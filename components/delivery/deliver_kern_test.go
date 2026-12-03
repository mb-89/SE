// se:template se/go-package 1.0.0

package delivery_test

// deliver's pull request through kern's GitHub component: the core that serves the checkout, found
// or started, and a real core on SE's wiring writing it on the token and the relay backend.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"kern/v4/components/clock"
	"kern/v4/components/github"
	"kern/v4/components/github/githubtest"
	kernhost "kern/v4/host"
	"kern/v4/index"
	"kern/v4/mcp"
	"se/components/delivery"
	"se/components/template"
)

// ghless is a branch ready to deliver where gh is not usable (Claude's cloud): its git side real,
// its pull requests only the core's; a gh call fails the test.
func ghless(t *testing.T) (*fixture, *fakePulls, *[]string) {
	f, pulls, pushed := behindMain(t)
	withoutGh(t)
	f.runs.on(gh(), func(p delivery.Program) delivery.Done {
		t.Errorf("gh was run: %v", p.Argv)
		return delivery.Done{Code: 1}
	})
	return f, pulls, pushed
}

// Where no kern core serves the checkout and none comes up, deliver refuses before it pushes: it
// writes its pull request through kern's GitHub component alone, and keeps nothing.
func TestDeliverWithoutAKernCoreRefusesBeforeItPushes(t *testing.T) {
	f, pulls, pushed := ghless(t)
	t.Cleanup(delivery.UseRealCore())
	t.Cleanup(delivery.StartCoreWith(func(string) error { return fmt.Errorf("no binary to serve") }))
	code, _, errs := f.deliver()
	if code != 1 || !strings.Contains(errs, "nothing was pushed") || !strings.Contains(errs, "no kern core serves") || !strings.Contains(errs, "none started there") {
		t.Fatalf("deliver exits %d: %s", code, errs)
	}
	noWrites(t, pulls, pushed)
	if _, err := os.Stat(filepath.Join(f.root, ".se", "work", delivery.DeliveredPullRecord)); err == nil {
		t.Fatal("a pull request is kept")
	}
}

// A branch that goes on to its box's next work issue opens another pull request: the one recorded
// is another work issue's, and a pull request the list holds open from the branch wins over none.
func TestDeliverForAnotherWorkIssueOfTheBranchOpensAnotherPullRequest(t *testing.T) {
	f, pulls, _ := ghless(t)
	if code, out, errs := f.deliver(); code != 0 {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if got := argAfter(pulls.argv[0], "--pull"); got != "" {
		t.Fatalf("the first delivery names pull request %q", got)
	}
	record := filepath.Join(f.root, ".se", "work", delivery.DeliveredPullRecord)
	if code, out, errs := f.deliver(); code != 0 || argAfter(pulls.argv[1], "--pull") != "7" {
		t.Fatalf("deliver again exits %d, asked %v: %s%s", code, pulls.argv[1], out, errs)
	}
	write(t, record, strings.Replace(read(t, record), "**Work issue:** none, authorized fix", "**Work issue:** #41", 1))
	pulls.state = "merged"
	if code, out, errs := f.deliver(); code != 0 || argAfter(pulls.argv[2], "--pull") != "" || len(pulls.written("POST")) != 2 {
		t.Fatalf("a delivery after another work issue's exits %d, asked %v, wrote %v: %s%s", code, pulls.argv[2], pulls.calls, out, errs)
	}
}

// coreOnSEsWiring is a real core on SE's wiring of its Go components that write a pull request,
// kern's GitHub component on backend: on the token, reaching githubtest's REST server srv; on the
// relay, answered by session (sessionAnswering). It is the core deliver writes through, as `se`
// serves it.
func coreOnSEsWiring(t *testing.T, backend string, srv *githubtest.Server) (mcp.Host, *github.GitHub) {
	return coreOnSEsWiringAt(t, t.TempDir(), backend, srv)
}

// coreOnSEsWiringAt is coreOnSEsWiring serving the checkout at root.
func coreOnSEsWiringAt(t *testing.T, root, backend string, srv *githubtest.Server) (mcp.Host, *github.GitHub) {
	return coreServing(t, root, seRoot(t), backend, srv)
}

// coreServing is coreOnSEsWiringAt whose template components serve the checkout served, as a core
// started in it serves it: SE's own checkout, or a project's.
func coreServing(t *testing.T, root, served, backend string, srv *githubtest.Server) (mcp.Host, *github.GitHub) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(seRoot(t), "wiring.toml"))
	if err != nil {
		t.Fatal(err)
	}
	w, err := index.ParseWiring(data)
	if err != nil {
		t.Fatal(err)
	}
	kept := map[string]bool{"clock": true, "github": true, "template": true, "templates": true}
	var instances []index.Instance
	for _, in := range w.Instances {
		if !kept[in.Name] {
			continue
		}
		switch in.Name {
		case "github":
			in.Config = map[string]index.ConfigValue{"backend": {Value: backend}, "api": {Value: srv.URL}, "refresh": {Value: "0s"}, "step-wait": {Value: "10s"}}
		case "template", "templates":
			in.Config = map[string]index.ConfigValue{"root": {Value: served}}
		}
		instances = append(instances, in)
	}
	var wires []index.Wire
	for _, wire := range w.Wires {
		if instance, _, _ := strings.Cut(wire.Port, "."); kept[instance] {
			wires = append(wires, wire)
		}
	}
	w.Instances, w.Wires, w.Hooks = instances, wires, nil
	options := github.Options{Proxy: func(*http.Request) (*url.URL, error) { return nil, nil }, Clock: kernhost.Wall{}}
	if backend == github.Token {
		options.Token = func() (string, error) { return "test-token", nil }
	}
	g := github.New(options)
	c, err := kernhost.Serve(kernhost.Options{Root: root, Wiring: w,
		Components: []*index.Component{clock.New(clock.Options{}).Component, g.Component, template.Component, template.TemplatesComponent}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Stop("the case ends"); <-c.Ended() })
	standing, _ := c.Standing()
	return mcp.Host{Root: standing.Root}, g
}

var waitingCall = regexp.MustCompile(`(?m)^\d+\. (\S+) (\{.*\})$`)

// sessionAnswering is the session's side of kern's relay while the test runs: each GitHub tool
// call the component's outbox waits for, answered by a PostToolUse hook to core as GitHub's MCP
// server answers it (githubtest.Session): an empty list, the pull request NewPull opened, the one
// updated. It answers the input of each write it was asked.
func sessionAnswering(t *testing.T, core mcp.Host, g *github.GitHub) *[]map[string]any {
	t.Helper()
	asked := &[]map[string]any{}
	var mu sync.Mutex
	done := make(chan struct{})
	stopped := make(chan struct{})
	t.Cleanup(func() { close(done); <-stopped })
	go func() {
		defer close(stopped)
		answered := map[string]bool{}
		for {
			select {
			case <-done:
				return
			case <-time.After(5 * time.Millisecond):
			}
			waiting := waitingCall.FindAllStringSubmatch(g.Outbox(), -1)
			standing := map[string]bool{}
			for _, m := range waiting {
				standing[m[0]] = true
			}
			for call := range answered { // a call that left the outbox may be asked again
				if !standing[call] {
					delete(answered, call)
				}
			}
			for _, m := range waiting {
				if answered[m[0]] {
					continue
				}
				answered[m[0]] = true
				var input map[string]any
				if json.Unmarshal([]byte(m[2]), &input) != nil {
					continue
				}
				var answer any = []any{}
				switch m[1] {
				case "create_pull_request", "update_pull_request":
					number := input["pullNumber"]
					if number == nil {
						number = githubtest.NewPull
					}
					answer = map[string]any{"id": "4003", "url": fmt.Sprintf("https://github.com/owner/repo/pull/%v", number)}
					mu.Lock()
					*asked = append(*asked, map[string]any{"tool": m[1], "input": input})
					mu.Unlock()
				}
				text, _ := json.Marshal(answer)
				use, _ := json.Marshal(map[string]any{"hook_event_name": "PostToolUse", "tool_name": "mcp__github__" + m[1], "tool_input": input,
					"tool_response": []any{map[string]any{"type": "text", "text": string(text)}}})
				if _, err := kernhost.Post(kernhost.Wall{}, core.Root, "PostToolUse", use, 10*time.Second); err != nil {
					t.Errorf("the session's answer to %s: %v", m[1], err)
				}
			}
		}
	}()
	return asked
}

// A core serving a project checkout that keeps neither templates/ nor a pull request template, as
// most projects do, fills the field report from SE's folder (SE_ROOT, as a routed command and the
// launcher's home name it), so deliver opens its pull request through it; the folder --templates
// names is read in place of SE's templates, and the project's own pull request template wins
// where it keeps one.
func TestACoreServingAProjectFillsTheFieldReportFromSEsFolder(t *testing.T) {
	t.Setenv("SE_ROOT", seRoot(t))
	f, _, _ := ghless(t)
	for _, own := range []string{"templates", filepath.Join(".github", "pull_request_template.md")} {
		if _, err := os.Stat(filepath.Join(f.root, own)); err == nil {
			t.Fatalf("the project keeps %s", own)
		}
	}
	core, _ := coreServing(t, t.TempDir(), f.root, github.Token, githubtest.NewServer(t))
	t.Cleanup(delivery.UseCore(core))
	if code, out, errs := f.deliver(); code != 0 || !strings.Contains(out, fmt.Sprintf("field report in PR #%d for behind-main", githubtest.NewPull)) {
		t.Fatalf("deliver through a project's core exits %d: %s%s", code, out, errs)
	}
	description := filepath.Join(f.root, ".se", "work", "pull-request-description.md")
	fill := func(extra ...string) string {
		answer, err := core.Call(context.Background(), "templates fill", append([]string{"--filing", "field-report", "--body-file", description,
			"--title", "behind-main", "--input-text", "", "--worktree", f.root}, extra...))
		if err != nil {
			return "error: " + err.Error()
		}
		return answer.Text + answer.Error
	}

	pullTemplate := read(t, filepath.Join(seRoot(t), ".github", "pull_request_template.md"))
	bare, templates := t.TempDir(), t.TempDir() // an SE folder without templates/, and the templates elsewhere
	write(t, filepath.Join(bare, ".github", "pull_request_template.md"), pullTemplate)
	entries, err := os.ReadDir(filepath.Join(seRoot(t), "templates"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			write(t, filepath.Join(templates, e.Name()), read(t, filepath.Join(seRoot(t), "templates", e.Name())))
		}
	}
	t.Setenv("SE_ROOT", bare)
	if text := fill(); strings.HasPrefix(text, "passes\n") {
		t.Fatalf("with no templates in SE's folder the fill answers %q", text)
	}
	if text := fill("--templates", templates); !strings.HasPrefix(text, "passes\n") {
		t.Fatalf("the fill with --templates answers %q, and wants the folder read in place of SE's templates", text)
	}

	t.Setenv("SE_ROOT", seRoot(t))
	write(t, filepath.Join(f.root, ".github", "pull_request_template.md"), strings.Replace(pullTemplate, "**Result:**", "**Project check:** <check>  **Result:**", 1))
	if text := fill(); !strings.Contains(text, `missing "**Project check:**"`) {
		t.Fatalf("the fill answers %q, and wants the project's own pull request template to decide", text)
	}
}

// Where no kern core serves the checkout, as in a session whose start did not load kern, deliver
// starts it, as `se start` does, and holds a lease while it writes, returned once the pull request
// is written: no gh, and no core before the delivery.
func TestDeliverStartsTheCoreWhereNoneRunsAndHoldsALeaseWhileItWrites(t *testing.T) {
	f, _, pushed := ghless(t)
	t.Cleanup(delivery.UseRealCore())
	srv := githubtest.NewServer(t)
	var started []string
	var core mcp.Host
	t.Cleanup(delivery.StartCoreWith(func(root string) error {
		started = append(started, root)
		core, _ = coreOnSEsWiringAt(t, root, github.Token, srv)
		return nil
	}))
	if code, out, errs := f.deliver(); code != 0 || !strings.Contains(out, fmt.Sprintf("field report in PR #%d for behind-main", githubtest.NewPull)) {
		t.Fatalf("deliver exits %d: %s%s", code, out, errs)
	}
	if root, _ := filepath.EvalSymlinks(f.root); len(started) != 1 || started[0] != root && started[0] != f.root {
		t.Fatalf("deliver started cores in %v, and wants one in %s", started, f.root)
	}
	if posted := srv.Posted(); len(posted) != 1 || !strings.HasPrefix(posted[0], "/repos/owner/repo/pulls ") || len(*pushed) != 1 {
		t.Fatalf("GitHub was sent %v, pushed %v", posted, *pushed)
	}
	status, err := core.Status()
	if err != nil || len(status.Health.Sessions) != 0 {
		t.Fatalf("after the delivery the core holds the leases %v (%v), and wants deliver's returned", status.Health.Sessions, err)
	}
	if code, _, errs := f.deliver(); code != 0 || len(started) != 1 {
		t.Fatalf("deliver again exits %d and started %v, and wants the running core used: %s", code, started, errs)
	}
}

// Without gh, deliver opens its pull request through kern's GitHub component, its field report the
// filled field-report template the pull verbs accept, then updates it on a second delivery: the
// real core on SE's wiring, on the token backend against githubtest's REST server and on the relay
// backend answered by the session's tool calls. A description the template refuses opens no pull
// request.
func TestDeliverOpensThenUpdatesItsPullRequestThroughKernsGitHubComponent(t *testing.T) {
	for _, backend := range []string{github.Token, github.Relay} {
		t.Run(backend, func(t *testing.T) {
			f, _, pushed := ghless(t)
			srv := githubtest.NewServer(t)
			core, g := coreOnSEsWiring(t, backend, srv)
			t.Cleanup(delivery.UseCore(core))
			var session *[]map[string]any
			if backend == github.Relay {
				session = sessionAnswering(t, core, g)
			}
			for range 2 {
				if code, out, errs := f.deliver(); code != 0 || !strings.Contains(out, fmt.Sprintf("field report in PR #%d for behind-main", githubtest.NewPull)) {
					t.Fatalf("deliver exits %d: %s%s", code, out, errs)
				}
			}
			var opened, updated map[string]any
			posted := srv.Posted()
			if backend == github.Token {
				if len(posted) != 2 || !strings.HasPrefix(posted[0], "/repos/owner/repo/pulls ") || !strings.HasPrefix(posted[1], fmt.Sprintf("PATCH /repos/owner/repo/pulls/%d ", githubtest.NewPull)) {
					t.Fatalf("GitHub was sent %v, and wants the pull request opened, then updated", posted)
				}
				for i, into := range []*map[string]any{&opened, &updated} {
					if err := json.Unmarshal([]byte(posted[i][strings.Index(posted[i], "{"):]), into); err != nil {
						t.Fatal(err)
					}
				}
			} else {
				if len(posted) != 0 || len(*session) != 2 || (*session)[0]["tool"] != "create_pull_request" || (*session)[1]["tool"] != "update_pull_request" {
					t.Fatalf("REST was sent %v and the session asked %v, and wants the session to open, then update the pull request", posted, *session)
				}
				opened, updated = (*session)[0]["input"].(map[string]any), (*session)[1]["input"].(map[string]any)
				if updated["pullNumber"] != float64(githubtest.NewPull) || opened["owner"] != "owner" || opened["repo"] != "repo" {
					t.Fatalf("the session opened %v and updated %v", opened, updated)
				}
			}
			description := read(t, filepath.Join(f.root, ".se", "work", "pull-request-description.md"))
			if opened["head"] != "behind-main" || opened["base"] != "main" || opened["title"] != "behind-main" || !strings.Contains(opened["body"].(string), frBegin) ||
				updated["body"] != description || updated["title"] != "behind-main" || len(*pushed) != 2 {
				t.Fatalf("opened %v, updated %v, pushed %v", opened, updated, *pushed)
			}
			var kept map[string]any
			if err := json.Unmarshal([]byte(read(t, filepath.Join(f.root, ".se", "work", delivery.DeliveredPullRecord))), &kept); err != nil {
				t.Fatal(err)
			}
			if kept["number"] != float64(githubtest.NewPull) || kept["branch"] != "behind-main" || kept["body"] != description {
				t.Fatalf("kept %v", kept)
			}

			refused := filepath.Join(t.TempDir(), "refused.md")
			write(t, refused, strings.Replace(description, "**Result:** complete", "**Result:** done", 1))
			answer, err := core.Call(context.Background(), "templates fill", []string{"--filing", "field-report", "--body-file", refused,
				"--title", "behind-main", "--input-text", "", "--worktree", f.root, "--repo", "owner/repo", "--head", "behind-main", "--base", "main"})
			if err != nil || !strings.HasPrefix(answer.Text, "refused: ") || !strings.Contains(answer.Text, "Result must be exactly complete or partial") {
				t.Fatalf("a description the field report template refuses answers %+v, %v", answer, err)
			}
			if again := srv.Posted(); len(again) != len(posted) || session != nil && len(*session) != 2 {
				t.Fatalf("a refused description sent GitHub %v, the session %v", again[len(posted):], *session)
			}
		})
	}
}
