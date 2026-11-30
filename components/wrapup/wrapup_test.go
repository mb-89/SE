package wrapup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	publiccheck "se/components/public-check"
	"slices"
	"strings"
	"testing"
	"time"
)

// seRoot is SE's checkout this package lives in, whose templates the report fills.
var seRoot, _ = filepath.Abs(filepath.Join("..", ".."))

// profile is a user profile path, built from parts so no tracked file holds the value the public
// check refuses.
var profile = "/" + "home" + "/alice"

// doors are the fakes behind a session's doors: the programs it runs (the public check, gh,
// deliver) and git, each call recorded. The public check refuses a report that holds a user
// profile path, as the public list's `user-profile-path` does.
type doors struct {
	programs [][]string
	git      [][]string
	gh       bool // gh is usable
	worktree string
	posted   []string // the bodies gh posted
}

// check stands in for the public check, which the component's own tests hold
// (components/public-check): it refuses a report holding the profile path, naming its place.
func (d *doors) check(o *publiccheck.Options, out io.Writer) int {
	d.programs = append(d.programs, []string{"se", "public-check", "--built", o.Built})
	data, _ := os.ReadFile(o.Built)
	if strings.Contains(string(data), profile) {
		io.WriteString(out, "built:report.md:2:5: user-profile-path\npublic-check: FAILED with 1 hit(s)\n")
		return 1
	}
	io.WriteString(out, "public-check: passed\n")
	return 0
}

func (d *doors) run(_ context.Context, _ string, argv []string) (string, string, int, error) {
	d.programs = append(d.programs, argv)
	script := ""
	if len(argv) > 6 {
		script = filepath.Base(argv[6])
	}
	switch {
	case argv[0] == "gh" && argv[1] == "auth":
		if d.gh {
			return "", "", 0, nil
		}
		return "", "not logged in", 1, nil
	case argv[0] == "gh" && argv[1] == "issue":
		body, _ := os.ReadFile(argv[len(argv)-1])
		d.posted = append(d.posted, string(body))
		return "https://example.com/alice/project/issues/" + argv[3] + "#issuecomment-1\n", "", 0, nil
	case script == "work_tickets.py":
		return "Delivered: PR #7\n", "", 0, nil
	}
	return "", "unknown program", 127, nil
}

func (d *doors) runGit(_ context.Context, dir string, args ...string) (string, error) {
	d.git = append(d.git, append([]string{dir}, args...))
	switch strings.Join(args[:2], " ") {
	case "rev-parse --verify":
		return "0123\n", nil
	case "worktree list":
		return "worktree /work/project\nHEAD 0123\nbranch refs/heads/main\n\n" +
			"worktree " + d.worktree + "\nHEAD 0123\nbranch refs/heads/landed-work\n\n" +
			"worktree /work/project.worktrees/live\nHEAD 4567\nbranch refs/heads/live-work\n", nil
	case "merge-base --is-ancestor":
		if args[2] == "refs/heads/live-work" {
			return "", errors.New("exit status 1")
		}
		return "", nil
	case "status --porcelain":
		return "", nil
	case "worktree remove", "branch -d":
		return "", nil
	case "branch --show-current":
		return "session-branch\n", nil
	case "for-each-ref --format=%(refname:short)":
		return "main\nsession-branch\nlanded-work\nold-claim\n", nil
	}
	return "", errors.New("fake git: no " + strings.Join(args, " "))
}

func session(t *testing.T, kind string) (Env, *doors) {
	t.Helper()
	d := &doors{gh: true, worktree: "/work/project.worktrees/landed"}
	root := t.TempDir()
	e := Env{Root: root, SE: seRoot, Session: "session_" + kind, Kind: kind, Run: d.run, Git: d.runGit, PublicCheck: d.check,
		Now: func() time.Time { return time.Date(2026, 11, 29, 18, 0, 0, 0, time.UTC) }, Out: &bytes.Buffer{}}
	return e, d
}

func hear(t *testing.T, e Env, tool string, input map[string]any, response string) {
	t.Helper()
	raw, _ := json.Marshal(response)
	if err := Hear(e, Payload{Session: e.Session, Tool: tool, Input: input, Response: raw}); err != nil {
		t.Fatal(err)
	}
}

// Ending a fake session of each kind writes its field report where its kind's goes and leaves
// no branch, worktree or note of its own behind; the sessions it created are named to archive.
func TestASessionOfEachKindEndsWithItsReportAndLeavesNothingBehind(t *testing.T) {
	for _, kind := range Kinds {
		t.Run(kind, func(t *testing.T) {
			e, d := session(t, kind)
			if err := e.Note("The suite waited on a lock for a minute."); err != nil {
				t.Fatal(err)
			}
			hear(t, e, "mcp__github__issue_write", map[string]any{"owner": "alice", "repo": "project",
				"method": "update", "issue_number": float64(12), "state": "closed"}, "")
			hear(t, e, "mcp__claude-code-remote__create_session", map[string]any{}, `{"session_id":"session_child1"}`)
			done, err := e.Cleanup(context.Background(), 0, "alice/project", false)
			if err != nil {
				t.Fatal(err)
			}
			if kind == "worker" {
				if !slices.ContainsFunc(d.programs, func(a []string) bool { return slices.Contains(a, "deliver") }) {
					t.Fatalf("a worker's report is deliver's, ran %v", d.programs)
				}
			} else {
				posted := d.programs[len(d.programs)-1]
				if want := []string{"gh", "issue", "comment", "12", "--repo", "alice/project"}; !slices.Equal(posted[:6], want) {
					t.Fatalf("posted %v, want %v", posted, want)
				}
				if body := d.posted[len(d.posted)-1]; !strings.HasPrefix(body, "Field report of the "+kind+" session session_"+kind+", 2026-11-29:\n- The suite waited") {
					t.Fatalf("report %q", body)
				}
			}
			if !slices.Equal(done.Worktrees, []string{"/work/project.worktrees/landed"}) {
				t.Fatalf("worktrees removed %v: the live one stays, the landed one goes", done.Worktrees)
			}
			if !slices.Equal(done.Branches, []string{"landed-work", "old-claim"}) {
				t.Fatalf("branches removed %v: main, the current one and those out in a worktree kept stay", done.Branches)
			}
			if !slices.Equal(done.Sessions, []string{"session_child1"}) || !done.Notes {
				t.Fatalf("cleanup %+v", done)
			}
			if _, err := os.Stat(e.Dir()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the session's notes are left behind: %v", err)
			}
		})
	}
}

// A report that holds a private term is refused by the public check before anything is posted,
// and a cleanup by hand then removes nothing.
func TestAReportHoldingAPrivateTermIsRefusedAndNothingIsPosted(t *testing.T) {
	e, d := session(t, "integrator")
	if err := e.Note("Ran it from " + profile + "/project by hand."); err != nil {
		t.Fatal(err)
	}
	_, err := e.Cleanup(context.Background(), 12, "alice/project", false)
	if err == nil || !strings.Contains(err.Error(), "the public check refuses the report, so nothing was posted") ||
		!strings.Contains(err.Error(), "user-profile-path") {
		t.Fatalf("got %v", err)
	}
	for _, argv := range d.programs {
		if argv[0] == "gh" && argv[1] == "issue" {
			t.Fatalf("posted after a refusal: %v", argv)
		}
	}
	if len(d.git) != 0 {
		t.Fatalf("a refused cleanup removed: %v", d.git)
	}
	if notes, _ := e.Notes(); len(notes) != 1 {
		t.Fatalf("the notes went: %v", notes)
	}
	// From the hook, the refused report keeps the notes and the cleanup goes on.
	done, err := e.Cleanup(context.Background(), 12, "alice/project", true)
	if err != nil || done.Notes || !strings.HasPrefix(done.Report, "Field report not posted:") {
		t.Fatalf("hook cleanup %+v %v", done, err)
	}
}

func TestTheReportGoesOnTheLastIssueClosedElseTheLastFiledOrCommentedOn(t *testing.T) {
	r := Record{Events: []Event{{Filed, Ref{"a/b", 3}}, {Closed, Ref{"a/b", 4}}, {Commented, Ref{"a/b", 5}}}}
	for kind, want := range map[string]int{"se": 4, "integrator": 4, "retro": 4} {
		if got, err := Target(kind, 0, "a/b", r); err != nil || got.Number != want {
			t.Fatalf("%s: %v %v", kind, got, err)
		}
	}
	unclosed := Record{Events: []Event{{Commented, Ref{"a/b", 5}}, {Filed, Ref{"a/b", 6}}}}
	if got, err := Target("se", 0, "a/b", unclosed); err != nil || got.Number != 6 {
		t.Fatalf("se: %v %v", got, err)
	}
	if _, err := Target("integrator", 0, "a/b", unclosed); !errors.Is(err, ErrNoTarget) {
		t.Fatalf("an integrator that closed none has no issue: %v", err)
	}
	if got, _ := Target("integrator", 9, "a/b", unclosed); got.Number != 9 {
		t.Fatalf("--issue wins: %v", got)
	}
}

func TestWithoutGhTheReportIsCheckedAndPrintedAsAStep(t *testing.T) {
	e, d := session(t, "se")
	d.gh = false
	said, err := e.Report(context.Background(), 12, "alice/project")
	if err != nil || !strings.Contains(said, "gh is not usable, so post it on alice/project#12") {
		t.Fatalf("%q %v", said, err)
	}
	var step Step
	if err := json.Unmarshal(e.Out.(*bytes.Buffer).Bytes(), &step); err != nil || step.Tool != "add_issue_comment" ||
		step.Input["issue_number"] != float64(12) || !strings.Contains(step.Input["body"].(string), "Nothing to bring to the retro.") {
		t.Fatalf("step %+v %v", step, err)
	}
}

func TestTheRecordHearsWhatAToolCallDidToAnIssue(t *testing.T) {
	cases := []struct {
		payload Payload
		want    []Event
	}{
		{Payload{Tool: "mcp__github__issue_write", Input: map[string]any{"owner": "a", "repo": "b", "method": "create"},
			Response: json.RawMessage(`"{\"number\":31,\"url\":\"https://example.com/a/b/issues/31\"}"`)}, []Event{{Filed, Ref{"a/b", 31}}}},
		{Payload{Tool: "mcp__github__add_issue_comment", Input: map[string]any{"owner": "a", "repo": "b", "issue_number": float64(8)}},
			[]Event{{Commented, Ref{"a/b", 8}}}},
		{Payload{Tool: "Bash", Input: map[string]any{"command": "gh issue close 14 --repo a/b && gh issue comment 15 --body x"}},
			[]Event{{Closed, Ref{"a/b", 14}}, {Commented, Ref{"a/b", 15}}}},
		{Payload{Tool: "Bash", Input: map[string]any{"command": "uv run python scripts/work_tickets.py integrate --worktree ."},
			Response: json.RawMessage(`{"stdout":"landed #21: 0123abc\nCheck: success\n"}`)}, []Event{{Closed, Ref{"", 21}}}},
		{Payload{Tool: "Bash", Input: map[string]any{"command": "uv run python scripts/work_tickets.py file --worktree . --title x"},
			Response: json.RawMessage(`{"stdout":"https://example.com/a/b/issues/40\n"}`)}, []Event{{Filed, Ref{"", 40}}}},
		{Payload{Tool: "Bash", Input: map[string]any{"command": "se issues file --worktree . --title x"},
			Response: json.RawMessage(`{"stdout":"https://example.com/a/b/issues/41\n"}`)}, []Event{{Filed, Ref{"", 41}}}},
		{Payload{Tool: "Bash", Input: map[string]any{"command": "se issues escalate --worktree . --issue 9 --file q.md"}},
			[]Event{{Commented, Ref{"", 9}}}},
		{Payload{Tool: "Read", Input: map[string]any{"file_path": "/issues/3"}}, nil},
	}
	for _, c := range cases {
		if got, _ := Events(c.payload); !slices.Equal(got, c.want) {
			t.Errorf("%s %v: got %v, want %v", c.payload.Tool, c.payload.Input, got, c.want)
		}
	}
}

// A retro's start asks each live integrator and SE session for a field report, and no other.
func TestARetroStartAsksEachLiveIntegratorAndSESessionForAReport(t *testing.T) {
	e, _ := session(t, "retro")
	list := []byte(`{"sessions":[
		{"id":"session_se","title":"SE","status":"idle","status_bucket":"review_ready"},
		{"id":"session_int","title":"SE/project/integrator","status":"running","status_bucket":"working"},
		{"id":"session_area","title":"SE/project/integrator/docs","status":"idle"},
		{"id":"session_gone","title":"SE/project/integrator","status":"archived"},
		{"id":"session_done","title":"SE","status_bucket":"completed"},
		{"id":"session_worker","title":"SE/project/worker/12/topic","status":"running"},
		{"id":"session_retro","title":"SE","status":"running"}]}`)
	sessions, err := Sessions(list)
	if err != nil {
		t.Fatal(err)
	}
	e.Session = "session_retro"
	steps, err := e.Requests(sessions, "https://example.com/alice/project/issues/40")
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	for _, s := range steps {
		asked = append(asked, s.Input["session_id"].(string))
		if s.Tool != "send_message" || s.Input["message"] != "Field report requested for the retro https://example.com/alice/project/issues/40: run `se report`, then keep working; do not clean up." {
			t.Fatalf("step %+v", s)
		}
	}
	if !slices.Equal(asked, []string{"session_se", "session_int", "session_area"}) {
		t.Fatalf("asked %v", asked)
	}
}

func TestNotesStayInTheIgnoredSessionFolder(t *testing.T) {
	e, _ := session(t, "reviewer")
	e.Session = "session/../x"
	if err := e.Note("  two   words "); err != nil {
		t.Fatal(err)
	}
	if rel, _ := filepath.Rel(e.Root, e.Dir()); rel != filepath.FromSlash(".se/sessions/session----x") {
		t.Fatalf("notes at %s", rel)
	}
	if notes, _ := e.Notes(); !slices.Equal(notes, []string{"two words"}) {
		t.Fatalf("notes %v", notes)
	}
	if kind, _ := (Env{Root: e.Root, Session: e.Session}).KindOf(); kind != "reviewer" {
		t.Fatalf("the kind a note gave is remembered: %s", kind)
	}
	if err := e.Note(" "); err == nil {
		t.Fatal("an empty note is refused")
	}
}

// The session hook's PostToolUse goes into the session's record, in-process; a payload with no
// session, or one that did nothing the record keeps, writes nothing.
func TestTheSessionHookRecordsAToolCallInTheSessionsRecord(t *testing.T) {
	root := t.TempDir()
	HookEvent("PostToolUse", root, seRoot, []byte(`{"session_id":"session_h1","tool_name":"Read","tool_input":{}}`))
	HookEvent("PostToolUse", root, seRoot, []byte(`{"tool_name":"mcp__github__add_issue_comment","tool_input":{"issue_number":3}}`))
	if _, err := os.Stat(filepath.Join(root, ".se")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a call that did nothing the record keeps wrote: %v", err)
	}
	HookEvent("PostToolUse", root, seRoot, []byte(`{"session_id":"session_h1","tool_name":"mcp__github__add_issue_comment",`+
		`"tool_input":{"owner":"alice","repo":"project","issue_number":3}}`))
	r, err := Env{Root: root, Session: "session_h1"}.Load()
	if err != nil || !slices.Equal(r.Events, []Event{{Commented, Ref{"alice/project", 3}}}) {
		t.Fatalf("record %+v %v", r, err)
	}
}
