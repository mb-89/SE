package learn

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/learn/notes"
	"se/internal/learn/retro"
)

const (
	retrosDir    = "docs/retros"
	retroFormat  = "retro/1"
	overhaulEach = 3 // every third retro is an overhaul (F25)
)

// pushes gives the last push-to-dev number, from the `SE-Push-Dev:` trailers of HEAD's history (C18).
func pushes(x sio.IO) (int, error) {
	log, err := x.VCS.Log("HEAD")
	n := 0
	for _, c := range log {
		if v, err := strconv.Atoi(c.Trailers.Get("SE-Push-Dev")); err == nil && v > n {
			n = v
		}
	}
	return n, err
}

// RetroDue says whether a retro is due (F22, E9 b6): every `every` pushes to dev make one retro, and there are
// fewer retro reports in docs/retros/ than that.
func RetroDue(x sio.IO, every int) (bool, error) {
	n, err := pushes(x)
	if err != nil || every <= 0 {
		return false, err
	}
	done, err := retros(x.Files)
	return n/every > done, err
}

// retros counts the retro reports in docs/retros/.
func retros(f sio.Files) (int, error) {
	names, err := f.List(retrosDir)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return 0, err
	}
	n := 0
	for _, name := range names {
		if strings.HasSuffix(name, ".md") {
			n++
		}
	}
	return n, nil
}

// Retro is `se retro` (C31) for the harnesses found on this machine; every is learn.retro_every and rules are the
// ids of the rules the person may switch off. The retro's number is the pushes to dev over every, or one more than
// the reports there are; every third is an overhaul (F25), and so is the first after a failed suite-only test
// (F15). It reads the transcripts of every chat of the project since the last retro (C39 transcripts, CR-6 E9);
// with none, the harness module's answer is a warning. A transcript line that is not JSON is named in a warning.
// Either way the retro works from the rest (UC9 f1). The miner finds the repeated
// sequences and the tool proposals (F23); the person answers each proposal on t (C31 use 1). The report names the
// time per step (C11), the chats and their harness versions (C25 use 4), the sequences, the accepted proposals, the
// leftover branches it removes, the RAID entries whose check came true, the rules switched off in the project, the tests a release missed, the refusals of the op log since the last retro
// with a sample of them (F22), at an overhaul the rules that never fired and the agent bench (C31 use 4), and ends
// with "Anything else?". It is written to docs/retros/retro-<n>.md (retro/1), not committed. Not built, and said in
// a warning: the cleanup of worktrees, debts, rules switched off in a chat. With
// Copilot as the harness, the transcripts are its OpenTelemetry file export: with none, the harness module's
// refusal names the setting (C39 error 2); reading the export is not built. With Copilot next to another harness,
// a warning says why Copilot's chats are left out.
func Retro(x sio.IO, harnesses []string, every int, rules []string, t cli.Term) cli.Answer {
	_, noExport := x.Harness.Export(x.Env)
	if slices.Equal(harnesses, []string{"copilot"}) {
		if noExport != nil {
			return cli.Refuse(noExport.Error(), "turn on the harness's session log, then se retro")
		}
		return cli.Stub()
	}
	since := lastRetro(x)
	chats, noLog := x.Harness.Transcripts(since, Transcript(x)) // none: named in a warning, the retro goes on (UC9 f1)
	done, err := retros(x.Files)
	if err != nil {
		return cli.Fail("cannot list "+retrosDir+" ("+err.Error()+")", "check the folder, then se retro again")
	}
	n := done + 1
	if p, _ := pushes(x); every > 0 && p/every > n {
		n = p / every
	}
	refused, err := refusals(x, since)
	if err != nil {
		return cli.Fail("cannot read "+opLogPath+" ("+err.Error()+")", "check the op log, then se retro again")
	}
	entries := 0
	var versions []string // the harness versions of the chats (C25 use 4, CR-8 H4: a session start may not know it)
	var verbs [][]string
	seen := map[string]string{} // verb -> the call first seen for it
	var warn []cli.Note
	if noLog != nil {
		warn = append(warn, cli.Note{Cause: noLog.Error(), Remedy: "turn on the harness's session log, then se retro"})
	}
	for _, chat := range slices.Sorted(maps.Keys(chats)) {
		entries += len(chats[chat])
		versions = append(versions, cmp.Or(x.Harness.Version(chat, ""), "unknown"))
		cs, bad := calls(chats[chat])
		var vs []string
		for _, c := range cs {
			v := verb(c.tool, c.input)
			if seen[v] == "" {
				seen[v] = shown(c, v)
			}
			vs = append(vs, v)
		}
		verbs = append(verbs, vs)
		if len(bad) > 0 {
			warn = append(warn, cli.Note{Cause: fmt.Sprintf("the transcript of chat %s cannot be read: %d of %d lines are not JSON (line %d first); the retro works from the rest",
				chat, len(bad), len(chats[chat]), bad[0]), Remedy: "check the harness's session log of chat " + chat})
		}
	}
	from := "the start"
	if !since.IsZero() {
		from = "the last retro (" + since.UTC().Format(time.RFC3339) + ")"
	}
	seqs := mine(verbs)
	var proposals []Sequence
	for _, s := range seqs {
		if s.Count >= proposeAt {
			proposals = append(proposals, s)
		}
	}
	overhaul := n%overhaulEach == 0 || suiteOnlyFailed(x, since)
	var unused []string
	if overhaul {
		unused = neverFired(x, rules)
	}
	head := fmt.Sprintf("retro %d: %s; %s, %s, %s", n, retro.MostTime(measures(x, since)), count(len(seqs), "repeated sequence", "repeated sequences"),
		count(len(proposals), "tool proposal", "tool proposals"), count(len(unused), "rule to switch off", "rules to switch off"))
	var lines []string
	var accepted []string
	if t.In != nil {
		t.In = bufio.NewReader(t.In) // one reader for all answers
	}
	if t.Out == nil {
		t.Out = io.Discard
	}
	if len(proposals) == 0 {
		lines = append(lines, head)
	} else {
		fmt.Fprintln(t.Out, head+"; accept each?")
		for _, p := range proposals {
			if t.Confirm("proposal: " + p.Show(seen) + ". Accept?") {
				accepted = append(accepted, p.Show(seen))
			}
		}
		fmt.Fprintln(t.Out)
	}
	lines = append(lines, fmt.Sprintf("read %d chats, %d transcript entries since %s; harness versions: %s", len(chats),
		entries, from, strings.Join(slices.Compact(slices.Sorted(slices.Values(versions))), ", ")))
	for _, s := range seqs {
		lines = append(lines, "  "+s.Show(seen))
	}
	for _, p := range accepted {
		lines = append(lines, "accepted: proposal: "+p+"; build it as a tool of the project (registry/<name>.yaml with replaces)")
	}
	var a cli.Answer
	if overhaul {
		what := "nothing: every rule fired"
		if len(unused) > 0 {
			what = strings.Join(unused, ", ") + " (no refusal and no open finding so far)"
		}
		lines = append(lines, "overhaul: switch off "+what)
		line, err := benchAgent(x)
		if err != nil {
			a = a.Warn("the reference task was not timed ("+err.Error()+")", "repair the harness, then se bench --agent")
		} else {
			lines = append(lines, line)
		}
	}
	removed, err := cleanup(x, t)
	if err != nil {
		a = a.Warn("cannot remove the leftover branches ("+err.Error()+")", "remove them with git branch -d")
	}
	lines = append(lines, removed...)
	came, err := cameTrue(x)
	if err != nil {
		a = a.Warn("cannot run every RAID check ("+err.Error()+")", "fix the check in "+raidPath+", then se retro again")
	}
	lines = append(lines, came...)
	lines = append(lines, switchedOff(x, rules)...)
	lines = append(lines, missed(x)...)
	lines = append(lines, refusalLines(refused, from)...)
	lines = append(lines, "Anything else?")
	report := retrosDir + "/retro-" + strconv.Itoa(n) + ".md"
	text := "---\nformat: " + retroFormat + "\n---\n\n# Retro " + strconv.Itoa(n) + "\n\n" + strings.Join(lines, "\n") + "\n"
	if err := x.Files.Write(report, []byte(text), owner); err != nil {
		return cli.Fail("cannot write "+report+" ("+err.Error()+")", "check "+retrosDir+", then se retro again")
	}
	lines = append(lines, "report: "+report)
	lines = append(lines, openNotes(x, t.In != nil)...) // never in the report: the report is committed, a note is private
	a.Result = strings.Join(lines, "\n")
	for _, w := range warn {
		a = a.Warn(w.Cause, w.Remedy)
	}
	if slices.Contains(harnesses, "copilot") { // C31: every chat of the project; say which are left out
		why, remedy := "SE does not read Copilot's OpenTelemetry export yet", "review Copilot's chats by hand"
		if noExport != nil {
			why, remedy = noExport.Error(), "turn on Copilot's session log, then se retro"
		}
		a = a.Warn("Copilot chats left out ("+why+")", remedy)
	}
	return a.Warn("the retro does not do these parts yet: cleanup of worktrees, debts, rules switched off in a chat",
		"do the parts you need by hand")
}

// suiteOnlyFailed says whether a release stopped on a failed suite-only test since the time: the op log of
// se release names it in the detail suite-only=<ids> (C32 use 5); the next retro is an overhaul (F15).
func suiteOnlyFailed(x sio.IO, since time.Time) bool {
	ls, _ := logLines(x)
	return slices.ContainsFunc(ls, func(l string) bool {
		f := strings.Split(l, "\t")
		at, err := time.Parse(time.RFC3339, f[0])
		return err == nil && !at.Before(since) && slices.ContainsFunc(f[min(4, len(f)):], func(d string) bool {
			return strings.HasPrefix(d, "suite-only=")
		})
	})
}

// measures gives the step measures of the sessions since the time from the log, through the hub (LN2.1). No hub, or
// a hub that cannot answer, gives none: the line then says that no step was measured.
func measures(x sio.IO, since time.Time) []retro.StepMeasure {
	if x.Hub == nil {
		return nil
	}
	p, err := x.Hub.Port(ModuleName)
	if err != nil {
		return nil
	}
	ms, err := retro.Sessions(p, since)
	if err != nil {
		return nil
	}
	return ms
}

// openNotes gives a line per open note, with its text only when a person reads: the text of a note is private.
func openNotes(x sio.IO, person bool) []string {
	if x.Hub == nil {
		return nil
	}
	p, err := x.Hub.Port(ModuleName)
	if err != nil {
		return nil
	}
	ns, err := notes.Held(p)
	if err != nil || len(ns) == 0 {
		return nil
	}
	if !person {
		return []string{fmt.Sprintf("open notes: %d; a person reads them with se retro in a terminal", len(ns))}
	}
	out := []string{fmt.Sprintf("open notes: %d", len(ns))}
	for _, n := range ns {
		out = append(out, "  "+n.ID+" ("+n.Session+"): "+strings.Join(strings.Fields(n.Text), " "))
	}
	return out
}

// cleanup removes each leftover branch: one whose every commit the default branch holds (its work was pushed to
// dev), never the default branch or the branch checked out (F22, C31). For each other branch it says the commits
// not on the default branch and the date of the last one, and asks (CR-13 #833): yes deletes it, no or no answer
// (an agent's call) keeps it. It gives "removed: branch <name>" and "kept: branch <name> (...)" lines.
func cleanup(x sio.IO, t cli.Term) ([]string, error) {
	def, _, err := x.VCS.DefaultBranch()
	if err != nil {
		return nil, err
	}
	cur, _ := x.VCS.Branch()
	bs, err := x.VCS.Branches()
	var out []string
	for _, b := range bs {
		if b == def || b == cur {
			continue
		}
		left, e := x.VCS.Unpushed(def, b)
		if e != nil {
			err = errors.Join(err, e)
			continue
		}
		if len(left) == 0 {
			if e = x.VCS.BranchDelete(b); e == nil {
				out = append(out, "removed: branch "+b)
			}
			err = errors.Join(err, e)
			continue
		}
		ahead := count(len(left), "commit", "commits") + " not on " + def
		last := "unknown"
		if l, e := x.VCS.Log(b); e == nil && len(l) > 0 {
			last = l[0].Date.UTC().Format(time.DateOnly)
		}
		fmt.Fprintf(t.Out, "branch %s: %s, last commit %s\n", b, ahead, last)
		if !t.Confirm("Delete branch " + b + "?") {
			out = append(out, "kept: branch "+b+" ("+ahead+")")
			continue
		}
		if e = x.VCS.BranchDelete(b); e == nil {
			out = append(out, "removed: branch "+b+" ("+ahead+")")
		}
		err = errors.Join(err, e)
	}
	return out, err
}

func setting(x sio.IO, key string) (value any, scope string) {
	var v struct {
		Value any
		Scope string
	}
	_ = callInto(x, "E2.setting", `{"key": "`+key+`", "release": true}`, &v) // a value always comes
	return v.Value, v.Scope
}

// switchedOff names each rule switched off in the project (F22): "rules switched off: rule.doc-003.on (project)".
func switchedOff(x sio.IO, rules []string) []string {
	var out []string
	for _, id := range rules {
		k := "rule." + id + ".on"
		if v, scope := setting(x, k); v == false && scope != "default" {
			out = append(out, "rules switched off: "+k+" ("+scope+")")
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
		k := "rule." + id + ".on"
		fired := slices.ContainsFunc(open, func(f struct{ Rule string }) bool { return f.Rule == id }) ||
			slices.ContainsFunc(ls, func(l string) bool { return strings.Contains(l, "\trule="+id) })
		if v, _ := setting(x, k); v != false && !fired {
			out = append(out, k)
		}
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
			out = append(out, "missed by the impact check: "+t+" (release "+r.Version+")")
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

// sampleSize is the most refusals the retro shows for the person to check for false ones (F22).
const sampleSize = 3

// refusalLines count the refusals and show a sample of them, spread over the time since from: each false one
// becomes a test (C31).
func refusalLines(refused [][]string, from string) []string {
	lines := []string{fmt.Sprintf("refusals since %s: %d", from, len(refused))}
	if len(refused) == 0 {
		return lines
	}
	lines[0] += "; a sample to check for false ones (each false refusal becomes a test):"
	k := min(sampleSize, len(refused))
	for i := range k {
		f := refused[i*(len(refused)-1)/max(1, k-1)]
		lines = append(lines, "  "+strings.Join(f, " "))
	}
	return lines
}

// refusals gives the op-log lines with the result "refused" since the time (C06): time, source, operation and
// details of each.
func refusals(x sio.IO, since time.Time) ([][]string, error) {
	ls, err := logLines(x)
	var out [][]string
	for _, l := range ls {
		f := strings.Split(l, "\t")
		if len(f) < 4 || f[3] != "refused" {
			continue
		}
		if at, err := time.Parse(time.RFC3339, f[0]); err == nil && at.Before(since) {
			continue
		}
		out = append(out, append(f[:3:3], f[4:]...))
	}
	return out, err
}

// lastRetro is the time of the last retro: the date of the newest commit that changed a report in docs/retros/;
// the zero time when there is none.
func lastRetro(x sio.IO) time.Time {
	log, _ := x.VCS.Log("HEAD") // a repository with no commit has no retro
	for _, c := range log {
		if slices.ContainsFunc(c.Files, func(f string) bool { return strings.HasPrefix(f, retrosDir+"/") }) {
			return c.Date
		}
	}
	return time.Time{}
}
