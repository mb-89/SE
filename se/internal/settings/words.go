package settings

// This file holds the words of the person. An agent's set applies only when the person asked for exactly it, in words
// that they typed into this chat. SE does not take the agent's word for that. Two witnesses must agree on what the person
// said, and on the question that they answered: the hooks of the harness, and the record of the session. The prompt hook
// cannot tell who sent a prompt: it also runs for scheduled tasks and for the messages of other sessions. The record can,
// but a program can write a row into it. In doubt SE refuses.
//
// The rows of the record are no documented contract of Claude Code. SE takes only the marks that it knows for a typed
// message; a missing or unknown one is a no. This stops a mistake of an agent. It does not stop a fraud: an agent that
// forges a hook call and the record from its shell gets through, as with a typed command (DEC-U42).

import (
	"encoding/json"
	"errors"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/cli"
)

// Words keeps the last words of the person in each chat of this daemon. A daemon that starts again knows none.
type Words struct {
	// Read gives each complete line of a record from an offset on, with the offset where it starts, and the offset after
	// the last one; below 0 it reads the end of the file (harness.Lines).
	Read func(path string, from int64, line func(at int64, text string)) (next int64, err error)
	// Wait waits a moment for the harness, which writes the record beside its work.
	Wait func()

	mu    sync.Mutex
	chats map[string]*spoken
}

// tries is how often Look reads the record for a prompt that is not there yet.
const tries = 5

// unread is the offset of a record that nobody read yet.
const unread = -1

// spoken is what SE knows of one chat.
type spoken struct {
	record  string
	seen    int64   // where the record ended at the last look, before a tool ran; unread: no look yet
	final   string  // the agent's last message of its turn, as the harness gave it at the end of the turn
	pending []heard // the prompts since the last tool call: nobody knows yet who sent them
	last    *message
}

// heard is a prompt as the hook brought it. Its row stands after from: the harness can write it before it calls the hook.
type heard struct {
	text, record, top, final string
	from                     int64
}

// message is the last message of the person. doubt says why it cannot count at all; "" when it can.
type message struct {
	heard
	at    int64     // where its row starts
	sent  time.Time // when the person sent it; zero: nothing says it
	asked []remark  // what the agent said since the person's message before
	doubt string
}

// remark is a text of the agent that the person sees. box: a tool shows it.
type remark struct {
	text string
	at   time.Time
	box  bool
}

// line is a row of the record with its place.
type line struct {
	at int64
	recorded
}

func (w *Words) chat(id string) *spoken {
	if w.chats == nil {
		w.chats = map[string]*spoken{}
	}
	if w.chats[id] == nil {
		w.chats[id] = &spoken{seen: unread}
	}
	return w.chats[id]
}

// Hear takes a prompt that the hook brings, before the model reads it. top is the project of the session's folder, ""
// for none; record is the file of the session's record.
func (w *Words) Hear(chat, top, record, prompt string) {
	if w == nil || chat == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.chat(chat)
	if s.record != record {
		s.record, s.seen = record, unread
	}
	if s.seen == unread {
		var end int64 // after the last row of the agent and its tools: the prompt's row can stand there already
		ended := false
		_, err := w.Read(record, unread, func(at int64, text string) {
			if ended {
				end, ended = at, false
			}
			var r recorded
			ended = json.Unmarshal([]byte(text), &r) == nil && (r.Type == "assistant" || r.Type == "user" && len(blocks(r.Message.Content)) == 0)
			if ended {
				end = at + 1
			}
		})
		switch {
		case err == nil:
			s.seen = end
		case errors.Is(err, fs.ErrNotExist): // the first message of a session: its record is not there yet
			s.seen = 0
		}
	}
	s.pending = append(s.pending, heard{text: strings.TrimSpace(prompt), record: record, top: top, final: s.final, from: s.seen})
}

// Final takes the last message of the agent at the end of its turn, as the hook brings it.
func (w *Words) Final(chat, text string) {
	if w == nil || chat == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.chat(chat).final = text
}

// Look finds out who sent the prompts that were heard since the last tool call. It runs before a tool of the agent does,
// so that no tool of this turn can have written their rows. A prompt with no row by then is one that SE knows nothing of.
func (w *Words) Look(chat string) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.look(chat)
}

func (w *Words) look(chat string) {
	s := w.chats[chat]
	if s == nil {
		return
	}
	for _, h := range s.pending {
		same := 0 // how often this text was heard: so many rows of it are in order
		for _, o := range s.pending {
			if o.text == h.text {
				same++
			}
		}
		if m := w.find(chat, h, same); m != nil {
			s.last = m
		}
	}
	s.pending = nil
	if next, err := w.Read(s.record, max(0, s.seen), func(int64, string) {}); err == nil && s.seen != unread {
		s.seen = next
	}
}

// Forget drops what SE knows of a chat that ended.
func (w *Words) Forget(chat string) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.chats, chat)
}

// rows gives the rows of a record from an offset on.
func (w *Words) rows(record string, from int64) ([]line, error) {
	var out []line
	_, err := w.Read(record, from, func(at int64, text string) {
		var r recorded
		if json.Unmarshal([]byte(text), &r) == nil {
			out = append(out, line{at, r})
		}
	})
	return out, err
}

// find gives the prompt h as a message of the person, nil for one of somebody else, or one with a doubt.
func (w *Words) find(chat string, h heard, same int) *message {
	for i := range tries {
		if i > 0 {
			w.Wait()
		}
		ls, err := w.rows(h.record, unread)
		if h.from == unread || err != nil {
			continue
		}
		people, others, last := 0, 0, 0
		for n, l := range ls {
			if l.at < h.from || !l.prompts(h.text) {
				continue
			}
			if l.sender(chat) == nobody {
				others++
			} else {
				people, last = people+1, n
			}
		}
		switch {
		case people+others == 0:
			continue
		case people == 0:
			return nil
		case others > 0 || people > same:
			return &message{doubt: unclear}
		}
		m := &message{heard: h, at: ls[last].at}
		if ls[last].sender(chat) == tapped {
			m.doubt = "the last message of the person was tapped or suggested, and not typed"
		}
		m.asked, m.sent = before(chat, ls[:last], ls[last], h.text)
		return m
	}
	return &message{doubt: unclear}
}

// unclear is the doubt about a prompt whose row is missing, or stands there twice.
const unclear = "SE cannot tell who sent the last message of this chat"

// before gives what the agent said since the person's message before the row at, and when the person sent that row: the
// earliest time that the record names.
func before(chat string, ls []line, at line, text string) (said []remark, sent time.Time) {
	var waits []time.Time // the prompts with this text in the queue
	for _, l := range ls {
		switch {
		case l.Side:
		case l.Type == "assistant":
			said = append(said, l.remarks()...)
		case l.Type == "queue-operation" && l.Operation == "enqueue":
			if s, _ := l.Content.(string); strings.TrimSpace(s) == text {
				waits = append(waits, l.At)
			}
		default:
			if l.prompts(text) && len(waits) > 0 { // the queue held that one
				waits = waits[1:]
			}
			if l.sender(chat) != nobody {
				said = nil
			}
		}
	}
	times := []time.Time{ms(at.SentMs), ms(at.Attachment.SentMs)}
	if at.Type == "attachment" { // its time is the one at which it went into the queue
		times = append(times, at.At)
	}
	if len(waits) > 0 {
		times = append(times, waits[0])
	}
	for _, t := range times {
		if !t.IsZero() && (sent.IsZero() || t.Before(sent)) {
			sent = t
		}
	}
	if !sent.IsZero() && at.At.Before(sent) {
		sent = at.At
	}
	return said, sent
}

// Take gives the words of the person that order this one change in the project top, and spends them: an order counts once.
// Else it gives why they do not. place is the place that the person's words name when only the place differs.
func (w *Words) Take(chat, top, key, value, scope string) (words, cause, place string) {
	const none = "no typed word of the person in this chat asks for it"
	if w == nil {
		return "", none, ""
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.look(chat)
	s := w.chats[chat]
	if s == nil || s.last == nil {
		return "", none, ""
	}
	m := s.last
	switch {
	case m.doubt != "":
		return "", m.doubt, ""
	case m.top == "" || m.top != top:
		return "", "the person's session stands in no folder of this project", ""
	}
	if cause := w.after(chat, m); cause != "" {
		return "", cause, ""
	}
	words = m.text
	at, ok := order(m.text, key, value)
	switch {
	case ok && at != scope:
		return "", "the person's words name another place", at
	case !ok && !agrees(m.text):
		return "", "the last message of the person is no plain order for this change", ""
	case !ok:
		q := Question(key, value, scope)
		if cause := m.answers(q); cause != "" {
			return "", cause, ""
		}
		words += " (to: " + q + ")"
	}
	m.doubt = "the last order of the person is done already"
	return words, "", ""
}

// after says why the message m is not the person's last word; "" when it is. A message that the hook did not bring, or
// that still waits in the queue, can take the order back.
func (w *Words) after(chat string, m *message) string {
	ls, err := w.rows(m.record, m.at)
	if err != nil || len(ls) == 0 || ls[0].at != m.at {
		return unclear
	}
	waits := 0
	for _, l := range ls[1:] {
		switch {
		case l.sender(chat) != nobody:
			return "the person wrote something after it"
		case l.Type != "queue-operation":
		case l.Operation == "enqueue":
			waits++
		case waits > 0: // taken out of the queue: its row says who sent it
			waits--
		}
	}
	if waits > 0 {
		return "a message waits, and SE cannot tell yet who sent it"
	}
	return ""
}

// answers says why the message is no answer to the question q; "" when it is one: q is the whole last message of the
// agent, no other question stands beside it, and it went out before the person sent the answer.
func (m *message) answers(q string) string {
	const no = "the person's yes does not answer the one question for this change"
	var last *remark
	for i, r := range m.asked {
		if r.box {
			if strings.TrimSpace(r.text) != q {
				return no
			}
			continue
		}
		last = &m.asked[i]
		if strings.TrimSpace(r.text) != q && asks(r.text) {
			return no
		}
	}
	if last == nil || strings.TrimSpace(last.text) != q || !strings.HasSuffix(strings.TrimSpace(m.final), q) {
		return no
	}
	if m.sent.IsZero() || last.at.IsZero() || !last.at.Before(m.sent) {
		return "SE cannot tell that the person's yes came after the question"
	}
	return ""
}

// asks says whether a text holds a question mark of any kind.
func asks(s string) bool {
	return strings.ContainsAny(s, "?？؟⸮\u037e⁇⁈⁉﹖︖❓❔¿") || strings.Contains(s, "&quest") || strings.Contains(s, "&#")
}

// Sentence is the plain order for a change. The person can say it as it stands.
func Sentence(key string, value any, scope string) string {
	return cli.SetSentence(key, value, scope == FromProject)
}

// Question is the one question that a yes of the person answers.
func Question(key string, value any, scope string) string { return Sentence(key, value, scope) + "?" }

// NeverByWord says that the person changes the key only by their own command: the settings that hold this lock, or that
// open a way around it. This is the one list of them; TestNoGuardOfTheSettingsGoesByWord looks for one that is missing.
func NeverByWord(key string) bool {
	return strings.HasPrefix(key, "guard.settings.") || slices.Contains([]string{
		"guard.acts.reserved",  // an agent would do the acts of a person
		"guard.shell.unparsed", // a line that SE cannot read could hide a call of the hook
		"guard.files.outside",  // the record of the session lies outside the project
		"guard.files.link-outside",
		"tests.command", // se push runs it
	}, key)
}

// plainValue is a value that can go by word: one word of plain letters, so that the question reads as what SE sets.
var plainValue = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/:+-]{0,59}$`)

// sayable says whether a value can go by word.
func sayable(value string) bool {
	return plainValue.MatchString(value) && !slices.Contains(small(), strings.ToLower(value)) && !strings.HasSuffix(value, ".")
}

// small are the small words that a plain order can hold after its verb.
func small() []string {
	return []string{"please", "to", "for", "this", "the", "in", "guard", "setting", "now", "chat", "session", "project", "bitte", "auf", "für", "fuer",
		"diesen", "dieses", "das", "den", "die", "im", "projekt", "einstellung", "jetzt"}
}

// words gives the words of a sentence, without the marks around them.
func words(s string) []string {
	var out []string
	for _, f := range strings.Fields(s) {
		if f = strings.Trim(strings.TrimRight(f, ".,!`"), "`"); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// low gives the letters A to Z of a word small, and leaves each other one: another alphabet has letters that look alike.
func low(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

// order reads the text as one plain order of key and value, and gives its place. It starts with its verb and takes only
// words that it knows: a reason, a condition, a doubt, a quote or a second matter makes it no plain order, and the agent asks.
func order(text, key, value string) (place string, ok bool) {
	ws := words(text)
	for len(ws) > 0 && slices.Contains([]string{"please", "ok", "okay", "yes", "now", "ja", "bitte", "jetzt"}, low(ws[0])) {
		ws = ws[1:]
	}
	if strings.ContainsAny(strings.TrimSpace(text), "\n\r") || len(ws) == 0 ||
		!slices.Contains([]string{"set", "switch", "turn", "change", "setz", "setze", "stell", "stelle", "schalt", "schalte"}, low(ws[0])) {
		return "", false
	}
	keys, values, chat, project := 0, 0, false, false
	for _, w := range ws[1:] {
		switch l := low(w); {
		case l == key:
			keys++
		case w == value, l == value && slices.Contains([]string{"off", "on", "warn", "block", "warning", "error", "info", "true", "false"}, value):
			values++
		case !slices.Contains(small(), l):
			return "", false
		case l == "chat" || l == "session":
			chat = true
		case l == "project" || l == "projekt":
			project = true
		}
	}
	if keys != 1 || values != 1 || chat && project {
		return "", false
	}
	if project {
		return FromProject, true
	}
	return FromSession, true
}

// agrees says whether the whole text is a plain yes.
func agrees(text string) bool {
	return slices.Contains([]string{"yes", "y", "yep", "yeah", "yes please", "yes do it", "yes do that", "yes go ahead", "yes thanks", "ok", "okay",
		"ok do it", "sure", "do it", "go ahead", "ja", "ja bitte", "ja gerne", "ja mach das", "ja mach", "mach das", "mach es", "klar", "👍"},
		low(strings.Join(words(text), " ")))
}

// recorded is a line of a record, as far as SE reads it.
type recorded struct {
	Type      string    `json:"type"`
	Session   string    `json:"sessionId"`
	At        time.Time `json:"timestamp"`
	SentMs    int64     `json:"sentAtMs"`
	Meta      bool      `json:"isMeta"`
	Side      bool      `json:"isSidechain"`
	Summary   bool      `json:"isCompactSummary"`
	Task      string    `json:"scheduledTaskId"`
	Fire      string    `json:"scheduledFireId"`
	Source    string    `json:"promptSource"`
	RowSource string    `json:"rowSource"`
	Turn      string    `json:"turnOrigin"`
	Operation string    `json:"operation"`
	Content   any       `json:"content"`
	marks
	Message struct {
		Content any `json:"content"`
	} `json:"message"`
	Attachment struct {
		Type   string `json:"type"`
		Prompt any    `json:"prompt"`
		Mode   string `json:"commandMode"`
		Meta   bool   `json:"isMeta"`
		Human  bool   `json:"humanTurn"`
		SentMs int64  `json:"sentAtMs"`
		marks
	} `json:"attachment"`
}

// marks are the marks of a prompt that say who sent it, and how.
type marks struct {
	Origin struct {
		Kind string `json:"kind"`
	} `json:"origin"`
	NotTyped bool `json:"textNotTyped"`
	Perhaps  bool `json:"mayNotBeTyped"`
}

// sender is who sent the prompt of a row.
type sender int

const (
	nobody sender = iota // no prompt, or one that no person sent into this chat
	tapped               // a person sent it, and the harness says that they may not have typed it: an agent can write the text of a button
	person               // a person typed it
)

// sender says who sent the row's prompt, by the marks that the harness gives a message of the person.
func (r recorded) sender(chat string) sender {
	a := r.Attachment
	if r.Session != chat || r.Meta || r.Side || r.Summary || r.Task != "" || r.Fire != "" || r.Source == "system" || r.RowSource != "" {
		return nobody
	}
	switch {
	case r.Type == "user" && r.Origin.Kind == "human" && r.Turn == "human" && len(blocks(r.Message.Content)) > 0:
	case r.Type == "attachment" && a.Type == "queued_command" && a.Origin.Kind == "human" && a.Mode == "prompt" && a.Human && !a.Meta: // sent while the agent works
	default:
		return nobody
	}
	if r.NotTyped || r.Perhaps || a.NotTyped || a.Perhaps {
		return tapped
	}
	return person
}

// blocks gives the text blocks of a content; none when it holds the result of a tool.
func blocks(content any) []string {
	switch c := content.(type) {
	case string:
		return []string{c}
	case []any:
		var out []string
		for _, b := range c {
			m, _ := b.(map[string]any)
			if m["type"] == "tool_result" {
				return nil
			}
			if s, ok := m["text"].(string); ok && m["type"] == "text" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// prompts says whether the row is the one of the prompt with this text, whoever sent it. The whole text counts, not a
// part of it.
func (r recorded) prompts(text string) bool {
	var ts []string
	switch {
	case r.Type == "user":
		ts = blocks(r.Message.Content)
	case r.Type == "attachment" && r.Attachment.Type == "queued_command":
		ts = blocks(r.Attachment.Prompt)
	}
	return len(ts) > 0 && strings.TrimSpace(strings.Join(ts, "\n")) == text
}

// remarks gives what a row of the agent shows the person: its texts, and the questions of the tools that ask.
func (r recorded) remarks() []remark {
	var out []remark
	for _, s := range blocks(r.Message.Content) {
		out = append(out, remark{text: s, at: r.At})
	}
	c, _ := r.Message.Content.([]any)
	for _, b := range c {
		m, _ := b.(map[string]any)
		in, _ := m["input"].(map[string]any)
		switch name, _ := m["name"].(string); {
		case m["type"] != "tool_use":
		case name == "WrapUp":
			if q, _ := in["ask"].(string); q != "" {
				out = append(out, remark{text: q, at: r.At, box: true})
			}
		case strings.HasSuffix(name, "AskUserQuestion"), name == "ExitPlanMode":
			out = append(out, remark{at: r.At, box: true})
		}
	}
	return out
}

func ms(n int64) time.Time {
	if n <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(n)
}
