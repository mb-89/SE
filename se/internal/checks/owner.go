package checks

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/items"
	"se/internal/module/host"
	"se/internal/msg"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
)

// RunName is the request for the findings of the named files, or of every file, as they are now (contracts.cue).
const RunName = "checks/run"

// SuitesPath is the file of the passes of the I/O modules' suites, which chk-036 rests on.
const SuitesPath = ".se/io-suites.yaml"

// TraceName is the value on the hub that holds the trace of the project.
const TraceName = "trace/current"

const (
	passBatch = 32                     // the files that the owner checks before it lets an ask in
	allWait   = 500 * time.Millisecond // the time that an ask for every file takes before the next ask gets in
	lookWait  = 100 * time.Millisecond // the time that an ask for the open looks takes at most to check files: a prompt waits for it
)

// Owner computes the findings of one workspace, once (IT1.6). It follows no file itself: it asks the item index what
// changed (files/since), checks these files and the files whose findings rest on the change, and keeps the findings on
// the hub. Every command and hook asks it, and reads no file.
type Owner struct {
	x sio.IO
	// told, when set, is called with the files of each batch that the owner checked, and with none when no more is due of what
	// it took in (tests).
	told func(checked []string)

	mu   sync.Mutex // guards what follows, and makes one run at a time
	mark string     // the change up to which the owner knows the files
	*project
	files   map[string]followed          // what the owner knows of each file of the tree that a rule reads
	inputs  map[string][sha256.Size]byte // the files that the project is read from (restsOn)
	outside map[string]bool              // files that Git ignores
	se      bool                         // the tree is an SE project (C13)
	suites  map[string]bool              // the I/O modules, by name: whether the suite of each is stale
	head    string                       // the commit, and the tips of the dev branch, at which findings that rest on the history were made
	due     map[string]bool              // the files to check: true also when their bytes are the same
	left    []keptFile                   // the rules that the tree leaves out, as kept last; nil: a check of the whole tree goes
	bad     map[string]error             // the files whose last check failed
	said    string                       // the cause in the owner's finding, "" for none
	trace   *graph                       // the trace of the files; nil: a file with a node changed
	judged  []Finding                    // what the rules of the graph find in trace, at no level
	kept    []Finding                    // those as kept last, at the levels of the project; nil: none was kept yet
	open    []Look                       // the open looks of trace, as kept last
	looked  string                       // the commits and the runs that open rests on; "" for looks that are to be made
	still   string                       // the commits and the texts with which no look is open, whatever else changes; "" for none

	looking *looker // the look that runs beside the lock; nil: none does

	early map[string]*early // what the texts that are due say alone (ahead)

	merges state.Merges // whether a push has the tree

	besides sync.Mutex   // guards theirs
	theirs  []string     // the files whose findings a run beside the owner kept
	heard   atomic.Value // the mark that files/changed told last
	begun   atomic.Bool  // the owner checked every file once, and knows the open looks
	lost    atomic.Value // why its last look at the project failed, a string; "" when it did not
	wake    chan struct{}
}

// followed is what the owner knows of one file: its findings, and what they rest on.
type followed struct {
	sum    [sha256.Size]byte // of the bytes
	res    Result
	rests  rests
	serves []string // the contract uses that a code file names in `serves:` lines
	nodes  []Node   // what the file gives to the trace
}

// looker is one look. done closes at its end, and then kept says whether what it saw holds for the files as they are; err is why it
// failed.
type looker struct {
	done chan struct{}
	kept bool
	err  error
}

// Own starts the owner of the workspace of x on the port p of the checks. It returns at once: the owner checks the tree
// in the background, and an ask for some files does not wait for it. The stop it gives waits for the owner's end.
func Own(x sio.IO, p sio.HubPort) (func(), error) { return own(&Owner{x: x}, p) }

func own(o *Owner, p sio.HubPort) (func(), error) {
	o.wake, o.due = make(chan struct{}, 1), map[string]bool{}
	o.merges.Files, o.merges.Git = o.x.Files, o.x.VCS
	o.said = "?" // an owner before this one can have left its finding
	unwatch, err := p.Watch(items.FilesName, func(v sio.Value) {
		for _, m := range v.Messages {
			if s, ok := m.(*msg.State); ok {
				o.heard.Store(s.Values[items.FieldMark])
			}
		}
		o.nudge()
	})
	if err != nil {
		return nil, err
	}
	unanswer, err := p.Answer(RunName, o.answer)
	if err != nil {
		unwatch()
		return nil, err
	}
	o.nudge()
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		var again <-chan time.Time
		for {
			select {
			case <-stop:
				return
			case <-o.wake:
			case <-again:
			}
			err := o.work(stop)
			o.lost.Store(causeOf(err))
			if again = nil; err != nil {
				again = o.x.Clock.After(time.Minute)
			}
		}
	}()
	return func() {
		unwatch()
		unanswer()
		close(stop)
		<-done
		o.mu.Lock()
		l := o.looking // one that an ask began
		o.mu.Unlock()
		if l != nil {
			<-l.done
		}
	}, nil
}

// nudge makes the owner ask for changes, soon.
func (o *Owner) nudge() {
	select {
	case o.wake <- struct{}{}:
	default: // it will ask anyway
	}
}

// refusedIn is the start of a refusal inside the text of another one: "refused: vc-007: ".
var refusedIn = regexp.MustCompile(`refused: [a-z]+-\d+: `)

// causeOf gives the reason of err in a few words, "" for none: of a refusal that holds another one, the cause of the inner one, and
// not what each of them expects.
func causeOf(err error) string {
	if err == nil {
		return ""
	}
	parts := refusedIn.Split(err.Error(), -1)
	last := parts[len(parts)-1]
	for _, end := range []string{". Expected: ", "; expected: ", "; remedy: "} {
		last, _, _ = strings.Cut(last, end)
	}
	return cmp.Or(last, err.Error())
}

// work takes the changes in and checks what is due, a batch at a time, until nothing is due. With an error it must be
// tried again.
func (o *Owner) work(stop <-chan struct{}) error {
	o.mu.Lock()
	o.after()
	var err error
	was := o.mark
	if o.mark == "" || o.heard.Load() != any(o.mark) { // an index without a watcher gives a new mark at each ask
		err = o.pull()
	}
	news := o.mark != was || len(o.due) > 0 // the start wakes the owner twice: the second wake brings nothing
	o.mu.Unlock()
	if err == nil {
		o.ahead()
	}
	if err != nil {
		return err // the index starts, and files/changed tells when it runs; or it cannot, and the ask of a command says why
	}
	for more := true; more && err == nil; {
		select {
		case <-stop:
			return nil
		default:
		}
		o.mu.Lock() // an ask gets in between two batches
		more, err = o.step(news)
		o.mu.Unlock()
	}
	return err
}

// ahead reads the files that are due with the rules that need the text alone, when they are many: at the first look at a project. No ask
// waits for it. What it found goes when no file is due any more.
func (o *Owner) ahead() {
	o.mu.Lock()
	ps, mark := slices.Sorted(maps.Keys(o.due)), o.mark
	if len(ps) <= passBatch {
		o.mu.Unlock()
		return
	}
	t := newRun(o.x)
	t.project = o.project
	needs := t.needs()
	o.mu.Unlock()
	got := t.ahead(ps, needs)
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.mark == mark { // else some of these texts can be older than what the owner knows
		o.early = got
	}
}

// after makes the files due whose findings a run beside the owner kept, and what the owner keeps of the whole tree: that
// run can have read older texts. A file that Git ignores stays with who checked it. The caller holds o.mu.
func (o *Owner) after() {
	o.besides.Lock()
	ps := o.theirs
	o.theirs = nil
	o.besides.Unlock()
	if len(ps) == 0 {
		return
	}
	for _, p := range ps {
		if _, held := o.files[p]; held || !exists(o.x.Files, p) {
			o.due[p] = true
		}
	}
	o.left, o.looked, o.still = nil, "", ""
}

// step checks a batch of the files that are due, and says whether more can be due. news says whether the work it ends
// had something to take in. The caller holds o.mu, and does not hold it while a look runs.
func (o *Owner) step(news bool) (more bool, err error) {
	batch := make([]string, 0, passBatch)
	for p := range o.due {
		if batch = append(batch, p); len(batch) == passBatch {
			break
		}
	}
	if len(batch) > 0 {
		err = o.check(batch)
	} else {
		var known bool
		if err = o.leave(); err == nil {
			known, err = o.looks(nil)
		}
		if known {
			o.begun.Store(true)
			o.early = nil
		}
	}
	o.tell(cmp.Or(err, o.failure()))
	if len(batch) == 0 && news && o.told != nil {
		o.told(nil)
	}
	return len(batch) > 0, err
}

// leave keeps the rules that the tree leaves out, when no file is due and they are not those that were kept last. From
// then on the open findings are known. The caller holds o.mu.
func (o *Owner) leave() error {
	if len(o.due) > 0 || len(o.bad) > 0 {
		return nil
	}
	var res Result
	for _, p := range slices.Sorted(maps.Keys(o.files)) {
		one := o.files[p].res
		res.add(Result{Missed: one.Missed, Found: slices.DeleteFunc(slices.Clone(one.Found), func(f Finding) bool { return !firstOf(f) })})
	}
	code, err := res.folded()
	if err != nil {
		return err
	}
	now := []keptFile{res.left(), code}
	if o.left != nil && reflect.DeepEqual(o.left, now) {
		return nil
	}
	if err = keepAll(o.x, now, o.left == nil); err == nil {
		o.left = now
	}
	return err
}

// layers gives the settings in force in the project, as the owner read them last.
func (o *Owner) layers() state.Layers {
	t := newRun(o.x)
	t.project = o.project
	return t.layers("")
}

// judge makes the trace again when a node changed, and keeps what the rules of the graph find in it, when that is not what
// was kept last. It reads no file, and asks Git nothing. The caller holds o.mu.
func (o *Owner) judge() error {
	if len(o.due) > 0 || len(o.bad) > 0 || !o.se || o.trace != nil {
		return nil
	}
	g := newGraph(o.nodes())
	t := newRun(o.x)
	t.project = o.project
	g.inModule = t.inModule
	found := g.judged()
	now := atLevel(o.layers(), found)
	if o.kept == nil || !slices.Equal(o.kept, now) {
		fs, err := graphChanges(o.x, graphIDs(), now)
		if err != nil {
			return err
		}
		ks, err := keptGraph(graphIDs(), fs)
		if err == nil && len(ks) > 0 {
			err = keepAll(o.x, ks, false)
		}
		if err != nil {
			return err
		}
	}
	o.trace, o.judged, o.kept, o.looked = g, found, now, ""
	return nil
}

// looks makes the open looks known, and waits for that until limit; nil: to the end of the look. A look that ran before can have read the
// history before a commit that the caller comes after: one more follows it, which costs nothing where nothing changed. known is false
// while the looks are not known. The caller holds o.mu, and does not hold it during the wait.
func (o *Owner) looks(limit <-chan time.Time) (known bool, err error) {
	for {
		before := o.looking != nil
		l, err := o.look()
		if l == nil {
			return err == nil && len(o.due) == 0, err
		}
		ended := false
		o.mu.Unlock()
		select {
		case <-l.done:
			ended = true
		case <-limit:
		}
		o.mu.Lock()
		if !ended {
			return false, nil
		}
		if !before {
			return l.kept, l.err
		}
	}
}

// look looks at what rests on a changed text, when no file is due. It reads no file of the tree, but Git can be slow: so it runs beside the
// lock, and no ask waits for it. One runs at a time, and look gives that one; nil: there is nothing to look at now. The caller holds o.mu.
func (o *Owner) look() (*looker, error) {
	if o.looking != nil {
		return o.looking, nil
	}
	if len(o.due) > 0 || len(o.bad) > 0 {
		return nil, nil
	}
	if !o.se || o.merges.Now() { // the push looks at its merge itself
		return nil, nil
	}
	if err := o.judge(); err != nil {
		return nil, err
	}
	t := newRun(o.x)
	t.project = o.project
	t.needs() // the look reads no more of the project than this, and what it reads is its own
	own := *o.project
	t.project = &own
	l, g, looked, still := &looker{done: make(chan struct{})}, o.trace, o.looked, o.still
	o.looking = l
	go func() {
		defer close(l.done)
		var s sight
		var err error
		if broke := host.Caught(func() { s, err = t.sight(g, looked, still) }); broke != nil { // it ends this look, and no other part of the program
			err = broke
		}
		o.mu.Lock()
		defer o.mu.Unlock()
		o.looking = nil
		if o.trace != g || o.merges.Now() { // the look is of files that are not there any more
			o.nudge()
			return
		}
		if err == nil && s.at != looked {
			err = o.see(s)
		}
		l.kept, l.err = err == nil, err
	}()
	return l, nil
}

// sight is what a look saw: the open looks, and what they rest on, as Owner.looked and Owner.still say it.
type sight struct {
	open      []Look
	at, still string
}

// sight looks at the graph g, unless nothing changed since the look that was at looked, with the texts still: a commit, or what the dev
// branch has.
func (t *checkRun) sight(g *graph, looked, still string) (s sight, err error) {
	base, _, err := lastPush(t.x)
	if err != nil {
		return s, err
	}
	head, _ := t.x.VCS.Tip("HEAD")
	if s.at = base + " " + head; s.at == looked {
		return s, nil
	}
	wants, _ := json.Marshal(slices.DeleteFunc(slices.Clone(g.nodes), func(n Node) bool { return !n.wants() }))
	texts, same := s.at+" "+hashOf(string(wants)), true
	if still != texts {
		if s.open, same, err = looks(t, g); err != nil {
			return s, err
		}
	}
	if same {
		s.still = texts
	}
	return s, nil
}

// see keeps what a look at o.trace saw as findings, and writes the trace. The caller holds o.mu.
func (o *Owner) see(s sight) error {
	var now []Finding
	if len(s.open) > 0 {
		if now = atLevel(o.layers(), lookFound(s.open)); len(now) == 0 {
			s.open = nil
		}
	}
	fs, err := graphChanges(o.x, []string{lookRule}, now)
	if err != nil {
		return err
	}
	ks, err := keptGraph([]string{lookRule}, fs)
	if err == nil && len(ks) > 0 {
		err = keepAll(o.x, ks, false)
	}
	if err == nil {
		err = publishTrace(o.x, o.trace, s.open)
	}
	if err == nil {
		o.open, o.looked, o.still = s.open, s.at, s.still
	}
	return err
}

// bare says whether the file of the result traces to nothing.
func (r Result) bare() bool {
	return slices.ContainsFunc(r.Found, func(f Finding) bool { return f.Rule == string(errid.TraceNothing) })
}

// publishTrace writes the trace on the hub: what each node rests on, the open looks as its suspects, as its orphans
// what nothing needs any more, and as bare the files that trace to nothing, as their open findings say. The status counts them (S).
func publishTrace(x sio.IO, g *graph, open []Look) error {
	p, err := portOf(x)
	if p == nil || err != nil {
		return err
	}
	bare, err := openAt(x, string(errid.TraceNothing))
	if err != nil {
		return err
	}
	tr := traceOf(g, open)
	for _, f := range bare.Findings {
		tr.Bare = append(tr.Bare, f.Path)
	}
	slices.Sort(tr.Bare)
	tr.Bare = slices.Compact(tr.Bare)
	return p.Write(TraceName, tr)
}

// traceOf gives the trace as it stands on the hub: what each node rests on, the open looks as its suspects, and what nothing
// needs any more as its orphans. An open change request has the items that it changes as its links.
func traceOf(g *graph, open []Look) *msg.Trace {
	tr := &msg.Trace{Type: "trace", V: msg.Version("trace"), Links: map[string][]string{}, Orphans: []string{},
		Suspects: map[string][]string{}, Clipped: append([]string{}, g.clipped...)}
	for _, u := range unneeded(g) {
		tr.Orphans = append(tr.Orphans, u.Node.ID)
	}
	for i, n := range g.nodes {
		if len(n.Changes) > 0 {
			tr.Links[n.ID] = slices.Clone(n.Changes)
		}
		for _, e := range g.above[i] {
			tr.Links[n.ID] = append(tr.Links[n.ID], g.nodes[e.to].ID)
		}
	}
	for _, l := range open {
		tr.Suspects[l.On.ID] = append(tr.Suspects[l.On.ID], l.At.ID)
	}
	return tr
}

// nodes gives the nodes of every file. The caller holds o.mu.
func (o *Owner) nodes() []Node {
	var out []Node
	for _, f := range o.files {
		out = append(out, f.nodes...)
	}
	return out
}

// restsOn says whether the project of a run is read from p, so that findings of the whole tree rest on it: the settings,
// the modules, the process with its templates, and what Git ignores.
func restsOn(p string) bool {
	dir, base := path.Dir(p)+"/", path.Base(p)
	return !items.Planted(p) && (p == sio.ProjectFile || p == modulesPath || base == manifestName || base == ".gitignore" ||
		dir == state.ModelPath && path.Ext(p) == ".cue" || dir == templatesDir && path.Ext(p) == ".md")
}

// reads says whether a rule or the trace reads p.
func (o *Owner) reads(p string) bool {
	return !items.Planted(p) && (hasNodes(p) || slices.ContainsFunc(fileRules(o.formats), func(r rule) bool { return r.reads(p) }))
}

// pull asks what changed since the last time, and notes the files that are due for it. The caller holds o.mu.
func (o *Owner) pull() error {
	ch, err := items.AskRecord[items.Changes](o.x.Hub, sentinelname.ModuleName, "se", items.SinceName, map[string]any{items.FieldMark: o.mark})
	if err != nil {
		return err
	}
	files.Learn(o.x.Files, ch.Files)
	var tree map[string]bool // the files of the tree, asked at the first need
	inTree := func() (map[string]bool, error) {
		if tree != nil {
			return tree, nil
		}
		ps, err := Tree(o.x.VCS)
		if err != nil {
			return nil, err
		}
		tree = make(map[string]bool, len(ps))
		for _, p := range ps {
			tree[p] = true
		}
		return tree, nil
	}
	for _, p := range ch.Paths {
		o.merges.Heard(p)
		delete(o.early, p)
	}
	if ch.All || ch.New {
		o.early = nil
	}
	if ch.All || ch.New { // it names no file that Git ignores, as the record of a push
		o.merges.Heard(state.UnderWayPath)
		if _, err := inTree(); err != nil {
			return err
		}
		ch.Paths = slices.Concat(slices.Collect(maps.Keys(tree)), slices.Collect(maps.Keys(o.files)), slices.Collect(maps.Keys(o.inputs)))
	}
	anew := ch.New
	for _, p := range ch.Paths {
		if was, in := o.inputs[p]; !anew && restsOn(p) && o.sum(p) != was {
			if anew = in; !in { // a new file, which Git can ignore
				if _, err := inTree(); err != nil {
					return err
				}
				anew = tree[p]
			}
		}
	}
	if anew {
		if _, err := inTree(); err != nil {
			return err
		}
		if err := o.again(tree); err != nil {
			return err
		}
		o.mark = ch.Mark
		return nil
	}
	for _, p := range ch.Paths {
		if p == SuitesPath {
			o.dueWhere(func(f followed) bool { return f.rests.suite != "" })
		}
		if _, held := o.files[p]; !held { // it may have come or gone
			o.linked(p)
			if !o.reads(p) || o.outside[p] || !exists(o.x.Files, p) {
				continue
			}
			if _, err := inTree(); err != nil {
				return err
			}
			if !tree[p] {
				o.outside[p] = true
				continue
			}
			if isCode(p) {
				o.dueWhere(func(f followed) bool { return f.rests.uses })
			}
		}
		o.due[p] = o.due[p]
	}
	if len(ch.IDs) > 0 && o.project.some != nil { // the first item of the project came, or the last one went
		n, err := items.AskItems(o.x.Hub, sentinelname.ModuleName)
		if err != nil {
			return err
		}
		if some := n > 0; some != *o.project.some {
			o.project.some = &some
			o.dueWhere(func(f followed) bool { return f.rests.none })
		}
	}
	ids, twice, kinds := setOfAll(ch.IDs), setOfAll(ch.Twice), map[string]bool{}
	for _, id := range ch.IDs {
		kinds[items.Letters(id)] = true
	}
	o.dueWhere(func(f followed) bool {
		return twice[f.rests.twice] || slices.ContainsFunc(f.rests.kinds, func(k string) bool { return kinds[k] }) || slices.ContainsFunc(f.rests.ids, func(id string) bool { return ids[id] })
	})
	if head := o.history(); head != o.head {
		o.head = head
		o.dueWhere(func(f followed) bool { return f.rests.git })
	}
	o.mark = ch.Mark
	return nil
}

// setOfAll gives ps as a set.
func setOfAll(ps []string) map[string]bool {
	out := make(map[string]bool, len(ps))
	for _, p := range ps {
		out[p] = true
	}
	return out
}

// sum gives the digest of the bytes of p; that of a file that is not there is zero.
func (o *Owner) sum(p string) [sha256.Size]byte {
	b, err := o.x.Files.Read(p)
	if err != nil {
		return [sha256.Size]byte{}
	}
	return sha256.Sum256(b)
}

// history gives the tips when findings rest on the history, else those noted last. After a push alone, with no new commit, the project
// forgets which push it knew.
func (o *Owner) history() string {
	for _, f := range o.files {
		if f.rests.git {
			now := o.tips()
			if now != o.head {
				o.pushedAt = ""
			}
			return now
		}
	}
	return o.head
}

// tips gives the head commit, and what the dev branch has here and at the remote. It asks for the tips only: the common commit can take Git
// long, and an ask waits here.
func (o *Owner) tips() string {
	now, _ := o.x.VCS.Tip("HEAD")
	main, remote, _ := o.x.VCS.DefaultBranch()
	for _, dev := range []string{"refs/remotes/" + remote + "/" + main, "refs/heads/" + main} {
		id, _ := o.x.VCS.Tip(dev)
		now += " " + id
	}
	return now
}

// again makes every file of the tree due, and forgets what was known. The caller holds o.mu.
func (o *Owner) again(tree map[string]bool) error {
	gone, err := gone(o.x, slices.Collect(maps.Keys(tree)))
	if err != nil {
		return err
	}
	o.project, o.se = newProject(), sio.IsProject(o.x.Files)
	o.project.whole = true
	o.files, o.inputs, o.outside = map[string]followed{}, map[string][sha256.Size]byte{}, map[string]bool{}
	o.suites, o.due, o.bad, o.left, o.trace, o.kept = map[string]bool{}, map[string]bool{}, map[string]error{}, nil, nil, nil
	for p := range tree {
		if restsOn(p) {
			o.inputs[p] = o.sum(p)
		}
		if o.reads(p) {
			o.due[p] = true
		}
	}
	for _, p := range gone {
		o.due[p] = true
	}
	return nil
}

// dueWhere makes the files due that fn picks, whatever their bytes.
func (o *Owner) dueWhere(fn func(f followed) bool) {
	for p, f := range o.files {
		if fn(f) {
			o.due[p] = true
		}
	}
}

// linked makes the files due that link to p or to a folder that holds it.
func (o *Owner) linked(p string) {
	o.dueWhere(func(f followed) bool {
		return slices.ContainsFunc(f.rests.links, func(l string) bool { return l == p || strings.HasPrefix(p, l+"/") })
	})
}

// check runs every rule on the files ps, at the levels of the project, and keeps their findings. It leaves out a file
// that is only due for new bytes and has the old ones. A file that cannot be read does not stop the others: bad keeps
// why. An error is one that stops the check of every file. The caller holds o.mu.
func (o *Owner) check(ps []string) error {
	t := newRun(o.x)
	t.project, t.early = o.project, o.early
	var run []string
	now := map[string]followed{}
	for _, p := range ps {
		was, held := o.files[p]
		var b []byte
		var err error
		if a := o.early[p]; a != nil {
			b = a.text // read since the mark: a change after it makes the file due again
		} else {
			b, err = o.x.Files.Read(p)
		}
		delete(o.bad, p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			o.bad[p] = err
			delete(o.files, p)
			o.trace = nil
			continue
		}
		if err == nil {
			f := followed{sum: sha256.Sum256(b)}
			if held && !o.due[p] && f.sum == was.sum {
				continue
			}
			if isCode(p) {
				f.serves = servedBy(b)
			}
			t.texts[p], now[p] = b, f
		}
		run = append(run, p)
	}
	t.gather(run)
	of := map[string][]Node{}
	for p, f := range now {
		f.nodes = t.nodesIn(p, t.texts[p])
		of[p], now[p] = f.nodes, f
	}
	t.lookFor(of)
	for _, p := range run {
		res, err := t.check("", p, true)
		if err = errors.Join(err, t.index); err != nil {
			return err
		}
		if f, there := now[p]; there {
			t.marks(p, t.texts[p], f.nodes)
			f.res, f.rests = res, t.rests
			now[p] = f
		}
	}
	if err := t.flush(false); err != nil {
		return err
	}
	for _, p := range ps {
		delete(o.due, p)
	}
	for _, p := range run {
		was, held := o.files[p]
		f, there := now[p]
		if held && !slices.Equal(was.serves, f.serves) {
			o.dueWhere(func(f followed) bool { return f.rests.uses })
		}
		if isGo(p) && o.doorsChanged(p, t.doorsOf(p, t.texts[p])) {
			o.dueWhere(func(f followed) bool { return f.rests.doors == path.Dir(p) })
		}
		if !reflect.DeepEqual(was.nodes, f.nodes) || was.res.bare() != f.res.bare() {
			o.trace = nil
		}
		switch {
		case there:
			o.files[p] = f
		case held:
			delete(o.files, p)
			o.linked(p)
		}
	}
	for m, stale := range t.stale {
		if was, known := o.suites[m]; known && was != stale {
			o.dueWhere(func(f followed) bool { return f.rests.suite == m })
		}
		o.suites[m] = stale
	}
	if o.told != nil && len(run) > 0 {
		o.told(run)
	}
	return nil
}

// failure gives the files whose last check failed as one error.
func (o *Owner) failure() error {
	if len(o.bad) == 0 {
		return nil
	}
	first := slices.Min(slices.Collect(maps.Keys(o.bad)))
	return fmt.Errorf("%d not checked: %s: %w", len(o.bad), first, o.bad[first])
}

// tell keeps the failure of the owner as a finding, and closes it when err is nil. The path is the owner's own: a good
// run of the command se check closes the findings on its path. The caller holds o.mu.
func (o *Owner) tell(err error) {
	const at = "the background checks"
	cause, fs := "", []Finding{api.Closed(FailRule, at)}
	if err != nil {
		cause = at + " failed (" + err.Error() + ")"
		fs = append(fs, Finding{Rule: FailRule, Severity: "warning", Path: at, Cause: cause, Remedy: "run se check --all"})
	}
	if cause != o.said && Apply(o.x, fs) == nil { // a failed write is tried again with the next change
		o.said = cause
	}
}

// answer gives the findings of the files that an ask names, or of every file, as the files are now. The session of the
// ask is the chat whose levels are in force.
func (o *Owner) answer(ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, RunName+" got a "+msg.NameOf(ask), "a request with paths",
			"send a request message")
	}
	all, _ := r.Args["all"].(bool)
	trace, _ := r.Args["trace"].(bool)
	open, _ := r.Args["looks"].(bool)
	more, _ := r.Args["more"].(bool)
	var ps []string
	list, _ := r.Args["paths"].([]any)
	for _, v := range list {
		if p, _ := v.(string); p != "" {
			ps = append(ps, p)
		}
	}
	if kept, _ := r.Args["kept"].(bool); kept { // the run waits for no check
		o.besides.Lock()
		o.theirs = append(o.theirs, ps...)
		o.besides.Unlock()
		o.nudge()
		return items.Record(RunName, Result{})
	}
	if len(ps) == 0 && !all && !trace && !open {
		return nil, msg.Refuse(errid.ChecksAsk, "the ask names no file", "paths: at least one path of the repository",
			"name the files to check")
	}
	wait := allWait
	if open {
		if !o.begun.Load() { // a prompt does not wait for the first check of the project
			lost, _ := o.lost.Load().(string)
			return items.Record(RunName, Result{Due: 1, Lost: lost})
		}
		wait = lookWait
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	fs := o.x.Files
	if !all && !trace { // a hook waits, after an edit or with a prompt
		o.x.Files = files.Hurried(fs)
		defer func() { o.x.Files = fs }()
	}
	o.after()
	if !more || o.mark == "" { // what changed before the ask counts; for one that goes on, what changed before its first ask
		if err := o.pull(); err != nil {
			return nil, err
		}
	}
	defer func() {
		if len(o.due) > 0 { // the files that the changes alter
			o.nudge()
		}
	}()
	if all || trace || open {
		until := o.x.Clock.Now().Add(wait)
		for len(o.due) > 0 {
			if !o.x.Clock.Now().Before(until) {
				return items.Record(RunName, Result{Due: len(o.due)})
			}
			if _, err := o.step(true); err != nil {
				return nil, err
			}
		}
		if err := o.failure(); err != nil {
			return nil, err
		}
		if trace {
			if err := o.judge(); err != nil { // who asks for the trace reads the findings of its rules too
				return nil, err
			}
			return items.Record(RunName, Result{Nodes: o.nodes()})
		}
		o.x.Files = fs // the look reads on when this ask is over, and the lock is free meanwhile
		switch known, err := o.looks(o.x.Clock.After(wait)); {
		case err != nil:
			return nil, err
		case !known: // no file is due, and the looks are: ask again
			return items.Record(RunName, Result{Due: max(1, len(o.due))})
		}
		o.begun.Store(true)
		if open {
			return items.Record(RunName, Result{Looks: o.open})
		}
		ps = slices.Sorted(maps.Keys(o.files))
	}
	res, err := o.findings(r.Session, ps)
	if err = cmp.Or(err, o.leave()); err != nil {
		return nil, err
	}
	if all {
		res.Found = append(res.Found, atLevel(state.Read(o.x, Settings(), r.Session), append(lookFound(o.open), o.judged...))...)
	}
	return items.Record(RunName, res)
}

// findings gives the findings of ps at the levels in force in the chat. The caller holds o.mu.
func (o *Owner) findings(chat string, ps []string) (res Result, err error) {
	t := newRun(o.x)
	t.project = o.project
	if !maps.Equal(levelsIn(t.layers(chat)), levelsIn(t.layers(""))) { // in this order: the project keeps its own levels
		res, err = t.checkAll(chat, ps, true) // for this answer: the findings that SE keeps are at the levels of the project
		res.fold()
		return res, err
	}
	var due, other []string
	for _, p := range ps {
		if _, is := o.due[p]; is {
			due = append(due, p)
		} else if _, held := o.files[p]; !held {
			other = append(other, p) // Git ignores it, or it is gone: nobody follows it
		}
	}
	if len(due) > 0 {
		if err := o.check(due); err != nil {
			return res, err
		}
		o.tell(o.failure())
	}
	if len(other) > 0 {
		if res, err = unfolded(o.x, chat, other, true, false); err != nil {
			return res, err
		}
	}
	for _, p := range ps {
		if f, held := o.files[p]; held {
			res.add(f.res)
		}
	}
	res.fold()
	return res, nil
}

// levelsIn gives the level of each rule in force in in; none for a rule that is off.
func levelsIn(in state.Layers) map[string]string {
	out := map[string]string{}
	for id := range levels() {
		if l, on := level(in, id, ""); on {
			out[id] = l
		}
	}
	return out
}

// asked gives the findings of ps, or with whole of every file, from the owner of the workspace at the levels in force in
// the chat. ok is false when no owner answers, or it failed: the caller then runs the checks itself.
func asked(x sio.IO, chat string, ps []string, whole bool) (res Result, ok bool) {
	if x.Hub == nil || len(ps) == 0 && !whole {
		return res, false
	}
	args := map[string]any{"paths": ps}
	if whole {
		args = map[string]any{"all": true}
	}
	return askOwner(x, chat, args)
}

// The times of Begun: how long a command waits at most for the first look at a project, how long that look may fail before the
// command says so (a part that has just started may fail once), and the pause between two asks.
const (
	begunMost  = 10 * time.Second
	begunLost  = 300 * time.Millisecond
	begunPause = 20 * time.Millisecond
)

// Begun waits until the owner has looked at the whole project once since the hub started, and says whether it has. Else why
// says what to tell: the look failed, or it goes on. It comes back at once, with nothing to tell, in a project that nobody checks
// (checks.background off, or no project of SE).
func Begun(x sio.IO) (begun bool, why string) {
	if x.Hub == nil || x.Clock == nil {
		return false, ""
	}
	from := x.Clock.Now()
	var lost time.Time // since when each answer says that the look failed
	for ; ; x.Clock.Sleep(begunPause) {
		res, err := items.AskRecord[Result](x.Hub, cli.ModuleName, "", RunName, map[string]any{"looks": true})
		now := x.Clock.Now()
		switch {
		case err != nil || res.Due == 0:
			return err == nil, ""
		case res.Lost == "":
			lost = time.Time{}
		case lost.IsZero():
			lost = now
		case now.Sub(lost) >= begunLost:
			return false, "SE cannot check the project (" + res.Lost + "); remedy: se check --all"
		}
		if now.Sub(from) >= begunMost {
			return false, "SE still checks the project; remedy: ask again in a moment"
		}
	}
}

// stillFor is how long a command asks an owner that comes no further. One ask takes allWait, and a batch of files on a slow
// disk some seconds.
const stillFor = 20 * time.Second

// askOwner asks the owner until it checked every file that the answer needs. Only the first ask takes in what changed: else
// an index that follows no file would make each changed file due again at each ask, and on a slow disk there would be no end.
// ok is false for an owner that comes no further: the caller then checks the files itself.
func askOwner(x sio.IO, chat string, args map[string]any) (Result, bool) {
	args = maps.Clone(args)
	least, at := -1, time.Time{} // the fewest files that were due, and since when
	for {
		res, err := items.AskRecord[Result](x.Hub, cli.ModuleName, chat, RunName, args)
		if err != nil || res.Due == 0 || args["trace"] != nil || args["looks"] != nil {
			return res, err == nil && res.Due == 0
		}
		if now := x.Clock.Now(); least < 0 || res.Due < least {
			least, at = res.Due, now
		} else if now.Sub(at) >= stillFor {
			return Result{}, false
		}
		args["more"] = true
	}
}
