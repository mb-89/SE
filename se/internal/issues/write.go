package issues

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	sio "se/internal/io"
)

// Reader reads the plan: the cut and the package files (sio.Files).
type Reader interface {
	Read(path string) ([]byte, error)
	List(dir string) ([]string, error)
}

// Remoter gives the remotes of the project (sio.VersionControl).
type Remoter interface {
	Remotes() ([]sio.Remote, error)
}

// Clock is the clock door: the pace, the waits and the date of the first version row.
type Clock interface {
	Now() time.Time
	Sleep(d time.Duration)
}

// Deps are the ports Write uses.
type Deps struct {
	Files Reader
	VC    Remoter
	Clock Clock
	Host  Host
}

// Options are the request of one run.
type Options struct {
	// Write writes; false is a dry run, which reads and counts (D14).
	Write bool
	// Cut is the path of the cut; "" is ch6/i<n>/packages.yaml of the highest n.
	Cut string
	// Iter is the iteration; "" takes it from the cut's folder ch6/i<n>/.
	Iter string
	// Repos is the setting plan.repos: the repositories, as owner/name, whose issues match packages (D2). Empty
	// is origin alone; origin is always one of them, and the only one IS1.1 writes to.
	Repos []string
}

// Note is one thing for the person: an issue that SE did not change, and why.
type Note struct{ ID, Issue, Why string }

// Report is the result of a run. In a dry run the counts are the writes the run would make.
type Report struct {
	Dry        bool
	Repo, Iter string
	// Created, Updated, Linked, Unlinked and Closed count issues and links; Made counts labels.
	Created, Updated, Linked, Unlinked, Closed, Made int
	Comments                                         int
	// Writes counts all writes; Waited is the time the run waited for the host's rate limit.
	Writes int
	Waited time.Duration
	// Stopped is the time from which a rerun can go on, when the host asked for a wait above MaxWait.
	Stopped string
	Notes   []Note
}

const (
	// Pace is the least time between two writes (D13).
	Pace = time.Second
	// MaxWait is the longest wait for the rate limit inside a run (D13).
	MaxWait = 15 * time.Minute
	// visibleTries and visibleWait bound the lists after the creates (D9, SP4: up to 7.7 s of lag).
	visibleTries = 10
	visibleWait  = 2 * time.Second
	packageLabel = "se:package"
	droppedLabel = "se:dropped"
)

// StateLabels gives the state labels of the issue protocol (CP1) in the cockpit's order (cockpit.html,
// item-checks: STATES); an open issue has at most one.
func StateLabels() []string {
	return []string{"se:design", "se:wait-input", "se:input-blessed", "se:build", "se:wait-output", "se:sent-back",
		outputBlessed}
}

// outputBlessed is the state of a blessed design output (CP1.7).
const outputBlessed = "se:output-blessed"

// StatesIn gives the labels of known among labels, once each, in the order of labels. An old name of a state
// label, which older issues carry, counts as its new name: it is the same state, for good (DEC-U89, item-checks:
// OLD_NAMES). SE never writes an old name.
func StatesIn(labels, known []string) []string {
	var out []string
	for _, l := range labels {
		if l == "se:accepted" {
			l = outputBlessed
		}
		if slices.Contains(known, l) && !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out
}

// labelSet gives the labels IS1.1 makes sure of, with a colour and a description (D7).
func labelSet(iter string) []Label {
	return []Label{
		{packageLabel, "5319e7", "A package of the plan (SE)"},
		{"se:iter-" + iter, "c5def5", "Iteration " + iter + " (SE)"},
		{"se:design", "fbca04", "Design input in work (SE)"},
		{"se:wait-input", "d93f0b", "Design input waits for the person (SE)"},
		{"se:input-blessed", "0e8a16", "Design input blessed, build not started (SE)"},
		{"se:build", "fbca04", "Build in work (SE)"},
		{"se:wait-output", "d93f0b", "Output waits for the person (SE)"},
		{"se:sent-back", "b60205", "Sent back, rework not started (SE)"},
		{outputBlessed, "0e8a16", "Design output blessed (SE)"},
		{droppedLabel, "cccccc", "Dropped from the plan (SE)"},
	}
}

// errStop ends a run that must wait longer than MaxWait.
var errStop = errors.New("stopped for the rate limit")

// run is the state of one run.
type run struct {
	d      Deps
	o      Options
	r      *Report
	iter   string
	origin string
	last   time.Time
	fakeN  int
}

// Write brings the issues in step with the cut (IS1.1). A refusal is a *msg.Refusal; the run then wrote nothing.
func Write(d Deps, o Options) (Report, error) {
	cut := o.Cut
	if cut == "" {
		var err error
		if cut, err = latestCut(d.Files); err != nil {
			return Report{}, err
		}
	}
	plan, err := Load(d.Files, cut)
	if err != nil {
		return Report{}, err
	}
	iter := o.Iter
	if iter == "" {
		iter = plan.Iter
	}
	if iter == "" {
		return Report{}, refuse("the iteration of "+cut+" is not known", "a cut in ch6/i<n>/ or an iteration in iter",
			"give the iteration in iter")
	}
	origin, err := originRepo(d.VC)
	if err != nil {
		return Report{}, err
	}
	rep := &Report{Dry: !o.Write, Repo: origin, Iter: iter}
	x := &run{d: d, o: o, r: rep, iter: iter, origin: origin}
	bodies := map[string]string{}
	var big []string
	for _, pk := range plan.Packages { // D15 and DEC-U43: every body before any write
		b := BodyOf(pk, iter, d.Clock.Now())
		switch n := chars(b); {
		case n > Limit:
			big = append(big, fmt.Sprintf("%s (%d characters)", pk.ID, n))
		case n > Limit/2:
			x.note(pk.ID, "", fmt.Sprintf("its body has %d characters, more than half the limit of %d; little room is left for the output", n, Limit))
		}
		bodies[pk.ID] = b
	}
	if len(big) > 0 {
		return Report{}, refuse("the body of "+strings.Join(big, ", ")+" is above the limit of 65,536 characters",
			"each body within 65,536 characters (DEC-U43)", "split the package into smaller packages")
	}
	err = x.publish(plan, bodies)
	if errors.Is(err, errStop) {
		return *rep, nil
	}
	return *rep, err
}

// latestCut gives ch6/i<n>/packages.yaml of the highest n.
func latestCut(r Reader) (string, error) {
	names, _ := r.List("ch6")
	best, bestN := "", -1
	for _, n := range names {
		var k int
		if _, err := fmt.Sscanf(n, "i%d", &k); err == nil && fmt.Sprintf("i%d", k) == strings.TrimSuffix(n, "/") && k > bestN {
			if _, err := r.Read("ch6/" + fmt.Sprintf("i%d", k) + "/packages.yaml"); err == nil {
				best, bestN = fmt.Sprintf("ch6/i%d/packages.yaml", k), k
			}
		}
	}
	if best == "" {
		return "", refuse("the project has no cut", "a cut in ch6/i<n>/packages.yaml", "give the path of the cut in cut")
	}
	return best, nil
}

var (
	sshForm  = regexp.MustCompile(`^(?:ssh://)?[^@/]+@github\.com[:/]([^/]+)/([^/]+?)(?:\.git)?/?$`)
	httpForm = regexp.MustCompile(`^https?://(?:[^@/]+@)?github\.com/([^/]+)/([^/]+?)(?:\.git)?/?$`)
)

// RepoOf gives owner/name of a GitHub remote URL, SSH or HTTPS.
func RepoOf(url string) (string, bool) {
	for _, f := range []*regexp.Regexp{sshForm, httpForm} {
		if m := f.FindStringSubmatch(url); m != nil {
			return m[1] + "/" + m[2], true
		}
	}
	return "", false
}

// originRepo gives owner/name of the remote origin.
func originRepo(vc Remoter) (string, error) {
	rs, err := vc.Remotes()
	if err != nil {
		return "", refuse("the remotes cannot be read ("+err.Error()+")", "a Git repository with the remote origin", "run in the project")
	}
	for _, r := range rs {
		if r.Name == "origin" {
			if repo, ok := RepoOf(r.URL); ok {
				return repo, nil
			}
			return "", refuse("the remote origin ("+r.URL+") is no GitHub repository", "origin on github.com",
				"set origin to the project's GitHub repository")
		}
	}
	return "", refuse("the project has no remote origin on GitHub", "origin on github.com", "add the remote origin")
}

func (x *run) note(id, issue, why string) {
	x.r.Notes = append(x.r.Notes, Note{ID: id, Issue: issue, Why: why})
}

// write does one write at the pace of D13, or only counts it in a dry run.
func (x *run) write(do func() error) error {
	if !x.o.Write {
		x.r.Writes++
		return nil
	}
	for {
		if !x.last.IsZero() {
			if d := x.last.Add(Pace).Sub(x.d.Clock.Now()); d > 0 {
				x.d.Clock.Sleep(d)
			}
		}
		err := do()
		var rl *RateLimited
		if errors.As(err, &rl) {
			if rl.Wait > MaxWait {
				x.r.Stopped = x.d.Clock.Now().Add(rl.Wait).UTC().Format("2006-01-02 15:04 UTC")
				return errStop
			}
			x.d.Clock.Sleep(rl.Wait)
			x.r.Waited += rl.Wait
			x.last = x.d.Clock.Now()
			continue
		}
		x.last = x.d.Clock.Now()
		if err == nil {
			x.r.Writes++
		}
		return err
	}
}

// state gives the state label of an issue, or "". An old name gives its new name.
func state(i Issue) string {
	if s := StatesIn(i.Labels, append(StateLabels(), droppedLabel)); len(s) > 0 {
		return s[0]
	}
	return ""
}

// editable says whether the package text of an issue is IS1.1's to change (D8): open, with no state or in design.
func editable(i Issue) bool {
	s := state(i)
	return i.State == "open" && (s == "" || s == "se:design")
}

// untouched says whether a copy is safe to close (D12): open, no state, no comment, text as IS1.1 wrote it.
func untouched(i Issue, m Marker) bool {
	return i.State == "open" && state(i) == "" && i.Comments == 0 && Hash(TextOf(i.Body)) == m.Cut
}

// gone says whether an issue was closed by IS1.1 as dropped or as a copy.
func gone(i Issue) bool {
	return i.State == "closed" && (i.StateReason == "duplicate" || i.Has(droppedLabel))
}

// found are the issues of one package ID.
type found struct {
	marked []Issue // with the marker of this iteration
	titled []Issue // the ID in the title, no marker
}

// publish does the run after the checks: list, labels, creates, updates, links, dropped (D9).
func (x *run) publish(plan Plan, bodies map[string]string) error {
	repos := []string{x.origin}
	for _, r := range x.o.Repos {
		if r == "origin" || r == "" {
			continue
		}
		if !slices.Contains(repos, r) {
			repos = append(repos, r)
		}
	}
	labels := []string{packageLabel, "se:iter-" + x.iter}
	byID := map[string]*found{}
	get := func(id string) *found {
		if byID[id] == nil {
			byID[id] = &found{}
		}
		return byID[id]
	}
	for _, repo := range repos {
		is, err := x.d.Host.List(repo, labels)
		if err != nil {
			return fmt.Errorf("cannot list the issues of %s: %w", repo, err)
		}
		for _, i := range is {
			i.Repo = repo
			if gone(i) {
				continue
			}
			if m, ok := MarkerOf(i.Body); ok {
				if m.Iter == x.iter {
					get(m.ID).marked = append(get(m.ID).marked, i)
				}
				continue
			}
			if id, _, _ := strings.Cut(i.Title, " "); id != "" {
				get(id).titled = append(get(id).titled, i)
			}
		}
	}
	for _, f := range byID { // origin first, then the lowest number (D12)
		for _, l := range [][]Issue{f.marked, f.titled} {
			sort.SliceStable(l, func(a, b int) bool {
				if (l[a].Repo == x.origin) != (l[b].Repo == x.origin) {
					return l[a].Repo == x.origin
				}
				return l[a].Number < l[b].Number
			})
		}
	}

	// The issue of each package, and the packages with none.
	own := map[string]Issue{}
	unsure := map[string]bool{}
	var missing []Package
	for _, pk := range plan.Packages {
		f := get(pk.ID)
		switch {
		case len(f.marked) > 0:
			own[pk.ID] = f.marked[0]
			for _, t := range f.titled {
				x.note(pk.ID, t.Ref(), "a second issue for "+pk.ID+" next to "+f.marked[0].Ref()+"; SE did not change it")
			}
		case len(f.titled) == 1:
			own[pk.ID] = f.titled[0]
		case len(f.titled) > 1:
			unsure[pk.ID] = true
			for _, t := range f.titled {
				x.note(pk.ID, t.Ref(), fmt.Sprintf("one of %d issues for %s; SE changed none of them; close all but one", len(f.titled), pk.ID))
			}
		default:
			missing = append(missing, pk)
		}
	}

	if err := x.labels(); err != nil {
		return err
	}

	// Creates, all in plan order (D9).
	created := map[string]bool{}
	for _, pk := range missing {
		var i Issue
		err := x.write(func() (err error) {
			i, err = x.d.Host.Create(x.origin, NewIssue{Title: pk.ID + " " + pk.Title, Body: bodies[pk.ID], Labels: labels})
			return err
		})
		if err != nil {
			return x.failed("create the issue of "+pk.ID, err)
		}
		if !x.o.Write {
			x.fakeN--
			i = Issue{Number: x.fakeN, ID: int64(x.fakeN), Title: pk.ID + " " + pk.Title, Body: bodies[pk.ID], State: "open", Labels: labels}
		}
		i.Repo = x.origin
		own[pk.ID], created[pk.ID] = i, true
		x.r.Created++
	}
	if x.o.Write && len(created) > 0 {
		x.visible(own, created, labels)
	}

	// Updates: adoption (D6) and the update rule (D8); copies (D12).
	for _, pk := range plan.Packages {
		i, ok := own[pk.ID]
		if !ok || created[pk.ID] || i.Repo != x.origin {
			continue
		}
		if err := x.update(pk, i, bodies[pk.ID]); err != nil {
			return err
		}
		for _, c := range get(pk.ID).marked[min(1, len(get(pk.ID).marked)):] {
			if err := x.copyOf(pk.ID, i, c); err != nil {
				return err
			}
		}
	}

	// Links (D10).
	for _, pk := range plan.Packages {
		i, ok := own[pk.ID]
		if !ok {
			continue
		}
		if err := x.links(pk, i, created[pk.ID], own, unsure); err != nil {
			return err
		}
	}

	// Dropped packages (D11): marked issues of origin whose package left the cut.
	var dropped []string
	for id := range byID {
		if !plan.has(id) {
			dropped = append(dropped, id)
		}
	}
	sort.Strings(dropped)
	for _, id := range dropped {
		for _, i := range byID[id].marked {
			if i.Repo != x.origin {
				continue
			}
			if err := x.drop(id, i); err != nil {
				return err
			}
		}
	}
	return nil
}

// failed gives the error of a write that failed, or errStop.
func (x *run) failed(what string, err error) error {
	if errors.Is(err, errStop) {
		return err
	}
	return fmt.Errorf("cannot %s in %s: %w", what, x.origin, err)
}

// labels makes the missing labels of the protocol; it never changes one that exists (D7).
func (x *run) labels() error {
	have, err := x.d.Host.Labels(x.origin)
	if err != nil {
		return fmt.Errorf("cannot list the labels of %s: %w", x.origin, err)
	}
	for _, l := range labelSet(x.iter) {
		if slices.ContainsFunc(have, func(h Label) bool { return strings.EqualFold(h.Name, l.Name) }) {
			continue
		}
		if err := x.write(func() error { return x.d.Host.NewLabel(x.origin, l) }); err != nil {
			return x.failed("make the label "+l.Name, err)
		}
		x.r.Made++
	}
	return nil
}

// visible lists origin until it shows every new issue (D9); after the last try it goes on.
func (x *run) visible(own map[string]Issue, created map[string]bool, labels []string) {
	for try := 0; try < visibleTries; try++ {
		is, err := x.d.Host.List(x.origin, labels)
		if err == nil {
			seen := map[int]bool{}
			for _, i := range is {
				seen[i.Number] = true
			}
			all := true
			for id := range created {
				all = all && seen[own[id].Number]
			}
			if all {
				return
			}
		}
		x.d.Clock.Sleep(visibleWait)
	}
}

// update adopts an issue with no marker, or brings an own issue's title and text in step with the plan (D6, D8).
func (x *run) update(pk Package, i Issue, body string) error {
	title := pk.ID + " " + pk.Title
	m, marked := MarkerOf(i.Body)
	var c Change
	switch {
	case !marked && editable(i):
		c.Body = body
	case !marked:
		return nil // matched by its title; a later state or closed: no write (D6)
	default:
		text := TextOf(i.Body)
		ours := Hash(text) == m.Cut
		if ours && editable(i) {
			if text != pk.Text {
				c.Body = withText(i.Body, pk.ID, x.iter, pk.Text)
			}
		} else if Hash(pk.Text) != m.Cut {
			why := "the plan changed its text after the worker started it; SE did not write it"
			if i.State != "open" {
				why = "the plan changed its text after it was closed; SE did not write it"
			} else if ours {
				why = "the plan changed its text after " + state(i) + "; SE did not write it"
			}
			x.note(pk.ID, i.Ref(), why)
		}
		if !(ours && editable(i)) && i.Title != title {
			x.note(pk.ID, i.Ref(), "its title differs from the plan ("+title+"); SE did not write it")
			title = i.Title
		}
	}
	if editable(i) && i.Title != title {
		c.Title = title
	}
	if c == (Change{}) {
		return nil
	}
	if err := x.write(func() (err error) { _, err = x.d.Host.Update(x.origin, i.Number, c); return err }); err != nil {
		return x.failed("update "+i.Ref(), err)
	}
	x.r.Updated++
	return nil
}

// copyOf closes an untouched copy of an issue as a duplicate and lists any other (D12).
func (x *run) copyOf(id string, keep, c Issue) error {
	m, _ := MarkerOf(c.Body)
	if c.Repo != x.origin || !untouched(c, m) {
		x.note(id, c.Ref(), "a second issue for "+id+" next to "+keep.Ref()+"; it was changed, so SE did not close it")
		return nil
	}
	if err := x.write(func() (err error) {
		_, err = x.d.Host.Update(x.origin, c.Number, Change{State: "closed", StateReason: "duplicate"})
		return err
	}); err != nil {
		return x.failed("close the copy "+c.Ref(), err)
	}
	x.r.Closed++
	return nil
}

// links sets the blocked-by links of an issue to its card's `in` (D10). It removes only links to packages of the
// same iteration, and only on an issue nobody started; on an issue outside origin it writes nothing and lists the
// missing links.
func (x *run) links(pk Package, i Issue, isNew bool, own map[string]Issue, unsure map[string]bool) error {
	var want []Issue
	for _, in := range pk.In {
		if b, ok := own[in]; ok && !unsure[in] {
			want = append(want, b)
		}
	}
	var have []Issue
	if !isNew && (len(want) > 0 || i.BlockedBy > 0) {
		var err error
		if have, err = x.d.Host.Blockers(i.Repo, i.Number); err != nil {
			return fmt.Errorf("cannot read the links of %s: %w", i.Ref(), err)
		}
	}
	for _, b := range want {
		if slices.ContainsFunc(have, func(h Issue) bool { return h.ID == b.ID }) {
			continue
		}
		if i.Repo != x.origin {
			x.note(pk.ID, i.Ref(), "no link to its blocker "+b.Ref()+"; SE writes no links outside "+x.origin)
			continue
		}
		if err := x.write(func() error { return x.d.Host.Link(x.origin, i.Number, b.ID) }); err != nil {
			return x.failed("link "+i.Ref()+" to "+b.Ref(), err)
		}
		x.r.Linked++
	}
	if i.Repo != x.origin {
		return nil
	}
	for _, h := range have {
		if !h.Has(packageLabel) || !h.Has("se:iter-"+x.iter) || slices.ContainsFunc(want, func(b Issue) bool { return b.ID == h.ID }) {
			continue
		}
		if m, ok := MarkerOf(h.Body); !ok && unsure[strings.SplitN(h.Title, " ", 2)[0]] {
			continue // one of two issues for a package: which one is meant is not known
		} else if ok && unsure[m.ID] {
			continue
		}
		if !editable(i) { // no silent change to started work (as D11)
			x.note(pk.ID, i.Ref(), "a link to "+h.Ref()+" that its card has not; SE did not remove it, as the issue is started or closed")
			continue
		}
		if err := x.write(func() error { return x.d.Host.Unlink(x.origin, i.Number, h.ID) }); err != nil {
			return x.failed("unlink "+i.Ref()+" from "+h.Ref(), err)
		}
		x.r.Unlinked++
	}
	return nil
}

// drop closes the issue of a package that left the cut, when nobody started it; else it lists it (D11). A run
// that stopped half way goes on: the label marks a drop whose comment is written.
func (x *run) drop(id string, i Issue) error {
	if s := state(i); i.State != "open" || (s != "" && s != droppedLabel) {
		if i.State == "open" {
			x.note(id, i.Ref(), "the plan dropped "+id+" after it was started ("+s+"); SE left it open")
		}
		return nil
	}
	if i.BlockedBy > 0 {
		have, err := x.d.Host.Blockers(i.Repo, i.Number)
		if err != nil {
			return fmt.Errorf("cannot read the links of %s: %w", i.Ref(), err)
		}
		for _, h := range have {
			if err := x.write(func() error { return x.d.Host.Unlink(x.origin, i.Number, h.ID) }); err != nil {
				return x.failed("unlink "+i.Ref(), err)
			}
			x.r.Unlinked++
		}
	}
	var steps []func() error
	if !i.Has(droppedLabel) {
		steps = append(steps,
			func() error {
				return x.d.Host.Comment(x.origin, i.Number, "The plan no longer holds "+id+". SE closes this issue as not planned.")
			},
			func() error { return x.d.Host.AddLabels(x.origin, i.Number, []string{droppedLabel}) })
		x.r.Comments++
	}
	steps = append(steps, func() error {
		_, err := x.d.Host.Update(x.origin, i.Number, Change{State: "closed", StateReason: "not_planned"})
		return err
	})
	for _, s := range steps {
		if err := x.write(s); err != nil {
			return x.failed("close the dropped "+i.Ref(), err)
		}
	}
	x.r.Closed++
	return nil
}
