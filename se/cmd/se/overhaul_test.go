package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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
	hook := real.Build(t, d.tmp, "se-hook", "se/cmd/se-hook")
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
