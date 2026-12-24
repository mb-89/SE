package work

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	pstate "se/internal/state"
	"se/internal/tally"
	"se/internal/vc"
	"se/internal/work/state"
)

// The names the module reads, writes and answers.
const (
	NextName     = "next/get"
	stepsName    = "steps/resolved"
	itemsName    = "items/changed"
	minuteName   = "clock/minute"
	settingsName = "settings/effective"
	traceName    = "trace/current"
	notDerived   = "the step states are not derived yet: work/state holds none"
	waitDerived  = "wait until the Work queue has read the repository, then ask again"
	stepsUnknown = "the step definitions are not known: steps/resolved has no writer yet"
	stepsNone    = "the process of the project defines no step: a file of process/ does not load"
)

// Module is the Work queue's module on the hub (N3, N4). It writes work/state with WQ1.1's writer, now and after
// each change it sees, and answers next/get from the states it derived last. It keeps those states as its private
// state, with the head commit they were derived at.
type Module struct {
	Port  sio.HubPort // the port of the instance work
	Files sio.Files   // the working tree: the input files of the steps, and the items that the person marks (Backlog)
	// Folder is the base name of the repository's top folder: the name of a foreign project (WQ1.6).
	Folder string
	// Queue reads the person's queue; nil: not known. It is one read of a small file (savedQueue).
	Queue func() Waiting
	// Behind gives what the remote's default branch had more at the last fetch; nil: not asked.
	Behind func() (string, error)
	// Merges knows whether se push has a commit of its own checked out; nil: it never has.
	Merges Merges
	// Base is the branch the push merges into the package; "" means main.
	Base string

	taking sync.Mutex // one takeQueue at a time: a late one must not write an older queue over a newer one
	mu     sync.Mutex
	saved  string         // the file that the queue comes from (Waiting.File)
	queued time.Time      // when the queue that work/packages holds was read from GitHub; zero: none
	counts map[string]any // the counts of the values as they came last; nil: none read yet
	defs   []state.Step   // the step definitions of the last derivation
	last   *state.States  // the states of the last derivation; nil: none yet
	fault  *Fault         // why the last derivation failed; nil: it did not
	past   readGit        // what is known of the history
	at     tip            // the history that the last derivation read
	late   atomic.Bool    // a derivation waits for the end of a se push
}

// Merges says whether se push has a commit of its own checked out. It hears of each file that changes (state.Merges).
type Merges interface {
	Heard(p string)
	Now() bool
}

// heard tells Merges the files of v; a write with none says that any file may have changed.
func (m *Module) heard(v sio.Value) {
	if m.Merges == nil {
		return
	}
	if len(v.Messages) == 0 {
		m.Merges.Heard(pstate.UnderWayPath)
	}
	for _, x := range v.Messages {
		if it, ok := x.(*msg.Item); ok {
			m.Merges.Heard(it.Path)
		}
	}
}

func (m *Module) merging() bool { return m.Merges != nil && m.Merges.Now() }

// Serve answers next/get on the port until stop.
func (m *Module) Serve() (stop func(), err error) { return m.Port.Answer(NextName, m.Ask) }

// Run writes work/state now and again after each change: a write of steps/resolved, or one of items/changed that names
// a file that a step owns, derives the step states again; a write of a counted value writes its counts, from what the
// watch brought; each minute of clock/minute checks the head commit, and a new one derives the states again. So does a
// minute after a derivation that failed. While se push has its merge checked out, the derivation waits for the end of the
// push. The start and each minute also take the person's queue. It runs until stop.
func (m *Module) Run() (stop func(), err error) {
	derive := func(sio.Value) {
		if m.late.Store(m.merging()); !m.late.Load() {
			_ = m.Refresh(true)
		}
	}
	watches := map[string]func(sio.Value){stepsName: derive,
		itemsName: func(v sio.Value) {
			m.heard(v)
			if m.late.Load() || m.touched(v) {
				derive(v)
			}
		},
		settingsName: func(sio.Value) { _ = m.Refresh(false) },
		minuteName: func(v sio.Value) {
			m.takeQueue()
			if m.late.Load() || m.merging() || m.moved() {
				derive(v)
			}
		}}
	for _, name := range tally.Counted() {
		watches[name] = m.count
	}
	var stops []func()
	stopAll := func() {
		for _, s := range stops {
			s()
		}
	}
	for name, fn := range watches {
		s, err := m.Port.Watch(name, fn)
		if err != nil {
			stopAll()
			return nil, err
		}
		stops = append(stops, s)
	}
	if err := m.Refresh(true); err != nil {
		stopAll()
		return nil, err
	}
	m.takeQueue() // before the project is open, so that the first reader of work/state gets Q
	return stopAll, nil
}

// takeQueue writes work/packages, and work/state with its time, when se-flow read the cards again. With no saved queue it
// writes nothing: Q stays what it was, "?" at first. When the origin names another repository, with no saved queue yet, Q
// is "?" again. A foreign project has no queue.
func (m *Module) takeQueue() {
	if m.Queue == nil {
		return
	}
	m.taking.Lock()
	defer m.taking.Unlock()
	w := m.Queue()
	m.mu.Lock()
	other := w.File != m.saved
	known := w.Read.IsZero() || w.Read.Equal(m.queued) && !other
	if other && w.Read.IsZero() && m.counts != nil && m.counts["Q"] != "?" {
		m.setQ("?", w)
	}
	m.mu.Unlock()
	if known || m.foreign() || m.Port.Write(PackagesName, w.Packages...) != nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setQ(len(w.Packages), w)
}

// setQ writes work/state with Q and the time of the queue w; the next minute writes it again. The caller holds the lock.
// The watch does not bring this Q when work/packages holds the same as before.
func (m *Module) setQ(q any, w Waiting) {
	m.saved, m.queued = w.File, w.Read
	if m.counts != nil { // else refresh reads them
		m.counts["Q"] = q
	}
	_ = m.refresh(false)
}

// count writes work/state with the counts of v, a counted value that changed. It reads no other counted value again.
func (m *Module) count(v sio.Value) {
	c, err := tally.Counts(v)
	if err != nil {
		return // a value of a newer version: the counts stay as they are
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.counts == nil {
		return // the first refresh reads each value
	}
	maps.Copy(m.counts, c)
	_ = m.refresh(false)
}

// touched says whether the files of v, a write of items/changed, can change the state of a step: one of them is owned
// by a step. A write with no file says that the index starts to follow the tree, which may have changed before.
func (m *Module) touched(v sio.Value) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(v.Messages) == 0 || slices.ContainsFunc(v.Messages, func(x msg.Message) bool {
		it, ok := x.(*msg.Item)
		return ok && state.Owned(m.defs, it.Path)
	})
}

// moved says whether the states of the last derivation are not of the history of now, or the last derivation gave none.
func (m *Module) moved() bool {
	if m.foreign() {
		return false
	}
	now, _ := HubGit{m.Port}.tip() // one commit, not the history (VC1.5)
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.last == nil || now != m.at
}

// Refresh writes work/state. With derive, it first derives the step states again from steps/resolved, the log and
// the files (state.Read over vc/read); else it keeps the states of the last derivation.
func (m *Module) Refresh(derive bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.refresh(derive)
}

// refresh is Refresh with the lock held.
func (m *Module) refresh(derive bool) error {
	if m.counts == nil {
		c, err := tally.ReadCounts(m.Port)
		if err != nil {
			return err
		}
		m.counts = c
	}
	w := state.Writer{Port: m.Port, Counts: m.counts, Queued: m.queued}
	if m.foreign() { // a foreign project: SE keeps no state there, so it derives none (WQ1.6)
		m.last, m.fault = nil, nil
		w.Foreign = cmp.Or(m.Folder, "this repository")
		_, err := w.Write()
		return err
	}
	if derive {
		if err := m.derive(); err != nil {
			return err
		}
	}
	w.Project, w.Flow = m.project(), m.flow()
	var err error
	if w.Part, err = tally.Part(m.Port, m.counts); err != nil {
		return err
	}
	if m.last != nil {
		st := *m.last
		w.States = func() (state.States, error) { return st, nil }
	}
	_, err = w.Write()
	return err
}

// foreign says whether the working tree is a foreign project: no se.yaml at its top marks an SE project (C13).
func (m *Module) foreign() bool {
	return m.Files != nil && !sio.IsProject(m.Files)
}

// flow says whether se-flow manages the project: then it has the next step, and SE proposes none.
func (m *Module) flow() bool { return m.Files != nil && state.HasFlow(m.Files) }

// project gives the project's name from settings/effective (project.name); "" when no writer provided it or it is
// not set. SE names no iteration (WQ1.8).
func (m *Module) project() string {
	v, err := m.Port.Read(settingsName)
	if err != nil || !v.Provided {
		return ""
	}
	for _, x := range v.Messages {
		if s, ok := x.(*msg.Settings); ok && s.Key == "project.name" {
			name, _ := s.Value.(string)
			return name
		}
	}
	return ""
}

// tip is a state of the history: its head commit ("": none), and the mark of where a shallow clone is cut.
type tip struct{ head, cut string }

func (h HubGit) tip() (tip, error) {
	c, cut, err := h.newest("HEAD")
	if errors.Is(err, sio.ErrNotFound) {
		return tip{}, nil
	}
	return tip{c.ID, cut}, err
}

// history gives version control at the head commit. Of the log it keeps the checkpoints. When the head commit goes on from
// the last one, only the commits after that one are read. The caller holds the lock.
func (m *Module) history() (readGit, error) {
	g := HubGit{m.Port}
	at, err := g.tip()
	if err != nil {
		return readGit{}, err
	}
	if at == m.past.tip && m.past.between != nil {
		return m.past, nil
	}
	now := readGit{HubGit: g, tip: at, between: map[string][]string{}, held: map[string]error{}}
	if at.head != "" {
		if now.marks, now.from, now.held, err = m.past.upTo(g, at); err != nil {
			return readGit{}, err
		}
	}
	m.past = now
	return now, nil
}

// readGit is HubGit that asks once what cannot change while the head commit is head: its checkpoints, the files that
// differ between two commits, and whether a commit holds a path.
type readGit struct {
	HubGit
	tip
	marks   []sio.Commit
	from    []string
	between map[string][]string
	held    map[string]error // "<commit>:<path>" -> what Files said of it
}

// upTo gives the checkpoints of now from h, where its history begins, and what is known of its commits.
func (g readGit) upTo(h HubGit, now tip) (marks []sio.Commit, from []string, held map[string]error, err error) {
	head := now.head
	if g.head != "" && g.cut == now.cut { // else older commits came
		// A merge can bring a checkpoint that is older than one that is known: their order then needs the whole log. So
		// does the beginning, which counts while there is no checkpoint.
		more, edge, err := h.Trailed(g.head+".."+head, vc.TrailerStep)
		if err == nil && slices.Contains(edge, g.head) && (len(edge) == 1 || len(more) == 0 && len(g.marks) > 0) {
			return append(more, g.marks...), g.from, g.held, nil
		}
	}
	marks, from, err = h.Trailed(head, vc.TrailerStep)
	return marks, from, map[string]error{}, err
}

func (g readGit) Head(string) (sio.Commit, error) {
	if g.head == "" {
		return sio.Commit{}, sio.ErrNotFound
	}
	return sio.Commit{ID: g.head}, nil
}

func (g readGit) Trailed(string, string) ([]sio.Commit, []string, error) { return g.marks, g.from, nil }

// Files says of a path at a commit only whether it is there: the derivation asks no more. Of a whole commit it gives the
// files, for what Git ignores is no input of a step (state.InGit).
func (g readGit) Files(ref string) ([]string, error) {
	if !strings.Contains(ref, ":") {
		return g.HubGit.Files(ref)
	}
	err, known := g.held[ref]
	if !known {
		if _, err = g.HubGit.Files(ref); err == nil || errors.Is(err, sio.ErrNotFound) {
			g.held[ref] = err
		}
	}
	return nil, err
}

func (g readGit) Changed(base string) ([]string, error) {
	if ps, ok := g.between[base]; ok {
		return ps, nil
	}
	ps, err := g.HubGit.Changed(base)
	if err == nil && strings.Contains(base, "..") {
		g.between[base] = ps
	}
	return ps, err
}

// derive sets the private state: the states, or the fault that stopped the derivation.
func (m *Module) derive() error {
	m.defs, m.last, m.fault = nil, nil, nil
	steps, _, err := m.steps()
	if err != nil || len(steps) == 0 {
		return err
	}
	m.defs = steps
	g, err := m.history()
	if err != nil {
		m.fault = &Fault{Cause: "version control did not answer: " + err.Error(),
			Remedy: "check that the Version control element runs, then ask again"}
		return nil
	}
	m.at = g.tip
	st, err := state.Read(steps, g, m.Files)
	if err != nil {
		m.fault = &Fault{Cause: "the step states could not be derived: " + err.Error(),
			Remedy: "fix the cause, then ask again"}
		return nil
	}
	m.last = &st
	return nil
}

// steps reads steps/resolved: the static definitions of the steps (PS1.1). known is false while no writer wrote it.
func (m *Module) steps() (steps []state.Step, known bool, err error) {
	v, err := m.Port.Read(stepsName)
	if err != nil || !v.Provided {
		return nil, false, err
	}
	for _, x := range v.Messages {
		if s, ok := x.(*msg.Step); ok {
			steps = append(steps, state.Step{ID: s.ID, Inputs: s.Inputs, Owns: s.Owns, DefHash: s.DefHash,
				Repeatable: s.Repeatable, RenamedFrom: s.RenamedFrom, Holds: s.Holds, Gate: s.Kind == "gate"}) // a renamed step keeps its state (PS1.5)
		}
	}
	return steps, true, nil
}

// Raw answers the JSON bytes of an ask. A newer major version is refused before anything is read (MSG1 G2).
func (m *Module) Raw(ask []byte) ([]msg.Message, error) {
	a, err := msg.Decode(ask)
	if err != nil {
		return nil, err
	}
	return m.Ask(a)
}

// Ask answers one ask of next/get (N3). It reads steps/resolved and the states of the last derivation (work/state
// when this module derived none), and writes nothing. An ask outside assume (args: {}) is refused.
func (m *Module) Ask(ask msg.Message) ([]msg.Message, error) {
	req, ok := ask.(*msg.Request)
	if !ok || req.Kind != NextName {
		return nil, msg.Refuse(errid.MsgType, "the ask is not a request of next/get",
			"the Work queue answers next/get here", "ask the element that answers it")
	}
	for k := range req.Args {
		return nil, msg.Refuse(errid.WorkAsk, "next/get takes no arg "+k, "the contract of next/get takes no args",
			"leave out "+k)
	}
	a, err := m.answer()
	if err != nil {
		return nil, err
	}
	a.Flow = a.Foreign == "" && m.flow()
	if a.Foreign == "" && !a.Flow {
		a.Handover = m.handover()
		if m.Behind != nil {
			a.Behind, _ = m.Behind() // Git that does not answer is named where the steps are read
		}
	}
	if a.Foreign == "" {
		a.Unneeded = m.unneededText(m.unneeded())
	}
	if a.Foreign == "" {
		v, _ := m.Port.Read("notes/open") // while nobody knows the notes, none is named
		var open []*msg.Note
		for _, x := range v.Messages {
			if n, ok := x.(*msg.Note); ok {
				open = append(open, n)
			}
		}
		a.Comments = api.CommentsWait(open)
		a.Due = m.due()
	}
	a.Need = m.need()
	return []msg.Message{&msg.Answer{Type: "answer", V: msg.Version("answer"), Text: a.Text(), NeedsPerson: a.Need.Waiting > 0}}, nil
}

// due gives the line on the change requests whose gate came, from the states of the last derivation; "" before the first.
func (m *Module) due() string {
	m.mu.Lock()
	defs, last := m.defs, m.last
	m.mu.Unlock()
	if last == nil || m.Files == nil {
		return ""
	}
	rs, err := state.OpenRequests(m.Files)
	line := due(*last, rs, defs)
	if err != nil {
		line = strings.TrimPrefix(line+"\nwhich change requests wait is not known: "+err.Error(), "\n")
	}
	return line
}

// unneeded gives what the trace names as needed by nothing. While a look at a changed text is open it gives none: the rework
// can give one of these its link back.
func (m *Module) unneeded() []string {
	v, err := m.Port.Read(traceName)
	if err != nil {
		return nil
	}
	for _, x := range v.Messages {
		if tr, ok := x.(*msg.Trace); ok && len(tr.Suspects) == 0 {
			return tr.Orphans
		}
	}
	return nil
}

// unneededText says of the names that no requirement needs them any more, and how they go: with the issue that made them so,
// whose bless is the person's yes; in a project without the flow tool, after a yes in the chat. "" for no name.
func (m *Module) unneededText(names []string) string {
	if len(names) == 0 {
		return ""
	}
	says := strings.Join(names[:min(len(names), shownUnneeded)], ", ")
	if n := len(names) - shownUnneeded; n > 0 {
		says += fmt.Sprintf(" and %d more", n)
	}
	way := "ask the person, and remove them only on their yes"
	if m.Files != nil && sio.HasFlow(m.Files) {
		way = "remove them on the branch of the issue that made them so, and name each in its hand-in"
	}
	return "no requirement needs any more: " + says + "; " + way + "; se check --trace says why"
}

// answer gives the answer from the step definitions and the states.
func (m *Module) answer() (Answer, error) {
	if m.foreign() { // no state to answer from (WQ1.7)
		return Answer{Foreign: cmp.Or(m.Folder, "this repository"), Below: state.FlowBelow(m.Files)}, nil
	}
	steps, known, err := m.steps()
	if err != nil {
		return Answer{}, err
	}
	if !known {
		return Answer{Broken: []Fault{{wait: true, Cause: stepsUnknown,
			Remedy: "start the Process element, which writes steps/resolved, then ask again"}}}, nil
	}
	if len(steps) == 0 {
		return Answer{Broken: Recovery(HubGit{m.Port}, m.Files, state.States{}, nil, []Fault{{Cause: stepsNone,
			Remedy: "se status E names the file and the fault: correct it, then ask again"}})}, nil
	}
	m.mu.Lock()
	last, fault := m.last, m.fault
	m.mu.Unlock()
	switch {
	case fault != nil:
		return Answer{Broken: []Fault{*fault}}, nil
	case last != nil:
		a := Next(*last, steps)
		if faults := Recovery(HubGit{m.Port}, m.Files, *last, steps, a.Broken); len(faults) > 0 {
			return Answer{Broken: faults}, nil
		}
		return a, nil
	}
	v, err := m.Port.Read(tally.Name)
	if err != nil {
		return Answer{}, err
	}
	st, ok := fromValue(v, steps)
	if !ok {
		return Answer{Broken: []Fault{{wait: true, Cause: notDerived, Remedy: waitDerived}}}, nil
	}
	return Next(st, steps), nil
}

// fromValue gives the states that work/state holds: each step's state and the out-of-date steps, in model order.
// It carries no reason. ok is false when work/state holds no step states.
func fromValue(v sio.Value, steps []state.Step) (state.States, bool) {
	of, _ := tally.StepsOf(v)
	if len(of) == 0 {
		return state.States{}, false
	}
	st := state.States{Of: of}
	for _, x := range steps {
		switch of[x.ID] {
		case state.Green:
			st.Green = append(st.Green, x.ID)
		case state.Unknown:
			st.Unknown = append(st.Unknown, x.ID)
		case state.OutOfDate:
			st.OutOfDate = append(st.OutOfDate, x.ID)
		}
	}
	if len(st.OutOfDate) > 0 {
		st.Next = st.OutOfDate[0]
	}
	return st, true
}

// HandoverPath is the project's local handover note (F6): git-ignored, never committed (HND1).
const HandoverPath = ".se/handover.md"

// handover gives HandoverPath when the local note is newer than the last checkpoint (AB5.7): no checkpoint goes on from
// the commit that its head: line names, a merge brought none that is newer, or the note names no commit. It gives "" with no
// note, or a note a checkpoint followed. On a clone there is no note: the state comes from the commits only.
func (m *Module) handover() string {
	if m.Files == nil {
		return ""
	}
	b, err := m.Files.Read(HandoverPath)
	if err != nil {
		return ""
	}
	head := noteHead(string(b))
	if head == "" {
		return HandoverPath
	}
	m.mu.Lock()
	g, err := m.history()
	m.mu.Unlock()
	if err != nil {
		return ""
	}
	if g.head == head {
		return HandoverPath
	}
	later, from, err := g.HubGit.Trailed(head+".."+g.head, vc.TrailerStep)
	switch {
	case err != nil || !slices.Contains(from, head): // the commit is not on this branch: the note may still help
		later = g.marks
	case len(from) > 1: // a merge: the dates tell
		c, err := g.HubGit.Head(head)
		if err != nil {
			return ""
		}
		later = slices.DeleteFunc(later, func(x sio.Commit) bool { return x.Date.Before(c.Date) })
	}
	if len(later) > 0 {
		return ""
	}
	return HandoverPath
}

// noteHead gives the head: line of the note's front matter, or "".
func noteHead(note string) string {
	lines := strings.Split(note, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for _, l := range lines[1:] {
		if strings.TrimSpace(l) == "---" {
			break
		}
		if v, ok := strings.CutPrefix(l, "head:"); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
