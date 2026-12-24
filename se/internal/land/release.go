package land

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"se/internal/io/vcs/gitwords"
	"se/internal/sentinel/sentinelname"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/checks/store"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/learn/raid"
	"se/internal/private"
	"se/internal/state"
	"se/internal/testsel"
	wstate "se/internal/work/state"
)

// owner is E8 as the files module names the owner of .se/releases/ (C02).
const owner = sentinelname.ModuleName

// releases is the folder of the release records.
const releases = ".se/releases/"

// Release is `se release` (C32). It reads the project settings and the defaults only, never a chat's (Q9).
// It merges the committed dev branch into the release branch (`release.branch`) in a temporary tree (its commit,
// no branch checked out); at the first release the release branch starts from the dev branch. E6 checks that tree
// again with the project settings, and E7 runs every test of every language there (the release suite, F15). It
// shows the report. Any open warning, error or critical finding (tests that did not run are the warning chk-042), or
// a failed test, gives no push and no tag (F16). Else it moves the release branch to the tree and asks the person;
// on yes, or on the bless of its issue (confirm.go), it commits the record (.se/releases/<version>.yaml), pushes the release branch and tags its tip, with the release
// notes in the tag's message (notes), and pushes the tag. What the project declares for its places is built before the question
// and sent after the tag (publish.go). At the end the branch of the call is checked out again.
func Release(x sio.IO, schema state.Schema, t cli.Term, verify Verify) cli.Answer {
	if t.In != nil && !state.ByPerson(x) { // an agent can give a program a terminal (script): its y is no yes
		t.In = nil
	}
	x = NoChat(x)
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not release here", "tag with git")
	}
	return answered(func(end ender) cli.Answer {
		main, remote, err := x.VCS.DefaultBranch()
		end.must(err, cli.Refuse, errid.VcDefaultNone, "", state.NameDefault+", then se release")
		branch := ofProject(end, state.Read(x, schema, ""), schema, "release.branch", "se release")
		return inTree(x, "se release", func(end ender) cli.Answer { return toRelease(end, x, schema, t, main, branch, remote, verify) })
	})
}

// ofProject gives the text of the setting key, from the project or the default, never a chat's. It halts when the settings do not read:
// on the defaults alone a release would go to another branch, get another number, or miss its places.
func ofProject(end ender, ls state.Layers, schema state.Schema, key, again string) string {
	if _, known := schema[key]; !known {
		return ""
	}
	v, err := ls.Get(key)
	end.must(err, cli.Refuse, errid.SettingsFileUnreadable, "cannot read the settings of the project", "repair what the cause names, then "+again)
	s, _ := v.Value.(string)
	return strings.TrimSpace(s)
}

// unmade takes out each record of a release that was never made: SE wrote it, and its commit failed or was ended. It gives the local changes
// without them. A record that a commit holds stays.
func unmade(x sio.IO, untracked, dirty []string) (u, d []string, err error) {
	theirs := func(ps []string) (out []string) {
		for _, p := range ps {
			name, in := strings.CutPrefix(p, releases)
			version, record := strings.CutSuffix(name, ".yaml")
			if _, number := semver(version); in && record && number {
				_, no := x.VCS.Show("HEAD", p)
				if errors.Is(no, sio.ErrNotFound) {
					no = errors.Join(x.VCS.Unstage([]string{p}), x.Files.Remove(p, owner))
					err = errors.Join(err, no)
					continue
				}
				err = errors.Join(err, no)
			}
			out = append(out, p)
		}
		return out
	}
	return theirs(untracked), theirs(dirty), err
}

// toRelease does the push to release from the branch of the call. It leaves the release tree checked out: inTree checks
// that branch out again.
func toRelease(end ender, x sio.IO, schema state.Schema, t cli.Term, main, branch, remote string, verify Verify) cli.Answer {
	const again = "se release"
	end.must(Machinery(x, verify), cli.Fail, errid.ChecksFailed, "cannot keep what SE found of its own files", "se release again")
	// every refusal that needs no check comes first: it changes nothing
	untracked, dirty, err := local(x.VCS)
	end.git(err, "list the local changes", again)
	untracked, dirty, err = unmade(x, untracked, dirty)
	end.must(err, cli.Fail, errid.LandPutBack, "cannot take out the record of a release that was ended", "se release again")
	end.when(len(dirty) > 0, cli.Refuse(errid.LandUncommitted, fmt.Sprintf("uncommitted changes in %d files (%s)", len(dirty), testsel.Brief(dirty)),
		"commit them and se push, or stash them, then se release"))
	drafts := unkept(end, x, untracked) // the release tree does not show them
	start, err := x.VCS.Branch()
	end.must(err, cli.Refuse, errid.VcBranchNone, "", "check out a branch, then se release")
	dev, err := x.VCS.Head(main)
	end.git(err, "read "+main, again)
	if start != main && start != branch && !wstate.HasFlow(x.Files) { // the branches of the cards are no work of the person's
		mine, err := x.VCS.Log(main + "..HEAD")
		end.git(err, "read "+start, again)
		n, are := len(mine), " are"
		if n == 1 {
			are = " is"
		}
		end.when(n > 0, cli.Refuse(errid.LandUncommitted, counted(n, "commit", "commits")+" of "+start+are+" not on "+main+", so the release would lack them",
			"se push, then se release; to release without them: git checkout "+main+", then se release"))
	}
	base, far, apart, err := level(x.VCS, branch, remote)
	end.silent(err, branch, cmp.Or(remote, "this repository"), again)
	end.when(apart, cli.Refuse(errid.LandApart, fmt.Sprintf("%s and %s/%s each have commits that the other lacks", branch, remote, branch),
		fmt.Sprintf("git checkout %s, git merge %s/%s, git checkout %s, then se release", branch, remote, branch, start)))
	tip := cmp.Or(base, dev.ID) // no release branch yet: it starts from the dev branch
	way := state.UnderWay{Branch: start, At: tip, Making: "push " + main + " to " + branch}
	end.wrote(mark(x, way), state.UnderWayPath, again)
	end.must(x.VCS.Checkout(tip), cli.Refuse, errid.LandCheckout, "cannot check out "+branch,
		"move the untracked files that "+branch+" also holds out of the way, then se release")
	merged, err := holds(x.VCS, tip, dev.ID)
	end.git(err, "read "+branch, again)
	if !merged {
		var conflicts []string
		tip, conflicts, err = x.VCS.Merge(main, way.Making, nil)
		end.git(err, "merge "+main+" into "+branch, again)
		end.when(len(conflicts) > 0, cli.Refuse(errid.VcConflict, "merge conflict between "+main+" and "+branch+" in "+strings.Join(conflicts, ", "),
			"merge "+main+" into "+branch+" by hand, solve the conflicts, then se release"))
	}
	log, err := x.VCS.Log("HEAD")
	end.git(err, "read "+branch, again)
	tags, err := x.VCS.Tags()
	end.git(err, "read the tags", again)
	last, since := lastTag(tags, log)
	if last != "" && len(since) == 0 {
		if a := publishAgain(end, x, schema, t, remote, last, log, tags, dev.ID, log[0].ID, way); a != nil { // a place lacks it
			return *a
		}
		fix := "se push, then se release"
		if remote != "" { // a release that was ended before its last push
			fix += "; if " + remote + " lacks the tag, a person runs git push " + remote + " " + last
		}
		return cli.Refuse(errid.LandReleaseNothing, "nothing to release: no commit since "+last, fix)
	}
	version, kind := nextVersion(last, since)
	if file := ofProject(end, state.Read(x, schema, ""), schema, VersionKey, again); file != "" { // the project's own number
		own := versionAt(end, x.VCS, tip, file, again)
		version, kind = format(own), "first release"
		untagged(end, tags, version)
		if last != "" {
			kind = bump(mustSemver(last), own)
		}
	}
	files, err := x.VCS.Files(tip)
	end.git(err, "list the release tree", again)
	// the project settings and the defaults only (Q9); the findings of files that are gone close
	run, err := checks.Release(x)
	end.able(err, "check the release tree")
	suite, err := testsel.All(x, files, tip)
	end.able(err, "run the release suite")
	settings := state.OffDefault(x, schema)
	open := openNow(end, x, files, suite.Found)
	risks, err := raid.HighRisks(x.Files)
	end.able(err, "read the RAID register")
	items := report(version, kind, branch, main, since, suite, settings, risks, open)
	if x.OS != nil { // the operating system the suites ran on (F40)
		name, _, err := x.OS.Name()
		if err != nil {
			name = "not known (" + err.Error() + ")"
		}
		items = append(items, "tested on: "+name)
	}
	for _, m := range run.Missed { // the person reads which rules said nothing
		items = append(items, strings.Join(m.Rules, ", ")+" "+m.Error())
	}
	left, err := undone(x)
	end.able(err, "read the steps of the project")
	if len(left) > 0 {
		items = slices.Insert(items, 1, "steps not done: "+strings.Join(left, ", ")+"; the release may not do what the need says") // before what passes
	}
	if len(drafts) > 0 {
		items = append(items, "not in it, for no step has ended with it: "+testsel.Brief(drafts))
	}
	promised, err := wants(x, last)
	end.able(err, "read what the release promises")
	for _, l := range promised { // the person reads what the release will promise before the question
		fmt.Fprintln(t.Out, l)
	}
	fmt.Fprintln(t.Out, strings.Join(items, "\n")) // what passes and what does not, also when it stops (S5)
	no := refuseRelease(open, suite)
	end.when(no.Kind != cli.Done, no)
	if _, _, wrong := checkedRecord(version, branch, items); wrong != nil { // before the branch moves and the person is asked
		return *wrong
	}
	a := testsel.Tell(cli.Result(""), suite)
	forward(end, x, branch, tip, again) // the release branch is prepared, also for a no (F15)
	out, places := declared(end, x, schema)
	by := ""         // who said yes, for the record: a release cannot be taken back
	if t.In == nil { // an agent or a pipe: the yes is a person's. In a terminal they get the question.
		repo := repoOf(x, remote)
		if !asks(x, repo) {
			a.Result = "no push, no tag: a release needs the yes of a person; the person runs se release in a terminal of their own" + state.Caller(x).Below()
			return a
		}
		lines := askedLines(items, places) // the bless is the yes for the places too
		yes := confirmed(end, x, version, branch, dev.ID, repo, lines)
		if yes == nil {
			b := ask(end, x, version, branch, dev.ID, remote, lines, way)
			b.Warnings = append(a.Warnings, b.Warnings...)
			return b
		}
		by = "the owner, " + yes.At.UTC().Format("2006-01-02 15:04") + " UTC, " + yes.URL
		fmt.Fprintln(t.Out, "the person blessed "+version+": "+yes.URL)
	}
	name := "v" + version
	if out != nil {
		out.agent = t.In == nil
		defer out.close()
		out.open(end, places)
		out.make(end, name, told(name, notes(since, promised), items), dev.ID, tip, way)
		fmt.Fprintln(t.Out, out.line())
	}
	if by == "" {
		if !t.Confirm("Push and tag?") {
			a.Result = "no push, no tag"
			return a
		}
		by = "a person in a terminal"
	}
	items = append(items, "yes: "+by)
	p, rec, wrong := checkedRecord(version, branch, items)
	if wrong != nil {
		return *wrong
	}
	id := tip
	if b, err := x.VCS.Show("HEAD", p); err != nil || !bytes.Equal(b, rec) { // else a release that was ended made it
		way.At, way.Making = tip, "release "+version
		end.wrote(errors.Join(mark(x, way), x.Files.Write(p, rec, owner)), p, again)
		id, err = x.VCS.Commit(way.Making, nil, []string{p})
		end.git(err, "commit "+p, again)
	}
	message := "release " + version + "\n\n" + notes(since, promised) + strings.Join(items, "\n") + "\n"
	if remote != "" { // the branch here follows the remote's: a refused push moves nothing
		kept(end, x, remote, id, again, private.Text{At: "the message of the tag " + name, Body: message})
		cause, moved := publish(x.VCS, remote, branch, id, far)
		end.when(moved, cli.Refuse(errid.LandRemoteMoved, "no tag: "+branch+" not pushed: "+cause, "se release"))
		end.when(cause != "", cli.Refuse(errid.LandRemoteRefused, "no tag: "+branch+" not pushed: "+cause, "se release, once the remote takes the push"))
	}
	forward(end, x, branch, id, again)
	end.git(x.VCS.Tag(name, message), "tag "+name, again)
	a.Result = fmt.Sprintf("pushed %s %.6s; tagged %s on %s", branch, id, name, branch)
	if remote == "" {
		a.Result = fmt.Sprintf("tagged %s on %s; not pushed: no remote", name, branch)
	} else if err := x.VCS.Push(remote, name); err != nil {
		fix := "a person runs git push " + remote + " " + name
		if out != nil {
			fix += ", then se release"
		}
		return a.Warn("tagged "+name+"; tag not pushed: "+gitwords.Line(err), fix)
	} else if repo := repoOf(x, remote); repo != "" { // GitHub shows the message of the tag there
		a.Result += "; its notes: https://github.com/" + repo + "/releases/tag/" + name
	}
	if out != nil {
		a = out.page(out.send(a), remote)
	}
	return a
}

// openNow keeps what the suite found and gives the findings that stop a release of files: each one that is open and no info.
func openNow(end ender, x sio.IO, files []string, suite []api.Finding) []store.Finding {
	var found []api.Finding
	o, err := store.Open(x)
	end.able(err, "read the open findings")
	for _, f := range o.Findings { // the tests that did not run now: their findings replace the open ones (C32 error 2)
		if f.Rule == testsel.NotRunRule {
			found = append(found, api.Closed(f.Rule, f.Path))
		}
	}
	end.must(store.Apply(x, append(found, suite...)), cli.Fail, errid.ChecksFindings, "cannot keep the findings of the settings", "se release again")
	o, err = store.Open(x)
	end.able(err, "read the open findings")
	open := slices.DeleteFunc(o.Findings, func(f store.Finding) bool {
		own := f.Rule == store.FailRule && f.Path == "se push" // closes when this push answers
		return f.Severity == "info" || own
	})
	others, err := store.Beside(x) // such as a setting that SE does not know: the project meant something, and the release would not do it
	end.able(err, "read the open findings")
	for _, f := range others { // one that names no file is of this machine
		if f.Severity != "info" && slices.Contains(files, f.Path) {
			open = append(open, f)
		}
	}
	return open
}

// unkept gives the untracked files that a step of the process wrote and that its end would commit. They stop no release: a
// draft can wait. The person reads them before the question.
func unkept(end ender, x sio.IO, untracked []string) (out []string) {
	if len(untracked) == 0 {
		return nil
	}
	st, err := asDerived(x)
	end.able(err, "read the steps of the project")
	for _, id := range st.Open {
		for _, p := range st.Changed[id] {
			if slices.Contains(untracked, p) {
				out = append(out, p)
			}
		}
	}
	return out
}

// NoChat gives x as a release sees it: the caller has no chat, so no level and no on/off of any rule, SE's own
// included, comes from a chat layer (C32, C04, Q9). `se` main runs the whole release with it.
func NoChat(x sio.IO) sio.IO {
	x.Harness = noChat{x.Harness}
	return x
}

type noChat struct{ sio.Harness }

func (h noChat) Caller(env map[string]string) sio.Caller {
	c := h.Harness.Caller(env)
	c.Chat = ""
	return c
}

// able halts a release that could not do the step what: a part not built, a newer stored format, or SE's
// own failure.
func (end ender) able(err error, what string) {
	end.when(errors.Is(err, sio.ErrNotImplemented), cli.Stub())
	if id, cause, remedy, ok := api.AsRefusal(err); ok {
		end.halt(cli.Refuse(id, cause, remedy))
	}
	end.must(err, cli.Fail, errid.LandReleaseFailed, "cannot "+what, "se release again")
}

// lastTag gives the newest version tag ("v1.2.3" or "1.2.3") on HEAD's history and the commits since it, newest
// first; with none, "" and every commit.
func lastTag(tags []sio.Tag, log []sio.Commit) (string, []sio.Commit) {
	for i, c := range log {
		if best := newest(tags, c.ID); best != "" {
			return best, log[:i]
		}
	}
	return "", log
}

// newest gives the newest version tag, of the commit id alone unless that is ""; "" for none.
func newest(tags []sio.Tag, id string) (best string) {
	for _, t := range tags {
		if v, ok := semver(t.Name); ok && (id == "" || t.ID == id) && (best == "" || less(mustSemver(best), v)) {
			best = t.Name
		}
	}
	return best
}

// semver reads "v1.2.3" or "1.2.3".
func semver(s string) ([3]int, bool) {
	m := regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`).FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return [3]int{}, false
	}
	var v [3]int
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

func mustSemver(s string) [3]int { v, _ := semver(s); return v }

func less(a, b [3]int) bool { return slices.Compare(a[:], b[:]) < 0 }

// nextVersion gives the version of the release of a project that names no version file (Semantic Versioning 2.0) and the kind of the bump, from the Conventional
// Commits 1.0 types of the commits since the last tag: a breaking change ("!" or a BREAKING CHANGE footer) is major, feat
// minor, anything else patch. With no tag the first release is 0.1.0.
func nextVersion(last string, since []sio.Commit) (string, string) {
	if last == "" {
		return "0.1.0", "first release"
	}
	from := mustSemver(last)
	// the header of a Conventional Commits 1.0 message: "type(scope)!: description"
	conventional := regexp.MustCompile(`^(\w+)(\([^)]*\))?(!)?: `)
	level := 2 // 0 major, 1 minor, 2 patch
	for _, c := range since {
		m := conventional.FindStringSubmatch(c.Message)
		switch {
		case m != nil && m[3] == "!" || strings.Contains(c.Message, "\nBREAKING CHANGE: ") || strings.Contains(c.Message, "\nBREAKING-CHANGE: "):
			level = 0
		case m != nil && m[1] == "feat":
			level = min(level, 1)
		}
	}
	v := raised(from, level)
	return format(v), bump(from, v)
}

func format(v [3]int) string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

// bump names the kind of the step from a to b.
func bump(a, b [3]int) string {
	for i, kind := range bumps() {
		if a[i] != b[i] {
			return kind
		}
	}
	return "no change"
}

// report gives the lines of the report the person confirms, which the record keeps (C32): the version on the
// release branch with the pushes to dev since the last tag, what passed, the tests run and reused, the languages
// whose tests did not run (chk-042 switched off), the tests that skipped themselves, the project settings off their
// defaults, the pushes to dev under chat settings and the open high risks.
func report(version, kind, branch, main string, since []sio.Commit, suite testsel.Outcome, settings, risks []string, open []store.Finding) []string {
	pushes := 0
	var chat []string
	for _, c := range since {
		n := c.Trailers.Get("SE-Push-Dev")
		if n == "" {
			continue
		}
		pushes++
		var set []string
		for _, t := range c.Trailers {
			if t.Key == "SE-Chat-Setting" {
				set = append(set, t.Value)
			}
		}
		if len(set) > 0 {
			chat = append(chat, "push "+n+": "+strings.Join(set, ", "))
		}
	}
	passes := "passes: all checks"
	if len(open) > 0 { // the release stops for them below: the report does not say it passes
		var each []string
		for _, f := range open {
			each = append(each, f.Rule+" ("+f.Severity+")")
		}
		passes = "checks: " + counted(len(open), "open finding", "open findings") + ": " + strings.Join(each, ", ")
	}
	items := []string{fmt.Sprintf("%s (%s) on %s: %s to %s", version, kind, branch, counted(pushes, "push", "pushes"), main), passes}
	if suite.Selected > 0 {
		items = append(items, fmt.Sprintf("tests: %d run, %d reused (passed on the same files)", suite.Selected-suite.Reused, suite.Reused))
	}
	if only := suiteOnlyFailed(suite); len(only) > 0 { // the next se retro is an overhaul (F25)
		items = append(items, "suite-only test failed: "+strings.Join(only, ", ")+"; overhaul due: run se retro")
	}
	if len(suite.NotRun) > 0 { // only when the person switched chk-042 off
		items = append(items, "tests not run: "+strings.Join(suite.NotRun, ", "))
	}
	if suite.Skips != "" {
		items = append(items, suite.Skips)
	}
	items = append(items,
		"project settings off default: "+cmp.Or(strings.Join(settings, "; "), "none"),
		"chat settings: ignored, checks run again with project settings",
		fmt.Sprintf("pushes to %s under chat settings since the last tag: %d", main, len(chat)),
	)
	if len(chat) > 0 {
		items[len(items)-1] += " (" + strings.Join(chat, "; ") + ")"
	}
	return append(items, "high risks: "+cmp.Or(strings.Join(risks, ", "), "none"))
}

// checkedRecord gives the release record (C41 release/1, YAML since ST1.5) and its path: the version, the release branch and the lines of
// the report. It refuses one that is not what its template allows (F44.d).
func checkedRecord(version, branch string, items []string) (string, []byte, *cli.Answer) {
	p := releases + version + ".yaml"
	b, _ := yaml.Marshal(struct {
		Format  string   `yaml:"format"`
		Version string   `yaml:"version"`
		Branch  string   `yaml:"branch"`
		Report  []string `yaml:"report"`
	}{"release/1", version, branch, items})
	if bad := checks.ReleaseProblems(p, b); len(bad) > 0 {
		a := cli.Refuse(errid.ReleaseRecordForm, "no tag: the release record is wrong: "+bad[0].Cause, bad[0].Remedy)
		return p, b, &a
	}
	return p, b, nil
}

// refuseRelease refuses a release with open findings (F16: each with its cause), or a suite that failed or did not end, else answers Done.
// Failed suite-only tests are logged as suite-only=<ids> on either refusal, so the next se retro is an overhaul (C32 use 5, F25).
func refuseRelease(open []store.Finding, suite testsel.Outcome) cli.Answer {
	var a cli.Answer
	ids := suite.FailedIDs()
	switch {
	case len(open) > 0:
		var each, fixes []string
		for _, f := range open {
			s := f.Rule + " " + f.Severity + " in " + at(f)
			if f.Cause != "" {
				s += " (" + f.Cause + ")"
			}
			each = append(each, s)
			if !slices.Contains(fixes, f.Remedy) {
				fixes = append(fixes, f.Remedy)
			}
		}
		a = cli.Refuse(errid.LandReleaseFindings, "no tag: "+counted(len(open), "open finding", "open findings")+": "+strings.Join(each, ", "),
			strings.Join(fixes, "; ")+"; then se release").Log(fmt.Sprintf("findings=%d", len(open)))
	case len(ids) > 0:
		a = cli.Refuse(errid.TestselRed, fmt.Sprintf("the release suite failed: %d of %d tests (%s)", len(ids), suite.Selected, testsel.Brief(ids)),
			"make them pass on a work branch, se push, then se release")
	case len(suite.OverTime) > 0:
		a = cli.Refuse(errid.TestselStopped, "the release suite did not end: "+strings.Join(suite.OverTime, "; "), testsel.OverTimeRemedy+"; then se release")
	default:
		return cli.Result("")
	}
	if only := suiteOnlyFailed(suite); len(only) > 0 {
		a = a.Log("suite-only=" + strings.Join(only, ","))
	}
	return a
}

// suiteOnlyFailed gives the failed tests that run only in the release suite.
func suiteOnlyFailed(suite testsel.Outcome) []string {
	return slices.DeleteFunc(suite.FailedIDs(), func(id string) bool { return !slices.Contains(suite.SuiteOnly, id) })
}
