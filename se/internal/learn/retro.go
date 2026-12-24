package learn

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
	"se/internal/learn/live"
	"se/internal/learn/notes"
	"se/internal/learn/principles"
	"se/internal/learn/retro"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/resolve"
)

const (
	// retrosDir keeps the retros, each in a folder retro-<n>. It is local: a retro never goes into version control.
	retrosDir    = ".se/retros"
	retroFormat  = "retro/1"
	recordFile   = "retro.yaml" // the document of one retro: its record and the decisions with their answers
	overhaulEach = 3            // every third retro is an overhaul (F25)
	windowDays   = 30           // the days of history that a first retro reads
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
	Report retro.Report
	Dir    string // the folder of the vault
	Page   string // the page that obs built, or ""
	Text   string
}

// record is retro.yaml: what the next retro needs to know of this one.
type record struct {
	Format   string    `yaml:"format"`
	Retro    int       `yaml:"retro"`
	At       time.Time `yaml:"at"`
	Overhaul bool      `yaml:"overhaul"`

	Facts     string           `yaml:"facts,omitempty"`   // the bottom line without the count of the findings (LN2.11)
	Classes   []retro.Class    `yaml:"classes,omitempty"` // what we change
	Decisions []retro.Decision `yaml:"decisions,omitempty"`
	Notes     []retro.Noted    `yaml:"notes,omitempty"` // the notes that were open, each with what became of it
}

// lastRetros reads the store: the record of the newest retro, and how many retros ran since the last overhaul. It
// reads the records from the newest back to the last overhaul only. A record it cannot read is named in bad.
func lastRetros(f sio.Files) (last record, since int, bad []string, err error) {
	names, err := f.List(retrosDir)
	if errors.Is(err, sio.ErrNotFound) {
		return record{}, 0, nil, nil
	}
	if err != nil {
		return record{}, 0, nil, err
	}
	for _, n := range retroNumbers(names) {
		r, err := readRecord(f, n)
		if err != nil {
			bad = append(bad, fmt.Sprintf("%s/retro-%d/%s", retrosDir, n, recordFile))
			last.Retro = max(last.Retro, n) // its number is taken
			continue
		}
		if last.At.IsZero() {
			r.Retro = max(n, last.Retro)
			last = r
		}
		if r.Overhaul {
			break
		}
		since++
	}
	return last, since, bad, nil
}

// readRecord gives the document of the retro n.
func readRecord(f sio.Files, n int) (r record, err error) {
	b, err := f.Read(fmt.Sprintf("%s/retro-%d/%s", retrosDir, n, recordFile))
	if err == nil {
		err = yaml.Unmarshal(b, &r)
	}
	if err == nil && r.At.IsZero() {
		err = errors.New("it has no time")
	}
	return r, err
}

// newest gives the document of the newest retro that can be read.
func newest(f sio.Files) (int, record, error) {
	names, err := f.List(retrosDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return 0, record{}, fmt.Errorf("%s cannot be listed: %w", retrosDir, err)
	}
	for _, n := range retroNumbers(names) {
		if r, err := readRecord(f, n); err == nil {
			return n, r, nil
		}
	}
	return 0, record{}, msg.Refuse(errid.LearnRetroNone, "there is no retro on this machine", "a retro with decisions", "se retro")
}

var retroName = regexp.MustCompile(`^retro-([0-9]+)$`)

// retroNumbers gives the numbers of the retros in the names of the store, the newest first.
func retroNumbers(names []string) []int {
	var out []int
	for _, name := range names {
		if m := retroName.FindStringSubmatch(strings.TrimSuffix(path.Base(name), "/")); m != nil {
			n, _ := strconv.Atoi(m[1])
			out = append(out, n)
		}
	}
	slices.Sort(out)
	slices.Reverse(out)
	return slices.Compact(out)
}

// Pushes keeps the pushes to dev after the last retro, for who asks often whether a retro is due: Git is asked only
// after a new commit or a new retro.
type Pushes struct {
	head string
	last time.Time
	of   int // how many are enough: no more are read
	n    int
}

// RetroDue says whether a retro is due (F22, E9 b6): `every` pushes to dev or more came after the last retro. Git
// searches these pushes, and the newest ones tell.
func (p *Pushes) RetroDue(x sio.IO, every int) (bool, error) {
	if every <= 0 {
		return false, nil
	}
	last, _, _, err := lastRetros(x.Files)
	if err != nil {
		return false, err
	}
	c, err := x.VCS.Head("HEAD")
	if errors.Is(err, sio.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if c.ID != p.head || !last.At.Equal(p.last) || every != p.of {
		log, err := sio.WithTrailer(x.VCS, c.ID, "SE-Push-Dev", every)
		if err != nil {
			return false, err
		}
		*p = Pushes{c.ID, last.At, every, pushesAfter(log, last.At)}
	}
	return p.n >= every, nil
}

// pushesAfter counts the pushes to dev after the time: the commits with an `SE-Push-Dev:` trailer (C18).
func pushesAfter(log []sio.Commit, at time.Time) int {
	n := 0
	for _, c := range log {
		if c.Trailers.Get("SE-Push-Dev") != "" && c.Date.After(at) {
			n++
		}
	}
	return n
}

// overhaulWhy says why this retro is an overhaul, or "": it was asked for, it is the third since the last one (F25),
// or a suite-only test failed at a release (F15).
func overhaulWhy(ask Ask, since int, ops []retro.OpLine) string {
	switch {
	case ask.Overhaul:
		return "it was asked for"
	case since+1 >= overhaulEach:
		return fmt.Sprintf("every %d retros one is an overhaul", overhaulEach)
	case slices.ContainsFunc(ops, func(l retro.OpLine) bool {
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
	last, since, bad, err := lastRetros(x.Files)
	if err != nil {
		return Retro{}, fmt.Errorf("%s cannot be listed: %w", retrosDir, err)
	}
	r := retro.Report{Number: last.Retro + 1, Since: last.At, Notes: -1, NoIssues: !sio.HasFlow(x.Files)}
	r.NotChecked = append(r.NotChecked, retro.Missing{What: "the field reports", Why: "each one stands in the issue of its work, and SE does not read GitHub",
		Remedy: "read the last chapter of each issue that is done"})
	readNotes(x, &r, clean)
	for _, p := range bad {
		r.Missing = append(r.Missing, retro.Missing{What: "the record " + p, Why: "it cannot be read", Remedy: "remove the folder of that retro"})
	}
	chats := readLogs(x, &r, clean)
	from := last.At
	if from.IsZero() {
		from = now.AddDate(0, 0, -windowDays)
	}
	log, whole, remote, err := commitsSince(x.VCS, from)
	switch {
	case err != nil:
		r.NotChecked = append(r.NotChecked, retro.Missing{What: "the commits", Why: err.Error(), Remedy: "make a first commit"})
	case !whole.IsZero():
		r.Missing = append(r.Missing, retro.Missing{What: "commits before " + whole.UTC().Format(time.DateOnly),
			Why: "this is a shallow clone, so the retro counts the commits only from that day on", Remedy: "git fetch --unshallow " + cmp.Or(remote, "<remote>") + ", then se retro again"})
	}
	r.Commits = len(log)
	r.Redone = slices.DeleteFunc(retro.RedoneIn(changes(log)), func(d retro.Redone) bool {
		b, err := x.Files.Read(d.File)
		return err != nil || retro.Generated(b) // nobody settles a file that is gone, or that a program writes
	})
	if ids := elsewhere(log, chats); len(ids) > 0 {
		r.Missing = append(r.Missing, retro.Missing{What: "the logs of " + count(len(ids), "session", "sessions") + " that the commits name: " + strings.Join(ids, ", "),
			Why: "no log read here names them: they ran on other machines or in the cloud", Remedy: "run se retro there before the session ends"})
	}
	r.Repo = repository(x, log)
	readProject(x, ask, &r)
	if r.Scripts, err = committedScripts(x.VCS, log); err != nil {
		r.NotChecked = append(r.NotChecked, retro.Missing{What: "the ad hoc scripts", Why: err.Error(), Remedy: "make a first commit"})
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
func stay(ns []retro.Noted) string {
	var ids []string
	for _, n := range ns {
		if n.Became == "" {
			ids = append(ids, n.ID)
		}
	}
	if len(ids) == 0 {
		return "each note has its answer, and none is open"
	}
	return count(len(ids), "note stays", "notes stay") + " open until a finding says what became of it, with note: <id>: " + strings.Join(ids, ", ")
}

// packs is where Git keeps the versions of all files, packed. A linked worktree has none of its own.
const packs = ".git/objects/pack"

// repository gives what Git holds packed, and what the commits of the log added and is still there. It
// reads sizes alone and starts no program.
func repository(x sio.IO, log []sio.Commit) (out retro.Repo) {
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
func readLogs(x sio.IO, r *retro.Report, clean func(string) string) map[string][]string {
	lines, err := logLines(x)
	switch {
	case err != nil:
		r.Missing = append(r.Missing, retro.Missing{What: "the operation log " + opLogPath, Why: err.Error(), Remedy: "update SE, or move the log away"})
	case len(lines) == 0:
		r.Missing = append(r.Missing, retro.Missing{What: "the operation log " + opLogPath, Why: "there is none", Remedy: "SE writes it with its first command"})
	}
	r.OpLog = len(lines) > 0
	for i, l := range lines {
		lines[i] = clean(l)
	}
	r.Ops = retro.OpLines(lines, r.Since)

	chats, err := x.Harness.Transcripts(r.Since, Transcript(x))
	if err != nil {
		m := retro.Missing{What: "the session logs of this machine", Why: err.Error(), Remedy: "turn on the session log of the harness"}
		if !r.Since.IsZero() {
			m.What, m.Remedy = "a session log since the last retro", "work first, then run the next retro; if you did, turn on the session log of the harness"
		}
		r.Missing = append(r.Missing, m)
	}
	r.Chats = retro.ReadChats(chats, clean)
	for _, c := range r.Chats {
		if len(c.Bad) > 0 {
			r.Missing = append(r.Missing, retro.Missing{What: fmt.Sprintf("%d of %d lines of session %s", len(c.Bad), c.Entries, c.ID),
				Why: fmt.Sprintf("they are not JSON, line %d first", c.Bad[0]), Remedy: "nothing: the report works from the rest"})
		}
	}
	for _, id := range started(r.Ops) {
		if _, ok := chats[id]; !ok {
			r.Missing = append(r.Missing, retro.Missing{What: "the log of session " + id, Why: "the operation log names it, but its file is gone",
				Remedy: "run the retro before the harness removes old logs"})
		}
	}
	if x.Programs != nil && x.Programs.OnPath("copilot", x.Env) {
		why := "SE does not read the export of Copilot yet"
		if _, err := x.Harness.Export(x.Env); err != nil {
			why = err.Error()
		}
		r.NotChecked = append(r.NotChecked, retro.Missing{What: "the sessions of Copilot", Why: why, Remedy: "read them by hand"})
	}
	r.Steps, err = measures(x, r.Since)
	if err != nil || len(r.Steps) == 0 {
		why := "no step has a log"
		if err != nil {
			why = cause(err)
		}
		r.NotChecked = append(r.NotChecked, retro.Missing{What: "the time per step of the process", Why: why, Remedy: "the shares by kind of work stand in for it"})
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
func started(ops []retro.OpLine) []string {
	var out []string
	for _, l := range ops {
		for _, d := range l.Details {
			if p, ok := strings.CutPrefix(d, transcriptDetail); ok {
				if id := strings.TrimSuffix(path.Base(strings.ReplaceAll(p, "\\", "/")), ".jsonl"); id != "." && !slices.Contains(out, id) {
					out = append(out, id)
				}
			}
		}
	}
	return out
}

// namedSessions gives the distinct sessions that the commits name in a trailer whose key ends in -Session.
func namedSessions(log []sio.Commit) []string {
	var out []string
	for _, c := range log {
		for _, t := range c.Trailers {
			if strings.HasSuffix(t.Key, "-Session") && !slices.Contains(out, t.Value) {
				out = append(out, t.Value)
			}
		}
	}
	return out
}

// elsewhere gives the sessions that the commits name and no chat read here names: their logs are on another machine.
func elsewhere(log []sio.Commit, chats map[string][]string) []string {
	var out []string
	for _, s := range slices.Sorted(slices.Values(namedSessions(log))) {
		id := path.Base(s)
		if _, ok := chats[id]; ok || slices.Contains(out, id) {
			continue
		}
		if !slices.ContainsFunc(slices.Collect(maps.Values(chats)), func(ls []string) bool { return retro.Names(ls, id) }) {
			out = append(out, id)
		}
	}
	return out
}

// measures gives the step measures of the sessions since the time from the log, through the hub (LN2.1).
func measures(x sio.IO, since time.Time) ([]retro.StepMeasure, error) {
	p, err := learnPort(x)
	if err != nil {
		return nil, err
	}
	return retro.Sessions(p, since)
}

// readProject reads what else the retro reports: the RAID register, the tests a release missed, the
// rules switched off and the leftover branches.
func readProject(x sio.IO, ask Ask, r *retro.Report) {
	not := func(what, why, remedy string) {
		r.NotChecked = append(r.NotChecked, retro.Missing{What: what, Why: why, Remedy: remedy})
	}
	if entries, err := loadRaid(x.Files); err != nil {
		not("the risks that came true", err.Error(), "do what the reason says")
	} else if entries == nil {
		not("the risks that came true", "there is no entry in "+raidFolder+"/", "se raid add")
	} else {
		came, err := cameTrue(x, entries)
		r.CameTrue = came
		if err != nil {
			not("some risks of the RAID register", err.Error(), "fix the check of the entry")
		}
	}
	r.MissedTests = missed(x)
	r.SwitchedOff = switchedOff(x, ask.Rules)
	left, squashed, err := leftover(x.VCS)
	r.Leftover, r.Squashed = left, squashed
	if err != nil {
		not("the leftover branches", err.Error(), "git branch --merged lists them")
	}
	if r.Corrections, err = loose(x.Files); err != nil {
		not("the corrections in "+correctionsPath, err.Error(), "repair the file, then se retro again")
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
func readNotes(x sio.IO, r *retro.Report, clean func(string) string) {
	not := func(what string, err error, remedy string) {
		r.NotChecked = append(r.NotChecked, retro.Missing{What: what, Why: cause(err), Remedy: remedy})
	}
	p, err := learnPort(x)
	if err != nil {
		not("the open notes", err, "run se retro again; se status N counts them")
		return
	}
	open, unread, err := notes.Read(p)
	if err != nil {
		not("the open notes", err, "run se retro again; se status N counts them")
		return
	}
	r.Notes = len(open) + len(unread)
	for _, id := range slices.Sorted(maps.Keys(unread)) {
		not("the note "+id, cmp.Or(unread[id], errors.New("it has no text")), "repair or remove its file; it stays open")
	}
	for _, n := range open {
		r.Noted = append(r.Noted, retro.Noted{ID: n.ID, Session: n.Session, Text: clean(n.Text)})
	}
}

// settle writes into ns what became of each note, and gives those that close now. A note that the retro does not have is refused.
func settle(ns []retro.Noted, became map[string]string) (closing []notes.Open, err error) {
	for _, id := range slices.Sorted(maps.Keys(became)) {
		i := slices.IndexFunc(ns, func(n retro.Noted) bool { return n.ID == id })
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
	return x.Hub.Port(ModuleName)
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

func setting(x sio.IO, key string) (value any, scope string) {
	var v struct {
		Value any
		Scope string
	}
	_ = callInto(x, "E2.setting", `{"key": "`+key+`", "release": true}`, &v) // a value always comes
	return v.Value, v.Scope
}

// switchedOff names each rule switched off in the project (F22): "rule.chk-031.level (project)".
func switchedOff(x sio.IO, rules []string) []string {
	var out []string
	for _, id := range rules {
		k := api.LevelKey(id)
		if v, scope := setting(x, k); v == "off" && scope != "default" {
			out = append(out, k+" ("+scope+")")
		}
	}
	return out
}

// neverFired gives the rules on in the project that have no refusal in the op log and no open finding: what an
// overhaul proposes to switch off (F25, Q10).
func neverFired(x sio.IO, rules []string) []string {
	ls, _ := logLines(x)
	var open []struct{ Rule string }
	_ = callInto(x, "E6.open_findings", `{"rule": ""}`, &open)
	var out []string
	for _, id := range rules {
		fired := slices.ContainsFunc(open, func(f struct{ Rule string }) bool { return f.Rule == id }) ||
			slices.ContainsFunc(ls, func(l string) bool { return strings.Contains(l, "\trule="+id) })
		if v, _ := setting(x, api.LevelKey(id)); v != "off" && !fired {
			out = append(out, id)
		}
	}
	return out
}

// overBudget names each test with an open note of a budget (F10.a): what it counted, and the budget.
func overBudget(x sio.IO) []string {
	var open []struct{ Path, Cause string }
	_ = callInto(x, "E6.open_findings", `{"rule": "`+errid.TestBudget.String()+`"}`, &open)
	var out []string
	for _, f := range open {
		out = append(out, f.Path+": "+f.Cause)
	}
	return out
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

// count gives "1 tool proposal" or "3 tool proposals".
func count(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + more
}

// overhaul measures what an overhaul adds (F22.g): the live tests, the hotspots, the design principles and the rules that never
// fired, which are the ones that are due to end. It reads the committed files once, for both measures.
func overhaul(x sio.IO, ask Ask, why string, now time.Time, r *retro.Report) *retro.Overhaul {
	o := &retro.Overhaul{Why: why, Limits: limits(x), NeverFired: neverFired(x, ask.Rules), OverBudget: overBudget(x)}
	not := func(what, why, remedy string) {
		r.NotChecked = append(r.NotChecked, retro.Missing{What: what, Why: why, Remedy: remedy})
	}
	unused, early := idle(x, ask.Commands, now)
	r.Unused = unused
	if early > 0 {
		not("whether somebody uses "+count(early, "command", "commands"), fmt.Sprintf("the operation log names their runs, or the project has them, for less than %d days", idleDays), "the next overhaul after that time")
	}
	not("the speed of SE and of the agent", "a measurement of time costs tokens, and it is the benchmark's", "se bench")
	not("the full test suite", "an overhaul runs only the live tests", "se test --all")
	not("the guidance that nobody loads", "SE keeps only the newest step of a session", "read the guidance of the steps by hand")
	tests, err := Live(x, ask.Live)
	if err != nil {
		not("the record of the live tests", err.Error(), "check "+benchDir)
	}
	for _, t := range tests {
		if t.Result == live.NotRun {
			not("the live test "+t.Name, t.Cause, "se bench --live")
		}
	}
	r.Live = tests
	paths, err := x.VCS.Files("HEAD")
	if err != nil {
		not("the files, the copies and the principles", err.Error(), "make a first commit")
		return o
	}
	log, err := x.VCS.LogSince("HEAD", now.AddDate(0, 0, -o.Limits.Days))
	if err != nil {
		not("the churn of the files", err.Error(), "make a first commit")
	}
	t := retro.Tree{Files: map[string][]byte{}, Changes: changes(log)}
	for _, p := range paths {
		t.Files[p] = nil // its path is checked, too
		if readable(p) {
			if b, err := x.Files.Read(p); err == nil { // a file removed since the commit has no text
				t.Files[p] = b
			}
		}
	}
	if on, err := x.VCS.Shallow(); err == nil && on {
		not("the whole churn", fmt.Sprintf("this clone holds only the newest %s", count(len(log), "commit", "commits")), "git fetch --unshallow")
	}
	t.Packages, err = packages(x, t)
	if err != nil {
		not("the reach of the files", err.Error(), "repair the Go tool or the module; then no central file stays hidden")
	}
	o.Hotspots = retro.Hotspots(t, o.Limits)
	src := principleSource(t.Files)
	if len(principles.Names(src.Principles)) == 0 {
		src.Principles = principles.Own
	}
	for _, h := range o.Hotspots {
		if h.Kind != retro.Old {
			f := h.Finding
			if h.Kind == retro.Central {
				f = fmt.Sprintf("central: %.0f %% of the packages rebuild, %s changed it", h.Reach*100, count(h.Cards, "card", "cards"))
			}
			src.Locality = append(src.Locality, principles.Row{Place: h.File, Finding: f, Weight: h.Cards})
		}
	}
	tables, broken := principles.Check(src)
	o.Principles = tables
	for _, p := range broken {
		not("the principles in "+p, "the file does not parse", "fix the file")
	}
	return o
}

// limits gives the limits of the hotspots from the settings.
func limits(x sio.IO) retro.Limits {
	l := retro.DefaultLimits()
	for key, to := range map[string]*int{"reach_pct": &l.ReachPct, "cards": &l.Cards, "days": &l.Days, "copy_pct": &l.CopyPct} {
		v, _ := setting(x, "learn.overhaul_"+key)
		switch n := v.(type) {
		case int:
			*to = n
		case float64: // a call gives its answer through JSON
			*to = int(n)
		}
	}
	for key, to := range map[string]*[]string{"old_words": &l.OldWords, "ignore": &l.Ignore} {
		if v, _ := setting(x, "learn.overhaul_"+key); v != nil {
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

// readable says whether the overhaul reads the text of the file: code, contracts, settings and PRINCIPLES.md.
func readable(p string) bool {
	return p == principlesFile || path.Base(p) == "go.mod" || slices.Contains([]string{".go", ".cue", ".yaml", ".yml", ".py", ".js", ".ts", ".sh", ".css", ".ps1", ".cmd"}, path.Ext(p))
}

const principlesFile = "PRINCIPLES.md"

// changes gives the commits as the hotspots read them.
func changes(log []sio.Commit) []retro.Change {
	var out []retro.Change
	for _, c := range log {
		subject, _, _ := strings.Cut(c.Message, "\n")
		out = append(out, retro.Change{ID: c.ID, Subject: subject, Files: c.Files, Texts: c.Texts, Cut: c.Cut})
	}
	return out
}

// packages lists the Go packages of the modules that the commits of the window touched: no other module can hold a
// central file. A module that the Go tool cannot list is an error; the others stay.
func packages(x sio.IO, t retro.Tree) ([]retro.Package, error) {
	if !slices.ContainsFunc(slices.Collect(maps.Keys(t.Files)), func(p string) bool { return path.Base(p) == "go.mod" }) {
		return nil, nil // no Go here: nothing is missing
	}
	touched := map[string]bool{}
	for _, c := range t.Changes {
		if len(c.Files) >= retro.Bulk {
			continue
		}
		for _, f := range c.Files {
			for d := path.Dir(f); ; d = path.Dir(d) {
				if _, ok := t.Files[path.Join(d, "go.mod")]; ok {
					touched[d] = true
					break
				}
				if d == "." || d == "/" {
					break
				}
			}
		}
	}
	if len(touched) == 0 {
		return nil, errors.New("no commit of the time window touched a Go module")
	}
	var dirs []string
	for d := range touched {
		dirs = append(dirs, d)
	}
	slices.Sort(dirs)
	var out []retro.Package
	var errs error
	for _, d := range dirs { // unbatched: the Go tool lists one module per call
		res, err := x.Programs.Run("go", []string{"-C", d, "list", "-deps",
			"-json=ImportPath,Dir,Standard,ForTest,Deps,GoFiles,CgoFiles,EmbedFiles", "./..."}, "")
		if err == nil && res.Exit != 0 {
			err = fmt.Errorf("go list in %s: %s", d, firstLine(res.Stderr))
		}
		if err != nil {
			errs = errors.Join(errs, err)
			continue
		}
		ps, err := listed(d, res.Stdout, x.Files.Rel)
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

// listed reads the output of go list in the folder of a module: the packages of the repository, with the paths that rel gives.
func listed(module, out string, rel func(string) (string, error)) ([]retro.Package, error) {
	var ps []retro.Package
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
		k := retro.Package{Path: p.ImportPath, Module: module, Deps: p.Deps}
		for _, f := range slices.Concat(p.GoFiles, p.CgoFiles, p.EmbedFiles) {
			k.Files = append(k.Files, path.Join(dir, f))
		}
		ps = append(ps, k)
	}
	return ps, nil
}

var moduleLine = regexp.MustCompile(`(?m)^module\s+(\S+)`)

// principleSource picks what the principles are checked on: the Go modules that hold a door, without tests, test
// support and mains. With no door anywhere, every Go module.
func principleSource(files map[string][]byte) principles.Source {
	s := principles.Source{Principles: string(files[principlesFile]), Modules: map[string]string{}}
	mods, manifests := map[string]bool{}, resolve.NewChecker()
	for p, b := range files {
		if path.Base(p) == "module.yaml" {
			if m, err := manifests.Parse(p, b); err == nil && m.Door != nil {
				s.Doors = append(s.Doors, path.Dir(p))
			}
		}
	}
	slices.Sort(s.Doors)
	for p := range files {
		if path.Base(p) != "go.mod" {
			continue
		}
		d := path.Dir(p)
		if len(s.Doors) == 0 || slices.ContainsFunc(s.Doors, func(door string) bool { return d == "." || strings.HasPrefix(door, d+"/") }) {
			mods[d] = true
		}
	}
	for d := range mods {
		if m := moduleLine.FindSubmatch(files[path.Join(d, "go.mod")]); m != nil {
			s.Modules[d] = string(m[1])
		}
	}
	for p, b := range files {
		if path.Ext(p) != ".go" || strings.HasSuffix(p, "_test.go") || len(b) == 0 || aside(p) || mainPackage.Match(b) ||
			!slices.ContainsFunc(modulesAbove(p), func(d string) bool { return mods[d] }) {
			continue
		}
		s.Files = append(s.Files, principles.File{Path: p, Text: b})
	}
	slices.SortFunc(s.Files, func(a, b principles.File) int { return cmp.Compare(a.Path, b.Path) })
	return s
}

var mainPackage = regexp.MustCompile(`(?m)^package main\r?$`)

// aside says whether p is test data or test support, which meets the world on purpose.
func aside(p string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(p), "/"), func(d string) bool {
		return d == "testdata" || d == "vendor" || d == "tests" || d == "testkit"
	})
}

// modulesAbove gives the folders above the file p, the nearest first.
func modulesAbove(p string) []string {
	var out []string
	for d := path.Dir(p); ; d = path.Dir(d) {
		out = append(out, d)
		if d == "." || d == "/" {
			return out
		}
	}
}

// store scrubs the vault with the private check, writes it, lets obs build its page, and writes the record last:
// a retro that did not finish is no retro.
func store(x sio.IO, r retro.Report, now time.Time, clean func(string) string) (Retro, error) {
	out := Retro{Report: r, Dir: fmt.Sprintf("%s/retro-%d", retrosDir, r.Number)}
	files := retro.Vault(r)
	// the folder ignores itself: a report holds the person's notes, and a project may lack the line of its .gitignore
	if err := x.Files.Write(retrosDir+"/.gitignore", []byte("*\n"), owner); err != nil {
		return Retro{}, fmt.Errorf("%s/.gitignore cannot be written: %w", retrosDir, err)
	}
	for p := range files {
		files[p] = clean(files[p])
	}
	if err := writeAll(x.Files, out.Dir, files); err != nil {
		return Retro{}, err
	}
	page, how := buildPage(x, out.Dir)
	out.Page = page
	doc := record{Format: retroFormat, Retro: r.Number, At: now, Overhaul: r.Overhaul != nil, Facts: clean(retro.Facts(r))}
	for _, c := range retro.Classes(r) {
		doc.Classes = append(doc.Classes, c.Each(clean))
	}
	for _, d := range retro.Decisions(r) {
		doc.Decisions = append(doc.Decisions, d.Each(clean))
	}
	doc.Notes = r.Noted
	if err := writeRecord(x.Files, out.Dir, doc); err != nil {
		return Retro{}, err
	}
	next := Blessed(x)
	if !r.NoIssues {
		next = append(next, unfiled(x.Files, r.Number)...)
	}
	out.Text = clean(strings.Join(append([]string{fmt.Sprintf("%s #%d: %s\n%s", r.Kind(), r.Number, retro.BottomLine(r), how)}, next...), "\n"))
	return out, nil
}

// Outcome is what became of one answer: Text for the person with the title of the decision and what its issue must say,
// or the refusal.
type Outcome struct {
	ID, Title, Text, Brief string
	Words                  string // what the person wrote beside the decisions, the first time that SE reads it
	Refusal                *msg.Refusal
}

// Noted gives the notes of the newest retro, each with what became of it.
func Noted(f sio.Files) []retro.Noted {
	_, r, _ := newest(f) // Decisions says what is broken
	return r.Notes
}

// Decisions gives what the person decides in the newest retro, with the answers so far, and the number of the retro.
func Decisions(f sio.Files) (int, []retro.Decision, error) {
	n, r, err := newest(f)
	return n, r.Decisions, err
}

// Decide writes what the person said on the issue into the document of the newest retro (LN2.4, PG12, F22.e): body is the
// text of the issue, and said are the comments of the person there. by is retro.ByPerson; it is retro.BySession for words that a
// session brings from its chat, which need no body. Each answer stands in the document with its source. With no
// answer of the person nothing is written: nobody answers for them. The chapters of the decisions and the page follow
// the document. page is the report to show again.
func Decide(x sio.IO, by, body string, said []retro.Said) (out []Outcome, page string, err error) {
	n, last, err := newest(x.Files)
	if err != nil {
		return nil, "", err
	}
	clean, err := cleaner(x)
	if err != nil {
		return nil, "", err
	}
	var closing []notes.Open
	if by == retro.BySession { // the words are of one chat: those on a note answer the note, and the rest the decisions
		body = retro.Asks(n, last.Decisions)
		words := ""
		for _, s := range said {
			words += clean(s.Body) + "\n"
		}
		became, rest := retro.OnNotes(last.Notes, words)
		if closing, err = settle(last.Notes, became); err != nil {
			return nil, "", err
		}
		for _, c := range closing {
			i := slices.IndexFunc(last.Notes, func(o retro.Noted) bool { return o.ID == c.ID })
			out = append(out, Outcome{ID: c.ID, Title: "Note " + strconv.Itoa(i+1), Text: "Closed: " + last.Notes[i].Became})
		}
		if !slices.ContainsFunc(last.Notes, func(o retro.Noted) bool { return o.Became == "" }) {
			rest = retro.Numbered(last.Decisions, rest)
		}
		said = []retro.Said{{Body: rest, At: said[0].At}}
	}
	replies := retro.Answers(n, last.Decisions, body, said)
	if by == retro.BySession && len(last.Decisions) == 1 { // nothing to decide: what the person says answers the last question, all of it
		for _, s := range said {
			if text := strings.TrimSpace(s.Body); text != "" {
				d := last.Decisions[0]
				replies = []retro.Reply{{ID: d.ID, Answer: retro.Answer{Text: text, At: s.At, Version: d.Version(n)}}}
			}
		}
	}
	if len(replies) == 0 && by == retro.BySession && len(closing) == 0 {
		return nil, "", msg.Refuse(errid.LearnRetroUnanswered, "there are no words of the person", "the words of the person, a line for each decision, such as 1 yes", "ask the person in the chat, and give their words")
	}
	if len(replies) == 0 && by != retro.BySession {
		return nil, "", msg.Refuse(errid.LearnRetroUnanswered, fmt.Sprintf("the issue has no answer of the person to a decision of retro #%d", n),
			"a key that the person pressed on the issue, or a comment that they wrote there", "the person answers on the issue in the cockpit; nobody answers for them")
	}
	wrote := len(closing) > 0
	for _, r := range replies {
		r.By, r.Text = by, clean(r.Text)
		o, before, words := Outcome{ID: r.ID}, answerOf(last.Decisions, r.ID), r.Text
		if by == retro.BySession && r.ID == retro.AnythingElse && before != nil && before.By == by { // a chat says one thing after the other: the first words stay
			if slices.Contains(strings.Split(before.Text, "\n"), words) || before.Text == words {
				r.Text = before.Text
			} else {
				r.Text = before.Text + "\n" + words
			}
		}
		if o.Text, err = retro.Decide(n, last.Decisions, r.ID, r.Answer); err != nil && !errors.As(err, &o.Refusal) {
			return nil, "", err
		}
		wrote = wrote || o.Refusal == nil
		if now := answerOf(last.Decisions, r.ID); r.ID == retro.AnythingElse && now != before {
			o.Words = words
		}
		if i := slices.IndexFunc(last.Decisions, func(d retro.Decision) bool { return d.ID == r.ID }); i >= 0 && o.Refusal == nil {
			o.Title, o.Brief = last.Decisions[i].Title, retro.Brief(n, last.Decisions[i])
			if by == retro.BySession && r.Act == retro.AskBack {
				o.Text = last.Decisions[i].Unread(i + 1)
			}
		}
		out = append(out, o)
	}
	dir := fmt.Sprintf("%s/retro-%d", retrosDir, n)
	if !wrote {
		return out, page, nil
	}
	if err := writeRecord(x.Files, dir, last); err != nil {
		return nil, "", err
	}
	files := retro.Answered(n, last.Decisions)
	if len(closing) > 0 {
		maps.Copy(files, retro.Settled(last.Notes))
	}
	if err := writeAll(x.Files, dir, files); err != nil {
		return nil, "", err
	}
	page, _ = buildPage(x, dir)
	if err := closeNotes(x, closing); err != nil {
		out = append(out, Outcome{Title: "Your notes", Text: "not each of them is closed: " + cause(err)})
	}
	return out, cmp.Or(page, dir+"/manifest.md"), nil
}

// closeNotes closes the notes whose answer stands in the report: only then a note goes.
func closeNotes(x sio.IO, closing []notes.Open) error {
	if len(closing) == 0 {
		return nil
	}
	p, err := learnPort(x)
	if err != nil {
		return err
	}
	return notes.Taken(p, closing)
}

// writeAll writes the files of a vault below dir.
func writeAll(f sio.Files, dir string, files map[string]string) error {
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if err := f.Write(dir+"/"+p, []byte(files[p]), owner); err != nil {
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
	dir := fmt.Sprintf("%s/retro-%d", retrosDir, n)
	manifest, err := x.Files.Read(dir + "/manifest.md")
	if err != nil {
		return Retro{}, fmt.Errorf("%s/manifest.md cannot be read: %w", dir, err)
	}
	cs, ds, added, err := retro.Judge(last.Classes, last.Decisions, text, clean)
	if err != nil {
		return Retro{}, err
	}
	closing, err := settle(last.Notes, retro.Became(text, clean))
	if err != nil {
		return Retro{}, err
	}
	last.Classes, last.Decisions = cs, ds
	if err := writeRecord(x.Files, dir, last); err != nil {
		return Retro{}, err
	}
	issues := sio.HasFlow(x.Files)
	files := retro.Renewed(string(manifest), last.Facts, n, cs, ds, issues)
	if len(last.Notes) > 0 {
		maps.Copy(files, retro.Settled(last.Notes))
	}
	if err := writeAll(x.Files, dir, files); err != nil {
		return Retro{}, err
	}
	page, how := buildPage(x, dir)
	out := Retro{Dir: dir, Page: page, Text: fmt.Sprintf("%s added to retro #%d. %s\n%s", count(added, "finding is", "findings are"), n, retro.Count(cs, issues), how)}
	if len(last.Notes) > 0 {
		out.Text += "\n" + stay(last.Notes)
	}
	if err := closeNotes(x, closing); err != nil {
		out.Text += "; not each of them is closed: " + cause(err)
	}
	return out, nil
}

// unfiled names each retro before the retro n that has findings with no issue.
func unfiled(f sio.Files, n int) (out []string) {
	names, _ := f.List(retrosDir)
	for _, k := range retroNumbers(names) { // unbatched: a small file of this machine for each retro
		if r, err := readRecord(f, k); err == nil && k < n {
			if left := retro.Unfiled(r.Classes); left > 0 {
				out = append(out, fmt.Sprintf("Retro #%d: %s no issue.", k, count(left, "finding has", "findings have")))
			}
		}
	}
	return out
}

func answerOf(ds []retro.Decision, id string) *retro.Answer {
	if i := slices.IndexFunc(ds, func(d retro.Decision) bool { return d.ID == id }); i >= 0 {
		return ds[i].Answer
	}
	return nil
}

func writeRecord(f sio.Files, dir string, r record) error {
	b, err := yaml.Marshal(r)
	if err == nil {
		err = f.Write(dir+"/"+recordFile, b, owner)
	}
	if err != nil {
		return fmt.Errorf("%s/%s cannot be written: %w", dir, recordFile, err)
	}
	return nil
}

// Blessed gives what the session needs for each decision of the retros on this machine that is blessed and not built: no
// commit since the bless names it in its trailer.
func Blessed(x sio.IO) []string {
	names, err := x.Files.List(retrosDir)
	if err != nil {
		return nil
	}
	type open struct{ name, brief string }
	var found []open
	for _, n := range retroNumbers(names) { // unbatched: a small file of this machine for each retro
		r, err := readRecord(x.Files, n)
		if err != nil {
			continue // the retro names it as missing
		}
		for _, d := range r.Decisions {
			if b := retro.Brief(n, d); b != "" {
				found = append(found, open{retro.Name(n, d.ID), b})
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	log, _ := sio.WithTrailer(x.VCS, "HEAD", retro.Trailer, 0) // with no answer, each one still stands
	need, _ := x.Files.Read("docs/need.md")                    // a requirement of a project without se-flow can take one up
	var out []string
	for _, o := range found {
		if !bytes.Contains(need, []byte("("+o.name+")")) && !slices.ContainsFunc(log, func(c sio.Commit) bool {
			return slices.ContainsFunc(c.Trailers, func(t sio.Trailer) bool { return t.Key == retro.Trailer && t.Value == o.name })
		}) {
			out = append(out, o.brief)
		}
	}
	return out
}

// PrivateList gives the list of the private check: the public list, with the person's own at the path of the setting.
func PrivateList(x sio.IO) (*private.List, error) {
	at, _ := setting(x, private.KeyList)
	where, _ := at.(string)
	return private.LoadFrom(x, private.Config{List: where})
}

// cleaner gives the function that takes the private data out of a text: the home folder, and all that the private
// check finds. A text that is cut later goes through it before the cut, as no list knows half a token.
func cleaner(x sio.IO) (func(string) string, error) {
	list, err := PrivateList(x)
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
