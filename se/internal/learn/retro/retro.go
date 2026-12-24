package retro

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/learn"
	"se/internal/learn/live"
	"se/internal/learn/notes"
	"se/internal/msg"
)

const (
	retroFormat  = "retro/1"
	overhaulEach = 3  // every third retro is an overhaul (F25)
	windowDays   = 30 // the days of history that a first retro reads
)

// Ask is what one retro is asked for.
type Ask struct {
	Overhaul bool      // the person or the agent asks for an overhaul now
	Rules    []string  // the ids of the rules the person may switch off
	Commands []Command // the commands that the project can drop
	Live     LiveAsk   // for the live tests of an overhaul

	IsTest func(path string) bool // whether a code file holds tests; nil: none does
}

// Retro is the answer of one retro: its report and what the caller tells the person.
type Retro struct {
	Report Report
	Dir    string // the folder of the vault
	Page   string // the page that obs built, or ""
	Text   string
}

// record is retro.yaml: the mark of the retro, and what its answers need.
type record struct {
	learn.Mark `yaml:",inline"`

	Facts     string     `yaml:"facts,omitempty"`   // the bottom line without the count of the findings (LN2.11)
	Classes   []Class    `yaml:"classes,omitempty"` // what we change
	Decisions []Decision `yaml:"decisions,omitempty"`
	Notes     []Noted    `yaml:"notes,omitempty"` // the notes that were open, each with what became of it
}

// newest gives the document of the newest retro that can be read.
func newest(f sio.Files) (int, record, error) {
	all, err := learn.Retros[record](f)
	if err != nil {
		return 0, record{}, err
	}
	for r := range all {
		if r.Err == nil {
			return r.N, r.Doc, nil
		}
	}
	return 0, record{}, msg.Refuse(errid.LearnRetroNone, "there is no retro on this machine", "a retro with decisions", "se retro")
}

// overhaulWhy says why this retro is an overhaul, or "": it was asked for, it is the third since the last one (F25),
// or a suite-only test failed at a release (F15).
func overhaulWhy(ask Ask, since int, ops []OpLine) string {
	switch {
	case ask.Overhaul:
		return "it was asked for"
	case since+1 >= overhaulEach:
		return fmt.Sprintf("every %d retros one is an overhaul", overhaulEach)
	case slices.ContainsFunc(ops, func(l OpLine) bool {
		return slices.ContainsFunc(l.Details, func(d string) bool { return strings.HasPrefix(d, "suite-only=") })
	}):
		return "a test of the full suite failed at a release"
	}
	return ""
}

// RunRetro is `se retro` (C31, LN2): it reads the logs since the last retro, measures them, runs the overhaul first
// when one is due or asked for, and writes the report as an obs vault to .se/retros/retro-<n>. It uses no model, but an
// overhaul runs the live tests, each a small run of the person's agent (Live). It changes nothing else: what is to change stands in the report. What it cannot read or check, the report names.
func RunRetro(x sio.IO, ask Ask) (Retro, error) {
	now := x.Clock.Now().UTC()
	clean, err := cleaner(x)
	if err != nil {
		return Retro{}, err
	}
	last, since, bad, err := learn.Last[record](x.Files)
	if err != nil {
		return Retro{}, err
	}
	r := Report{Number: last.Retro + 1, Since: last.At, Notes: -1, NoIssues: !sio.HasFlow(x.Files)}
	r.Skip("the field reports", "each one stands in the issue of its work, and SE does not read GitHub", "read the last chapter of each issue that is done")
	readNotes(x, &r, clean)
	for _, p := range bad {
		r.Lack("the record "+p, "it cannot be read", "remove the folder of that retro")
	}
	chats := readLogs(x, &r, clean)
	from := last.At
	if from.IsZero() {
		from = now.AddDate(0, 0, -windowDays)
	}
	log, whole, remote, err := commitsSince(x.VCS, from)
	switch {
	case err != nil:
		r.Skip("the commits", err.Error(), "make a first commit")
	case !whole.IsZero():
		r.Lack("commits before "+whole.UTC().Format(time.DateOnly),
			"this is a shallow clone, so the retro counts the commits only from that day on", "git fetch --unshallow "+cmp.Or(remote, "<remote>")+", then se retro again")
	}
	r.Commits = len(log)
	r.Redone = slices.DeleteFunc(RedoneIn(changes(log)), func(d Redone) bool {
		b, err := x.Files.Read(d.File)
		return err != nil || Generated(b) // nobody settles a file that is gone, or that a program writes
	})
	if ids := elsewhere(log, chats); len(ids) > 0 {
		r.Lack("the logs of "+learn.Count(len(ids), "session", "sessions")+" that the commits name: "+strings.Join(ids, ", "),
			"no log read here names them: they ran on other machines or in the cloud", "run se retro there before the session ends")
	}
	r.Repo = sizes(x, log)
	readProject(x, ask, &r)
	if r.Scripts, err = committedScripts(x.VCS, log); err != nil {
		r.Skip("the ad hoc scripts", err.Error(), "make a first commit")
	}
	r.Scripts = withRuns(x, r.Scripts, r.Chats, ask.IsTest)
	if why := overhaulWhy(ask, since, r.Ops); why != "" {
		r.Overhaul = overhaul(x, ask, why, now, &r)
	}
	out, err := store(x, r, now, clean)
	if err == nil && len(r.Noted) > 0 {
		out.Text += "\n" + stay(r.Noted)
	}
	return out, err
}

// stay says which notes are open, and how one closes.
func stay(ns []Noted) string {
	var ids []string
	for _, n := range ns {
		if n.Became == "" {
			ids = append(ids, n.ID)
		}
	}
	if len(ids) == 0 {
		return "each note has its answer, and none is open"
	}
	return learn.Count(len(ids), "note stays", "notes stay") + " open until a finding says what became of it, with note: <id>: " + strings.Join(ids, ", ")
}

// packs is where Git keeps the versions of all files, packed. A linked worktree has none of its own.
const packs = ".git/objects/pack"

// sizes gives what Git holds packed, and what the commits of the log added and is still there. It
// reads sizes alone and starts no program.
func sizes(x sio.IO, log []sio.Commit) (out Repo) {
	names, _ := x.Files.List(packs)
	for _, n := range names {
		if path.Ext(n) == ".pack" {
			size, _, _ := x.Files.Look(packs+"/"+n, 0)
			out.Packed += size
		}
	}
	seen := map[string]bool{}
	for _, c := range log {
		if c.Cut {
			continue // each file looks new there
		}
		for _, p := range slices.Sorted(maps.Keys(c.Texts)) {
			if c.Texts[p].Was != "" || seen[p] {
				continue
			}
			seen[p] = true
			if size, _, err := x.Files.Look(p, 0); err == nil {
				out.Grown += size
				if size > out.Size {
					out.Largest, out.Size = p, size
				}
			}
		}
	}
	return out
}

// commitsSince gives the commits since from. A shallow clone brings what it lacks of them first, as a push does for its joins; whole is
// the time from which they are all there when the remote does not give them, else zero.
func commitsSince(g sio.VersionControl, from time.Time) (log []sio.Commit, whole time.Time, remote string, err error) {
	_, remote, _ = g.DefaultBranch()
	if rs, _ := g.Remotes(); remote == "" && len(rs) == 1 { // a clone of one branch does not say which the default one is
		remote = rs[0].Name
	}
	err = sio.Deepened(g, remote, func() (cut []string, err error) {
		log, err = g.LogSince("HEAD", from)
		whole = time.Time{}
		for _, c := range log {
			if c.Cut {
				cut = append(cut, c.ID)
				if c.Date.After(whole) {
					whole = c.Date
				}
			}
		}
		return cut, err
	})
	return log, whole, remote, err
}

// readLogs reads the sessions' transcripts, the operation log and the step measures since the last retro. Each log
// that is not there is named in r. It gives the transcripts, by chat. clean takes the private data out of a text.
func readLogs(x sio.IO, r *Report, clean func(string) string) map[string][]string {
	lines, err := learn.LogLines(x)
	switch {
	case err != nil:
		r.Lack("the operation log "+learn.OpLog, err.Error(), "update SE, or move the log away")
	case len(lines) == 0:
		r.Lack("the operation log "+learn.OpLog, "there is none", "SE writes it with its first command")
	}
	r.OpLog = len(lines) > 0
	for i, l := range lines {
		lines[i] = clean(l)
	}
	r.Ops = OpLines(lines, r.Since)

	chats, err := x.Harness.Transcripts(r.Since, learn.Transcript(x))
	switch {
	case err != nil && r.Since.IsZero():
		r.Lack("the session logs of this machine", err.Error(), "turn on the session log of the harness")
	case err != nil:
		r.Lack("a session log since the last retro", err.Error(), "work first, then run the next retro; if you did, turn on the session log of the harness")
	}
	r.Chats = ReadChats(chats, clean)
	for _, c := range r.Chats {
		if len(c.Bad) > 0 {
			r.Lack(fmt.Sprintf("%d of %d lines of session %s", len(c.Bad), c.Entries, c.ID),
				fmt.Sprintf("they are not JSON, line %d first", c.Bad[0]), "nothing: the report works from the rest")
		}
	}
	for _, id := range started(r.Ops) {
		if _, ok := chats[id]; !ok {
			r.Lack("the log of session "+id,
				"the operation log names it, but its file is gone", "run the retro before the harness removes old logs")
		}
	}
	if x.Programs != nil && x.Programs.OnPath("copilot", x.Env) {
		why := "SE does not read the export of Copilot yet"
		if _, err := x.Harness.Export(x.Env); err != nil {
			why = err.Error()
		}
		r.Skip("the sessions of Copilot", why, "read them by hand")
	}
	p, err := learnPort(x)
	if err == nil {
		r.Steps, err = Sessions(p, r.Since)
	}
	if len(r.Steps) == 0 || err != nil {
		r.Skip("the time per step of the process", cause(cmp.Or(err, errors.New("no step has a log"))), "the shares by kind of work stand in for it")
	}
	return chats
}

// cause gives the cause of an error alone: the remedy of a refusal is for the caller of the part, not for the reader.
func cause(err error) string {
	var r *msg.Refusal
	if errors.As(err, &r) {
		return r.Cause
	}
	return err.Error()
}

// started gives the sessions that the operation log saw start, by the name of their log.
func started(ops []OpLine) []string {
	var out []string
	for _, l := range ops {
		for _, d := range l.Details {
			if p, ok := strings.CutPrefix(d, learn.TranscriptDetail("")); ok {
				if id := strings.TrimSuffix(path.Base(strings.ReplaceAll(p, "\\", "/")), ".jsonl"); id != "." && !slices.Contains(out, id) {
					out = append(out, id)
				}
			}
		}
	}
	return out
}

// elsewhere gives the sessions that the commits name, in a trailer whose key ends in -Session, and no chat read here names:
// their logs are on another machine.
func elsewhere(log []sio.Commit, chats map[string][]string) (out []string) {
	named := map[string]bool{}
	for _, c := range log {
		for _, t := range c.Trailers {
			if strings.HasSuffix(t.Key, "-Session") {
				named[path.Base(t.Value)] = true
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(named)) {
		if _, ok := chats[id]; !ok && !slices.ContainsFunc(slices.Collect(maps.Values(chats)), func(ls []string) bool { return Names(ls, id) }) {
			out = append(out, id)
		}
	}
	return out
}

// readProject reads what else the retro reports: the RAID register, the tests a release missed, the
// rules switched off and the leftover branches.
func readProject(x sio.IO, ask Ask, r *Report) {
	if entries, err := loadRaid(x.Files); err != nil {
		r.Skip("the risks that came true", err.Error(), "do what the reason says")
	} else if entries == nil {
		r.Skip("the risks that came true", "there is no entry in "+raidFolder+"/", "write one there by hand")
	} else if r.CameTrue, err = cameTrue(x, entries); err != nil {
		r.Skip("some risks of the RAID register", err.Error(), "fix the check of the entry")
	}
	r.MissedTests = missed(x)
	r.SwitchedOff = switchedOff(x, ask.Rules)
	var err error
	if r.Leftover, r.Squashed, err = leftover(x.VCS); err != nil {
		r.Skip("the leftover branches", err.Error(), "git branch --merged lists them")
	}
	if r.Corrections, err = loose(x.Files); err != nil {
		r.Skip("the corrections in "+correctionsPath, err.Error(), "repair the file, then se retro again")
	}
}

// correctionsPath keeps the corrections of the person (corrections/1).
const correctionsPath = ".se/corrections.yaml"

// loose gives the words of each correction that became no check yet.
func loose(f sio.Files) (out []string, err error) {
	b, err := f.Read(correctionsPath)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var file struct {
		Format     string `yaml:"format"`
		Correction []struct {
			Words string         `yaml:"words"`
			Check string         `yaml:"check"`
			Rest  map[string]any `yaml:",inline"`
		} `yaml:"correction"`
	}
	if err := api.YAML(correctionsPath, "corrections/1", b, &file); err != nil {
		return nil, err
	}
	for _, c := range file.Correction {
		if words := strings.Join(strings.Fields(c.Words), " "); c.Check == "" && words != "" {
			out = append(out, words)
		}
	}
	return out, nil
}

// readNotes puts the open notes into r, without private data.
func readNotes(x sio.IO, r *Report, clean func(string) string) {
	p, err := learnPort(x)
	var open []notes.Open
	var unread map[string]error
	if err == nil {
		open, unread, err = notes.Read(p)
	}
	if err != nil {
		r.Skip("the open notes", cause(err), "run se retro again; se status N counts them")
		return
	}
	r.Notes = len(open) + len(unread)
	for _, id := range slices.Sorted(maps.Keys(unread)) {
		r.Skip("the note "+id, cause(cmp.Or(unread[id], errors.New("it has no text"))), "repair or remove its file; it stays open")
	}
	for _, n := range open {
		r.Noted = append(r.Noted, Noted{ID: n.ID, Session: n.Session, Text: clean(n.Text)})
	}
}

// settle writes into ns what became of each note, and gives those that close now. A note that the retro does not have is refused.
func settle(ns []Noted, became map[string]string) (closing []notes.Open, err error) {
	for _, id := range slices.Sorted(maps.Keys(became)) {
		i := slices.IndexFunc(ns, func(n Noted) bool { return n.ID == id })
		if i < 0 {
			return nil, msg.Refuse(errid.LearnRetroFinding, "the findings are not added: this retro has no note "+id,
				"the id of a note in the chapter Your notes", "correct the id, and give all of them again")
		}
		ns[i].Became = became[id]
		closing = append(closing, notes.Open{ID: id, Session: ns[i].Session})
	}
	return closing, nil
}

// learnPort gives the port of this module on the hub of x.
func learnPort(x sio.IO) (sio.HubPort, error) {
	if x.Hub == nil {
		return nil, errors.New("this run has no hub")
	}
	return x.Hub.Port(learn.ModuleName)
}

// leftover gives the branches whose every commit the default branch holds, and those whose content alone it holds,
// without the default branch and the one checked out. It removes none (LN2.11).
func leftover(g sio.VersionControl) (left, squashed []string, err error) {
	def, _, err := g.DefaultBranch()
	if err != nil {
		return nil, nil, err
	}
	cur, _ := g.Branch()
	bs, err := g.Branches()
	for _, b := range bs { // unbatched: git compares one branch with the default branch per call
		if b == def || b == cur {
			continue
		}
		own, e := g.Unpushed(def, b)
		if e == nil && len(own) == 0 {
			left = append(left, b)
			continue
		}
		same, e2 := g.SameContent(def, b)
		if e2 == nil && same {
			squashed = append(squashed, b)
		}
		err = errors.Join(err, e, e2)
	}
	return left, squashed, err
}

// switchedOff names each rule switched off in the project (F22): "rule.chk-031.level (project)".
func switchedOff(x sio.IO, rules []string) []string {
	var out []string
	for _, id := range rules {
		k := api.LevelKey(id)
		if v, scope := learn.Setting(x, k); v == "off" && scope != "default" {
			out = append(out, k+" ("+scope+")")
		}
	}
	return out
}

// neverFired gives the rules on in the project that have no refusal in the op log and no open finding: what an
// overhaul proposes to switch off (F25, Q10).
func neverFired(x sio.IO, rules []string) []string {
	ls, _ := learn.LogLines(x)
	open := openFindings(x, "")
	return slices.DeleteFunc(slices.Clone(rules), func(id string) bool {
		v, _ := learn.Setting(x, api.LevelKey(id))
		return v == "off" || slices.ContainsFunc(open, func(f struct{ Rule, Path, Cause string }) bool { return f.Rule == id }) ||
			slices.ContainsFunc(ls, func(l string) bool { return strings.Contains(l, "\trule="+id) })
	})
}

// overBudget names each test with an open note of a budget (F10.a): what it counted, and the budget.
func overBudget(x sio.IO) (out []string) {
	for _, f := range openFindings(x, errid.TestBudget.String()) {
		out = append(out, f.Path+": "+f.Cause)
	}
	return out
}

// openFindings gives the open findings of the checks: those of the rule, or all of them for "".
func openFindings(x sio.IO, rule string) (open []struct{ Rule, Path, Cause string }) {
	_ = learn.Into(x, "E6.open_findings", `{"rule": "`+rule+`"}`, &open)
	return open
}

// releasesDir holds the release records (C41 release/1, E8's): each names the tests the impact check missed.
const releasesDir = ".se/releases"

// missed names each test a release record lists as missed by the impact check (F22).
func missed(x sio.IO) []string {
	names, _ := x.Files.List(releasesDir)
	var out []string
	for _, name := range names {
		b, err := x.Files.Read(releasesDir + "/" + name)
		var r struct {
			Version string   `yaml:"version"`
			Missed  []string `yaml:"missed"`
		}
		if err != nil || path.Ext(name) != ".yaml" || yaml.Unmarshal(b, &r) != nil {
			continue
		}
		for _, t := range r.Missed {
			out = append(out, t+" (release "+r.Version+")")
		}
	}
	return out
}

// overhaul measures what an overhaul adds (F22.g): the live tests, the hotspots and the rules that never
// fired, which are the ones that are due to end. It reads the committed files once, for both measures.
func overhaul(x sio.IO, ask Ask, why string, now time.Time, r *Report) *Overhaul {
	o := &Overhaul{Why: why, Limits: limits(x), NeverFired: neverFired(x, ask.Rules), OverBudget: overBudget(x)}
	unused, early := idle(x, ask.Commands, now)
	r.Unused = unused
	if early > 0 {
		r.Skip("whether somebody uses "+learn.Count(early, "command", "commands"), fmt.Sprintf("the operation log names their runs, or the project has them, for less than %d days", idleDays), "the next overhaul after that time")
	}
	r.Skip("the speed of SE and of the agent", "a measurement of time costs tokens, and no retro spends them", "se bench")
	r.Skip("the full test suite", "an overhaul runs only the live tests", "se test --all")
	r.Skip("the guidance that nobody loads", "SE keeps only the newest step of a session", "read the guidance of the steps by hand")
	tests, err := Live(x, ask.Live)
	if err != nil {
		r.Skip("the record of the live tests", err.Error(), "check "+benchDir)
	}
	for _, t := range tests {
		if t.Result == live.NotRun {
			r.Skip("the live test "+t.Name, t.Cause, "se bench --live")
		}
	}
	r.Live = tests
	paths, err := x.VCS.Files("HEAD")
	if err != nil {
		r.Skip("the files and the copies", err.Error(), "make a first commit")
		return o
	}
	log, err := x.VCS.LogSince("HEAD", now.AddDate(0, 0, -o.Limits.Days))
	if err != nil {
		r.Skip("the churn of the files", err.Error(), "make a first commit")
	}
	t := Tree{Files: map[string][]byte{}, Changes: changes(log)}
	for _, p := range paths {
		t.Files[p] = nil // its path is checked, too
		if readable(p) {
			if b, err := x.Files.Read(p); err == nil { // a file removed since the commit has no text
				t.Files[p] = b
			}
		}
	}
	if on, err := x.VCS.Shallow(); err == nil && on {
		r.Skip("the whole churn", fmt.Sprintf("this clone holds only the newest %s", learn.Count(len(log), "commit", "commits")), "git fetch --unshallow")
	}
	t.Packages, err = packages(x, t)
	if err != nil {
		r.Skip("the reach of the files", err.Error(), "repair the Go tool or the module; then no central file stays hidden")
	}
	o.Hotspots = Hotspots(t, o.Limits)
	return o
}

// limits gives the limits of the hotspots from the settings.
func limits(x sio.IO) Limits {
	l := DefaultLimits()
	for key, to := range map[string]*int{"reach_pct": &l.ReachPct, "cards": &l.Cards, "days": &l.Days, "copy_pct": &l.CopyPct} {
		v, _ := learn.Setting(x, "learn.overhaul_"+key)
		switch n := v.(type) {
		case int:
			*to = n
		case float64: // a call gives its answer through JSON
			*to = int(n)
		}
	}
	for key, to := range map[string]*[]string{"old_words": &l.OldWords, "ignore": &l.Ignore} {
		if v, _ := learn.Setting(x, "learn.overhaul_"+key); v != nil {
			*to = nil
			for _, w := range strings.Split(fmt.Sprint(v), ",") {
				if w = strings.TrimSpace(w); w != "" {
					*to = append(*to, w)
				}
			}
		}
	}
	return l
}

// readable says whether the overhaul reads the text of the file: code, contracts and settings.
func readable(p string) bool {
	return path.Base(p) == "go.mod" || slices.Contains([]string{".go", ".cue", ".yaml", ".yml", ".py", ".js", ".ts", ".sh", ".css", ".ps1", ".cmd"}, path.Ext(p))
}

// changes gives the commits as the hotspots read them.
func changes(log []sio.Commit) []Change {
	var out []Change
	for _, c := range log {
		subject, _, _ := strings.Cut(c.Message, "\n")
		out = append(out, Change{ID: c.ID, Subject: subject, Files: c.Files, Texts: c.Texts, Cut: c.Cut})
	}
	return out
}

// packages lists the Go packages of the modules that the commits of the window touched: no other module can hold a
// central file. A module that the Go tool cannot list is an error; the others stay.
func packages(x sio.IO, t Tree) ([]Package, error) {
	if !slices.ContainsFunc(slices.Collect(maps.Keys(t.Files)), func(p string) bool { return path.Base(p) == "go.mod" }) {
		return nil, nil // no Go here: nothing is missing
	}
	touched := map[string]bool{}
	for _, c := range t.Changes {
		if len(c.Files) >= Bulk {
			continue
		}
		for _, f := range c.Files {
			for d := path.Dir(f); ; d = path.Dir(d) {
				_, module := t.Files[path.Join(d, "go.mod")]
				if module {
					touched[d] = true
				}
				if module || d == "." || d == "/" {
					break
				}
			}
		}
	}
	if len(touched) == 0 {
		return nil, errors.New("no commit of the time window touched a Go module")
	}
	var out []Package
	var errs error
	for _, d := range slices.Sorted(maps.Keys(touched)) { // unbatched: the Go tool lists one module per call
		res, err := x.Programs.Run("go", []string{"-C", d, "list", "-deps",
			"-json=ImportPath,Dir,Standard,ForTest,Deps,GoFiles,CgoFiles,EmbedFiles", "./..."}, "")
		if err == nil && res.Exit != 0 {
			err = fmt.Errorf("go list in %s: %s", d, firstLine(res.Stderr))
		}
		if err != nil {
			errs = errors.Join(errs, err)
			continue
		}
		ps, err := goPackages(d, res.Stdout, x.Files.Rel)
		out, errs = append(out, ps...), errors.Join(errs, err)
	}
	return out, errs
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return l
}

// lastLine gives the last line of s: a program names its error there, after its usage.
func lastLine(s string) string {
	s = strings.TrimSpace(s)
	return s[strings.LastIndex(s, "\n")+1:]
}

// goPackages reads the output of go list in the folder of a module: the packages of the repository, with the paths that rel gives.
func goPackages(module, out string, rel func(string) (string, error)) ([]Package, error) {
	var ps []Package
	for d := json.NewDecoder(strings.NewReader(out)); d.More(); {
		var p struct {
			ImportPath, Dir, ForTest            string
			Standard                            bool
			Deps, GoFiles, CgoFiles, EmbedFiles []string
		}
		if err := d.Decode(&p); err != nil {
			return ps, err
		}
		dir, err := rel(p.Dir)
		if p.Standard || p.ForTest != "" || err != nil {
			continue // a package of the Go tool, of another module, or a test's
		}
		k := Package{Path: p.ImportPath, Module: module, Deps: p.Deps}
		for _, f := range slices.Concat(p.GoFiles, p.CgoFiles, p.EmbedFiles) {
			k.Files = append(k.Files, path.Join(dir, f))
		}
		ps = append(ps, k)
	}
	return ps, nil
}

// store scrubs the vault with the private check, writes it, lets obs build its page, and writes the record last:
// a retro that did not finish is no retro.
func store(x sio.IO, r Report, now time.Time, clean func(string) string) (Retro, error) {
	out := Retro{Report: r, Dir: learn.FolderOf(r.Number)}
	// the folder ignores itself: a report holds the person's notes, and a project may lack the line of its .gitignore
	if err := writeAll(x.Files, learn.RetrosDir, map[string]string{".gitignore": "*\n"}); err != nil {
		return Retro{}, err
	}
	files := Vault(r)
	for p := range files {
		files[p] = clean(files[p])
	}
	if err := writeAll(x.Files, out.Dir, files); err != nil {
		return Retro{}, err
	}
	page, how := buildPage(x, out.Dir)
	out.Page = page
	doc := record{Mark: learn.Mark{Format: retroFormat, Retro: r.Number, At: now, Overhaul: r.Overhaul != nil}, Facts: clean(Facts(r)), Notes: r.Noted}
	for _, c := range Classes(r) {
		doc.Classes = append(doc.Classes, c.Each(clean))
	}
	for _, d := range Decisions(r) {
		doc.Decisions = append(doc.Decisions, d.Each(clean))
	}
	if err := writeRecord(x.Files, out.Dir, doc); err != nil {
		return Retro{}, err
	}
	next := Blessed(x)
	if !r.NoIssues {
		next = append(next, unfiled(x.Files, r.Number)...)
	}
	out.Text = clean(strings.Join(append([]string{fmt.Sprintf("%s #%d: %s\n%s", r.Kind(), r.Number, BottomLine(r), how)}, next...), "\n"))
	return out, nil
}

// Outcome is what became of one answer: Text for the person with the title of the decision and what its issue must say,
// or the refusal.
type Outcome struct {
	ID, Title, Text, Brief string
	Words                  string // what the person wrote beside the decisions, the first time that SE reads it
	Refusal                *msg.Refusal
}

// NewestNotes gives the notes of the newest retro, each with what became of it.
func NewestNotes(f sio.Files) []Noted {
	_, r, _ := newest(f) // Decisions says what is broken
	return r.Notes
}

// Newest gives what the person decides in the newest retro, with the answers so far, and the number of the retro.
func Newest(f sio.Files) (int, []Decision, error) {
	n, r, err := newest(f)
	return n, r.Decisions, err
}

// TakeAnswers writes what the person said on the issue into the document of the newest retro (LN2.4, PG12, F22.e): body is the
// text of the issue, and said are the comments of the person there. by is ByPerson; it is BySession for words that a
// session brings from its chat, which need no body. Each answer stands in the document with its source. With no
// answer of the person nothing is written: nobody answers for them. The chapters of the decisions and the page follow
// the document. page is the report to show again.
func TakeAnswers(x sio.IO, by, body string, said []Said) (out []Outcome, page string, err error) {
	n, last, err := newest(x.Files)
	if err != nil {
		return nil, "", err
	}
	clean, err := cleaner(x)
	if err != nil {
		return nil, "", err
	}
	var closing []notes.Open
	if by == BySession { // the words are of one chat: those on a note answer the note, and the rest the decisions
		body = Asks(n, last.Decisions)
		words := ""
		for _, s := range said {
			words += clean(s.Body) + "\n"
		}
		became, rest := OnNotes(last.Notes, words)
		if closing, err = settle(last.Notes, became); err != nil {
			return nil, "", err
		}
		for _, c := range closing {
			i := slices.IndexFunc(last.Notes, func(o Noted) bool { return o.ID == c.ID })
			out = append(out, Outcome{ID: c.ID, Title: "Note " + strconv.Itoa(i+1), Text: "Closed: " + last.Notes[i].Became})
		}
		if !slices.ContainsFunc(last.Notes, func(o Noted) bool { return o.Became == "" }) {
			rest = Numbered(last.Decisions, rest)
		}
		said = []Said{{Body: rest, At: said[0].At}}
	}
	replies := Answers(n, last.Decisions, body, said)
	if by == BySession && len(last.Decisions) == 1 { // nothing to decide: what the person says answers the last question, all of it
		for _, s := range said {
			if text := strings.TrimSpace(s.Body); text != "" {
				d := last.Decisions[0]
				replies = []Reply{{ID: d.ID, Answer: Answer{Text: text, At: s.At, Version: d.Version(n)}}}
			}
		}
	}
	if len(replies) == 0 && by == BySession && len(closing) == 0 {
		return nil, "", msg.Refuse(errid.LearnRetroUnanswered, "there are no words of the person", "the words of the person, a line for each decision, such as 1 yes", "ask the person in the chat, and give their words")
	}
	if len(replies) == 0 && by != BySession {
		return nil, "", msg.Refuse(errid.LearnRetroUnanswered, fmt.Sprintf("the issue has no answer of the person to a decision of retro #%d", n),
			"a key that the person pressed on the issue, or a comment that they wrote there", "the person answers on the issue in the cockpit; nobody answers for them")
	}
	wrote := len(closing) > 0
	for _, r := range replies {
		r.By, r.Text = by, clean(r.Text)
		o, before, words := Outcome{ID: r.ID}, answerOf(last.Decisions, r.ID), r.Text
		if by == BySession && r.ID == AnythingElse && before != nil && before.By == by { // a chat says one thing after the other: the first words stay
			if slices.Contains(strings.Split(before.Text, "\n"), words) || before.Text == words {
				r.Text = before.Text
			} else {
				r.Text = before.Text + "\n" + words
			}
		}
		if o.Text, err = Decide(n, last.Decisions, r.ID, r.Answer); err != nil && !errors.As(err, &o.Refusal) {
			return nil, "", err
		}
		wrote = wrote || o.Refusal == nil
		if now := answerOf(last.Decisions, r.ID); r.ID == AnythingElse && now != before {
			o.Words = words
		}
		if i := slices.IndexFunc(last.Decisions, func(d Decision) bool { return d.ID == r.ID }); i >= 0 && o.Refusal == nil {
			o.Title, o.Brief = last.Decisions[i].Title, Brief(n, last.Decisions[i])
			if by == BySession && r.Act == AskBack {
				o.Text = last.Decisions[i].Unread(i + 1)
			}
		}
		out = append(out, o)
	}
	if !wrote {
		return out, "", nil
	}
	page, _, open, err := renew(x, n, last, Answered(n, last.Decisions), closing)
	if err != nil {
		return nil, "", err
	}
	if open != nil {
		out = append(out, Outcome{Title: "Your notes", Text: "not each of them is closed: " + cause(open)})
	}
	return out, cmp.Or(page, learn.FolderOf(n)+"/manifest.md"), nil
}

// renew writes the document of the retro n and the files of its report that changed, with the chapter of the notes, and builds the
// page again. Then it closes the notes that have their answer there: only then a note goes. open says why one stays.
func renew(x sio.IO, n int, doc record, files map[string]string, closing []notes.Open) (page, how string, open, err error) {
	dir := learn.FolderOf(n)
	if err := writeRecord(x.Files, dir, doc); err != nil {
		return "", "", nil, err
	}
	if len(doc.Notes) > 0 {
		maps.Copy(files, Settled(doc.Notes))
	}
	if err := writeAll(x.Files, dir, files); err != nil {
		return "", "", nil, err
	}
	page, how = buildPage(x, dir)
	if len(closing) > 0 {
		var p sio.HubPort
		if p, open = learnPort(x); open == nil {
			open = notes.Taken(p, closing)
		}
	}
	return page, how, open, nil
}

// writeAll writes the files of a vault below dir.
func writeAll(f sio.Files, dir string, files map[string]string) error {
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if err := f.Write(dir+"/"+p, []byte(files[p]), learn.ModuleName); err != nil {
			return fmt.Errorf("%s/%s cannot be written: %w", dir, p, err)
		}
	}
	return nil
}

// AddFindings adds the judged findings in text, a YAML list, to the newest retro, and builds its page again (LN2.11,
// F22.d). It starts no retro and writes only in the folder of that one.
func AddFindings(x sio.IO, text string) (Retro, error) {
	n, last, err := newest(x.Files)
	if err != nil {
		return Retro{}, err
	}
	clean, err := cleaner(x)
	if err != nil {
		return Retro{}, err
	}
	dir := learn.FolderOf(n)
	manifest, err := x.Files.Read(dir + "/manifest.md")
	if err != nil {
		return Retro{}, fmt.Errorf("%s/manifest.md cannot be read: %w", dir, err)
	}
	cs, ds, added, err := Judge(last.Classes, last.Decisions, text, clean)
	if err != nil {
		return Retro{}, err
	}
	closing, err := settle(last.Notes, Became(text, clean))
	if err != nil {
		return Retro{}, err
	}
	last.Classes, last.Decisions = cs, ds
	issues := sio.HasFlow(x.Files)
	page, how, open, err := renew(x, n, last, Renewed(string(manifest), last.Facts, n, cs, ds, issues), closing)
	if err != nil {
		return Retro{}, err
	}
	out := Retro{Dir: dir, Page: page, Text: fmt.Sprintf("%s added to retro #%d. %s\n%s", learn.Count(added, "finding is", "findings are"), n, Count(cs, issues), how)}
	if len(last.Notes) > 0 {
		out.Text += "\n" + stay(last.Notes)
	}
	if open != nil {
		out.Text += "; not each of them is closed: " + cause(open)
	}
	return out, nil
}

// unfiled names each retro before the retro n that has findings with no issue.
func unfiled(f sio.Files, n int) (out []string) {
	all, err := learn.Retros[record](f)
	if err != nil {
		return nil
	}
	for k := range all {
		if left := Unfiled(k.Doc.Classes); k.Err == nil && k.N < n && left > 0 {
			out = append(out, fmt.Sprintf("Retro #%d: %s no issue.", k.N, learn.Count(left, "finding has", "findings have")))
		}
	}
	return out
}

func answerOf(ds []Decision, id string) *Answer {
	if i := slices.IndexFunc(ds, func(d Decision) bool { return d.ID == id }); i >= 0 {
		return ds[i].Answer
	}
	return nil
}

func writeRecord(f sio.Files, dir string, r record) error {
	b, err := yaml.Marshal(r)
	if err == nil {
		err = f.Write(dir+"/"+learn.RecordFile, b, learn.ModuleName)
	}
	if err != nil {
		return fmt.Errorf("%s/%s cannot be written: %w", dir, learn.RecordFile, err)
	}
	return nil
}

// Blessed gives what the session needs for each decision of the retros on this machine that is blessed and not built: no
// commit since the bless names it in its trailer.
func Blessed(x sio.IO) []string {
	all, err := learn.Retros[record](x.Files)
	if err != nil {
		return nil
	}
	type open struct{ name, brief string }
	var found []open
	for r := range all {
		for _, d := range r.Doc.Decisions {
			if b := Brief(r.N, d); r.Err == nil && b != "" { // the retro names a document that it cannot read as missing
				found = append(found, open{Name(r.N, d.ID), b})
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	log, _ := sio.WithTrailer(x.VCS, "HEAD", Trailer, 0) // with no answer, each one still stands
	need, _ := x.Files.Read("docs/need.md")              // a requirement of a project without se-flow can take one up
	var out []string
	for _, o := range found {
		if !bytes.Contains(need, []byte("("+o.name+")")) && !slices.ContainsFunc(log, func(c sio.Commit) bool {
			return slices.ContainsFunc(c.Trailers, func(t sio.Trailer) bool { return t.Key == Trailer && t.Value == o.name })
		}) {
			out = append(out, o.brief)
		}
	}
	return out
}

// cleaner gives the function that takes the private data out of a text: the home folder, and all that the private
// check finds. A text that is cut later goes through it before the cut, as no list knows half a token.
func cleaner(x sio.IO) (func(string) string, error) {
	list, err := learn.PrivateList(x)
	if err != nil {
		return nil, err
	}
	home := func(text string) string { return text }
	if len(x.Home) > 1 { // obs refuses a page that names it; a project folder of a harness names it with hyphens
		h := regexp.MustCompile(`(?:` + regexp.QuoteMeta(x.Home) + `|(/)` + regexp.QuoteMeta(harness.ProjectFolder(x.Home)) + `)\b`)
		home = func(text string) string { return h.ReplaceAllString(text, "$1~") }
	}
	return func(text string) string {
		out, _ := list.Scrub(home(text))
		return out
	}, nil
}

// The files that obs makes of the vault.
const (
	pageFile     = "report.html"
	documentFile = "document.json"
)

// buildPage makes the page of the vault in dir with obs-document and obs-html, where both are installed. It gives the
// page, or "", and the sentence that says where the report is or how to build its page.
func buildPage(x sio.IO, dir string) (page, how string) {
	vault := dir + "/manifest.md"
	steps := [][]string{{"obs-document", "--source", vault, "--document", dir + "/" + documentFile},
		{"obs-html", dir + "/" + documentFile, dir + "/" + pageFile, "--style", sio.ObsStyle(x.Env)}}
	byHand := "report: " + vault + "\nTo build its page with obs: " + strings.Join(steps[0], " ") + " && " + strings.Join(steps[1], " ")
	if x.Programs == nil {
		return "", byHand
	}
	if !x.Files.Folder(sio.ObsStyle(x.Env)) {
		byHand += "\nobs-html needs its style, and " + sio.ObsStyle(x.Env) + " is no folder: " + sio.GetObs
	}
	for _, s := range steps { // unbatched: two look-ups on this machine
		if !x.Programs.OnPath(s[0], x.Env) {
			return "", byHand + "\n" + s[0] + " is not installed here."
		}
	}
	for _, s := range steps { // unbatched: the second program reads what the first one wrote
		res, err := x.Programs.Sealed(s[0], s[1:], "")
		if err == nil && res.Exit != 0 {
			err = errors.New(cmp.Or(lastLine(res.Stderr), lastLine(res.Stdout), fmt.Sprintf("exit %d", res.Exit)))
		}
		if err != nil {
			return "", byHand + "\n" + s[0] + " failed: " + err.Error()
		}
	}
	return dir + "/" + pageFile, "report: " + dir + "/" + pageFile + "\nits notes: " + vault
}
