package settings

// This file holds the answers of the person. An agent's set applies only when the person said yes to it, and there is one
// way to say it: SE writes a question for this one change, with a number of two digits, the agent sends it as its whole
// message, and the person types "yes" and the number. SE reads no other sentence. An order in the chat makes the agent ask.
//
// SE does not take the agent's word for the answer. The prompt hook brings what was typed, before the model reads it. It
// cannot tell who sent it: it also runs for scheduled tasks and for the messages of other sessions. The record of the
// session can tell. The Stop hook and the record both show that the question went out. In doubt nothing changes.
//
// The rows of the record are no documented contract of Claude Code. SE takes only the marks that it knows for a typed
// message; a missing or unknown one is a no. A question tool of the harness does not count: a hook can answer it for the
// person (code.claude.com/docs/en/hooks). All this stops a mistake of an agent. It does not stop a fraud: an agent that
// forges a hook call and the record from its shell gets through, and perhaps one that starts a second claude there, as with
// a typed command (DEC-U42).

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// Words keeps the questions of SE in each chat of this daemon, and the answers. A daemon that starts again knows none.
type Words struct {
	// Read gives each complete line of a record from an offset on, with the offset where it starts, and the offset after
	// the last one; below 0 it reads the end of the file (harness.Lines).
	Read func(path string, from int64, line func(at int64, text string)) (next int64, err error)
	// Folder gives the folder where the session of a record stands, "" when it cannot tell. cwd is where its shell is now
	// (harness.SessionFolder).
	Folder func(record, cwd string) string
	// Wait waits a moment for the harness, which writes the record beside its work.
	Wait func()
	// Pick gives a number from 0 to below n, by chance.
	Pick func(n int) int

	mu    sync.Mutex
	chats map[string]*spoken
}

// Change is the one change that an agent asks for: the project by its real top folder, the key, its old value and its
// new one, and the place.
type Change struct{ Top, Key, Old, Value, Scope string }

// question is a question of SE that nobody used up yet.
type question struct {
	Change
	number int
	text   string
	shown  bool // it was the whole last message of the agent
	// answer is where the person's yes stands in the record, and words what they typed; nil: no yes, or one taken back.
	answer *place
	words  string
}

// place is a place in a record. from: the prompts that went into the queue after it came later.
type place struct {
	record, text string
	at, from     int64
}

// tries is how often Look reads the record for a prompt that is not there yet.
const tries = 5

// unread is the offset of a record that nobody read yet.
const unread = -1

// spoken is what SE knows of one chat.
type spoken struct {
	record    string
	folder    string  // where the session stands; "": nobody knows
	seen      int64   // where the record ended at the last look, before a tool ran; unread: no look yet
	pending   []heard // the prompts since the last tool call: nobody knows yet who sent them
	questions []*question
	used      map[int]bool // the numbers of this chat: none comes twice while another is free
	asks      []*ask       // the questions for steps (steps.go)
	last      *newest      // the newest message of the person
	doubt     string       // why the last message of the person is no answer, where that helps them
}

// heard is a prompt as the hook brought it. Its row stands after from: the harness can write it before it calls the hook.
type heard struct {
	text, record string
	from         int64
	shown        []*question // the questions that had gone out by then
	to           *ask        // the question for a step that ended the last message of the agent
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
		w.chats[id] = &spoken{seen: unread, used: map[int]bool{}}
	}
	return w.chats[id]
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
	if s.folder == "" {
		s.folder = w.Folder(record, cwd)
	}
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
	h := heard{text: strings.TrimSpace(prompt), record: record, from: s.seen}
	for _, q := range s.questions {
		if q.shown {
			h.shown = append(h.shown, q)
		}
	}
	for _, a := range s.asks {
		if a.out {
			h.to = a
		}
	}
	s.pending = append(s.pending, h)
}

// Final takes the last message of the agent at the end of its turn, as the hook brings it.
func (w *Words) Final(chat, text string) {
	if w == nil || chat == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, q := range w.chat(chat).questions {
		q.shown = q.shown || strings.TrimSpace(text) == q.text
	}
	for _, a := range w.chat(chat).asks {
		a.out = strings.HasSuffix(strings.TrimSpace(text), a.text)
	}
}

// Look finds out who sent the prompts that were heard since the last tool call. It runs before a tool of the agent does,
// so that no tool of this turn can have written their rows. A prompt with no row by then is one that SE knows nothing of.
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
		same := 0 // how often this text was heard: so many rows of it are in order
		for _, o := range s.pending {
			if o.text == h.text {
				same++
			}
		}
		who, ls, n := w.find(chat, h, same)
		if who == nobody {
			continue
		}
		s.doubt = ""
		for _, q := range s.questions { // the last word of the person counts
			q.answer = nil
		}
		s.last = &newest{text: h.text, who: who, to: h.to}
		if who == person && h.to != nil {
			s.last.at = answered(ls, n, h, func(text string) bool { return strings.HasSuffix(text, h.to.text) }, 0)
		}
		number, yes := agrees(h.text)
		switch {
		case !yes:
			for _, q := range h.shown {
				if nearly.MatchString(h.text) && strings.Contains(h.text, fmt.Sprint(q.number)) {
					s.doubt = fmt.Sprintf("the answer has more or other signs than yes %d", q.number)
				}
			}
		case who == tapped:
			s.doubt = "the answer was tapped or suggested, and an agent can write such a text: the person types it"
		case who == unsure:
			s.doubt = "SE cannot tell who sent the answer"
		default:
			for _, q := range h.shown {
				if q.number == number {
					q.answer, q.words = answered(ls, n, h, func(text string) bool { return text == q.text }, q.number), h.text
				}
			}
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

// rows gives the rows at the end of a record.
func (w *Words) rows(record string) ([]line, error) {
	var out []line
	_, err := w.Read(record, unread, func(at int64, text string) {
		var r recorded
		if json.Unmarshal([]byte(text), &r) == nil {
			out = append(out, line{at, r})
		}
	})
	return out, err
}

// find gives who sent the prompt h, with the rows of the record and the number of its own.
func (w *Words) find(chat string, h heard, same int) (sender, []line, int) {
	for i := range tries {
		if i > 0 {
			w.Wait()
		}
		ls, err := w.rows(h.record)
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
			return nobody, nil, 0
		case others > 0 || people > same:
			return unsure, nil, 0
		}
		return ls[last].sender(chat), ls, last
	}
	return unsure, nil, 0
}

// answered gives the place of the answer h at the row n to the question that asks knows; nil when the record does not show the
// question before the answer, or shows its number (0: it has none) in other words of the agent after it. An answer can wait in the queue: then
// its place is there.
func answered(ls []line, n int, h heard, asks func(text string) bool, number int) *place {
	from := ls[n].at
	mine := func(l line) bool { return l.waiting() == h.text }
	waits, left := inQueue(ls[:n], ls[n].at)
	if i := slices.IndexFunc(waits, mine); i >= 0 {
		from = waits[i].at
	} else {
		for _, l := range left { // it left the queue before its row; one of before has the same text
			if mine(l) {
				from = l.at
			}
		}
	}
	asked := false
	for _, l := range ls[:n] {
		switch {
		case l.at >= from || l.Type != "assistant" || l.Side:
		case asks(strings.TrimSpace(strings.Join(blocks(l.Message.Content), "\n"))):
			asked = true
		case number > 0 && l.names(number): // the number got another meaning since
			asked = false
		}
	}
	if !asked {
		return nil
	}
	return &place{h.record, h.text, ls[n].at, from}
}

// Taken is what Take gives.
type Taken struct {
	Words    string // the words of the person that order the change; "" when there is no yes to it
	Doubt    string // why an answer did not count; "" when there was none
	Question string // the question to send then; "" when no question can say this change plainly
	Answer   string // what the person types for a yes
	Project  string // the project as the person sees it
}

// Take gives the person's yes to this one change, and spends it: a yes counts once. Without one it gives the question.
func (w *Words) Take(chat string, c Change) Taken {
	if w == nil {
		return Taken{Project: shown(path.Base(c.Top))}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.chat(chat)
	name := s.name(c.Top)
	out := Taken{Project: shown(name), Doubt: s.doubt}
	i := slices.IndexFunc(s.questions, func(q *question) bool { return q.Change == c })
	if i >= 0 && s.questions[i].answer != nil {
		q := s.questions[i]
		switch {
		case len(s.pending) > 0: // only a look before a tool of the agent settles who sent them
			out.Doubt = "SE cannot tell yet who sent the last message"
		default:
			out.Doubt = w.after(chat, q.answer)
		}
		if out.Doubt == "" {
			out.Words = q.words + " (to: " + q.text + ")"
			s.questions = slices.Delete(s.questions, i, i+1)
			return out
		}
	}
	if i < 0 {
		if !showable(name) {
			return out
		}
		q := &question{Change: c, number: w.number(s)}
		q.text = Question(out.Project, c, q.number)
		s.questions = append(s.questions, q)
		i = len(s.questions) - 1
	}
	out.Question, out.Answer = s.questions[i].text, fmt.Sprintf("yes %d", s.questions[i].number)
	return out
}

// number gives a number of two digits that this chat did not have yet. After the last one the oldest question goes, and
// the numbers of the others stay taken.
func (w *Words) number(s *spoken) int {
	const first, count = 10, 90
	if len(s.used) == count {
		if len(s.questions) == count {
			s.questions = s.questions[1:]
		}
		clear(s.used)
		for _, q := range s.questions {
			s.used[q.number] = true
		}
	}
	n := w.Pick(count)
	for s.used[first+n] {
		n = (n + 1) % count
	}
	s.used[first+n] = true
	return first + n
}

// after says why the answer at p is not the person's last word; "" when it is. A message that the hook did not bring, or
// that still waits in the queue, can take it back.
func (w *Words) after(chat string, p *place) string {
	ls, err := w.rows(p.record)
	i := slices.IndexFunc(ls, func(l line) bool { return l.at == p.at })
	if err != nil || i < 0 {
		return "SE cannot find the answer in the record of the session"
	}
	if slices.ContainsFunc(ls[i+1:], func(l line) bool { return l.sender(chat) != nobody }) {
		return "the person wrote something after the answer, or stopped the agent"
	}
	if slices.ContainsFunc(ls[i+1:], func(l line) bool { return l.prompts(p.text) || l.holds(p.text) }) {
		return "SE cannot tell who sent the answer"
	}
	if waits, _ := inQueue(ls, p.from); slices.ContainsFunc(waits, func(q line) bool { return q.at > p.from }) {
		return "a message waits, and SE cannot tell yet who sent it"
	}
	return ""
}

// inQueue gives the prompts that wait in the queue after the rows, and those that left it for the agent. Where the rows do not go back to the start of the record,
// an operation with no text can take out a prompt that they do not show: then it takes out none that came after keep.
func inQueue(ls []line, keep int64) (out, left []line) {
	for _, l := range ls {
		switch i := slices.IndexFunc(out, func(q line) bool { return q.waiting() == l.waiting() }); {
		case l.Type != "queue-operation":
		case l.enqueues():
			out = append(out, l)
		case l.Operation == "popAll": // the person took them back into their input
			out = nil
		case l.Operation == "dequeue": // it names no text: the oldest goes
			if len(out) > 0 && (ls[0].at == 0 || out[0].at <= keep) {
				out, left = out[1:], append(left, out[0])
			}
		case i >= 0:
			left = append(left, out[i])
			out = slices.Delete(out, i, i+1)
		}
	}
	return out, left
}

// name gives the project at top as the person sees it from the folder of their session: its short name, or its whole path
// where that could be another one.
func (s *spoken) name(top string) string {
	if s.folder == top || strings.HasPrefix(s.folder, top+"/") {
		return path.Base(top)
	}
	rel, below := strings.CutPrefix(top, strings.TrimSuffix(s.folder, "/")+"/")
	if s.folder == "" || !below || slices.Contains(strings.Split(s.folder, "/"), rel) {
		return top
	}
	return rel
}

// Question is the question for one change. It names the project, the key, and the old and the new value, so a yes covers
// exactly these. The agent can say before it that the answer will mean something more: the person reads this end last.
func Question(project string, c Change, number int) string {
	old, place := c.Old, "this chat in "+project
	switch {
	case old == "":
		old = "empty"
	case plainValue.MatchString(old):
	case readable(old):
		old = `"` + old + `"`
	default:
		old = "another value"
	}
	if c.Scope == FromProject {
		place = "the project " + project
	}
	return fmt.Sprintf("Set %s from %s to %s for %s? To do it, type: yes %d. A yes does this and nothing else.", c.Key, old, c.Value, place, number)
}

// showable says whether the name of a project can stand in the question.
func showable(project string) bool {
	return asciiName.MatchString(project) || readable(project)
}

// readable says whether a text can stand in the question in quotes: one line that a person sees as it is, with no sign that
// a chat reads as its own.
func readable(s string) bool {
	return s != "" && len(s) <= 255 && s == strings.Join(strings.Fields(s), " ") &&
		!strings.ContainsAny(s, "\"<>`\\*[]|~$?") && !strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
}

// asciiName is a name that needs no quotes.
var asciiName = regexp.MustCompile(`^/?[A-Za-z0-9][A-Za-z0-9._/-]*$`)

// shown gives a name as it stands in the question: in quotes where it could read as something else than a name.
func shown(name string) string {
	if asciiName.MatchString(name) {
		return name
	}
	return `"` + name + `"`
}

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
var plainValue = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9._/:+-]{0,58}[A-Za-z0-9/+])?$`)

// sayable says whether a value can go by word.
func sayable(value string) bool { return plainValue.MatchString(value) }

// nearly is a text that says yes, whatever else it holds.
var nearly = regexp.MustCompile(`(?i)yes|ja`)

// yes is the one form of an answer: the word and the number of the question, and nothing else.
var yes = regexp.MustCompile(`^(?i:yes|ja)[ ,]{1,2}([1-9][0-9])[.!]?$`)

// agrees gives the number of the question that the text says yes to.
func agrees(text string) (number int, ok bool) {
	m := yes.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	_, err := fmt.Sscan(m[1], &number)
	return number, err == nil
}

// recorded is a line of a record, as far as SE reads it.
type recorded struct {
	Type      string `json:"type"`
	Session   string `json:"sessionId"`
	Meta      bool   `json:"isMeta"`
	Side      bool   `json:"isSidechain"`
	Summary   bool   `json:"isCompactSummary"`
	Task      string `json:"scheduledTaskId"`
	Fire      string `json:"scheduledFireId"`
	Source    string `json:"promptSource"`
	RowSource string `json:"rowSource"`
	Turn      string `json:"turnOrigin"`
	Operation string `json:"operation"`
	Content   any    `json:"content"`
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
	unsure               // perhaps a person: it answers nothing, and takes an answer back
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

// enqueues says whether the row puts a prompt into the queue.
func (r recorded) enqueues() bool { return r.Type == "queue-operation" && r.Operation == "enqueue" }

// waiting gives the text of a row of the queue.
func (r recorded) waiting() string {
	return strings.TrimSpace(strings.Join(blocks(r.Content), "\n"))
}

// names says whether the row of the agent holds the number as a word, in a text or in what it gives to a tool.
func (r recorded) names(number int) bool {
	b, err := json.Marshal(r.Message.Content)
	return err != nil || regexp.MustCompile(fmt.Sprintf(`\b%d\b`, number)).Match(b)
}
