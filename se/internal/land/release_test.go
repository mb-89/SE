package land

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/programs"
)

// releaseWorld is an SE project on main with commits but no tag; the programs fake knows no program.
func releaseWorld(t *testing.T) (sio.IO, *files.Fake, *git.Fake, *programs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	return sio.IO{Files: tree, Git: g, Programs: p, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}, tree, g, p
}

// commit commits a file with the message, as a landing brings it.
func commit(t *testing.T, tree *files.Fake, g *git.Fake, p, msg string) {
	t.Helper()
	_ = tree.Seed(p, []byte(msg+"\n"))
	if _, err := g.Commit(msg, nil, []string{p}); err != nil {
		t.Fatal(err)
	}
}

func release(x sio.IO, answer string) (cli.Answer, string) {
	var out bytes.Buffer
	a := Release(x, schema(), nil, cli.Term{In: strings.NewReader(answer), Out: &out})
	return a, out.String()
}

// C32 use 1: the report, the question, and on yes a tag whose record lists the project settings off default.
func TestReleaseTags(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\nrule.tst-002.level = \"warning\"\n"))
	if _, err := g.Commit("setting", sio.Trailers{{Key: "SE-Setting", Value: "rule.tst-002.level=warning"}, {Key: "SE-Reason", Value: "slow suite"}}, []string{"se.toml"}); err != nil {
		t.Fatal(err)
	}
	_, _ = g.CommitEmpty("land work", sio.Trailers{{Key: "SE-Landing", Value: "1"}, {Key: "SE-Chat-Setting", Value: "rule.des-004.on=false"}})
	a, out := release(x, "n\n")
	want := "0.1.0 (first release): 1 landings; passes: all checks, release suite (no tests); project settings off default: " +
		"rule.tst-002.level = warning (since 1 Jan, by the person: reason slow suite); chat settings: ignored, checks run " +
		"again with project settings; landings under chat settings since the last tag: 1 (landing 1: rule.des-004.on=false); " +
		"high risks: none. Tag? [y/N] "
	if a.Kind != cli.Done || a.Result != "no tag" || out != want {
		t.Fatalf("got %+v\n%q", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Fatalf("tags %v", tags)
	}
	if a, _ = release(x, "y\n"); a.Result != "tagged v0.1.0; no remote: the tag stays local" {
		t.Fatalf("got %+v", a)
	}
	if a, _ = release(x, "y\n"); a.Kind != cli.Refusal || a.Note.Cause != "nothing to release: no commit since v0.1.0" {
		t.Fatalf("got %+v", a)
	}
	commit(t, tree, g, "notes/a.txt", "feat: a")
	a, out = release(x, "y\n")
	if !strings.HasPrefix(out, "0.2.0 (minor): 0 landings;") || a.Result != "tagged v0.2.0; no remote: the tag stays local" ||
		len(a.Warnings) != 1 || !strings.HasPrefix(a.Warnings[0].Cause, "git-cliff did not run (not taught: git-cliff --bumped-version)") {
		t.Fatalf("got %+v\n%q", a, out)
	}
}

// C32 error 1 (F16): an open warning gives no tag, with the finding.
func TestReleaseOpenWarning(t *testing.T) {
	x, _, g, _ := releaseWorld(t)
	if err := checks.Apply(x, []api.Finding{{Rule: "doc-003", Path: "se.toml", Line: 1, Severity: "warning", Cause: "main point late", Remedy: "put the main point first"}}); err != nil {
		t.Fatal(err)
	}
	a, out := release(x, "y\n")
	if a.Kind != cli.Refusal || out != "" || a.Note.Cause != "no tag: 1 open finding: doc-003 warning in se.toml:1 (main point late)" ||
		a.Note.Remedy != "put the main point first; then se release" {
		t.Fatalf("got %+v %q", a, out)
	}
	if tags, _ := g.Tags(); len(tags) != 0 {
		t.Fatalf("tags %v", tags)
	}
}

// Q9: a rule a chat switched off still finds its breach at release, and a release off the default branch is refused.
func TestReleaseChecksWithProjectSettings(t *testing.T) {
	x, tree, g, _ := releaseWorld(t)
	_ = tree.Seed(".se/sessions/c1.toml", []byte("rule.des-004.on = false\n"))
	x.Env["SE_CHAT_ID"] = "c1"
	commit(t, tree, g, "ch6/contracts.json", "x")
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	if _, err := g.Commit("contracts", nil, []string{"ch6/contracts.json"}); err != nil {
		t.Fatal(err)
	}
	if a, _ := release(x, "y\n"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "des-004 error in ch6/contracts.json:1 (C1 has no users)") {
		t.Fatalf("got %+v", a)
	}
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {}}`+"\n"))
	if _, err := g.Commit("fix: contracts", nil, []string{"ch6/contracts.json"}); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	if a, _ := release(x, "y\n"); a.Kind != cli.Refusal || a.Note.Cause != "not on main: a release tags main" {
		t.Fatalf("got %+v", a)
	}
}

// The version: git-cliff's when it runs, else the Conventional Commits types since the last tag.
func TestNextVersion(t *testing.T) {
	p := programs.NewFake()
	msgs := func(ms ...string) []sio.Commit {
		var cs []sio.Commit
		for _, m := range ms {
			cs = append(cs, sio.Commit{Message: m})
		}
		return cs
	}
	for _, c := range []struct {
		since      []sio.Commit
		want, kind string
	}{
		{msgs("chore: tidy", "land work"), "1.2.4", "patch"},
		{msgs("fix: a", "feat(cli): b"), "1.3.0", "minor"},
		{msgs("feat!: drop c", "fix: a"), "2.0.0", "major"},
		{msgs("fix: a\n\nBREAKING CHANGE: the flag is gone"), "2.0.0", "major"},
	} {
		if v, kind, note := nextVersion(p, "v1.2.3", c.since); v != c.want || kind != c.kind || note == nil {
			t.Errorf("%v: %s %s %v", c.since, v, kind, note)
		}
	}
	p.Teach("git-cliff --bumped-version", sio.Result{Stdout: "v1.4.0\n", Stderr: " INFO  git_cliff > Bumping...\n"})
	if v, kind, note := nextVersion(p, "v1.2.3", msgs("fix: a")); v != "1.4.0" || kind != "minor" || note != nil {
		t.Errorf("git-cliff: %s %s %v", v, kind, note)
	}
}

// lastTag finds the newest version tag on HEAD's history; other tags do not count.
func TestLastTag(t *testing.T) {
	log := []sio.Commit{{ID: "c3"}, {ID: "c2"}, {ID: "c1"}}
	tags := []sio.Tag{{Name: "v0.9.0", ID: "c1"}, {Name: "v1.0.0", ID: "c2"}, {Name: "nightly", ID: "c3"}, {Name: "v2.0.0", ID: "other"}}
	if last, since := lastTag(tags, log); last != "v1.0.0" || len(since) != 1 || since[0].ID != "c3" {
		t.Fatalf("%s %v", last, since)
	}
}
