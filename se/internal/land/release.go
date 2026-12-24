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
//
// yes is the answer to the question, given before: a person and an agent can give it, and it goes past no check.
func Release(x sio.IO, schema state.Schema, t cli.Term, yes bool) cli.Answer {
	x = NoChat(x)
	if state.Mode(x) != "SE" {
		return state.Foreign(x, "SE does not release here", "tag with git")
	}
	main, remote, err := x.VCS.DefaultBranch()
	if err != nil {
		return cli.Refuse(errid.VcDefaultNone, gitwords.Line(err), state.NameDefault+", then se release")
	}
	branch, err := ofProject(state.Read(x, schema, ""), schema, "release.branch")
	if err != nil {
		return *noSettings(err, "se release")
	}
	return inTree(x, "se release", func() cli.Answer { return toRelease(x, schema, t, yes, main, branch, remote) })
}

// ofProject gives the text of the setting key, from the project or the default, never a chat's. An error says that the settings do not read:
// on the defaults alone a release would go to another branch, get another number, or miss its places.
func ofProject(ls state.Layers, schema state.Schema, key string) (string, error) {
	if _, known := schema[key]; !known {
		return "", nil
	}
	v, err := ls.Get(key)
	s, _ := v.Value.(string)
	return strings.TrimSpace(s), err
}

func noSettings(err error, again string) *cli.Answer {
	a := cli.Refuse(errid.SettingsFileUnreadable, "cannot read the settings of the project ("+err.Error()+")", "repair what the cause names, then "+again)
	return &a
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
func toRelease(x sio.IO, schema state.Schema, t cli.Term, yes bool, main, branch, remote string) cli.Answer {
	if err := Machinery(x); err != nil {
		return cli.Fail(errid.ChecksFailed, "cannot keep what SE found of its own files ("+err.Error()+")", "se release again")
	}
	untracked, dirty, err := local(x.VCS)
	if err == nil {
		if untracked, dirty, err = unmade(x, untracked, dirty); err != nil {
			return cli.Fail(errid.LandPutBack, "cannot take out the record of a release that was ended ("+gitwords.Line(err)+")", "se release again")
		}
	}
	switch { // every refusal that needs no check comes first: it changes nothing
	case err != nil:
		return cli.Fail(errid.VcGit, "cannot list the local changes ("+gitwords.Line(err)+")", "se release again")
	case len(dirty) > 0:
		return cli.Refuse(errid.LandUncommitted, fmt.Sprintf("uncommitted changes in %d files (%s)", len(dirty), testsel.Brief(dirty)),
			"commit them and se push, or stash them, then se release")
	}
	drafts, err := unkept(x, untracked) // the release tree does not show them
	if err != nil {
		return stopped(err, "read the steps of the project")
	}
	start, err := x.VCS.Branch()
	if err != nil {
		return cli.Refuse(errid.VcBranchNone, gitwords.Line(err), "check out a branch, then se release")
	}
	dev, err := x.VCS.Head(main)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read "+main+" ("+gitwords.Line(err)+")", "se release again")
	}
	if start != main && start != branch && !wstate.HasFlow(x.Files) { // the branches of the cards are no work of the person's
		mine, err := x.VCS.Log(main + "..HEAD")
		if err != nil {
			return cli.Fail(errid.VcGit, "cannot read "+start+" ("+gitwords.Line(err)+")", "se release again")
		}
		if n := len(mine); n > 0 {
			return cli.Refuse(errid.LandUncommitted, fmt.Sprintf("%d %s of %s not on %s, so the release would lack them", n,
				map[bool]string{true: "commit", false: "commits"}[n == 1], start+map[bool]string{true: " is", false: " are"}[n == 1], main),
				"se push, then se release; to release without them: git checkout "+main+", then se release")
		}
	}
	base, far, apart, err := level(x.VCS, branch, remote)
	switch {
	case err != nil:
		return cli.Refuse(errid.LandRemoteSilent, "cannot read "+branch+" of "+cmp.Or(remote, "this repository")+" ("+gitwords.Line(err)+")", "make it answer, then se release")
	case apart:
		return cli.Refuse(errid.LandApart, fmt.Sprintf("%s and %s/%s each have commits that the other lacks", branch, remote, branch),
			fmt.Sprintf("git checkout %s, git merge %s/%s, git checkout %s, then se release", branch, remote, branch, start))
	}
	tip := cmp.Or(base, dev.ID) // no release branch yet: it starts from the dev branch
	way := state.UnderWay{Branch: start, At: tip, Making: "push " + main + " to " + branch}
	if err := mark(x, way); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+state.UnderWayPath+" ("+err.Error()+")", "se release again")
	}
	if err := x.VCS.Checkout(tip); err != nil {
		return cli.Refuse(errid.LandCheckout, "cannot check out "+branch+" ("+gitwords.Line(err)+")",
			"move the untracked files that "+branch+" also holds out of the way, then se release")
	}
	merged, err := holds(x.VCS, tip, dev.ID)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read "+branch+" ("+gitwords.Line(err)+")", "se release again")
	}
	if !merged {
		id, conflicts, err := x.VCS.Merge(main, way.Making, nil)
		switch {
		case err != nil:
			return cli.Fail(errid.VcGit, "cannot merge "+main+" into "+branch+" ("+gitwords.Line(err)+")", "se release again")
		case len(conflicts) > 0:
			return cli.Refuse(errid.VcConflict, "merge conflict between "+main+" and "+branch+" in "+strings.Join(conflicts, ", "),
				"merge "+main+" into "+branch+" by hand, solve the conflicts, then se release")
		}
		tip = id
	}
	log, err := x.VCS.Log("HEAD")
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read "+branch+" ("+gitwords.Line(err)+")", "se release again")
	}
	tags, err := x.VCS.Tags()
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read the tags ("+gitwords.Line(err)+")", "se release again")
	}
	last, since := lastTag(tags, log)
	if last != "" && len(since) == 0 {
		if a := publishAgain(x, schema, t, remote, last, log, tags, dev.ID, log[0].ID, way); a != nil { // a place lacks it
			return *a
		}
		fix := "se push, then se release"
		if remote != "" { // a release that was ended before its last push
			fix += "; if " + remote + " lacks the tag, a person runs git push " + remote + " " + last
		}
		return cli.Refuse(errid.LandReleaseNothing, "nothing to release: no commit since "+last, fix)
	}
	file, err := ofProject(state.Read(x, schema, ""), schema, VersionKey)
	if err != nil {
		return *noSettings(err, "se release")
	}
	var own [3]int // the project's own number, where a file holds it
	if file != "" {
		if own, err = versionAt(x.VCS, tip, file); err != nil {
			return unreadable(file, tip, err, "se release")
		}
		if no := tagged(tags, format(own)); no != nil {
			return *no
		}
	}
	files, err := x.VCS.Files(tip)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the release tree ("+gitwords.Line(err)+")", "se release again")
	}
	// the project settings and the defaults only (Q9); the findings of files that are gone close
	run, err := checks.Release(x)
	if err != nil {
		return stopped(err, "check the release tree")
	}
	ran, err := suite(x, schema, files, tip)
	if err != nil {
		return stopped(err, "run the release suite")
	}
	if no := moved(x, tip); no != nil {
		return *no
	}
	settings := state.OffDefault(x, schema)
	var found []api.Finding
	o, err := checks.Open(x)
	if err != nil {
		return stopped(err, "read the open findings")
	}
	for _, f := range o.Findings { // the tests that did not run now: their findings replace the open ones (C32 error 2)
		if f.Rule == testsel.NotRunRule {
			found = append(found, api.Closed(f.Rule, f.Path))
		}
	}
	if err := checks.Apply(x, append(found, ran.Found...)); err != nil {
		return cli.Fail(errid.ChecksFindings, "cannot keep the findings of the settings ("+err.Error()+")", "se release again")
	}
	if o, err = checks.Open(x); err != nil {
		return stopped(err, "read the open findings")
	}
	open := slices.DeleteFunc(o.Findings, func(f checks.Finding) bool {
		own := f.Rule == checks.FailRule && (f.Path == "se push" || f.Path == "se release") // closes when this command answers
		return f.Severity == "info" || own
	})
	others, err := checks.Beside(x) // such as a setting that SE does not know: the project meant something, and the release would not do it
	if err != nil {
		return stopped(err, "read the open findings")
	}
	for _, f := range others { // one that names no file is of this machine
		if f.Severity != "info" && slices.Contains(files, f.Path) {
			open = append(open, f)
		}
	}
	open = ran.also(open)
	risks, err := raid.HighRisks(x.Files)
	if err != nil {
		return stopped(err, "read the RAID register")
	}
	version, kind := nextVersion(last, since)
	if file != "" {
		version, kind = format(own), "first release"
		if last != "" {
			kind = bump(mustSemver(last), own)
		}
	}
	items := report(version, kind, branch, main, since, ran.Outcome, settings, risks, open)
	if x.OS != nil { // the operating system the suites ran on (F40)
		name, _, err := x.OS.Name()
		if err != nil {
			name = "not known (" + err.Error() + ")"
		}
		items = append(items, "tested on: "+name)
	}
	for _, l := range []string{ran.inPlace, ran.env} {
		if l != "" {
			items = append(items, l)
		}
	}
	for _, m := range run.Missed { // the person reads which rules said nothing
		items = append(items, strings.Join(m.Rules, ", ")+" "+m.Error())
	}
	left, err := undone(x)
	if err != nil {
		return stopped(err, "read the steps of the project")
	}
	if len(left) > 0 {
		items = slices.Insert(items, 1, "steps not done: "+strings.Join(left, ", ")+"; the release may not do what the need says") // before what passes
	}
	if len(drafts) > 0 {
		items = append(items, "not in it, for no step has ended with it: "+testsel.Brief(drafts))
	}
	promised, err := wants(x, last)
	if err != nil {
		return stopped(err, "read what the release promises")
	}
	for _, l := range promised { // the person reads what the release will promise before the question
		fmt.Fprintln(t.Out, l)
	}
	fmt.Fprintln(t.Out, strings.Join(items, "\n")) // what passes and what does not, also when it stops (S5)
	if a := refuseRelease(open, ran); a.Kind != cli.Done {
		return a
	}
	than, less, err := lessThan(x, schema, remote, tags, log, ran)
	line := lessLine(than, less, err)
	if than != "" || err != nil { // at the first release there is nothing to say
		fmt.Fprintln(t.Out, line)
		items = append(items, line)
	}
	if (yes || t.In != nil) && !state.ByPerson(x) && (err != nil || than == "" || len(less) > 0) {
		return cli.Refuse(errid.LandReleaseFailed, "no tag: an agent says yes, and "+line,
			"the person looks at it and runs se release; or put back what is less, then se release")
	}
	p, rec, wrong := checkedRecord(version, branch, items)
	if wrong != nil { // before the branch moves and the person is asked
		return *wrong
	}
	a := testsel.Tell(cli.Result(""), ran.Outcome)
	if err := x.VCS.FastForward(branch, tip); err != nil { // the release branch is prepared, also for a no (F15)
		return stuck(branch, err, "se release")
	}
	out, places, err := declared(x, schema)
	if err != nil {
		return *noSettings(err, "se release")
	}
	who, by := map[bool]string{true: "a person", false: "an agent"}[state.ByPerson(x)], "" // who said yes, for the record: a release cannot be taken back
	switch {
	case yes:
		by = who + " with --yes"
	case t.In == nil: // an agent or a pipe: it has the question from here, or from the issue
		repo := repoOf(x, remote)
		if !asks(x, repo) {
			a.Result = "no push, no tag yet: nothing is red. Push and tag? se release --yes says yes; an agent says it when the person asked for this release"
			return a
		}
		lines := askedLines(items, nil)
		if out != nil { // the bless is the yes for the places too
			lines = askedLines(items, places)
		}
		yes, no := confirmed(x, version, branch, dev.ID, repo, lines)
		if no != nil {
			return *no
		}
		if yes == nil {
			b := ask(x, version, branch, dev.ID, remote, lines, way)
			b.Warnings = append(a.Warnings, b.Warnings...)
			return b
		}
		by = "the owner, " + yes.At.UTC().Format("2006-01-02 15:04") + " UTC, " + yes.URL
		fmt.Fprintln(t.Out, "the person blessed "+version+": "+yes.URL)
	}
	if out != nil {
		out.agent = t.In == nil
		defer out.close()
		if no := out.open(places); no != nil {
			return *no
		}
		if no := out.make("v"+version, told("v"+version, notes(since, promised), items), dev.ID, tip, way); no != nil {
			return *no
		}
		fmt.Fprintln(t.Out, out.line())
	}
	if by == "" {
		if !t.Confirm("Push and tag?") {
			a.Result = "no push, no tag"
			return a
		}
		by = who + " in a terminal"
	}
	items = append(items, "yes: "+by)
	if p, rec, wrong = checkedRecord(version, branch, items); wrong != nil {
		return *wrong
	}
	if no := moved(x, tip); no != nil { // the question can wait for hours
		return *no
	}
	name := "v" + version
	id := tip
	if b, err := x.VCS.Show("HEAD", p); err != nil || !bytes.Equal(b, rec) { // else a release that was ended made it
		way.At, way.Making = tip, "release "+version
		if err := errors.Join(mark(x, way), x.Files.Write(p, rec, owner)); err != nil {
			return cli.Fail(errid.StateWrite, "cannot write "+p+" ("+err.Error()+")", "se release again")
		}
		if id, err = x.VCS.Commit(way.Making, nil, []string{p}); err != nil {
			return cli.Fail(errid.VcGit, "cannot commit "+p+" ("+gitwords.Line(err)+")", "se release again")
		}
		if made, err := x.VCS.Log(tip + ".." + id); err != nil || len(made) != 1 { // a commit came in just now
			return *onTop(cmp.Or(err, errors.New("the record of the release stands on another commit")))
		}
	}
	message := "release " + version + "\n\n" + notes(since, promised) + strings.Join(items, "\n") + "\n"
	if remote != "" { // the branch here follows the remote's: a refused push moves nothing
		if no := kept(x, remote, id, "se release", private.Text{At: "the message of the tag " + name, Body: message}); no != nil {
			return *no
		}
		if cause, moved := publish(x.VCS, remote, branch, id, far); moved {
			return cli.Refuse(errid.LandRemoteMoved, "no tag: "+branch+" not pushed: "+cause, "se release")
		} else if cause != "" {
			return cli.Refuse(errid.LandRemoteRefused, "no tag: "+branch+" not pushed: "+cause, "se release, once the remote takes the push")
		}
	}
	if err := x.VCS.FastForward(branch, id); err != nil {
		return stuck(branch, err, "se release")
	}
	if err := x.VCS.Tag(name, id, message); err != nil {
		return cli.Fail(errid.VcGit, "cannot tag "+name+" ("+gitwords.Line(err)+")", "se release again")
	}
	a.Result = fmt.Sprintf("pushed %s %.6s; tagged %s on %s", branch, id, name, branch)
	if remote == "" {
		a.Result = fmt.Sprintf("tagged %s on %s; not pushed: no remote", name, branch)
	} else if err := x.VCS.Push(remote, name); err != nil {
		fix := "a person runs git push " + remote + " " + name
		if out != nil {
			fix += ", then se release"
		}
		return cli.Refuse(errid.LandRemoteRefused, "the release is not out: "+branch+" is pushed, and its tag "+name+" is only here: "+gitwords.Line(err), fix)
	} else {
		a.Result += notesAt(x, remote, name)
	}
	if out != nil {
		a = out.page(out.send(a), remote)
	}
	return a
}

// moved refuses to go on when the tree is not the commit tip that the checks saw: somebody committed or changed a file while the release ran.
func moved(x sio.IO, tip string) *cli.Answer {
	at, err := x.VCS.Tip("HEAD")
	if err == nil && at != tip {
		return onTop(nil)
	}
	var dirty []string
	if err == nil {
		_, dirty, err = local(x.VCS)
	}
	if err != nil {
		a := cli.Fail(errid.VcGit, "cannot see whether the tree is as the checks saw it ("+gitwords.Line(err)+")", "se release again")
		return &a
	}
	if len(dirty) > 0 {
		a := cli.Refuse(errid.LandUncommitted, fmt.Sprintf("%s changed while the release ran, so nobody knows whether what was checked is green", testsel.Brief(dirty)),
			"commit the change and se push, or take it back, then se release")
		return &a
	}
	return nil
}

// onTop refuses a release while which HEAD moved: a commit came that no check saw. inTree says where such a commit stands.
func onTop(why error) *cli.Answer {
	cause := "HEAD moved while the release ran, and no check saw what came"
	if why != nil {
		cause += " (" + gitwords.Line(why) + ")"
	}
	a := cli.Refuse(errid.LandUncommitted, cause, "se push it, then se release")
	return &a
}

// notesAt gives the address of the notes of the release: GitHub shows the message of its tag there. "" for another host.
func notesAt(x sio.IO, remote, tag string) string {
	rs, _ := x.VCS.Remotes()
	for _, r := range rs {
		if repo, ok := sio.RepoOf(r.URL); ok && r.Name == remote {
			return "; its notes: https://github.com/" + repo + "/releases/tag/" + tag
		}
	}
	return ""
}

// unkept gives the untracked files that a step of the process wrote and that its end would commit. They stop no release: a
// draft can wait. The person reads them before the question.
func unkept(x sio.IO, untracked []string) ([]string, error) {
	if len(untracked) == 0 {
		return nil, nil
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, id := range st.Open {
		for _, p := range st.Changed[id] {
			if slices.Contains(untracked, p) {
				out = append(out, p)
			}
		}
	}
	return out, nil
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

// stopped answers a release that could not do the step what: a part not built, a newer stored format, or SE's
// own failure.
func stopped(err error, what string) cli.Answer {
	if errors.Is(err, sio.ErrNotImplemented) {
		return cli.Stub()
	}
	if id, cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(id, cause, remedy)
	}
	return cli.Fail(errid.LandReleaseFailed, "cannot "+what+" ("+err.Error()+")", "se release again")
}

// findingsCause names the open findings that stop a release (F16): their count, then each with its cause.
func findingsCause(fs []checks.Finding) string {
	var each []string
	for _, f := range fs {
		s := f.Rule + " " + f.Severity + " in " + at(f)
		if f.Cause != "" {
			s += " (" + f.Cause + ")"
		}
		each = append(each, s)
	}
	n := "1 open finding"
	if len(fs) > 1 {
		n = fmt.Sprintf("%d open findings", len(fs))
	}
	return "no tag: " + n + ": " + strings.Join(each, ", ")
}

// lastTag gives the newest version tag ("v1.2.3" or "1.2.3") on HEAD's history and the commits since it, newest
// first; with none, "" and every commit.
func lastTag(tags []sio.Tag, log []sio.Commit) (string, []sio.Commit) {
	for i, c := range log {
		best := ""
		for _, t := range tags {
			if v, ok := semver(t.Name); t.ID == c.ID && ok && (best == "" || less(mustSemver(best), v)) {
				best = t.Name
			}
		}
		if best != "" {
			return best, log[:i]
		}
	}
	return "", log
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
	for i, kind := range []string{"major", "minor", "patch"} {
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
func report(version, kind, branch, main string, since []sio.Commit, suite testsel.Outcome, settings, risks []string, open []checks.Finding) []string {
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
	plural := "es"
	if pushes == 1 {
		plural = ""
	}
	passes := "passes: all checks"
	if len(open) > 0 { // the release stops for them below: the report does not say it passes
		var each []string
		for _, f := range open {
			each = append(each, f.Rule+" ("+f.Severity+")")
		}
		passes = fmt.Sprintf("checks: %d open finding", len(open))
		if len(open) > 1 {
			passes += "s"
		}
		passes += ": " + strings.Join(each, ", ")
	}
	items := []string{fmt.Sprintf("%s (%s) on %s: %d push%s to %s", version, kind, branch, pushes, plural, main), passes}
	if suite.Selected > 0 {
		items = append(items, fmt.Sprintf("tests: %d run, %d reused (passed on the same files)", suite.Selected-suite.Reused, suite.Reused))
	}
	if only := suiteOnlyFailed(suite); len(only) > 0 { // the next se retro is an overhaul (F25)
		items = append(items, "suite-only test failed: "+strings.Join(only, ", ")+"; overhaul due: run se retro")
	}
	if suite.Command != "" {
		items = append(items, "the project's own tests pass: "+suite.Command)
	}
	if len(suite.Untested) > 0 {
		items = append(items, "code with no test that ran: "+strings.Join(suite.Untested, ", "))
	}
	if suite.Deselected > 0 {
		items = append(items, fmt.Sprintf("tests that the settings of pytest leave out: %d", suite.Deselected))
	}
	if len(suite.Elsewhere) > 0 {
		items = append(items, "tests for another system or a build tag, not run: "+testsel.Brief(suite.Elsewhere))
	}
	if len(suite.NotRun) > 0 { // the test command stands for them, or a person switched chk-042 off
		items = append(items, "tests not run: "+strings.Join(suite.NotRun, ", "))
	}
	if suite.Skips != "" {
		items = append(items, suite.Skips)
	}
	items = append(items,
		"project settings off default: "+orNone(settings, "; "),
		"chat settings: ignored, checks run again with project settings",
		fmt.Sprintf("pushes to %s under chat settings since the last tag: %d", main, len(chat)),
	)
	if len(chat) > 0 {
		items[len(items)-1] += " (" + strings.Join(chat, "; ") + ")"
	}
	return append(items, "high risks: "+orNone(risks, ", "))
}

// record is the release record (C41 release/1, YAML since ST1.5): the version, the release branch and the lines of
// the report.
func record(version, branch string, items []string) []byte {
	b, _ := yaml.Marshal(struct {
		Format  string   `yaml:"format"`
		Version string   `yaml:"version"`
		Branch  string   `yaml:"branch"`
		Report  []string `yaml:"report"`
	}{"release/1", version, branch, items})
	return b
}

// checkedRecord gives the release record and its path, or a refusal when it is not what its template allows (F44.d).
func checkedRecord(version, branch string, items []string) (string, []byte, *cli.Answer) {
	p, b := releases+version+".yaml", record(version, branch, items)
	if bad := checks.ReleaseProblems(p, b); len(bad) > 0 {
		a := cli.Refuse(errid.ReleaseRecordForm, "no tag: the release record is wrong: "+bad[0].Cause, bad[0].Remedy)
		return p, b, &a
	}
	return p, b, nil
}

func orNone(items []string, sep string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, sep)
}

// refuseRelease refuses a release with open findings, or a suite that failed or did not end, else answers Done. Failed suite-only tests
// are logged as suite-only=<ids> on either refusal, so the next se retro is an overhaul (C32 use 5, F25).
func refuseRelease(open []checks.Finding, suite ran) cli.Answer {
	var a cli.Answer
	ids := suite.FailedIDs()
	switch {
	case len(open) > 0:
		a = cli.Refuse(errid.LandReleaseFindings, findingsCause(open), strings.Join(remedies(open), "; ")+"; then se release").Log(fmt.Sprintf("findings=%d", len(open)))
	case len(ids) > 0:
		a = cli.Refuse(errid.TestselRed, fmt.Sprintf("the release suite failed: %d of %d tests (%s)", len(ids), suite.Selected, testsel.Brief(ids)),
			"make them pass on a work branch, se push, then se release")
		a.Note.Remedy += suite.missing
	case len(suite.OverTime) > 0:
		a = cli.Refuse(errid.TestselStopped, "the release suite did not end: "+strings.Join(suite.OverTime, "; "), testsel.OverTimeRemedy+"; then se release")
	case len(suite.Unknown) == 1:
		a = cli.Refuse(errid.LandReleaseFailed, suite.Unknown[0].Cause, suite.Unknown[0].Remedy+", then se release")
		if suite.RedCommand {
			a.Note.Remedy += suite.missing
		}
	case len(suite.Unknown) > 0:
		a = cli.RefuseAll(errid.LandReleaseFailed, "stop the release", "fix each one below, then se release", suite.Unknown)
	default:
		return cli.Result("")
	}
	if only := suiteOnlyFailed(suite.Outcome); len(only) > 0 {
		a = a.Log("suite-only=" + strings.Join(only, ","))
	}
	return a
}

// suiteOnlyFailed gives the failed tests that run only in the release suite.
func suiteOnlyFailed(suite testsel.Outcome) []string {
	var only []string
	for _, id := range suite.FailedIDs() {
		if slices.Contains(suite.SuiteOnly, id) {
			only = append(only, id)
		}
	}
	return only
}
