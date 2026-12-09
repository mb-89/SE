package land

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/git"
	"se/internal/learn"
	"se/internal/state"
	"se/internal/testsel"
)

// Release is `se release` (C32): it releases the default branch, with no uncommitted change. It reads the project
// settings and the defaults only, never a chat's (Q9): E6 checks the whole release tree again with them, and E7 runs
// every test of every language (the release suite, F15). Any open warning, error or critical finding (tests that
// did not run are the warning se-007), or a failed test, gives no tag (F16). Else it reports the version, the
// landings since the last tag, the project settings off their defaults, the landings made under chat settings and
// the open high risks, asks the person, and on yes tags HEAD with the report as the tag's record and pushes the tag
// to the default branch's remote.
//
// Not built: the release's own chat with the release agent (CR-1), the record in .se/releases/ and the changelog.
func Release(x sio.IO, schema state.Schema, args []string, t cli.Term) cli.Answer {
	x = NoChat(x)
	switch {
	case len(args) > 0:
		return cli.Refuse("se release takes no arguments", "se release")
	case state.Mode(x.Files) != "SE":
		return cli.Refuse("foreign project: SE does not release here", "tag with git; se new <name> starts an SE project")
	}
	main, remote, err := x.Git.DefaultBranch()
	if err != nil {
		return cli.Refuse(git.Line(err), "name it with git config init.defaultBranch <branch>, then se release")
	}
	if b, err := x.Git.Branch(); err != nil || b != main { // every refusal that needs no check comes first: it changes nothing
		return cli.Refuse("not on "+main+": a release tags "+main, "git checkout "+main+", then se release")
	}
	switch _, dirty, err := local(x.Git); {
	case err != nil:
		return cli.Fail("cannot list the local changes ("+git.Line(err)+")", "se release again")
	case len(dirty) > 0:
		return cli.Refuse(fmt.Sprintf("uncommitted changes in %d files (%s)", len(dirty), brief(dirty)),
			"commit them on a work branch and se land, or stash them, then se release")
	}
	log, err := x.Git.Log("HEAD")
	if err != nil {
		return cli.Fail("cannot read "+main+" ("+git.Line(err)+")", "se release again")
	}
	tags, err := x.Git.Tags()
	if err != nil {
		return cli.Fail("cannot read the tags ("+git.Line(err)+")", "se release again")
	}
	last, since := lastTag(tags, log)
	if last != "" && len(since) == 0 {
		return cli.Refuse("nothing to release: no commit since "+last, "land work, then se release")
	}
	files, err := checks.Tree(x.Git)
	if err != nil {
		return cli.Fail("cannot list the release tree ("+git.Line(err)+")", "se release again")
	}
	// the project settings and the defaults only (Q9); the findings of files that are gone close
	if _, _, err := checks.Paths(x, "", append(slices.Clip(files), checks.Gone(x, files)...)); err != nil {
		return stopped(err, "check the release tree")
	}
	suite, err := testsel.All(x, files, log[0].ID)
	if err != nil {
		return stopped(err, "run the release suite")
	}
	settings, found := state.OffDefault(x, schema)
	open, err := checks.Open(x)
	if err != nil {
		return stopped(err, "read the open findings")
	}
	for _, f := range open { // the tests that did not run now: their findings replace the open ones (C32 error 2)
		if f.Rule == testsel.NotRunRule {
			found = append(found, api.Closed(f.Rule, f.Path))
		}
	}
	if err := checks.Apply(x, append(found, suite.Found...)); err != nil {
		return cli.Fail("cannot keep the findings of the settings ("+err.Error()+")", "se release again")
	}
	if open, err = checks.Open(x); err != nil {
		return stopped(err, "read the open findings")
	}
	open = slices.DeleteFunc(open, func(f checks.Finding) bool {
		own := f.Rule == checks.FailRule && f.Path == "se release" // closes when this release answers
		return f.Severity == "info" || own
	})
	if len(open) > 0 {
		return cli.Refuse(findingsCause(open), remedies(open)).Log(fmt.Sprintf("findings=%d", len(open)))
	}
	if ids := suite.FailedIDs(); len(ids) > 0 {
		return cli.Refuse(fmt.Sprintf("the release suite failed: %d of %d tests (%s)", len(ids), suite.Selected, brief(ids)),
			"make them pass on a work branch, se land, then se release")
	}
	risks, err := learn.HighRisks(x.Files)
	if err != nil {
		return stopped(err, "read the RAID register")
	}
	version, kind, note := nextVersion(x.Programs, last, since)
	items := releaseReport(version, kind, since, suite, settings, risks)
	a := testsel.Tell(cli.Result(""), suite)
	if note != nil {
		a = a.Warn(note.Cause, note.Remedy)
	}
	if !t.Confirm(strings.Join(items, "; ") + ". Tag?") {
		a.Result = "no tag"
		return a
	}
	name := "v" + version
	if err := x.Git.Tag(name, "release "+version+"\n\n"+strings.Join(items, "\n")+"\n"); err != nil {
		return cli.Fail("cannot tag "+name+" ("+git.Line(err)+")", "se release again")
	}
	a.Result = "tagged " + name
	if remote == "" {
		a.Result += "; no remote: the tag stays local"
	} else if err := x.Git.Push(remote, name); err != nil {
		a = a.Warn("tagged "+name+"; not pushed: "+git.Line(err), "fix what the remote names, then git push "+remote+" "+name)
	}
	return a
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
	if cause, remedy, ok := api.AsRefusal(err); ok {
		return cli.Refuse(cause, remedy)
	}
	return cli.Fail("cannot "+what+" ("+err.Error()+")", "se release again")
}

// findingsCause names the open findings that stop a release (F16): their count, then each with its cause.
func findingsCause(fs []checks.Finding) string {
	var each []string
	for _, f := range fs {
		at := f.Path
		if f.Line > 0 {
			at += ":" + strconv.Itoa(f.Line)
		}
		s := f.Rule + " " + f.Severity + " in " + at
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

// remedies gives each remedy once, then how to release.
func remedies(fs []checks.Finding) string {
	var out []string
	for _, f := range fs {
		if !slices.Contains(out, f.Remedy) {
			out = append(out, f.Remedy)
		}
	}
	return strings.Join(out, "; ") + "; then se release"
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

// nextVersion gives the version of the release (Semantic Versioning 2.0) and the kind of the bump: git-cliff's
// `--bumped-version` (C32 standard, the rules of cliff.toml), else the Conventional Commits 1.0 types of the
// commits since the last tag: a breaking change ("!" or a BREAKING CHANGE footer) is major, feat minor, anything
// else patch. With no tag the first release is 0.1.0. When git-cliff does not run, a note says so.
func nextVersion(p sio.Programs, last string, since []sio.Commit) (string, string, *cli.Note) {
	if last == "" {
		return "0.1.0", "first release", nil
	}
	from := mustSemver(last)
	r, err := p.Run("git-cliff", []string{"--bumped-version"}, "")
	if v, ok := semver(lastLine(r.Stdout)); err == nil && r.Exit == 0 && ok {
		return format(v), bump(from, v), nil
	}
	cause := "git-cliff did not run"
	if err != nil {
		cause += " (" + err.Error() + ")"
	}
	note := &cli.Note{Cause: cause + ": the version comes from the commit types", Remedy: "se install --repair"}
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
	v := from
	v[level]++
	for i := level + 1; i < 3; i++ {
		v[i] = 0
	}
	return format(v), bump(from, v), note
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

func lastLine(s string) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	return ls[len(ls)-1]
}

// releaseReport gives the items of the report the person confirms, which the tag keeps as its record (C32): the
// version, the landings since the last tag, what passed, the languages whose tests did not run (se-007 switched
// off), the project settings off their defaults, the landings under chat settings and the open high risks.
func releaseReport(version, kind string, since []sio.Commit, suite testsel.Outcome, settings, risks []string) []string {
	landings := 0
	var chat []string
	for _, c := range since {
		n := c.Trailers.Get("SE-Landing")
		if n == "" {
			continue
		}
		landings++
		var set []string
		for _, t := range c.Trailers {
			if t.Key == "SE-Chat-Setting" {
				set = append(set, t.Value)
			}
		}
		if len(set) > 0 {
			chat = append(chat, "landing "+n+": "+strings.Join(set, ", "))
		}
	}
	passes := "passes: all checks"
	switch {
	case suite.Selected > 0:
		passes += fmt.Sprintf(", release suite (%d of %d tests)", suite.Passed, suite.Selected)
	case len(suite.NotRun) == 0:
		passes += ", release suite (no tests)"
	}
	items := []string{fmt.Sprintf("%s (%s): %d landings", version, kind, landings), passes}
	if len(suite.NotRun) > 0 { // only when the person switched se-007 off
		items = append(items, "tests not run: "+strings.Join(suite.NotRun, ", "))
	}
	items = append(items,
		"project settings off default: "+orNone(settings, "; "),
		"chat settings: ignored, checks run again with project settings",
		fmt.Sprintf("landings under chat settings since the last tag: %d", len(chat)),
	)
	if len(chat) > 0 {
		items[len(items)-1] += " (" + strings.Join(chat, "; ") + ")"
	}
	return append(items, "high risks: "+orNone(risks, ", "))
}

func orNone(items []string, sep string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, sep)
}
