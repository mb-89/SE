package notes

// This file is the collectors (LN1.4, F54.c, IF1.f). notes/collect is asked at a gate, at a retro, and by a worker
// at its end. The first collect drafts a report with one entry per open note; the agent fills it; the next collect
// checks it, files it (LN1.3's Reporter) and deletes every collected note. No note is left after a collect that
// passes (the person's change at bless). notes/list gives the open notes with their text to a person only.

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// The names the collectors answer.
const (
	CollectName = "notes/collect"
	ListName    = "notes/list"
	DoneName    = "notes/done"
)

// Collector answers notes/collect and notes/list for the note capture l.
type Collector struct {
	learn *Learn
	rp    Reporter
	read  func(path string) ([]byte, error) // the project files: the report the agent filled

	mu      sync.Mutex
	drafted map[string]bool // private state: the report paths drafted and not yet filed
}

// NewCollector gives the collectors of l. rp files the reports; read reads a project file.
func NewCollector(l *Learn, rp Reporter, read func(string) ([]byte, error)) *Collector {
	if rp.Learn == nil {
		rp.Learn = l
	}
	return &Collector{learn: l, rp: rp, read: read, drafted: map[string]bool{}}
}

// Serve answers notes/collect and notes/list on the reporter's port until stop.
func (c *Collector) Serve() (stop func(), err error) {
	stopC, err := c.rp.Port.Answer(CollectName, c.Collect)
	if err != nil {
		return nil, err
	}
	stopL, err := c.rp.Port.Answer(ListName, c.List)
	if err != nil {
		stopC()
		return nil, err
	}
	return func() { stopL(); stopC() }, nil
}

// request checks that ask is a request of name in a version this se reads.
func request(name string, ask msg.Message) (*msg.Request, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("%s got a %s message", name, msg.NameOf(ask)),
			"a request message", "send a request on "+name)
	}
	if want := msg.Version("request"); r.V != 0 && r.V != want {
		return nil, msg.Refuse(errid.MsgVersion, fmt.Sprintf("request v%d is not the version this se reads (v%d)", r.V, want),
			fmt.Sprintf("request with v %d", want),
			"update se on this machine, so that every process on the hub reads the same versions").See(msg.Contracts)
	}
	return r, nil
}

// Collect answers one ask of notes/collect. With package, it collects the notes of the asking worker's session into
// its field report; else every open note into the report of at (the gate's step or the retro; the session when
// none is given).
func (c *Collector) Collect(ask msg.Message) ([]msg.Message, error) {
	r, err := request(CollectName, ask)
	if err != nil {
		return nil, err
	}
	pkg, _ := r.Args["package"].(string)
	at, _ := r.Args["at"].(string)
	if pkg == "" && at == "" {
		at = r.Session
	}
	if pkg == "" && at == "" {
		return nil, msg.Refuse(errid.NotesNoTarget, "the collect names no package, gate or retro and comes from no session",
			"a collect with package, at or its session", "send at: the gate's step or the retro")
	}
	notes := c.learn.Open()
	if pkg != "" {
		notes = slices.DeleteFunc(notes, func(n *msg.Note) bool { return n.Session != r.Session })
	}
	if len(notes) == 0 {
		return []msg.Message{&msg.Answer{Text: "no open notes"}}, nil
	}
	target := Report{Package: pkg, At: at}
	if pkg != "" {
		target.At = ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.drafted[target.Path()] {
		data, err := c.read(target.Path())
		if err == nil {
			return c.file(target, notes, data)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, msg.Refuse(errid.NotesReportUnreadable, fmt.Sprintf("the report %s cannot be read: %v", target.Path(), err),
				"the drafted report in the project", "check the file, then collect again")
		}
	}
	return c.draft(target, notes)
}

// draft writes the draft of target with one empty entry per note, and answers what to fill.
func (c *Collector) draft(target Report, notes []*msg.Note) ([]msg.Message, error) {
	d, _ := Draft(target.Package, notes)
	d.At = target.At
	if _, err := c.rp.put(d); err != nil {
		return nil, err
	}
	c.drafted[d.Path()] = true
	return []msg.Message{&msg.Answer{Text: fmt.Sprintf("notes report %s: %s to fill; give each one disposition "+
		"and its fields, then collect again", d.Path(), count(len(d.Entries), "entry", "entries"))}}, nil
}

// file reads the filled report, checks it against every open note, files it and deletes the notes. A report that
// does not pass is refused with each finding; every note stays.
func (c *Collector) file(target Report, notes []*msg.Note, data []byte) ([]msg.Message, error) {
	r, err := Parse(string(data))
	if err != nil {
		return nil, err
	}
	r.Package, r.At = target.Package, target.At
	if fs := Check(r, notes); len(fs) > 0 {
		causes := make([]string, 0, len(fs))
		for _, f := range fs {
			causes = append(causes, f.Cause)
		}
		return nil, msg.Refuse(errid.NotesReportIncomplete, "the notes report "+r.Path()+" is not complete: "+
			strings.Join(causes, "; "), fs[0].Expectation, "fill "+r.Path()+", then collect again")
	}
	issue := 0
	if r.Package != "" {
		issue = c.issueOf(r.Package)
	}
	if fs, err := c.rp.File(r, notes, issue); err != nil || len(fs) > 0 {
		if err == nil {
			err = msg.Refuse(errid.NotesReportIncomplete, fs[0].Cause, fs[0].Expectation, fs[0].Remedy)
		}
		return nil, err
	}
	delete(c.drafted, r.Path())
	return []msg.Message{&msg.Answer{Text: fmt.Sprintf("collected %s into %s",
		count(len(notes), "note", "notes"), r.Path())}}, nil
}

// issueOf gives the number of the package issue of pkg: the issue whose title starts with the package id (IS1.1).
// No forge, or no such issue, gives 0: the file alone (IF6.c).
func (c *Collector) issueOf(pkg string) int {
	a, err := c.rp.Port.Call(IssuesName, &msg.Request{Kind: IssuesName, Actor: "worker",
		Args: map[string]any{"op": "read"}})
	if err != nil {
		return 0
	}
	for _, m := range a {
		it, ok := m.(*msg.Item)
		if !ok {
			continue
		}
		title, _ := it.Fields["title"].(string)
		if strings.HasPrefix(title, pkg+" ") {
			return number(it.Fields["number"])
		}
	}
	return 0
}

// number reads an issue number from item fields, which JSON may give as a float.
func number(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

// List answers one ask of notes/list: each open note with its text, for a person only (F54, LN1.2). The text comes
// from the notes artifact, or from the local store when the artifact does not hold the note.
func (c *Collector) List(ask msg.Message) ([]msg.Message, error) {
	if err := personOnly(ask); err != nil {
		return nil, err
	}
	var out []msg.Message
	for _, n := range c.learn.Open() {
		out = append(out, c.text(n))
	}
	return out, nil
}

// personOnly refuses an ask of notes/list that is not a person's.
func personOnly(ask msg.Message) error {
	r, err := request(ListName, ask)
	if err == nil && (r.Actor != "person" || r.Proof == "") {
		return msg.Refuse(errid.NotesPersonOnly, "nothing proves that the person asks: "+asker(r),
			"only the person reads the text of the open notes, with a proof (a page button or a typed command)",
			"the person types se note list in a terminal of their own; an agent collects the notes with se retro")
	}
	return err
}

// asker says where an ask came from that is not the person's.
func asker(r *msg.Request) string {
	if r.Actor == "person" {
		return "a session started this shell"
	}
	return "it comes from the " + r.Actor
}

// ListLocal answers notes/list from the store of this machine: each open note with its text, and one that does not read without.
func ListLocal(p sio.HubPort, ask msg.Message) ([]msg.Message, error) {
	if err := personOnly(ask); err != nil {
		return nil, err
	}
	open, unread, err := Read(p)
	if err != nil {
		return nil, err
	}
	var out []msg.Message
	for _, n := range open {
		out = append(out, &msg.Note{ID: n.ID, Session: n.Session, Text: n.Text})
	}
	for _, id := range slices.Sorted(maps.Keys(unread)) {
		out = append(out, &msg.Note{ID: id, Session: "unknown"}) // a note message names a session
	}
	return out, nil
}

// Done answers notes/done from the store of this machine: it closes the open notes that ids names, once somebody says what became of
// them (F54.c). The log keeps the words, and with one wrong number it closes none.
func Done(p sio.HubPort, ask msg.Message) ([]msg.Message, error) {
	r, err := request(DoneName, ask)
	if err != nil {
		return nil, err
	}
	why, _ := r.Args["why"].(string)
	ids, _ := r.Args["ids"].(string)
	open, _, err := Read(p)
	if err != nil {
		return nil, err
	}
	var closing []Open
	for _, id := range strings.FieldsFunc(ids, func(c rune) bool { return c == ',' || unicode.IsSpace(c) }) {
		i := slices.IndexFunc(open, func(n Open) bool { return n.ID == id })
		if i < 0 {
			return nil, msg.Refuse(errid.NotesUnknown, "no open note has the number "+id+"; none is closed", "the number of an open note, such as n-1a2b3c4d5e6f",
				"the person finds it with se note list; an agent has the number from the answer that made the note, or from se retro")
		}
		closing = append(closing, open[i])
	}
	if len(closing) == 0 || strings.TrimSpace(why) == "" {
		return nil, msg.Refuse(errid.NotesUnknown, "no note is named, or nothing says what became of it", "the number of an open note, and what became of it",
			`se note done <number> --why "<what became of it>"`)
	}
	if err := Taken(p, closing); err != nil {
		return nil, err
	}
	for _, n := range closing { // unbatched: one line of the log for each note
		_, _ = p.Call(LogName, &msg.Log{Session: n.Session, Kind: "note", Text: n.ID + " done: " + strings.Join(strings.Fields(why), " ")})
	}
	return []msg.Message{&msg.Answer{Text: count(len(closing), "note is", "notes are") + " done; " + count(len(open)-len(closing), "stays", "stay") + " open"}}, nil
}

// text gives n with its text from the notes artifact, else from notes/local, else without its text.
func (c *Collector) text(n *msg.Note) *msg.Note {
	for _, name := range []string{ArtifactName, LocalName} {
		a, err := c.rp.Port.Call(name, &msg.Note{Op: "return", ID: n.ID, Session: n.Session})
		if t, ok := answerOf(a).(*msg.Note); err == nil && ok {
			return &msg.Note{ID: n.ID, Session: n.Session, Step: n.Step, Path: n.Path, Text: t.Text}
		}
	}
	return &msg.Note{ID: n.ID, Session: n.Session, Step: n.Step, Path: n.Path}
}

// count gives "1 entry" or "3 entries".
func count(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, more)
}

// Open gives the open notes, sorted by id, without their text.
func (l *Learn) Open() []*msg.Note {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]*msg.Note, 0, len(l.open))
	for _, id := range slices.Sorted(maps.Keys(l.open)) {
		n := *l.open[id]
		out = append(out, &n)
	}
	return out
}
