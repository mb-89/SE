package settings

// This file holds the words of the person. An agent's set applies only when the person asked for exactly it, in words
// that they typed into this chat. SE does not take the agent's word for that. Two witnesses must agree: the prompt hook,
// which hears each prompt before the model runs, and the record of the session, which says who sent it. The hook alone
// cannot tell: it also runs for scheduled tasks and for the messages of other sessions. The record alone does not count
// either: a program can write a row into it. In doubt SE refuses.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"se/internal/cli"
)

// Words keeps the last words of the person in each chat of this daemon. A daemon that starts again knows none.
type Words struct {
	// Read gives the lines of a record from an offset on, and the next offset; below 0 it reads the end (harness.Lines).
	Read func(path string, from int64) (lines []string, next int64, err error)
	// Wait waits a moment for the harness, which writes the record beside its work.
	Wait func()

	mu    sync.Mutex
	chats map[string]*spoken
}

// tries is how often Look reads the record for a prompt that is not there yet.
const tries = 5

// spoken is what SE knows of one chat.
type spoken struct {
	record  string
	pending []heard // the prompts since the last tool call: nobody knows yet who sent them
	last    *message
}

// heard is a prompt as the hook brought it. from is the end of the record then: its row comes after it.
type heard struct {
	text string
	from int64
	past trail
}

// message is the last message of the person. lost: SE cannot tell who sent the last prompt, so it knows no last message.
type message struct {
	text  string
	sent  time.Time // when the person sent it; zero: nothing says it
	asked []remark  // what the agent said since the person's message before
	used  bool
	lost  bool
}

// remark is a text of the agent that the person sees.
type remark struct {
	text string
	at   time.Time
}

// trail is what the record says before a prompt: the agent's texts since the last message of the person, and when the
// prompt went into the queue.
type trail struct {
	said   []remark
	queued time.Time
}

// Hear takes a prompt that the hook brings, before the model reads it. record is the file of the session's record.
func (w *Words) Hear(chat, record, prompt string) {
	if w == nil || chat == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.chats == nil {
		w.chats = map[string]*spoken{}
	}
	s := w.chats[chat]
	if s == nil {
		s = &spoken{}
		w.chats[chat] = s
	}
	s.record = record
	h := heard{text: strings.TrimSpace(prompt), from: -1}
	if lines, next, err := w.Read(record, -1); err == nil {
		h.from = next
		for _, l := range lines {
			if r, ok := rowOf(l); ok {
				h.past.add(r, h.text)
			}
		}
	} else if errors.Is(err, fs.ErrNotExist) { // the first message of a session: its record is not there yet
		h.from = 0
	}
	s.pending = append(s.pending, h)
}

// Look finds out who sent the prompts that were heard since the last tool call. It runs before a tool of the agent does,
// so no program of the agent can have written their rows. A prompt with no row by then is one that SE knows nothing of.
func (w *Words) Look(chat string) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.chats[chat]
	if s == nil {
		return
	}
	for _, h := range s.pending {
		switch r, past, ok := w.find(s.record, h); {
		case !ok:
			s.last = &message{lost: true}
		case r.person(chat):
			s.last = &message{text: h.text, sent: r.sent(past.queued), asked: past.said}
		}
	}
	s.pending = nil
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

// find gives the row of the prompt h and what the record says before it.
func (w *Words) find(record string, h heard) (recorded, trail, bool) {
	for i := 0; h.from >= 0 && i < tries; i++ {
		if i > 0 {
			w.Wait()
		}
		lines, _, err := w.Read(record, h.from)
		if err != nil {
			continue
		}
		past := trail{slices.Clone(h.past.said), h.past.queued}
		for _, l := range lines {
			r, ok := rowOf(l)
			if !ok {
				continue
			}
			if r.prompts(h.text) {
				return r, past, true
			}
			past.add(r, h.text)
		}
	}
	return recorded{}, trail{}, false
}

// Take gives the words of the person that order this one change, and spends them: an order counts once. Else it gives why
// they do not. place is the place that the person's words name when only the place differs.
func (w *Words) Take(chat, key, value, scope string) (words, cause, place string) {
	const none = "no typed word of the person in this chat asks for it"
	if w == nil {
		return "", none, ""
	}
	w.Look(chat)
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.chats[chat]
	switch {
	case s == nil || s.last == nil:
		return "", none, ""
	case s.last.lost:
		return "", "SE cannot tell who sent the last message of this chat", ""
	case s.last.used:
		return "", "the last order of the person is done already", ""
	}
	t := s.last
	switch at, ok := order(t.text, key, value); {
	case ok && at == scope:
		t.used = true
		return t.text, "", ""
	case ok:
		return "", "the person's words name another place", at
	}
	if !agrees(t.text) {
		return "", "the last message of the person is no plain order for this change", ""
	}
	if cause := t.answers(Question(key, value, scope)); cause != "" {
		return "", cause, ""
	}
	t.used = true
	return t.text + " (to: " + Question(key, value, scope) + ")", "", ""
}

// answers says why the message is no answer to the question q; "" when it is one: q is the last line of the agent's
// last text, no other question stands beside it, and it went out before the person sent the message.
func (t *message) answers(q string) string {
	const no = "the person's yes does not answer the one question for this change"
	if len(t.asked) == 0 {
		return no
	}
	last := t.asked[len(t.asked)-1]
	marks := 0
	for _, r := range t.asked {
		marks += strings.Count(plain(r.text), "?")
	}
	text := strings.TrimSpace(plain(last.text))
	head, ok := strings.CutSuffix(text, q)
	if !ok || head != "" && !strings.HasSuffix(strings.TrimRight(head, " "), "\n") || marks != 1 || strings.ContainsAny(last.text, `<>[]\|~{}$&`) {
		return no
	}
	if t.sent.IsZero() || last.at.IsZero() || !last.at.Before(t.sent) {
		return "SE cannot tell that the person's yes came after the question"
	}
	return ""
}

// plain gives the text without the marks of Markdown that a question can have around it, and with one question mark for each kind.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '*', '`', '\r':
			return -1
		case '？', '؟', '⸮', '\u037e', '⁇', '⁈', '⁉', '﹖':
			return '?'
		}
		return r
	}, s)
}

// Sentence is the plain order for a change. The person can say it as it stands.
func Sentence(key string, value any, scope string) string {
	return cli.SetSentence(key, value, scope == FromProject)
}

// Question is the one question that a yes of the person answers.
func Question(key string, value any, scope string) string { return Sentence(key, value, scope) + "?" }

// NeverByWord says that the person changes the key only by their own command: the guards that hold this lock.
func NeverByWord(key string) bool {
	return slices.Contains([]string{"guard.settings.files", "guard.settings.agent-change", "guard.acts.reserved"}, key)
}

// sayable says whether a value can stand in the question as the person reads it: one short line with nothing hidden.
func sayable(value string) bool {
	return value != "" && len([]rune(value)) <= 80 && value == strings.TrimSpace(value) &&
		!strings.ContainsAny(value, "?*`"+`<>[]\|~{}$&`) && !strings.ContainsFunc(value, func(r rune) bool { return !unicode.IsPrint(r) })
}

// words gives the words of a sentence in lower case, without the marks around them.
func words(s string) []string {
	var out []string
	for _, f := range strings.Fields(s) {
		f = strings.Trim(strings.TrimRight(f, ".,!;:`"), "`")
		if f != "" {
			out = append(out, strings.ToLower(f))
		}
	}
	return out
}

// order reads the text as one plain order of key and value, and gives its place. It takes only words that it knows: a
// condition, a doubt, a quote or a second matter makes it no plain order, and the agent asks.
func order(text, key, value string) (place string, ok bool) {
	if strings.Contains(plain(text), "?") {
		return "", false
	}
	said, why := reason(text)
	if holds(words(why), "but", "unless", "until", "only", "after", "if", "when", "once", "except", "wait", "before", "stop", "no", "leave",
		"undo", "forget", "later", "don't", "don’t", "dont", "never", "aber", "erst", "wenn", "nur", "außer", "ausser", "nachdem", "bis",
		"bevor", "sobald", "falls", "sofern", "nein", "lass", "doch", "warte", "später", "nie") ||
		strings.Contains(strings.Join(words(why), " "), "do not") || strings.ContainsAny(why, "\"“”„<>") {
		return "", false
	}
	verb, keys, values, chat, project := false, 0, 0, false, false
	for _, w := range words(said) {
		switch {
		case w == strings.ToLower(key):
			keys++
		case w == strings.ToLower(value):
			values++
		case holds([]string{w}, "set", "switch", "turn", "change", "setz", "setze", "stell", "stelle", "schalt", "schalte"):
			verb = true
		case w == "chat" || w == "session":
			chat = true
		case w == "project" || w == "projekt":
			project = true
		case !holds([]string{w}, "please", "to", "for", "this", "the", "in", "guard", "setting", "now", "ok", "okay", "yes", "ja", "bitte", "auf",
			"für", "fuer", "diesen", "dieses", "diese", "das", "den", "die", "im", "einstellung", "jetzt"):
			return "", false
		}
	}
	if !verb || keys != 1 || values != 1 || chat && project {
		return "", false
	}
	if project {
		return FromProject, true
	}
	return FromSession, true
}

// reason parts an order from the reason that the person gives after it.
func reason(text string) (said, why string) {
	low := strings.ToLower(text)
	at, n := len(text), 0
	if len(low) != len(text) { // a letter whose small form has another length: the places would not fit
		return text, ""
	}
	for _, w := range []string{" because ", " since ", " weil ", " denn ", " reason: ", " grund: "} {
		if i := strings.Index(low, w); i >= 0 && i < at {
			at, n = i, len(w)
		}
	}
	return text[:at], text[min(len(text), at+n):]
}

func holds(ws []string, any ...string) bool {
	return slices.ContainsFunc(ws, func(w string) bool { return slices.Contains(any, w) })
}

// agrees says whether the whole text is a plain yes.
func agrees(text string) bool {
	return !strings.Contains(plain(text), "?") && slices.Contains([]string{"yes", "y", "yes please", "yes do it", "yes do that", "ok", "okay", "ok do it", "sure", "do it",
		"go ahead", "ja", "ja bitte", "ja mach das", "ja mach", "mach das", "mach es", "👍"}, strings.Join(words(text), " "))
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
	NotTyped  bool      `json:"textNotTyped"`
	Source    string    `json:"promptSource"`
	Turn      string    `json:"turnOrigin"`
	Task      string    `json:"scheduledTaskId"`
	Fire      string    `json:"scheduledFireId"`
	Operation string    `json:"operation"`
	Content   any       `json:"content"`
	Origin    origin    `json:"origin"`
	Message   struct {
		Content any `json:"content"`
	} `json:"message"`
	Attachment struct {
		Type     string `json:"type"`
		Prompt   any    `json:"prompt"`
		Mode     string `json:"commandMode"`
		Meta     bool   `json:"isMeta"`
		NotTyped bool   `json:"textNotTyped"`
		Origin   origin `json:"origin"`
		SentMs   int64  `json:"sentAtMs"`
	} `json:"attachment"`
}

// origin says who sent a prompt.
type origin struct {
	Kind string `json:"kind"`
}

// queued is the type of an attachment with a prompt that came while the agent worked.
const queued = "queued_command"

// rowOf reads a line of the record; false for one that is no row.
func rowOf(line string) (recorded, bool) {
	var r recorded
	return r, json.Unmarshal([]byte(line), &r) == nil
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

// prompts says whether the row is the one of the prompt with this text, whoever sent it.
func (r recorded) prompts(text string) bool {
	var ts []string
	switch {
	case r.Type == "user":
		ts = blocks(r.Message.Content)
	case r.Type == "attachment" && r.Attachment.Type == queued:
		ts = blocks(r.Attachment.Prompt)
	}
	return len(ts) > 0 && (strings.TrimSpace(strings.Join(ts, "\n")) == text ||
		slices.ContainsFunc(ts, func(t string) bool { return strings.TrimSpace(t) == text }))
}

// person says whether a person typed the row's prompt into the chat. It takes the harness's own word for it, and any
// mark of another sender takes that away.
func (r recorded) person(chat string) bool {
	if r.Session != chat || r.Meta || r.Side || r.Summary || r.NotTyped || r.Task != "" || r.Fire != "" ||
		slices.Contains([]string{"scheduled", "task_notification"}, r.Turn) || r.Source == "system" {
		return false
	}
	if r.Type == "attachment" {
		a := r.Attachment
		return a.Origin.Kind == "human" && a.Mode == "prompt" && !a.Meta && !a.NotTyped
	}
	return r.Origin.Kind == "human"
}

// sent gives when the person sent the prompt: the earliest time that the record names, for the row itself can come later. Zero:
// a prompt that waited, and nothing says since when.
func (r recorded) sent(inQueue time.Time) time.Time {
	at := r.At
	known := r.Type == "user"
	for _, t := range []time.Time{ms(r.SentMs), ms(r.Attachment.SentMs), inQueue} {
		if t.IsZero() {
			continue
		}
		known = true
		if t.Before(at) {
			at = t
		}
	}
	if !known {
		return time.Time{}
	}
	return at
}

func ms(n int64) time.Time {
	if n <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(n)
}

// add takes the row r, which stands before the prompt with this text.
func (t *trail) add(r recorded, prompt string) {
	switch {
	case r.Side:
	case r.Type == "assistant":
		for _, s := range blocks(r.Message.Content) {
			t.said = append(t.said, remark{s, r.At})
		}
	case r.Type == "queue-operation":
		if s, _ := r.Content.(string); r.Operation == "enqueue" && strings.TrimSpace(s) == prompt {
			t.queued = r.At
		}
	default:
		if r.prompts(prompt) { // the queue held that one
			t.queued = time.Time{}
		}
		if r.person(r.Session) && len(blocks(r.Message.Content))+len(blocks(r.Attachment.Prompt)) > 0 {
			t.said = nil
		}
	}
}
