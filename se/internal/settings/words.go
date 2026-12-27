package settings

// This file holds the words of the person. An agent's set applies only when the person asked for exactly it, in words
// that they typed into this chat. SE does not take the agent's word for that. Two witnesses must agree on what the person
// said, and on the question that they answered: the hooks of the harness, and the record of the session. The prompt hook
// cannot tell who sent a prompt: it also runs for scheduled tasks and for the messages of other sessions. The record can,
// but a program can write a row into it. In doubt SE refuses.
//
// The rows of the record are no documented contract of Claude Code. SE takes only the marks that it knows for a typed
// message; a missing or unknown one is a no. This stops a mistake of an agent. It does not stop a fraud: an agent that
// forges a hook call and the record from its shell gets through, and perhaps one that starts a second claude there, as with
// a typed command (DEC-U42).

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"se/internal/cli"
)

// Words keeps the last words of the person in each chat of this daemon. A daemon that starts again knows none.
type Words struct {
	// Read gives each complete line of a record from an offset on, with the offset where it starts, and the offset after
	// the last one; below 0 it reads the end of the file (harness.Lines).
	Read func(path string, from int64, line func(at int64, text string)) (next int64, err error)
	// Folder gives the folder where the session of a record stands, "" when it cannot tell. cwd is where its shell is now,
	// which the agent moves (harness.SessionFolder).
	Folder func(record, cwd string) string
	// Land gives the SE projects at a folder.
	Land func(folder string) Land
	// Wait waits a moment for the harness, which writes the record beside its work.
	Wait func()

	mu    sync.Mutex
	chats map[string]*spoken
}

// Land is the SE projects at the folder of a session, each by its real top folder.
type Land struct {
	Own   string   // the one that the folder stands in; "" for none
	Below []string // those below the folder
	Links bool     // a link leads to one of them
}

// Change is the one change that an agent asks for: the project by its real top folder, the key, its old value and its
// new one, and the place.
type Change struct{ Top, Key, Old, Value, Scope string }

// tries is how often Look reads the record for a prompt that is not there yet.
const tries = 5

// unread is the offset of a record that nobody read yet.
const unread = -1

// spoken is what SE knows of one chat.
type spoken struct {
	record  string
	folder  string          // where the session stands; "": nobody knows
	owns    []string        // the project that the folder stood in at each look; an agent can make one or take one away
	below   map[string]bool // each project that ever stood below the folder in this chat
	links   bool            // a link led to one of them
	brought map[string]bool // the prompts that the hook brought: only their rows are believed
	seen    int64           // where the record ended at the last look, before a tool ran; unread: no look yet
	final   string          // the agent's last message of its turn, as the harness gave it at the end of the turn
	pending []heard         // the prompts since the last tool call: nobody knows yet who sent them
	last    *message
}

// heard is a prompt as the hook brought it. Its row stands after from: the harness can write it before it calls the hook.
type heard struct {
	text, record, final string
	from                int64
}

// message is the last message of the person. doubt says why it cannot count at all; "" when it can.
type message struct {
	heard
	at    int64     // where its row starts
	whole bool      // asked goes back to the person's message before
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
		w.chats[id] = &spoken{seen: unread, brought: map[string]bool{}, below: map[string]bool{}}
	}
	return w.chats[id]
}

// Start takes the start of a session: the projects that stand there before the agent does anything.
func (w *Words) Start(chat, cwd, record string) {
	if w == nil || chat == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stand(w.chat(chat), record, cwd)
}

// stand notes where the session stands, and the projects there now.
func (w *Words) stand(s *spoken, record, cwd string) {
	if s.folder == "" {
		s.folder = w.Folder(record, cwd)
	}
	if s.folder == "" {
		return
	}
	l := w.Land(s.folder)
	if !slices.Contains(s.owns, l.Own) {
		s.owns = append(s.owns, l.Own)
	}
	for _, p := range l.Below {
		s.below[p] = true
	}
	s.links = s.links || l.Links
}

// means says whether "the project" of the person can only be the one at top: their session stands in it, or it is the
// only one that ever stood below the folder of the session.
func (s *spoken) means(top string) bool {
	if s.folder == "" || len(s.owns) != 1 {
		return false
	}
	return s.owns[0] == top || s.owns[0] == "" && !s.links && len(s.below) == 1 && s.below[top]
}

// name gives the project at top as the person sees it from the folder of their session.
func (s *spoken) name(top string) string {
	switch rel, below := strings.CutPrefix(top, strings.TrimSuffix(s.folder, "/")+"/"); {
	case s.folder == "":
		return top
	case below:
		return rel
	case len(s.owns) == 1 && s.owns[0] == top:
		return path.Base(top)
	}
	return top
}

// Hear takes a prompt that the hook brings, before the model reads it. cwd is the folder of the hook call; record is the
// file of the session's record.
func (w *Words) Hear(chat, cwd, record, prompt string) {
	if w == nil || chat == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.chat(chat)
	w.stand(s, record, cwd)
	if s.record != record {
		s.record, s.seen = record, unread
	}
	var end int64 // after the last row of the agent and its tools: the prompt's row can stand there already
	ended := false
	next, err := w.Read(record, unread, func(at int64, text string) {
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
	case errors.Is(err, fs.ErrNotExist): // the first message of a session: its record is not there yet
		s.seen = 0
	case err == nil && (s.seen == unread || next < s.seen): // a record that got shorter is written anew
		s.seen = end
	}
	h := heard{text: strings.TrimSpace(prompt), record: record, final: s.final, from: s.seen}
	s.final = "" // it was the last message before this prompt only
	s.brought[h.text] = true
	s.pending = append(s.pending, h)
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
		if m := w.find(chat, h, same, s.brought); m != nil {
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
func (w *Words) find(chat string, h heard, same int, brought map[string]bool) *message {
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
			switch {
			case l.at < h.from:
			case !l.prompts(h.text): // one with more text than the hook brought is in doubt
				if l.holds(h.text) {
					others++
				}
			case l.sender(chat) == nobody:
				others++
			default:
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
		switch ls[last].sender(chat) {
		case tapped:
			m.doubt = "the last message of the person was tapped or suggested, and not typed"
		case unsure:
			m.doubt = unclear
		}
		m.asked, m.whole = before(chat, ls[:last], brought)
		m.sent = ls[last].sent()
		for _, q := range queue(ls[:last]) { // a message can wait for long before its row comes
			if q.text == h.text && (m.sent.IsZero() || q.at.Before(m.sent)) {
				m.sent = q.at
			}
		}
		return m
	}
	return &message{doubt: unclear}
}

// unclear is the doubt about a prompt whose row is missing, or stands there twice.
const unclear = "SE cannot tell who sent the last message of this chat"

// before gives what the agent said since the person's message before, and whether the part of the record that SE reads
// goes back to it. A message of the person ends only what was said before they sent it.
func before(chat string, ls []line, brought map[string]bool) (said []remark, whole bool) {
	whole = len(ls) == 0 || ls[0].at == 0
	for _, l := range ls {
		switch {
		case l.Side:
		case l.Type == "assistant":
			said = append(said, l.remarks()...)
		case l.sender(chat) > unsure && slices.ContainsFunc(slices.Collect(maps.Keys(brought)), l.prompts):
			whole = true
			sent := l.sent()
			said = slices.DeleteFunc(said, func(r remark) bool { return !sent.IsZero() && r.at.Before(sent) })
		}
	}
	return said, whole
}

// queued is a prompt in the queue.
type queued struct {
	text string
	at   time.Time
}

// queue gives the prompts that wait in the queue after the rows.
func queue(ls []line) []queued {
	var out []queued
	for _, l := range ls {
		if l.Type != "queue-operation" {
			continue
		}
		text, _ := l.Content.(string)
		text = strings.TrimSpace(text)
		switch i := slices.IndexFunc(out, func(q queued) bool { return q.text == text }); {
		case l.Operation == "enqueue":
			out = append(out, queued{text, l.At})
		case l.Operation == "dequeue" && len(out) > 0: // it names no text: the oldest goes
			out = out[1:]
		case i >= 0:
			out = slices.Delete(out, i, i+1)
		}
	}
	return out
}

// sent gives when a prompt was sent, by its own row; zero when the row does not say it.
func (r recorded) sent() time.Time {
	var out time.Time
	for _, t := range []time.Time{ms(r.SentMs), ms(r.Attachment.SentMs)} {
		if !t.IsZero() && (out.IsZero() || t.Before(out)) {
			out = t
		}
	}
	if r.Type == "attachment" && out.IsZero() || !out.IsZero() && r.At.Before(out) { // the time of an attachment is the one at which it went into the queue
		return r.At
	}
	return out
}

// Taken is what Take gives.
type Taken struct {
	Words    string // the words of the person that order the change; "" when they do not
	Cause    string // why they do not
	Question string // the one question to ask then; "" when no question can say it
	Place    string // the place that the person's words name when only the place differs
	Project  string // the project as the person sees it
}

// Take gives the words of the person that order this one change, and spends them: an order counts once.
func (w *Words) Take(chat string, c Change) Taken {
	const none = "no typed word of the person in this chat asks for it"
	if w == nil {
		return Taken{Cause: none, Project: path.Base(c.Top)}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.look(chat)
	s := w.chats[chat]
	if s == nil { // SE started again: the question names the whole path, for nobody knows where the session stands
		s = &spoken{}
	}
	if s.folder != "" {
		w.stand(s, s.record, "")
	}
	out := Taken{Project: s.name(c.Top)}
	if showable(out.Project, c) {
		out.Question = Question(out.Project, c)
	}
	m := s.last
	switch {
	case m == nil:
		out.Cause = none
	case m.doubt != "":
		out.Cause = m.doubt
	default:
		out.Cause = w.after(chat, m)
	}
	if out.Cause != "" {
		return out
	}
	at, named, ok := order(m.text, c.Key, c.Value, out.Project)
	switch {
	case ok && at != c.Scope:
		out.Cause, out.Place = "the person's words name another place", at
	case ok && !named && !s.means(c.Top):
		out.Cause = "the person's words do not say which project they mean"
	case ok:
		out.Words = m.text
	case !agrees(m.text):
		out.Cause = "the last message of the person is no plain order for this change"
	case out.Question == "":
		out.Cause = "no question can say this change plainly"
	default:
		if out.Cause = m.answers(out.Question); out.Cause == "" {
			out.Words = m.text + " (to: " + out.Question + ")"
		}
	}
	if out.Words != "" {
		m.doubt = "the last order of the person is done already"
	}
	return out
}

// after says why the message m is not the person's last word; "" when it is. A message that the hook did not bring, or
// that still waits in the queue, can take the order back.
func (w *Words) after(chat string, m *message) string {
	ls, err := w.rows(m.record, unread)
	i := slices.IndexFunc(ls, func(l line) bool { return l.at == m.at })
	if err != nil || i < 0 {
		return unclear
	}
	if slices.ContainsFunc(ls[i+1:], func(l line) bool { return l.sender(chat) != nobody }) {
		return "the person wrote something after it, or stopped the agent"
	}
	for _, q := range queue(ls) {
		if m.sent.IsZero() || q.at.After(m.sent) && q.text != m.text {
			return "a message waits, and SE cannot tell yet who sent it"
		}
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
	if last == nil || !m.whole || strings.TrimSpace(last.text) != q || strings.TrimSpace(m.final) != q {
		return no
	}
	if m.sent.IsZero() || last.at.IsZero() || !last.at.Before(m.sent) {
		return "SE cannot tell that the person's yes came after the question"
	}
	return ""
}

// asks says whether a text of the agent can ask for a yes: it holds a question mark of any kind, or the word yes or no.
func asks(s string) bool {
	return strings.ContainsAny(s, "?？؟⸮\u037e⁇⁈⁉﹖︖❓❔¿‽՞፧꘏⳺⳻") || strings.Contains(s, "&quest") || strings.Contains(s, "&#") ||
		slices.ContainsFunc(strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) }),
			func(w string) bool { return slices.Contains([]string{"yes", "no", "ja", "nein"}, low(w)) })
}

// Sentence is the plain order for a change. The person can say it as it stands.
func Sentence(key string, value any, scope string) string {
	return cli.SetSentence(key, value, scope == FromProject, "")
}

// Question is the one question that a yes of the person answers.
// It names the project, the key, and the old and the new value, so the yes covers exactly these.
func Question(project string, c Change) string {
	old, place := c.Old, "this chat in "+project
	if old == "" {
		old = "empty"
	}
	if c.Scope == FromProject {
		place = "the project " + project
	}
	return "Set " + c.Key + " from " + old + " to " + c.Value + " for " + place + "?"
}

// showable says whether the names in the question read as what they are.
func showable(project string, c Change) bool {
	return plainName.MatchString(project) && !slices.Contains(small(), strings.ToLower(project)) && (c.Old == "" || plainValue.MatchString(c.Old))
}

// plainName is a name of a project that can stand in the question.
var plainName = regexp.MustCompile(`^/?[A-Za-z0-9_][A-Za-z0-9._/-]{0,119}$`)

// NeverByWord says that the person changes the key only by their own command: the settings that hold this lock, or that
// open a way around it. This is the one list of them; TestNoGuardOfTheSettingsGoesByWord looks for one that is missing.
func NeverByWord(key string) bool {
	return strings.HasPrefix(key, "guard.settings.") || slices.Contains([]string{
		"guard.acts.reserved",  // an agent would do the acts of a person
		"guard.shell.unparsed", // a line that SE cannot read could hide a call of the hook
		"guard.files.outside",  // the record of the session lies outside the project
		"guard.files.link-outside",
		"guard.shell.inline-code", // each hides a call of the hook in the text of another program
		"guard.shell.nested",
		"guard.shell.old-shell",
		"tests.command",  // se push runs it
		"release.branch", // another name takes the real one out of its guard
		"private.list",   // another file takes the private terms out of the check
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

// order reads the text as one plain order of key and value, and gives its place, and whether it names the project. It starts with its verb and takes only
// words that it knows: a reason, a condition, a doubt, a quote or a second matter makes it no plain order, and the agent asks.
func order(text, key, value, project string) (place string, named, ok bool) {
	ws := words(text)
	for len(ws) > 0 && slices.Contains([]string{"please", "ok", "okay", "yes", "now", "ja", "bitte", "jetzt"}, low(ws[0])) {
		ws = ws[1:]
	}
	if strings.ContainsAny(strings.TrimSpace(text), "\n\r") || len(ws) == 0 ||
		!slices.Contains([]string{"set", "switch", "turn", "change", "setz", "setze", "stell", "stelle", "schalt", "schalte"}, low(ws[0])) {
		return "", false, false
	}
	keys, values, chat, whole := 0, 0, false, false
	for i, w := range ws[1:] {
		switch l := low(w); {
		case w == project && !named && slices.Contains([]string{"project", "projekt"}, low(ws[i])): // right after "the project"
			named = true
		case l == key:
			keys++
		case w == value, l == value && slices.ContainsFunc([]string{"guard.", "rule.", "component."}, func(p string) bool { return strings.HasPrefix(key, p) }):
			values++
		case !slices.Contains(small(), l):
			return "", false, false
		case l == "chat" || l == "session":
			chat = true
		case l == "project" || l == "projekt":
			whole = true
		}
	}
	if keys != 1 || values != 1 || chat && whole {
		return "", false, false
	}
	if whole {
		return FromProject, named, true
	}
	return FromSession, false, true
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
	unsure               // perhaps a person: it orders nothing, and takes an order back
	tapped               // a person sent it, and the harness says that they may not have typed it: an agent can write the text of a button
	person               // a person typed it
)

// sender says who sent the row's prompt, by the marks that the harness gives a message of the person.
func (r recorded) sender(chat string) sender {
	a := r.Attachment
	if r.Session != chat || r.Meta || r.Side || r.Summary || r.Task != "" || r.Fire != "" {
		return nobody
	}
	from, known := r.marks, false
	switch {
	case r.Type == "user" && len(blocks(r.Message.Content)) > 0:
		known = r.Turn == "human" && r.RowSource == "" && slices.Contains([]string{"sdk", "typed"}, r.Source)
	case r.Type == "attachment" && a.Type == "queued_command": // sent while the agent works
		from, known = a.marks, a.Mode == "prompt" && a.Human && !a.Meta && r.RowSource == ""
	default:
		return nobody
	}
	switch {
	case from.Origin.Kind != "" && from.Origin.Kind != "human":
		return nobody
	case from.Origin.Kind == "" || !known:
		return unsure
	case r.NotTyped || r.Perhaps || a.NotTyped || a.Perhaps:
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

// said gives the text blocks of a row's prompt.
func (r recorded) said() []string {
	switch {
	case r.Type == "user":
		return blocks(r.Message.Content)
	case r.Type == "attachment" && r.Attachment.Type == "queued_command":
		return blocks(r.Attachment.Prompt)
	}
	return nil
}

// prompts says whether the row is the one of the prompt with this text, whoever sent it. The whole text counts, not a
// part of it.
func (r recorded) prompts(text string) bool {
	ts := r.said()
	return len(ts) > 0 && strings.TrimSpace(strings.Join(ts, "\n")) == text
}

// holds says whether one block of the row's prompt is the text.
func (r recorded) holds(text string) bool {
	return slices.ContainsFunc(r.said(), func(t string) bool { return strings.TrimSpace(t) == text })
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
		case strings.HasSuffix(name, "SendUserMessage"), strings.HasSuffix(name, "SendUserFile"), strings.HasSuffix(name, "PushNotification"):
			if b, _ := json.Marshal(in); asks(string(b)) {
				out = append(out, remark{at: r.At, box: true})
			}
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
