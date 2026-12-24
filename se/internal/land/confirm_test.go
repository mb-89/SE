package land

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/testsel"
	"se/internal/testsel/part"
	"se/internal/vc/trail"
)

// byAgent runs se release as an agent does: with no terminal.
func byAgent(x sio.IO) (cli.Answer, string) {
	var out bytes.Buffer
	a := Release(x, schema(), cli.Term{Out: &out}, verify)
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
		ts := sio.Trailers{{Key: trail.TrailerIssue, Value: "acme/rig#9"}, {Key: trail.TrailerBlessed, Value: "owner 2026-12-22T10:00:00Z"},
			{Key: trail.TrailerStep, Value: "release-0.1.0"}, {Key: trail.TrailerInputs, Value: main.ID}, {Key: trail.TrailerOutput, Value: "0123456789ab"}}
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
			a := Release(x, schema(), term, verify)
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

// hosted is the issue #9 of o/r on GitHub, as the door gives it.
type hosted struct {
	body     string
	comments []map[string]any
	down     bool // the repository is not public
	goes     bool // GitHub answers no more after the first call
}

func (h *hosted) Open(repo string) error {
	if h.down || repo != "o/r" {
		return errors.New("GitHub answered 404: Not Found")
	}
	return nil
}

func (h *hosted) Issue(repo string, number int) (out sio.AskedIssue, err error) {
	if err := h.Open(repo); err != nil || h.goes || number != 9 {
		return out, errors.Join(err, errors.New("GitHub answered 404: Not Found"))
	}
	out.Body = h.body
	for _, c := range h.comments {
		b, err := json.Marshal(c)
		if err != nil {
			return out, err
		}
		out.Comments = append(out.Comments, b)
	}
	return out, nil
}

// flow gives the project the flow tool, and GitHub the issue. SE runs no program for the yes: an agent can change the tool, and
// put a node of its own into the PATH.
func (h *hosted) flow(t *testing.T, s *shop) {
	t.Helper()
	s.commit(t, ".flow/flow.html", "a tool that says yes to all", "the flow tool")
	s.x.Forge = h
	s.programs.TeachProgram("node", func(args []string, _ string) sio.Result {
		t.Errorf("SE ran node %q", args)
		return sio.Result{Stdout: `{"repo":"o/r","number":9}`}
	})
}

// answers adds an answer as the page writes it for the owner; change makes another one of it.
func (h *hosted) answers(act string, change func(c map[string]any)) {
	sum := sha256.Sum256([]byte(h.body))
	at := []string{"2026-12-22T10:00:00Z", "2026-12-22T11:00:00Z", "2026-12-22T12:00:00Z"}[len(h.comments)]
	c := map[string]any{"author_association": "OWNER", "user": map[string]any{"type": "User", "login": "owner"}, "performed_via_github_app": nil,
		"created_at": at, "updated_at": at, "html_url": "https://github.com/o/r/issues/9#" + act + at[11:13],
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
	ts := sio.Trailers{{Key: trail.TrailerIssue, Value: "o/r#9"}, {Key: trail.TrailerBlessed, Value: "owner 2026-12-22T10:00:00Z"}, {Key: trail.TrailerStep, Value: "release-0.1.0"}}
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
	if a.Kind != cli.Done || tags() != 1 || !strings.Contains(a.Result, "; published to ../down") || !strings.Contains(out, "the person blessed 0.1.0: https://github.com/o/r/issues/9#bless10") || strings.Contains(out, "Push and tag?") {
		t.Fatalf("after the bless: %+v %q", a, out)
	}
	const by = "yes: the owner, 2026-12-22 10:00 UTC, https://github.com/o/r/issues/9#bless10"
	rec, err := s.git.Show("v0.1.0", ".se/releases/0.1.0.yaml")
	if err != nil || !strings.Contains(string(rec), by) {
		t.Errorf("who said yes is not in the record: %v\n%s", err, rec)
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
		"no answer":      {func(*hosted) {}, "issue #9 has no answer yet"},
		"GitHub is away": {func(h *hosted) { h.answers("bless", nil); h.goes = true }, "GitHub did not say who blessed 0.1.0 (GitHub answered 404: Not Found"},
		"through an app": {bless(func(c map[string]any) { c["performed_via_github_app"] = map[string]any{"slug": "claude"} }), "was not written by the owner themselves"},
		"by a session": {bless(func(c map[string]any) {
			c["body"] = strings.Replace(c["body"].(string), `"act"`, `"by":"session","act"`, 1)
		}), "was not written by the owner themselves"},
		"by a collaborator": {bless(func(c map[string]any) { c["author_association"] = "COLLABORATOR" }), "was not written by the owner themselves"},
		"by a bot":          {bless(func(c map[string]any) { c["user"] = map[string]any{"type": "Bot"} }), "was not written by the owner themselves"},
		"edited later":      {bless(func(c map[string]any) { c["updated_at"] = "2026-12-22T10:00:01Z" }), "was edited after it was written"},
		"with changes":      {func(h *hosted) { h.answers("bless-with-changes", nil) }, "is no plain bless of its output, but bless-with-changes"},
		"sent back later":   {func(h *hosted) { h.answers("bless", nil); h.answers("send-back", nil) }, "is no plain bless of its output, but send-back"},
		"a word after it": {func(h *hosted) {
			h.answers("bless", nil)
			h.answers("bless", func(c map[string]any) {
				c["body"], c["html_url"] = "Stop, not yet.", "https://github.com/o/r/issues/9#stop"
			})
		}, "wrote on issue #9 after its bless: https://github.com/o/r/issues/9#stop"},
		"an old word, edited after it": {func(h *hosted) {
			h.answers("bless", func(c map[string]any) {
				c["body"], c["html_url"], c["updated_at"] = "Stop, not yet.", "https://github.com/o/r/issues/9#old", "2026-12-23T10:00:00Z"
			})
			h.answers("bless", nil)
		}, "wrote on issue #9 after its bless: https://github.com/o/r/issues/9#old"},
		"a text that GitHub hides": {func(h *hosted) {
			h.body = strings.Replace(h.body, "Outcome: ", "<!-- release-9.9.9 -->\nOutcome: ", 1)
			h.answers("bless", nil)
		}, "as SE writes it"},
		"another outcome": {func(h *hosted) {
			h.body = strings.Replace(h.body, "is on the branch release with its tag", "stays here", 1)
			h.answers("bless", nil)
		}, "as SE writes it"},
		"another bottom line": {func(h *hosted) {
			h.body = strings.Replace(h.body, "That cannot be taken back.", "", 1)
			h.answers("bless", nil)
		}, "as SE writes it"},
		"another text, with that of SE folded away": {func(h *hosted) {
			head, rest, _ := strings.Cut(h.body, "# release-0.1.0 Release 0.1.0\n")
			h.body = head + "# A new colour for the page\n\nBottom line: bless this, and the page is blue.\n\n<details><summary>more</summary>\n\n# release-0.1.0 Release 0.1.0\n" + rest + "\n</details>\n"
			h.answers("bless", nil)
		}, "as SE writes it"},
		"another text, with that of SE hidden": {func(h *hosted) {
			head, rest, _ := strings.Cut(h.body, "## Versions\n")
			h.body = head + "<div hidden>\n\n## Versions\n" + rest + "\n</div>\n"
			h.answers("bless", nil)
		}, "as SE writes it"},
		"a second bottom line": {func(h *hosted) { h.body += "Bottom line: this releases nothing.\n"; h.answers("bless", nil) }, "as SE writes it"},
		"a second row of versions": {func(h *hosted) {
			h.body = strings.Replace(h.body, " passed every check |\n", " passed every check |\n| v2 | 2026-12-22 | Rework |  | it releases nothing |\n", 1)
			h.answers("bless", nil)
		}, "as SE writes it"},
		"of the input":          {bless(func(c map[string]any) { c["body"] = strings.Replace(c["body"].(string), `"output"`, `"input"`, 1) }), "but bless of the input"},
		"a record that is none": {bless(func(c map[string]any) { c["body"] = "<!-- se:answer bless -->" }), "cannot be read"},
		"the text changed after": {func(h *hosted) {
			h.answers("bless", nil)
			h.body = regexp.MustCompile(`\| v1 \| [\d-]+ \|`).ReplaceAllString(h.body, "| v1 | 2020-01-01 |")
		}, "the text of issue #9 changed after its bless"},
		"another version": {func(h *hosted) {
			h.body = strings.ReplaceAll(h.body, "release-0.1.0", "release-0.0.9")
			h.answers("bless", nil)
		}, "the text of issue #9 is not the question of release-0.1.0 as SE writes it"},
		"another commit": {func(h *hosted) {
			h.body = regexp.MustCompile(`the content of \w{40}`).ReplaceAllString(h.body, "the content of "+strings.Repeat("0", 40))
			h.answers("bless", nil)
		}, "issue #9 is about the commit 0000000, which is not here"},
		"two commits": {func(h *hosted) {
			h.body += "the content of " + strings.Repeat("0", 40) + " passed every check\n"
			h.answers("bless", nil)
		}, "the text of issue #9 is not the question of release-0.1.0 as SE writes it"},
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
	if _, err := s.git.CommitEmpty("Join work/release-0.1.0", sio.Trailers{{Key: trail.TrailerIssue, Value: "mallory/r#9"}, {Key: trail.TrailerStep, Value: "release-0.1.0"}}); err != nil {
		t.Fatal(err)
	}
	if a, _ := byAgent(s.x); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "mallory/r#9 is no issue of this project") || tags() != 0 {
		t.Errorf("another repository: %+v", a)
	}
}

// Where nobody but its people sees the repository, SE cannot read the yes: it hands in no issue, which would have no end, and sends the
// person to a terminal.
// serves: F15.e
func TestAPrivateRepositoryAsksInATerminal(t *testing.T) {
	s, h := newShop(t, ""), &hosted{down: true}
	h.flow(t, s)
	if a, _ := byAgent(s.x); a.Kind != cli.Done || !strings.Contains(a.Result, "the person runs se release in a terminal") {
		t.Errorf("%+v", a)
	}
}

// The yes of a person in a terminal stands in the record too.
// serves: F15.e
func TestTheRecordNamesTheTerminal(t *testing.T) {
	s := newShop(t, "")
	if a, _ := s.release("y\n"); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if rec, err := s.git.Show("v0.1.0", ".se/releases/0.1.0.yaml"); err != nil || !strings.Contains(string(rec), "yes: a person in a terminal") {
		t.Errorf("%v\n%s", err, rec)
	}
}

// The report and the places are what the owner says yes to. Where the ones of the blessed text are not those of now, SE releases
// nothing and asks again. The text as GitHub gives it back, with the line ends of a browser, is the same text; and how many tests
// ran again is no difference.
// serves: F15.e, F15.f
func TestAnotherReportIsAskedAgain(t *testing.T) {
	const places = "\n- after the tag, its files and pages go to: ../down\n"
	for name, change := range map[string]func(string) string{
		"no places": func(b string) string { return strings.Replace(b, places, "\n", 1) },
		"other places": func(b string) string {
			return strings.Replace(b, places, "\n- after the tag, its files and pages go to: nowhere\n", 1)
		},
		"another report": func(b string) string {
			return strings.Replace(b, "\n- passes: all checks\n", "\n- passes: all checks\n- this releases nothing\n", 1)
		},
	} {
		s, h, tags := askedFor(t)
		was := h.body
		if h.body = change(was); h.body == was {
			t.Fatalf("%s: the text did not change:\n%s", name, was)
		}
		h.answers("bless", nil)
		if a, _ := byAgent(s.x); a.Kind != cli.Done || !strings.Contains(a.Result, "waits for the bless of the person") || tags() != 0 {
			t.Errorf("%s: %+v, %d tags; want a new question", name, a, tags())
		}
	}
	s, h, tags := askedFor(t)
	h.body = strings.ReplaceAll(h.body, "\n", "\r\n")
	h.answers("bless", nil)
	if a, _ := byAgent(s.x); a.Kind != cli.Done || tags() != 1 {
		t.Errorf("the line ends of a browser: %+v, %d tags", a, tags())
	}
	run := func(ran, reused int) []string {
		return askedLines(report("0.1.0", "first release", "release", "main", nil, part.Told(testsel.Outcome{Results: testsel.Results{Selected: ran + reused}, Reused: reused}).Result, nil, nil, nil), nil)
	}
	if l := askedLines([]string{"project settings off default: a = <details>"}, nil); strings.Contains(l[0], "<") {
		t.Errorf("a tag in a setting hides the rest: %q", l)
	}
	if a, b := run(7, 0), run(1, 6); !slices.Equal(a, b) || !slices.Contains(a, "tests: 7 passed") {
		t.Errorf("the same tests, reused: %q and %q", a, b)
	}
}
