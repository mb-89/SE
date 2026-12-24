package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/io/localdoor"
	"se/internal/testkit/real"
)

// Six new builds come while many other programs keep the machine busy, and three sessions call without a pause (SE_OVERHAUL=1 SE_REAL=1).
// No call may pass with no verdict.
func TestRealInstallsOnABusyMachine(t *testing.T) {
	if os.Getenv("SE_BUSY_SELF") != "" { // one of the busy programs
		for {
		}
	}
	if os.Getenv("SE_OVERHAUL") != "1" {
		t.Skip("a measurement of time, overhaul tier: set SE_OVERHAUL=1")
	}
	const busy = 20
	r := newFaultRig(t)
	for range busy {
		c := exec.Command(os.Args[0], "-test.run=TestRealInstallsOnABusyMachine")
		c.Env = append(os.Environ(), "SE_BUSY_SELF=1")
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	}
	for i := range 6 {
		var calls, open atomic.Int64
		var worst atomic.Int64
		stop := make(chan struct{})
		var wg sync.WaitGroup
		for range sessions {
			wg.Go(func() {
				for {
					select {
					case <-stop:
						return
					default:
					}
					from := time.Now()
					if !r.force(r.proj) {
						open.Add(1)
					}
					if d := int64(time.Since(from)); d > worst.Load() {
						worst.Store(d)
					}
					calls.Add(1)
				}
			})
		}
		time.Sleep(200 * time.Millisecond)
		old := r.pid()
		r.install()
		r.until("a new hub stands", 30*time.Second, func() bool { p := r.pid(); return p != 0 && p != old })
		time.Sleep(3 * time.Second)
		close(stop)
		wg.Wait()
		say := t.Logf
		if open.Load() > 0 {
			say = t.Errorf
		}
		say("%d busy programs, install %d: %d of %d calls got no verdict in time, the slowest took %s", busy, i+1, open.Load(), calls.Load(), time.Duration(worst.Load()).Round(time.Millisecond))
	}
}

// TestRealWaitsAfterASessionStart measures how long an agent waits at each hook at the begin of a session: the start itself, the
// first prompt, and the first edit of a text and of a Go file. It is a measurement of the overhaul, with no budget: SE_OVERHAUL=1 and
// SE_REAL=1. SE_WAITS=<n> gives another number of sessions of each kind than 20. In one kind the hub of SE runs already, in the other
// it does not.
func TestRealWaitsAfterASessionStart(t *testing.T) {
	if os.Getenv("SE_OVERHAUL") != "1" {
		t.Skip("timed test, overhaul tier: set SE_OVERHAUL=1")
	}
	n, err := strconv.Atoi(os.Getenv("SE_WAITS"))
	if err != nil || n < 1 {
		n = 20
	}
	d := newDay(t, os.Getenv("SE_COST_PROJECT"))
	hook := real.Build(t, filepath.Dir(d.se), "se-hook", "se/cmd/se-hook") // beside se: another would ask a hub of its own
	client := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	for _, kind := range []string{"SE runs", "SE does not run"} {
		took, order := map[string][]time.Duration{}, []string{}
		timed := func(what string, do func()) {
			began := time.Now()
			do()
			if took[what] == nil {
				order = append(order, what)
			}
			took[what] = append(took[what], time.Since(began))
		}
		for i := range n + 1 { // the first is not counted: it fills the caches of the machine
			id := fmt.Sprintf("%.5s-%d", strings.ReplaceAll(kind, " ", ""), i)
			if kind != "SE runs" {
				real.StopHub(d.pid())
			}
			ask := func(event, tool string, input map[string]any) {
				t.Helper()
				b, _ := json.Marshal(map[string]any{"session_id": id, "cwd": d.proj, "hook_event_name": event, "tool_name": tool, "tool_input": input})
				q, _ := http.NewRequest(http.MethodPost, d.url, bytes.NewReader(b))
				q.Header.Set("Authorization", "Bearer "+d.token)
				q.Header.Set("Content-Type", "application/json")
				res, err := client.Do(q)
				if err != nil {
					t.Fatalf("%s, session %d, %s %s: %v", kind, i, event, tool, err)
				}
				_, _ = io.Copy(io.Discard, res.Body)
				_ = res.Body.Close()
			}
			edit := func(what, p string) {
				t.Helper()
				b, err := os.ReadFile(d.in(p))
				if err != nil {
					t.Fatal(err)
				}
				more := fmt.Sprintf("\n// %s %d\n", kind, i)
				in := map[string]any{"file_path": d.in(p), "old_string": "x", "new_string": more}
				timed("before the first edit of "+what, func() { ask("PreToolUse", "Edit", in) })
				d.put(d.in(p), string(b)+more)
				timed("after the first edit of "+what, func() { ask("PostToolUse", "Edit", in) })
			}
			tools := exec.Command(d.se, "mcp") // the harness starts the tools beside the hook
			tools.Dir, tools.Env = d.proj, d.env
			open, err := tools.StdinPipe()
			if err == nil {
				err = tools.Start()
			}
			if err != nil {
				t.Fatal(err)
			}
			timed("the session start", func() {
				c := exec.Command(hook, "--harness", "claude")
				c.Dir, c.Env = d.proj, d.env
				c.Stdin = strings.NewReader(`{"session_id":"` + id + `","cwd":` + real.JSON(d.proj) + `,"hook_event_name":"SessionStart","source":"startup"}`)
				if out, err := c.CombinedOutput(); err != nil {
					t.Fatalf("the hook of the session: %v %s", err, out)
				}
			})
			timed("the first prompt", func() { ask("UserPromptSubmit", "", nil) })
			edit("a text", d.text)
			edit("a Go file", d.code)
			_ = open.Close()
			_ = tools.Wait()
			if i == 0 {
				took, order = map[string][]time.Duration{}, nil
			}
			time.Sleep(2 * time.Second) // what SE does after an edit belongs to no other session
		}
		for _, what := range order {
			ds := slices.Sorted(slices.Values(took[what]))
			t.Logf("%-16s %-36s median %7.1f ms, worst %7.1f ms of %d", kind, what, ms(ds[len(ds)/2]), ms(ds[len(ds)-1]), len(ds))
		}
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// What a person and an agent wait for on a laptop on which a start of a program and an open of a file cost much, as with a virus
// scanner. SE_SLOW=<start>,<open> says how much longer each takes, such as SE_SLOW=300ms,10ms; SE_SLOW=0s,0s is this machine with
// the cost of strace; SE_SLOW=plain is this machine. SE_SLOW_PROJECT=<repository> takes a clone of that project.
// SE_COST_OUT=<folder> gets what each act started and opened. It measures and holds no budget.
func TestRealWaitsOnASlowLaptop(t *testing.T) {
	knob := os.Getenv("SE_SLOW")
	if knob == "" || os.Getenv("SE_OVERHAUL") != "1" {
		t.Skip("a measurement of the overhaul: SE_OVERHAUL=1 SE_REAL=1 SE_SLOW=<start>,<open>, such as SE_SLOW=300ms,10ms")
	}
	slow := real.Slow{Plain: knob == "plain"}
	if !slow.Plain {
		start, open, _ := strings.Cut(knob, ",")
		var err, no error
		slow.Start, err = time.ParseDuration(start)
		if slow.Open, no = time.ParseDuration(open); err != nil || no != nil {
			t.Fatalf("SE_SLOW=%s: want <start>,<open>, such as 300ms,10ms", knob)
		}
	}
	from := os.Getenv("SE_SLOW_PROJECT")
	d := newDay(t, from)
	a := real.NewActs(t, d.proj, filepath.Join(d.tmp, "xdg"), filepath.Join(d.tmp, "cfg"), filepath.Join(d.tmp, "home"), d.tmp)
	a.Slow = slow
	if slow == (real.Slow{}) {
		a.Slow.Start = time.Nanosecond // no delay, and the patience of a slow run
	}
	out, err := os.Create(filepath.Join(max(os.Getenv("SE_COST_OUT"), t.TempDir()), "waits.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if dir := os.Getenv("SE_COST_OUT"); dir != "" {
		defer a.Keep(dir)
	}
	quiet := func() {
		if slow.Plain {
			time.Sleep(2 * time.Second)
		} else {
			a.Quiet(2 * time.Second)
		}
	}
	bar := time.NewTicker(2 * time.Second) // the band of a session asks whether the hub runs, and what is new
	defer bar.Stop()
	go func() {
		for range bar.C {
			if res, err := (&http.Client{Timeout: 4 * time.Second}).Get(strings.TrimSuffix(d.url, "/hook/claude") + "/alive"); err == nil {
				_ = res.Body.Close()
			}
		}
	}()
	act := func(what string, do func()) {
		t.Helper()
		a.Take()
		began := time.Now()
		do()
		took := time.Since(began)
		c := a.Take()
		quiet()
		after := a.Take()
		n, m := c.Row(), after.Row()
		row := fmt.Sprintf("%-36s %7.2f s | %2d starts %4d opens %4d of the system %4d in vain | after it %2d starts %4d opens", what, took.Seconds(),
			n[0], n[1]+n[2], c.Others, c.Missed, m[0], m[1]+m[2])
		t.Log(row)
		fmt.Fprintf(out, "## %s\nfrom %.6f to %.6f\n%sAFTER IT\n%s", row, float64(began.UnixMicro())/1e6, float64(began.Add(took).UnixMicro())/1e6, c, strings.Join(after.Starts, "\n")+"\n")
	}
	se := func(args ...string) func() {
		return func() {
			said, ok := a.Run(d.proj, d.env, "", d.se, args...)
			fmt.Fprintf(out, "   se %v: %v %.300q\n", args, ok, said)
		}
	}
	// hook posts an event as the harness does, and waits as long as it does.
	hook := func(event, tool string, input map[string]any) {
		ev, _ := json.Marshal(map[string]any{"session_id": "s-1", "cwd": d.proj, "hook_event_name": event, "tool_name": tool, "tool_input": input})
		q, _ := http.NewRequest(http.MethodPost, d.url, bytes.NewReader(ev))
		q.Header.Set("Authorization", "Bearer "+d.token)
		q.Header.Set("Content-Type", "application/json")
		res, err := (&http.Client{Timeout: localdoor.Wait(event), Transport: &http.Transport{DisableKeepAlives: true}}).Do(q)
		if err != nil {
			fmt.Fprintf(out, "   %s: %v\n", event, err)
			fmt.Fprintf(out, "!! %s %s: NO ANSWER: %v\n", event, tool, err)
			return
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		fmt.Fprintf(out, "   %s: %.600s\n", event, b)
		if bytes.Contains(b, []byte("no answer within")) {
			fmt.Fprintf(out, "!! %s %s: SE gave up: %.200s\n", event, tool, b)
		}
	}
	session := func(id string) func() {
		return func() {
			ev := `{"session_id":"` + id + `","cwd":` + real.JSON(d.proj) + `,"hook_event_name":"SessionStart","source":"startup"}`
			said, _ := a.Run(d.proj, d.env, ev, filepath.Join(filepath.Dir(d.se), "se-hook"), "--harness", "claude")
			fmt.Fprintf(out, "   session start: %.600s\n", said)
		}
	}
	tools := func() {
		ask := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}` + "\n" + `{"jsonrpc":"2.0","id":2,"method":"tools/list"}` + "\n"
		a.Run(d.proj, d.env, ask, d.se, "mcp")
	}
	feed := func() string { b, _ := os.ReadFile(d.in(".se/status.json")); return string(b) }
	edit := func(what, p, more string) {
		b, err := os.ReadFile(d.in(p))
		if err != nil {
			t.Fatal(err)
		}
		ask := map[string]any{"file_path": d.in(p), "old_string": "x", "new_string": more}
		act(what+", before", func() { hook("PreToolUse", "Edit", ask) })
		was := feed()
		d.put(d.in(p), string(b)+more)
		wrote := time.Now()
		act(what+", after", func() { hook("PostToolUse", "Edit", ask) })
		if fi, err := os.Stat(d.in(".se/status.json")); err == nil && feed() != was {
			fmt.Fprintf(out, "!! the bar has it %.2f s after the edit, and a tick of 2 s at most\n", fi.ModTime().Sub(wrote).Seconds())
		}
	}
	bash := map[string]any{"command": "ls a"}
	commit := func() {
		cmd := map[string]any{"command": "git commit -am more"}
		hook("PreToolUse", "Bash", cmd)
		a.Run(d.proj, d.env, "", "git", "add", "-A")
		a.Run(d.proj, d.env, "", "git", "commit", "-qm", "more")
		hook("PostToolUse", "Bash", cmd)
	}
	quiet()
	act("session start, new machine", session("s-1"))
	act("the tools of a session", tools)
	act("session start, the hub runs", session("s-2"))
	time.Sleep(6 * time.Second) // SE keeps what it knows once it is quiet
	for i, n := range []string{"1st", "2nd"} {
		act(n+" prompt", func() { hook("UserPromptSubmit", "", nil) })
		act(n+" shell call, before", func() { hook("PreToolUse", "Bash", bash) })
		act(n+" shell call, after", func() { hook("PostToolUse", "Bash", bash) })
		edit(n+" edit of a text", d.text, fmt.Sprintf("\nSee [more](none%d.md).\n", i))
		edit(n+" edit of Go", d.code, "\n// More, the "+n+".\n")
		act(n+" call after it", func() { hook("PreToolUse", "Bash", bash) }) // it brings what the edit did not wait for
		act(n+" se status", se("status"))
		act(n+" se next", se("next"))
		act(n+" se check of a file", se("check", d.text))
		act(n+" se check --all", se("check", "--all"))
		if from == "" {
			act(n+" se test", se("test"))
		}
		act(n+" git commit", commit)
		act(n+" se push", se("push"))
	}
	time.Sleep(6 * time.Second)
	real.StopHub(d.pid())
	act("session start, no hub runs", session("s-3"))
	edit("edit of Go after it", d.code, "\n// More, after a start.\n")
	act("the next call after it", func() { hook("PreToolUse", "Bash", bash) }) // it brings what the edit did not wait for
}
