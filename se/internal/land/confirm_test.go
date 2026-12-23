package land

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/vc"
)

// byAgent runs se release as an agent does: with no terminal.
func byAgent(x sio.IO) (cli.Answer, string) {
	var out bytes.Buffer
	a := Release(x, schema(), cli.Term{Out: &out})
	return a, out.String()
}

// A commit says nothing about the yes of the person, for an agent can write each word of it: by git commit -m or -F, or in a
// merge. An agent releases nothing with it, and a person in a terminal still gets the question.
// serves: F15.e, F64.a, F64.c
func TestNoCommitBlessesARelease(t *testing.T) {
	for _, way := range []string{"a message written by hand", "a commit with trailers", "a merge"} {
		x, tree, g, _ := releaseWorld(t)
		commit(t, tree, g, ".flow/flow.html", "the flow tool")
		main, err := g.Head("main")
		if err != nil {
			t.Fatal(err)
		}
		ts := sio.Trailers{{Key: vc.TrailerIssue, Value: "acme/rig#9"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-22T10:00:00Z"},
			{Key: vc.TrailerStep, Value: "release-0.1.0"}, {Key: vc.TrailerInputs, Value: main.ID}, {Key: vc.TrailerOutput, Value: "0123456789ab"}}
		switch way {
		case "a message written by hand":
			said := "Join work/release-0.1.0\n"
			for _, tr := range ts {
				said += "\n" + tr.Key + ": " + tr.Value
			}
			_, err = g.CommitEmpty(said, nil)
		case "a commit with trailers":
			_, err = g.CommitEmpty("Join work/release-0.1.0", ts)
		default:
			if err = g.CheckoutNew("work/release-0.1.0"); err == nil {
				_, err = g.CommitEmpty("the question", nil)
			}
			if err == nil {
				err = g.Checkout("main")
			}
			if err == nil {
				_, _, err = g.Merge("work/release-0.1.0", "Join work/release-0.1.0", ts)
			}
		}
		if err != nil {
			t.Fatalf("%s: %v", way, err)
		}
		for _, terminal := range []bool{false, true} {
			var out bytes.Buffer
			term := cli.Term{Out: &out}
			if terminal {
				term.In = strings.NewReader("n\n")
			}
			a := Release(x, schema(), term)
			if want := map[bool]string{false: "needs the yes of a person; the person runs se release in a terminal", true: "no push, no tag"}[terminal]; a.Kind != cli.Done || !strings.Contains(a.Result, want) {
				t.Errorf("%s, a terminal %v: %+v; want %q", way, terminal, a, want)
			}
			if strings.Contains(out.String(), "Push and tag?") != terminal {
				t.Errorf("%s, a terminal %v: %q; only a terminal gets the question, and it always does", way, terminal, out.String())
			}
		}
		if tags, _ := g.Tags(); len(tags) != 0 {
			t.Errorf("%s: the tags %v; want none", way, tags)
		}
	}
}

// hosted is the issue #9 of o/r on GitHub, as the command comments of se-flow gives it.
type hosted struct {
	body     string
	comments []map[string]any
	old      bool   // se-flow has no such command
	down     bool   // GitHub does not answer
	repo     string // "": o/r
}

// flow lets node run a se-flow that gives the issue.
func (h *hosted) flow(t *testing.T, s *shop) {
	t.Helper()
	s.commit(t, ".flow/flow.html", "the flow tool", "the flow tool")
	s.programs.TeachProgram("node", func(args []string, _ string) sio.Result {
		switch strings.Join(args, " ") {
		case ".flow/flow.html manifest --json":
			if h.old {
				return sio.Result{Stdout: `{"commands":[{"name":"moves"}]}`}
			}
			return sio.Result{Stdout: `{"commands":[{"name":"moves"},{"name":"comments"}]}`}
		case ".flow/flow.html comments 9 --json":
			if h.down {
				return sio.Result{Exit: 1, Stderr: "flow: comments: GitHub does not answer\n"}
			}
			repo := h.repo
			if repo == "" {
				repo = "O/r"
			}
			b, _ := json.Marshal(map[string]any{"repo": repo, "number": 9, "body": h.body, "comments": h.comments})
			return sio.Result{Stdout: string(b)}
		}
		t.Errorf("node ran %q", args)
		return sio.Result{Exit: 1}
	})
}

// answers adds an answer as the page writes it for the owner; change makes another one of it.
func (h *hosted) answers(act string, change func(c map[string]any)) {
	sum := sha256.Sum256([]byte(h.body))
	at := []string{"2026-12-22T10:00:00Z", "2026-12-22T11:00:00Z", "2026-12-22T12:00:00Z"}[len(h.comments)]
	c := map[string]any{"author_association": "OWNER", "user": map[string]any{"type": "User", "login": "kim"}, "performed_via_github_app": nil,
		"created_at": at, "updated_at": at,
		"body": `<!-- se:answer {"v":1,"tab":"output","act":"` + act + `","body_sha256":"` + hex.EncodeToString(sum[:]) + `"} -->` + "\n**Blessed** (design output)\n"}
	if change != nil {
		change(c)
	}
	h.comments = append(h.comments, c)
}

// askedFor lets an agent ask for the release: SE writes the issue, and the flow takes it in and merges its branch.
func askedFor(t *testing.T) (*shop, *hosted, func() int) {
	t.Helper()
	s, h := newShop(t, "../down"), &hosted{}
	h.flow(t, s)
	a, out := byAgent(s.x)
	m := regexp.MustCompile(`git push origin (\w+):refs/heads/work/release-0\.1\.0,`).FindStringSubmatch(a.Result)
	tags := func() int { ts, _ := s.git.Tags(); return len(ts) }
	if a.Kind != cli.Done || m == nil || strings.Contains(out, "Push and tag?") || tags() != 0 || s.builds != 0 {
		t.Fatalf("the question: %+v %q, %d tags, %d builds", a, out, tags(), s.builds)
	}
	text, err := s.tree.Read(".se/issues/release-0.1.0.md")
	for _, want := range []string{"template: step\nid: release-0.1.0\nstep: release-0.1.0\n", "\n- passes: all checks\n", "after the tag, its files and pages go to: ../down", "Bottom line: bless this"} {
		if err != nil || !strings.Contains(string(text), want) {
			t.Errorf("no %q in the issue: %v\n%s", want, err, text)
		}
	}
	h.body = string(text)
	joins(t, s, m[1])
	return s, h, tags
}

// joins merges the commit of the question into main as the flow does, with the lines that name the issue.
func joins(t *testing.T, s *shop, c string) {
	t.Helper()
	ts := sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#9"}, {Key: vc.TrailerBlessed, Value: "kim 2026-12-22T10:00:00Z"}, {Key: vc.TrailerStep, Value: "release-0.1.0"}}
	if _, conflicts, err := s.git.Merge(c, "Join work/release-0.1.0", ts); err != nil || len(conflicts) > 0 {
		t.Fatal(err, conflicts)
	}
}

// The owner blesses the release on its issue, such as from the phone: SE reads the yes at GitHub, and the same command releases
// that content with no question. The places get it too. One bless is good for one release.
// serves: F15.e, F15.f, IF4.c, F64.a
func TestTheOwnersBlessOnGitHubReleases(t *testing.T) {
	s, h, tags := askedFor(t)
	h.answers("bless", nil)
	h.comments = append(h.comments, map[string]any{"author_association": "NONE", "user": map[string]any{"type": "User"}, "created_at": "2026-12-23T10:00:00Z",
		"updated_at": "2026-12-23T10:00:00Z", "body": `<!-- se:answer {"tab":"output","act":"send-back"} -->`}) // a stranger answers nothing
	a, out := byAgent(s.x)
	if a.Kind != cli.Done || tags() != 1 || !strings.Contains(a.Result, "; published to ../down") || !strings.Contains(out, "the person blessed 0.1.0") || strings.Contains(out, "Push and tag?") {
		t.Fatalf("after the bless: %+v %q", a, out)
	}
	if a, _ := byAgent(s.x); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "nothing to release") || tags() != 1 {
		t.Errorf("released twice: %+v", a)
	}
}

// Everything else on GitHub is no yes: SE releases nothing, says why, and asks no second time.
// serves: F15.e, F64.a, F64.c
func TestWhatIsNoBlessOnGitHub(t *testing.T) {
	bless := func(change func(c map[string]any)) func(*hosted) {
		return func(h *hosted) { h.answers("bless", change) }
	}
	for name, c := range map[string]struct {
		does func(h *hosted)
		says string
	}{
		"no answer":          {func(*hosted) {}, "issue #9 has no answer yet"},
		"GitHub is away":     {func(h *hosted) { h.answers("bless", nil); h.down = true }, "GitHub did not say who blessed 0.1.0 (se-flow ended with exit 1: flow: comments: GitHub does not answer)"},
		"another repository": {func(h *hosted) { h.answers("bless", nil); h.repo = "x/y" }, "se-flow answered with x/y#9"},
		"through an app":     {bless(func(c map[string]any) { c["performed_via_github_app"] = map[string]any{"slug": "claude"} }), "was not written by the owner themselves"},
		"by a session": {bless(func(c map[string]any) {
			c["body"] = strings.Replace(c["body"].(string), `"act"`, `"by":"session","act"`, 1)
		}), "was not written by the owner themselves"},
		"by a collaborator":      {bless(func(c map[string]any) { c["author_association"] = "COLLABORATOR" }), "was not written by the owner themselves"},
		"by a bot":               {bless(func(c map[string]any) { c["user"] = map[string]any{"type": "Bot"} }), "was not written by the owner themselves"},
		"edited later":           {bless(func(c map[string]any) { c["updated_at"] = "2026-12-22T10:00:01Z" }), "was edited after it was written"},
		"with changes":           {func(h *hosted) { h.answers("bless-with-changes", nil) }, "is no plain bless of its output, but bless-with-changes"},
		"sent back later":        {func(h *hosted) { h.answers("bless", nil); h.answers("send-back", nil) }, "is no plain bless of its output, but send-back"},
		"of the input":           {bless(func(c map[string]any) { c["body"] = strings.Replace(c["body"].(string), `"output"`, `"input"`, 1) }), "but bless of the input"},
		"a record that is none":  {bless(func(c map[string]any) { c["body"] = "<!-- se:answer bless -->" }), "cannot be read"},
		"the text changed after": {func(h *hosted) { h.answers("bless", nil); h.body += "one more line\n" }, "the text of issue #9 changed after its bless"},
		"another version": {func(h *hosted) {
			h.body = strings.ReplaceAll(h.body, "release-0.1.0", "release-0.0.9")
			h.answers("bless", nil)
		}, "issue #9 is not the question of release-0.1.0"},
		"another commit": {func(h *hosted) {
			h.body = regexp.MustCompile(`the content of \w{40}`).ReplaceAllString(h.body, "the content of "+strings.Repeat("0", 40))
			h.answers("bless", nil)
		}, "issue #9 is about the commit 0000000, which is not here"},
		"two commits": {func(h *hosted) {
			h.body += "the content of " + strings.Repeat("0", 40) + " passed every check\n"
			h.answers("bless", nil)
		}, "issue #9 is not the question of release-0.1.0"},
	} {
		s, h, tags := askedFor(t)
		c.does(h)
		if a, _ := byAgent(s.x); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.says) || a.Note.Remedy == "" || tags() != 0 {
			t.Errorf("%s: %+v, %d tags; want %q", name, a, tags(), c.says)
		}
	}
}

// The content changed after the bless: the person saw another one, so SE asks again, on a new issue. A line that names an issue
// of another repository releases nothing, whoever blessed it there.
// serves: F15.e, F64.a
func TestABlessIsForItsContentAndItsProject(t *testing.T) {
	s, h, tags := askedFor(t)
	h.answers("bless", nil)
	s.commit(t, "notes/a.txt", "a", "fix: a")
	if a, _ := byAgent(s.x); a.Kind != cli.Done || !strings.Contains(a.Result, ":refs/heads/work/release-0.1.0.2,") || tags() != 0 {
		t.Errorf("another content: %+v", a)
	}
	s, h, tags = askedFor(t)
	h.answers("bless", nil)
	if _, err := s.git.CommitEmpty("Join work/release-0.1.0", sio.Trailers{{Key: vc.TrailerIssue, Value: "mallory/r#9"}, {Key: vc.TrailerStep, Value: "release-0.1.0"}}); err != nil {
		t.Fatal(err)
	}
	if a, _ := byAgent(s.x); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "mallory/r#9 is no issue of this project") || tags() != 0 {
		t.Errorf("another repository: %+v", a)
	}
}

// With a se-flow that cannot give the comments, no issue is asked for: it would have no end.
// serves: F15.e
func TestAnOldFlowAsksForNoIssue(t *testing.T) {
	s, h := newShop(t, ""), &hosted{old: true}
	h.flow(t, s)
	if a, _ := byAgent(s.x); a.Kind != cli.Done || !strings.Contains(a.Result, "the person runs se release in a terminal") {
		t.Errorf("%+v", a)
	}
}
