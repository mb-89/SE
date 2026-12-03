package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kern/v4/bus"
	"kern/v4/components/clock"
	"kern/v4/components/github"
	"kern/v4/components/github/githubtest"
	"kern/v4/components/session"
	"kern/v4/host"
	"kern/v4/index"
	"kern/v4/mcp"
	"se/components/fleet"
	"se/components/origin"
	"se/components/queue"
	"se/components/render"
	retrodue "se/components/retro-due"
	"se/components/template"
	workqueue "se/components/work-queue"
)

// toolUse is a PostToolUse payload as a cloud session's hook hands it, with
// the GitHub tool's answer as its text.
func toolUse(tool string, input map[string]any, answer any) []byte {
	text, _ := json.Marshal(answer)
	quoted, _ := json.Marshal(string(text))
	in, _ := json.Marshal(input)
	return []byte(fmt.Sprintf(`{"session_id": "s1", "hook_event_name": "PostToolUse", "tool_name": %q, "tool_input": %s,
		"tool_use_id": "toolu_1", "tool_response": [{"type": "text", "text": %s}]}`, tool, in, quoted))
}

// fakeOrigin has origin read a main pushed now and the tracker alice/SE
// for the test, and puts origin's own readers back once it ends.
func fakeOrigin(t *testing.T) {
	read, tracker := origin.Read, origin.Tracker
	t.Cleanup(func() { origin.Read, origin.Tracker = read, tracker })
	origin.Read = func(string) (map[string]time.Time, error) {
		return map[string]time.Time{"main": time.Now()}, nil
	}
	origin.Tracker = func(string) string { return "alice/SE" }
}

// goWiring is SE's one wiring, the checkout's root wiring.toml, which the `se` binary serves
// (../../.. from this package), with its Go instances alone: it places SE's Python command groups
// beside the Go components, and a test of the Go derivations keeps the instances with no placement
// command and drops the placed Python ones, their wires (a streamed group's step port,
// integration.step) and the hooks that need them.
func goWiring(t *testing.T) index.Wiring {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "wiring.toml"))
	if err != nil {
		t.Fatal(err)
	}
	w, err := index.ParseWiring(data)
	if err != nil {
		t.Fatal(err)
	}
	var goInstances []index.Instance
	kept := map[string]bool{}
	for _, in := range w.Instances {
		if len(in.Command) == 0 {
			goInstances = append(goInstances, in)
			kept[in.Name] = true
		}
	}
	var wires []index.Wire
	for _, wire := range w.Wires {
		if inst, _, _ := strings.Cut(wire.Port, "."); kept[inst] {
			wires = append(wires, wire)
		}
	}
	w.Instances, w.Wires, w.Hooks = goInstances, wires, nil
	return w
}

// A core the launcher serves a project from SE's folder (`serve --home`, the door's `mcp --home`)
// reads SE's templates from that folder: where neither SE_ROOT nor the working directory names
// SE, the home is SE's folder for a project's root; another verb's --home is no served home.
func TestTheServedHomeIsSEsFolderForAProject(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	for _, args := range [][]string{{"serve", "--root", project, "--home", home}, {"mcp", "--home=" + home, "--root", project}} {
		if got := servedHome(args); got != home {
			t.Fatalf("servedHome(%v) = %q, and wants %q", args, got, home)
		}
	}
	if got := servedHome([]string{"agent", "--home", home}); got != "" {
		t.Fatalf("se agent --home is taken as a served home: %q", got)
	}
	t.Setenv(template.SEHomeEnv, "")
	t.Chdir(project)
	saved := template.ServedHome
	t.Cleanup(func() { template.ServedHome = saved })
	template.ServedHome = servedHome([]string{"serve", "--home", home})
	if got := template.SEFor(project); got != home {
		t.Fatalf("SE's folder for the project is %q, and wants the served home %q", got, home)
	}
}

// SE's wiring starts with kern's GitHub component and SE's own, and through
// the real core a session's GitHub tool answers land as snapshots, from
// which fleet/findings and retro-due/due derive at once, read by a client.
func TestSEsWiringDerivesTheFleetAndTheRetroFromTheNames(t *testing.T) {
	w := goWiring(t)
	fakeOrigin(t)
	workqueue.Origin = func(string) string { return "alice/SE" }
	workqueue.Worktrees = func(dir string) ([]string, error) { return []string{dir}, nil }
	workqueue.Env = func(k string) string { return map[string]string{"CLAUDECODE": "1"}[k] }
	// kern's zero Options reach nothing (kern 3): no token, proxy or cloud
	// session, so the GitHub component takes the relay; and no clock, so
	// the clock runs no loop, github.second stays unwritten and no refresh
	// runs while a case reads the snapshots its tool answers land.
	g := github.New(github.Options{})
	c, err := host.Serve(host.Options{Root: t.TempDir(), Wiring: w,
		Components: []*index.Component{clock.New(clock.Options{}).Component, g.Component, origin.Component, fleet.Component, retrodue.Component, template.Component, template.TemplatesComponent, workqueue.RootComponent, workqueue.QueueComponent, queue.Component, render.Component}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Stop("the case ends"); <-c.Ended() })
	s, _ := c.Standing()
	post := func(n int, answer map[string]any) {
		t.Helper()
		in := map[string]any{"method": "get", "owner": "alice", "repo": "SE", "issue_number": n}
		if _, err := host.Post(host.Wall{}, s.Root, "PostToolUse", toolUse("mcp__github__issue_read", in, answer), 10*time.Second); err != nil {
			t.Fatal(err)
		}
	}
	post(1, map[string]any{"number": 1, "title": "feat/a", "state": "open", "labels": []string{"work", "in-progress"}})
	post(2, map[string]any{"number": 2, "title": "decide", "state": "open", "labels": []string{"se-person"}})
	post(3, map[string]any{"number": 3, "title": "feat/c", "state": "open", "body": "## Blocked by\n\n#2\n"})

	nc, err := bus.Dial(s.Bus, bus.Client, s.Users[bus.Client])
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	get := func(name string, v any) {
		t.Helper()
		m, err := nc.Request(bus.Get+bus.Subject(name), nil, 10*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Value    json.RawMessage `json:"value"`
			Provided bool            `json:"provided"`
			Error    string          `json:"error"`
		}
		if err := json.Unmarshal(m.Data, &got); err != nil || got.Error != "" || !got.Provided {
			t.Fatalf("get %s answers %s, and wants a provided value", name, m.Data)
		}
		if err := json.Unmarshal(got.Value, v); err != nil {
			t.Fatal(err)
		}
	}
	var found fleet.Findings
	get("fleet/findings", &found)
	kinds := map[string]int{}
	for _, f := range found.Findings {
		kinds[f.Kind] = f.Issue
	}
	if found.Issues != 3 || found.Branches != 1 || kinds["no branch"] != 1 || kinds["waiting on the person"] != 2 {
		t.Fatalf("fleet/findings is %+v, and wants 3 issues read, #1 without a branch, #2 waiting on the person", found)
	}
	var due retrodue.Due
	get("retro-due/due", &due)
	if due.Issues != 3 || due.Landed != 0 || due.Due || due.DueAfter != 1000 || due.Days != 0 || due.OverhaulAfter != 3 {
		t.Fatalf("retro-due/due is %+v, and wants 3 issues read, none landed, the wiring's due after 1000 and no days, and 3 retros", due)
	}
	// The work queue reads the same names: the host opened alice/SE alone, its lists were not read
	// whole, so the queue is partial; #1's missing branch is SE's to remedy, #2 the person's.
	var q workqueue.Queue
	get(workqueue.Wired, &q)
	byRole := map[string][]string{}
	for _, e := range q.Entries {
		byRole[e.Role] = append(byRole[e.Role], fmt.Sprintf("%s #%d", e.Place, e.Number))
	}
	if q.Complete || len(q.Repositories) != 1 || q.Repositories[0] != "alice/SE" ||
		strings.Join(byRole["se"], ",") != "Stuck #1" || strings.Join(byRole["person"], ",") != "Needs you #2" {
		t.Fatalf("work-queue/queue is %+v (%v), and wants alice/SE partly read, SE's no branch #1 and the person's #2", q, byRole)
	}
	// From a warm core the head is read and rendered well within half a second.
	start := time.Now()
	var warm workqueue.Queue
	get(workqueue.Wired, &warm)
	head := workqueue.Text(warm, "se", 1)
	if took := time.Since(start); took > 500*time.Millisecond || !strings.HasPrefix(head, "partial: ") {
		t.Fatalf("the head %q took %s, and wants under 0.5 s", head, took)
	}
	t.Logf("the head from a warm core in %s", time.Since(start))
}

// SE's tracked wiring places no instance of the session record, so the `se`
// binary carries it switched off: through the real core, with the component
// carried and its folder under a temporary root, posted events leave no folder.
func TestSEsTrackedWiringLeavesTheSessionRecordOff(t *testing.T) {
	w := goWiring(t)
	for _, in := range w.Instances {
		if in.Component == session.Name {
			t.Fatalf("SE's wiring.toml places instance %s of the session record, and wants none", in.Name)
		}
	}
	fakeOrigin(t)
	root := t.TempDir()
	dir := filepath.Join(root, session.Dir)
	g := github.New(github.Options{})
	rec := session.New(session.Options{Dir: dir})
	c, err := host.Serve(host.Options{Root: root, Wiring: w,
		Components: []*index.Component{clock.New(clock.Options{}).Component, g.Component, origin.Component, fleet.Component, retrodue.Component, template.Component, template.TemplatesComponent, workqueue.RootComponent, workqueue.QueueComponent, queue.Component, render.Component, rec.Component}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Stop("the case ends"); <-c.Ended() })
	s, _ := c.Standing()
	for _, event := range []string{"SessionStart", "PostToolUse", "Stop"} {
		if _, err := host.Post(host.Wall{}, s.Root, event, []byte(`{"session_id": "s1"}`), 10*time.Second); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("SE's tracked wiring made the session folder (%v), and wants none", err)
	}
}

// Through the real core on SE's wiring, with kern's GitHub component reaching githubtest's REST
// server and no session's prior read, the work queue of owner/repo starts partial; `se work-queue`
// (ReadQueue) asks work-root's read, which asks the open lists, and answers the queue complete:
// issue 1 open, pull request 2 open, read at githubtest's time.
func TestTheWorkQueueReadsTheOpenListsItself(t *testing.T) {
	w := goWiring(t)
	srv := githubtest.NewServer(t)
	for i, in := range w.Instances {
		if in.Name == github.Name {
			w.Instances[i].Config = map[string]index.ConfigValue{"backend": {Value: github.Token}, "api": {Value: srv.URL}, "refresh": {Value: "0s"}}
		}
	}
	fakeOrigin(t)
	oldOrigin, worktrees, env := workqueue.Origin, workqueue.Worktrees, workqueue.Env
	t.Cleanup(func() { workqueue.Origin, workqueue.Worktrees, workqueue.Env = oldOrigin, worktrees, env })
	workqueue.Origin = func(string) string { return githubtest.Owner + "/" + githubtest.Repo }
	workqueue.Worktrees = func(dir string) ([]string, error) { return []string{dir}, nil }
	workqueue.Env = func(k string) string { return map[string]string{"CLAUDECODE": "1"}[k] }
	g := github.New(github.Options{Token: func() (string, error) { return "test-token", nil },
		Proxy: func(*http.Request) (*url.URL, error) { return nil, nil }, Clock: stillAt(githubtest.Read)})
	c, err := host.Serve(host.Options{Root: t.TempDir(), Wiring: w,
		Components: []*index.Component{clock.New(clock.Options{}).Component, g.Component, origin.Component, fleet.Component, retrodue.Component, template.Component, template.TemplatesComponent, workqueue.RootComponent, workqueue.QueueComponent, queue.Component, render.Component}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Stop("the case ends"); <-c.Ended() })
	s, _ := c.Standing()
	core := mcp.Host{Root: s.Root}

	v, err := core.Get(context.Background(), workqueue.Wired)
	if err != nil {
		t.Fatal(err)
	}
	var before workqueue.Queue
	if err := json.Unmarshal(mustJSON(t, v.Value), &before); err != nil || before.Complete || before.Issues != 0 {
		t.Fatalf("before the read the queue is %+v (%v), and wants it partial with nothing read", before, err)
	}
	q, warning, err := workqueue.ReadQueue(core, 10*time.Second)
	if err != nil || warning != "" {
		t.Fatalf("ReadQueue: %v, warning %q", err, warning)
	}
	if !q.Complete || q.Issues != 1 || q.Pulls != 1 || strings.Join(q.Repositories, ",") != "owner/repo" || !q.Since.Equal(githubtest.Read) {
		t.Fatalf("the queue is %+v, and wants owner/repo complete: one open issue and one open pull request, since %s", q, githubtest.Read)
	}
	// A complete queue asks no read again: the core's call is not made a second time.
	again, warning, err := workqueue.ReadQueue(refusingCalls{core}, time.Second)
	if err != nil || warning != "" || !again.Complete {
		t.Fatalf("a complete queue read again: %+v, %v, warning %q", again, err, warning)
	}
}

// refusingCalls is the core, whose every command call fails the test's ask.
type refusingCalls struct{ mcp.Host }

func (refusingCalls) Call(context.Context, string, []string) (host.CallAnswer, error) {
	return host.CallAnswer{}, fmt.Errorf("a complete queue runs no command")
}

// stillAt is a clock that stands at when: the GitHub component stamps its reads with it.
type stillAt time.Time

func (s stillAt) Now() time.Time                       { return time.Time(s) }
func (stillAt) After(d time.Duration) <-chan time.Time { return host.Wall{}.After(d) }

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
