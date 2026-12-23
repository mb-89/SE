package land

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/vc"
)

// byAgent runs se release as an agent does: with no terminal.
func byAgent(x sio.IO) (cli.Answer, string) {
	var out bytes.Buffer
	a := Release(x, schema(), cli.Term{Out: &out})
	return a, out.String()
}

// askedCommit gives the commit that the answer names for the branch of the issue id.
func askedCommit(t *testing.T, a cli.Answer, id string) string {
	t.Helper()
	m := regexp.MustCompile(`git push origin (\w+):refs/heads/work/` + regexp.QuoteMeta(id) + `,`).FindStringSubmatch(a.Result)
	if a.Kind != cli.Done || m == nil {
		t.Fatalf("no push of the issue %s in %+v", id, a)
	}
	return m[1]
}

// blesses merges the commit of the issue into main as the flow tool does after the bless of the person.
func blesses(t *testing.T, g *vcs.Fake, c, step string) {
	t.Helper()
	cs, err := g.Log(c)
	if err != nil {
		t.Fatal(err)
	}
	ts := sio.Trailers{{Key: vc.TrailerIssue, Value: "acme/rig#9"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-22T10:00:00Z"}, {Key: vc.TrailerStep, Value: step}}
	for _, k := range []string{vc.TrailerInputs, vc.TrailerOutput} {
		ts = append(ts, sio.Trailer{Key: k, Value: cs[0].Trailers.Get(k)})
	}
	if _, conflicts, err := g.Merge(c, "Join work/"+step, ts); err != nil || len(conflicts) > 0 {
		t.Fatal(err, conflicts)
	}
}

func flowWorld(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	x, tree, g, _ := releaseWorld(t)
	commit(t, tree, g, ".flow/flow.html", "the flow tool")
	return x, tree, g
}

// The person confirms a release on an issue: an agent gets the text and nothing is tagged. After the bless the same command
// releases that content, with no question. A bless of another content releases nothing.
// serves: F15.e, IF4.c, F64.a
func TestABlessedIssueReleases(t *testing.T) {
	x, tree, g := flowWorld(t)
	tags := func() int { ts, _ := g.Tags(); return len(ts) }
	a, out := byAgent(x)
	c := askedCommit(t, a, "release-0.1.0")
	text, err := x.Files.Read(".se/issues/release-0.1.0.md")
	for _, want := range []string{"template: step\nid: release-0.1.0\nstep: release-0.1.0\n", "# release-0.1.0 Release 0.1.0\n", "\n- passes: all checks\n", "Bottom line: bless this"} {
		if err != nil || !strings.Contains(string(text), want) {
			t.Errorf("no %q in the issue: %v\n%s", want, err, text)
		}
	}
	if strings.Contains(out, "Push and tag?") || tags() != 0 {
		t.Fatalf("an agent releases: %q, %d tags", out, tags())
	}
	if h, _ := g.Branch(); h != "main" {
		t.Errorf("the branch after the question: %s", h)
	}
	if a, _ := byAgent(x); tags() != 0 || askedCommit(t, a, "release-0.1.0") == "" { // the same content: the same issue
		t.Errorf("asked again: %+v", a)
	}
	commit(t, tree, g, "notes/a.txt", "fix: a")
	blesses(t, g, c, "release-0.1.0")
	a, _ = byAgent(x) // the content is another one than the person saw
	if tags() != 0 {
		t.Fatalf("released another content: %+v", a)
	}
	id := regexp.MustCompile(`work/(release-0\.1\.0\.\d+),`).FindStringSubmatch(a.Result)
	if id == nil {
		t.Fatalf("no new issue: %+v", a)
	}
	blesses(t, g, askedCommit(t, a, id[1]), "release-0.1.0")
	a, out = byAgent(x)
	if a.Kind != cli.Done || a.Result != "tagged v0.1.0 on release; not pushed: no remote" || !strings.Contains(out, "the person blessed 0.1.0") {
		t.Fatalf("after the bless: %+v %q", a, out)
	}
	if _, err := g.Show("v0.1.0", ".se/releases/0.1.0.yaml"); err != nil {
		t.Errorf("the record: %v", err)
	}
	if a, _ := byAgent(x); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "nothing to release") { // one bless, one release
		t.Errorf("released twice: %+v", a)
	}
}

// The commit of the question in main says nothing: only the bless of its issue does.
// serves: F15.e, F64.c
func TestAMergeWithNoBlessReleasesNothing(t *testing.T) {
	x, _, g := flowWorld(t)
	a, _ := byAgent(x)
	if _, conflicts, err := g.Merge(askedCommit(t, a, "release-0.1.0"), "a merge", nil); err != nil || len(conflicts) > 0 {
		t.Fatal(err, conflicts)
	}
	if a, _ = byAgent(x); a.Kind != cli.Done || !strings.Contains(a.Result, "waits for the bless of the person") {
		t.Fatalf("%+v", a)
	}
	if ts, _ := g.Tags(); len(ts) != 0 {
		t.Errorf("tags %v", ts)
	}
}

// A bless does not open the gate: a finding that came after it stops the release.
// serves: F15.e
func TestABlessStopsAtAFinding(t *testing.T) {
	x, _, g := flowWorld(t)
	a, _ := byAgent(x)
	blesses(t, g, askedCommit(t, a, "release-0.1.0"), "release-0.1.0")
	openWarning(t, x)
	if a, _ := byAgent(x); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "no tag: 1 open finding") {
		t.Fatalf("%+v", a)
	}
	if ts, _ := g.Tags(); len(ts) != 0 {
		t.Errorf("tags %v", ts)
	}
}
