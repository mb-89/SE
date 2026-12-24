package checks

import (
	"bytes"
	"errors"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/checks/errshape"
	"se/internal/checks/finds"
	"se/internal/checks/looks"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel/sentinelname"
	"se/internal/vc"
)

// checkRun is what the rules of one check run share: the files it read, what the item index said of the IDs that
// they name, and the findings it keeps. It lives for one run only, so no run sees another's tree. It reads the files
// of the run; what a rule needs of the rest of the project, it asks the item index (items/ids).
type checkRun struct {
	*looks.Trail
	doubt error            // why nobody knows the last push (past)
	kept  []finds.KeptFile // the findings the run keeps, written once at its end (flush)
	stale map[string]bool  // the I/O modules that were asked for, by name: whether the suite of each is stale
	*project
	// ledger and changed are the taken IDs and the changed files for chk-026, read once per run
	ledger  map[string]bool
	changed map[string]bool
	idRead  bool
	was     map[string]*checkRun                    // the project at a commit of its past, by the commit (past)
	before  *before                                 // the files of the commit that this run is on; nil: those of now
	headID  string                                  // the head commit, once past asked for it
	refs    issueRefsOf                             // what issuerefs found in the last file
	levels  func(rule, given string) (string, bool) // of the settings, read once (level)
	early   map[string]*early                       // what the texts alone say, by the file (ahead)
	costs   *costs                                  // what each rule costs; nil: nobody asked (se check --cost)
}

// issueRefsOf is what issuerefs found in the text of one file, for the two rules that read it.
type issueRefsOf struct {
	path  string
	text  []byte
	found []msg.Finding
}

// project is what every file of a run needs of the project, each part read at its first use. The owner of the findings
// keeps it from run to run, until a file that it is read from changes (restsOn).
type project struct {
	ground    *looks.Ground                                  // what the trail of a run reads
	languages []string                                       // that the project names (languages.go); nil: not read
	formats   map[string]string                              // the stored formats of the modules' owns: (MOD1.5, C41): path -> format
	mods      []worktree.Module                              // the elements with a manifest: a module for each folder of their code
	errs      map[string]bool                                // the constants (errid) of the errors that the manifests register, read with mods
	built     bool                                           // mods and errs are read
	doors     map[string]map[string]map[string]errshape.Door // what err.shape asked of the Go files: folder -> file -> its doors
	// pushed is the commit up to which the project is settled, as seen from the commit pushedAt; "" where nobody knows it
	pushed   string
	pushedAt string
	// mods0 are the modules of modules.yaml, and modsErr says why there are none
	mods0    []worktree.Module
	modsErr  error
	modsRead bool
	some     *bool // whether the project holds an item; nil while nobody asked
	whole    bool  // the run may read every file: a check of the tree, or the owner of the findings
}

// newRun gives a run on x.
func newRun(x sio.IO) *checkRun { return runOn(x, newProject()) }

// runOn gives a run on x that knows the project p.
func runOn(x sio.IO, p *project) *checkRun {
	return &checkRun{Trail: looks.TrailOn(x, p.ground), project: p, stale: map[string]bool{}, was: map[string]*checkRun{}}
}

func newProject() *project {
	return &project{ground: &looks.Ground{}, formats: resolve.BuiltinTable().Formats,
		errs: map[string]bool{}, doors: map[string]map[string]map[string]errshape.Door{}}
}

// gather reads those files of ps that name an ID and asks the index for all their IDs at once, so that a run of many
// files makes few asks. Then it reads them ahead.
func (t *checkRun) gather(ps []string) {
	var ids []string
	for _, p := range ps {
		md := path.Ext(p) == ".md"
		if !md && !trace.IsCode(p) || items.Planted(p) {
			continue
		}
		b, err := t.Read(p)
		if err != nil {
			continue // checkFile tells it
		}
		t.Texts[p] = b
		if md {
			ids = append(ids, vc.ItemID(b))
		}
		_, to := trace.TracesOf(p, b)
		ids = append(append(ids, trace.TraceIDs(to)...), trace.WholeIDs(to)...)
	}
	t.Look(ids)
	if t.early == nil && t.costs == nil && len(ps) > 1 { // se check --cost asks for the time of each rule
		t.early = t.ahead(ps, t.Needs())
	}
}

// didNot says whether rule did not check the file of now, for an input was not there.
func (t *checkRun) didNot(rule string) bool {
	return slices.ContainsFunc(t.Missed, func(m looks.Missed) bool { return slices.Contains(m.Rules, rule) })
}

// holds says whether the project holds one of ids, for rule. ok is false when the index does not say: the rule then
// did not check.
func (t *checkRun) holds(rule string, ids []string) (one, ok bool) {
	t.Rests.IDs = append(t.Rests.IDs, ids...)
	t.Look(ids)
	if t.Index != nil {
		t.Miss(rule, t.Index)
		return false, false
	}
	return slices.ContainsFunc(ids, func(id string) bool { return t.Known[id] }), true
}

// anItem says whether the project holds an item to trace to, for rule. ok is false when the index does not say: the rule then
// did not check. A folder that is no SE project has no index, and counts as one that has some.
func (t *checkRun) anItem(rule string) (some, ok bool) {
	t.Rests.None = true
	if !t.IsSE() {
		return true, true
	}
	if t.some == nil {
		if t.Index == nil {
			n, err := items.AskItems(t.X.Hub, sentinelname.ModuleName)
			if err == nil {
				some = n > 0
				t.some = &some
				return some, true
			}
			t.Index = t.NoIndex(err)
		}
		t.Miss(rule, t.Index)
		return false, false
	}
	return *t.some, true
}

// same gives the items that name id, when they are two or more, for rule. The one that
// had it at the last push comes first: it keeps the ID.
func (t *checkRun) same(rule, id string) []string {
	t.Rests.Twice = vc.NormalID(id)
	t.Look([]string{id})
	t.Miss(rule, t.Index)
	ps := t.Twice[vc.NormalID(id)]
	if t.before != nil { // the index is that of today
		ps = slices.DeleteFunc(slices.Clone(ps), func(p string) bool {
			b, err := t.X.Files.Read(p)
			return err != nil || vc.NormalID(vc.ItemID(b)) != vc.NormalID(id)
		})
	}
	if len(ps) < 2 || t.before != nil {
		return ps
	}
	t.Rests.Git = true
	was, err := t.past()
	if err == nil && was == nil {
		err = t.doubt
	}
	t.Miss(rule, err)
	if was == nil {
		return ps
	}
	ps = slices.Clone(ps)
	old := func(p string) bool {
		b, err := was.X.Files.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			t.Miss(rule, err)
		}
		return err == nil && vc.NormalID(vc.ItemID(b)) == vc.NormalID(id)
	}
	slices.SortStableFunc(ps, func(a, b string) int {
		switch x, y := old(a), old(b); {
		case x && !y:
			return -1
		case y && !x:
			return 1
		}
		return 0
	})
	return ps
}

// modules gives the modules of modules.yaml, for rule; rule "" does its work without them, and only a file that does not
// read stops it. A project whose modules have a manifest each needs no list beside them: nothing is missing there.
func (t *checkRun) modules(rule string) []worktree.Module {
	if !t.modsRead {
		t.modsRead = true
		t.mods0, t.modsErr = worktree.Modules(t.X.Files)
	}
	if none := errors.Is(t.modsErr, sio.ErrNotFound); !none || rule != "" && !(t.whole && len(t.elements()) > 0) {
		t.Miss(rule, t.modsErr)
	}
	return slices.Clone(t.mods0)
}

// serves gives the contract uses that the tree's code names in `serves:` lines. It reads every code file: only a
// check of the project's contracts asks it.
func (t *checkRun) serves() map[string]bool {
	t.Rests.Uses = true
	served := map[string]bool{}
	for _, p := range t.Tree() {
		if !trace.IsCode(p) {
			continue
		}
		b, err := t.Read(p)
		if err != nil {
			continue
		}
		for _, id := range servedBy(b) {
			served[id] = true
		}
	}
	return served
}

// servedBy gives the contract uses that the code b names in `serves:` lines.
func servedBy(b []byte) []string {
	if low := bytes.ToLower(b); !bytes.Contains(low, []byte("serves:")) && !bytes.Contains(low, []byte("traces:")) { // the search of a line costs more
		return nil
	}
	var out []string
	for _, l := range trace.Comments(b, "serves", "traces") {
		out = append(out, trace.IDs(l)...)
	}
	return out
}

// element gives the modules of the manifest at p: one for its own folder, and one for each folder of its code:, which
// counts from the folder that holds the module's own code folder. It notes the errors that the manifest declares. A file that is no
// manifest gives none. It reads these fields only: a manifest of a newer SE, with a key that this SE does not know, still
// owns its code, or each file of the module would be a finding that is not true.
func (t *checkRun) element(p string) []worktree.Module {
	b, err := t.X.Files.Read(p)
	if err != nil {
		return nil
	}
	var m struct {
		Template, Element string
		Code              []string
		Rules             []struct{ Name string }
	}
	if yaml.Unmarshal(b, &m) != nil || m.Element == "" || !strings.HasPrefix(m.Template, "manifest/") {
		return nil
	}
	for _, e := range m.Rules {
		t.errs[errid.Name(e.Name)] = true
	}
	dir := path.Dir(p)
	out := []worktree.Module{{Name: m.Element, Folder: dir}}
	for _, c := range m.Code {
		if root, ok := strings.CutSuffix(dir, c); ok {
			for _, c := range m.Code {
				out = append(out, worktree.Module{Name: m.Element, Folder: root + c})
			}
			break
		}
	}
	return out
}

// elements gives the modules of the tree's manifests, read once per run.
func (t *checkRun) elements() []worktree.Module {
	if !t.built {
		t.built = true
		for _, p := range t.Tree() {
			if path.Base(p) == worktree.ManifestName {
				t.mods = append(t.mods, t.element(p)...)
			}
		}
	}
	return t.mods
}

// keep notes the findings of path p by the rules ids for the run's one write of the set (flush). One write per file
// made a run quadratic: each read, checked and wrote the whole set (CK1.6).
func (t *checkRun) keep(p string, ids []string, found []finds.Finding) error {
	shaped, err := finds.ShapeAll(found)
	if err != nil {
		return err
	}
	t.kept = append(t.kept, finds.KeptFile{Path: p, IDs: ids, Shaped: shaped})
	return nil
}

// flush writes the run's findings, in the order the run kept them, with one write per set. A run of the whole tree
// writes an empty set too: only then is "no findings" known.
func (t *checkRun) flush(whole bool) error {
	if len(t.kept) == 0 && !whole {
		return nil
	}
	ks := t.kept
	t.kept = nil
	return finds.KeepAll(t.X, ks, whole)
}
