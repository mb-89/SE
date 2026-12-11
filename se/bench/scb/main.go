//go:build unix

// Command scb is the SlopCodeBench adapter of the benchmark pilot (ch8/bench-brief.md). SlopCodeBench's agent
// integration runs it in place of `claude`, with the same arguments. It runs `claude -p` headless with stream-json
// output. When a turn ends without the done marker, the stub person answers and the adapter resumes the session
// (--resume). It stops at the done marker, the budget, the stub-answer cap or the time limit. The se arm first runs
// `RUNME setup install` from the frozen SE copy, once per container, then starts each turn with `--agent se`.
//
// stdout is the stream of all turns. Each turn's own result event is renamed to "adapter_turn_result", and one
// final "result" event carries the sums, so the harness counts the cost of the whole checkpoint once.
//
// Settings come from the environment:
//
//	SCB_CLAUDE       the claude program (default: claude)
//	SCB_ARM          bare or se (default: bare)
//	SCB_SE_DIR       the SE copy with bin/runme and bin/se (se arm only, default /opt/se)
//	SCB_DONE_MARKER  the line that ends the work (default: SCB-DONE)
//	SCB_STUB         the stub person's answer
//	SCB_MAX_STUB     the cap of stub answers per checkpoint (default 8)
//	SCB_BUDGET_USD   the budget per checkpoint in USD (default 10)
//	SCB_TIME_LIMIT_S the time limit per checkpoint in seconds (default 2400)
//	SCB_GIT_INIT     1: make the workspace a Git repository with one commit, once (both arms)
//	SCB_SE_NEW       1: make the workspace an SE project with `se new`, once (se arm), as a person starts one
//	SCB_GIT_NAME, SCB_GIT_EMAIL  when set, the se arm passes them to the installer (--git-name, --git-email)
//	SCB_PATH_CHECK   1: log `command -v se` and `command -v python` in the agent's environment before the first turn
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const defaultStub = "Your call. Decide, and note your decision."

type usage struct {
	Input      int64 `json:"input_tokens"`
	CacheWrite int64 `json:"cache_creation_input_tokens"`
	CacheRead  int64 `json:"cache_read_input_tokens"`
	Output     int64 `json:"output_tokens"`
}

func (u *usage) add(o usage) {
	u.Input += o.Input
	u.CacheWrite += o.CacheWrite
	u.CacheRead += o.CacheRead
	u.Output += o.Output
}

// turn is what one `claude -p` run gave.
type turn struct {
	Session string
	Cost    float64
	Usage   usage
	Text    string
	IsError bool
	Subtype string
	Exit    int
	Got     bool // a result event came
	BgWaits int  // results after which the adapter waited for claude's open background tasks
	Results int  // result events in this claude run
}

type config struct {
	claude, arm, seDir, marker, stub string
	maxStub                          int
	budget                           float64
	limit                            time.Duration
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func readConfig() config {
	c := config{claude: env("SCB_CLAUDE", "claude"), arm: env("SCB_ARM", "bare"), seDir: env("SCB_SE_DIR", "/opt/se"),
		marker: env("SCB_DONE_MARKER", "SCB-DONE"), stub: env("SCB_STUB", defaultStub)}
	c.maxStub, _ = strconv.Atoi(env("SCB_MAX_STUB", "8"))
	c.budget, _ = strconv.ParseFloat(env("SCB_BUDGET_USD", "10"), 64)
	s, _ := strconv.Atoi(env("SCB_TIME_LIMIT_S", "2400"))
	c.limit = time.Duration(s) * time.Second
	return c
}

// split gives the claude arguments before the prompt, the prompt, and whether the harness asked to continue.
func split(args []string) (pass []string, prompt string, cont bool) {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--":
			if i+1 < len(args) {
				prompt = strings.Join(args[i+1:], " ")
			}
			return pass, prompt, cont
		case "--continue", "-c":
			cont = true
		case "--print", "-p":
		default:
			pass = append(pass, a)
		}
	}
	return pass, prompt, cont
}

var out = bufio.NewWriterSize(os.Stdout, 1<<16)

func emit(v any) {
	b, _ := json.Marshal(v)
	out.Write(append(b, '\n'))
	out.Flush()
}

// adapterVersion names the adapter's behaviour at the end of a turn, for the ledger (adapter_version).
// 1: stop claude's process group 10 s after each result event. 2: the same, except while claude's background tasks
// (task_started without a closing task_notification) are open: then the adapter waits, and gives claude 120 s after
// the last task ends to go on by itself.
const adapterVersion = "2"

// run runs one claude turn and forwards its stream. After a result event it stops claude a moment later, since
// claude may keep jobs alive; while claude's own background tasks are open it waits for them instead (version 2).
func run(ctx context.Context, c config, args []string) turn {
	cmd := exec.Command(c.claude, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin = strings.NewReader("")
	cmd.Stderr = os.Stderr
	pipe, err := cmd.StdoutPipe()
	t := turn{Exit: -1}
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		emit(map[string]any{"type": "adapter_error", "error": err.Error()})
		return t
	}
	kill := func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			kill()
		case <-done:
		}
	}()
	var timer *time.Timer // the pending stop of claude's group, re-armed or cancelled as the stream goes on
	arm := func(d time.Duration) {
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(d, kill)
	}
	disarm := func() {
		if timer != nil {
			timer.Stop()
			timer = nil
		}
	}
	open := map[string]bool{} // claude's background tasks that have started and not yet ended
	results := 0
	sc := bufio.NewScanner(pipe)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		line := sc.Bytes()
		var ev map[string]any
		if json.Unmarshal(line, &ev) != nil {
			out.Write(append(append([]byte{}, line...), '\n'))
			out.Flush()
			continue
		}
		if s, ok := ev["session_id"].(string); ok && s != "" {
			t.Session = s
		}
		if ev["type"] == "system" {
			id, _ := ev["task_id"].(string)
			switch ev["subtype"] {
			case "task_started":
				if id != "" {
					open[id] = true
				}
			case "task_notification":
				if st, _ := ev["status"].(string); id != "" && st != "" && st != "running" {
					delete(open, id)
					if results > 0 && len(open) == 0 { // the waited-for tasks ended: let claude go on, else stop it
						arm(120 * time.Second)
					}
				}
			}
		}
		if ev["type"] != "result" {
			if ev["type"] == "assistant" && results > 0 {
				disarm() // claude went on by itself after its result
			}
			out.Write(append(append([]byte{}, line...), '\n'))
			out.Flush()
			continue
		}
		var r struct {
			Cost    float64 `json:"total_cost_usd"`
			Usage   usage   `json:"usage"`
			Result  string  `json:"result"`
			IsError bool    `json:"is_error"`
			Subtype string  `json:"subtype"`
		}
		_ = json.Unmarshal(line, &r)
		results++
		// total_cost_usd and modelUsage add up over the results of one claude run; usage is the last turn's only.
		t.Usage.add(r.Usage)
		t.Cost, t.Text, t.IsError, t.Subtype, t.Got = r.Cost, r.Result, r.IsError, r.Subtype, true
		ev["type"] = "adapter_turn_result"
		ev["adapter_process_result"] = results
		ids := make([]string, 0, len(open))
		for id := range open {
			ids = append(ids, id)
		}
		ev["adapter_open_tasks"] = ids
		emit(ev)
		if len(open) > 0 { // claude's background tasks still run: wait for them (version 2)
			t.BgWaits++
			disarm()
			emit(map[string]any{"type": "adapter_wait_background", "open_tasks": ids})
			continue
		}
		arm(10 * time.Second) // the answer is in: give claude a moment to exit, then stop its group
	}
	_, _ = io.Copy(io.Discard, pipe)
	werr := cmd.Wait()
	disarm()
	close(done)
	t.Results = results
	if cmd.ProcessState != nil {
		t.Exit = cmd.ProcessState.ExitCode()
	}
	if werr != nil && !t.Got {
		emit(map[string]any{"type": "adapter_error", "error": werr.Error()})
	}
	return t
}

// setupSE runs `RUNME setup install` once per home: the se arm's container installs SE before its first turn.
func setupSE(ctx context.Context, c config) map[string]any {
	home, _ := os.UserHomeDir()
	if _, err := os.Stat(home + "/.se/apm.lock"); err == nil {
		return map[string]any{"type": "adapter_se_setup", "skipped": "already installed"}
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	start := time.Now()
	args := []string{"setup", "install"}
	if n, e := os.Getenv("SCB_GIT_NAME"), os.Getenv("SCB_GIT_EMAIL"); n != "" && e != "" {
		args = append(args, "--git-name", n, "--git-email", e)
	}
	cmd := exec.Command(c.seDir+"/RUNME", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin = strings.NewReader("")
	var buf strings.Builder
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Start()
	if err == nil {
		go func() { <-ctx.Done(); _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }()
		err = cmd.Wait()
	}
	exit := -1
	if cmd.ProcessState != nil {
		exit = cmd.ProcessState.ExitCode()
	}
	r := map[string]any{"type": "adapter_se_setup", "args": args, "exit": exit, "output": buf.String(),
		"seconds": time.Since(start).Seconds(), "timed_out": ctx.Err() != nil}
	if err != nil {
		r["error"] = err.Error()
	}
	return r
}

// sh runs a command in the workspace and gives its exit code and output.
func sh(name string, args ...string) (int, string) {
	cmd := exec.Command(name, args...)
	b, err := cmd.CombinedOutput()
	if err != nil && cmd.ProcessState == nil {
		return -1, err.Error()
	}
	return cmd.ProcessState.ExitCode(), string(b)
}

// prepare makes the workspace a Git repository and, for the se arm, an SE project, once per workspace.
func prepare(c config) map[string]any {
	r := map[string]any{"type": "adapter_workspace"}
	if os.Getenv("SCB_GIT_INIT") == "1" {
		if _, err := os.Stat(".git"); err != nil {
			_, o1 := sh("git", "init", "-q")
			_, o2 := sh("git", "add", "-A")
			code, o3 := sh("git", "commit", "-q", "--allow-empty", "-m", "Start: the workspace as the benchmark gives it")
			r["git_init"] = map[string]any{"exit": code, "output": o1 + o2 + o3}
		}
	}
	if c.arm == "se" && os.Getenv("SCB_SE_NEW") == "1" {
		if _, err := os.Stat("se.toml"); err != nil {
			home, _ := os.UserHomeDir()
			code, out := sh(home+"/.se/bin/se", "new")
			r["se_new"] = map[string]any{"exit": code, "output": out}
			_, o2 := sh("git", "add", "-A")
			code2, o3 := sh("git", "commit", "-q", "-m", "se new: the person starts an SE project")
			r["se_new_commit"] = map[string]any{"exit": code2, "output": o2 + o3}
		}
	}
	return r
}

func main() {
	c := readConfig()
	pass, prompt, cont := split(os.Args[1:])
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), c.limit)
	defer cancel()

	setup := map[string]any(nil)
	if c.arm == "se" {
		setup = setupSE(ctx, c)
		emit(setup)
		pass = append(pass, "--agent", "se")
	}
	if w := prepare(c); len(w) > 1 {
		emit(w)
	}
	if os.Getenv("SCB_PATH_CHECK") == "1" {
		code, o := sh("sh", "-c", "echo se=$(command -v se); echo python=$(command -v python); echo python3=$(command -v python3); echo TMPDIR=$TMPDIR; echo PATH=$PATH")
		emit(map[string]any{"type": "adapter_path_check", "exit": code, "output": o})
	}

	var total usage
	var cost float64
	var turns, stubs, bgWaits, maxResults int
	var last turn
	session, endedBy, msg := "", "", prompt
	for {
		args := append([]string{"-p"}, pass...)
		switch {
		case session != "":
			args = append(args, "--resume", session)
		case cont:
			args = append(args, "--continue")
		}
		args = append(args, "--", msg)
		emit(map[string]any{"type": "adapter_turn", "turn": turns + 1, "person": map[bool]string{true: "", false: msg}[turns == 0]})
		t := run(ctx, c, args)
		turns++
		bgWaits += t.BgWaits
		if t.Results > maxResults {
			maxResults = t.Results
		}
		cost += t.Cost
		total.add(t.Usage)
		if t.Session != "" {
			session = t.Session
		}
		last = t
		switch {
		case ctx.Err() != nil:
			endedBy = "timeout"
		case !t.Got, t.IsError:
			endedBy = "error"
		case strings.Contains(t.Text, c.marker):
			endedBy = "done"
		case cost >= c.budget:
			endedBy = "budget"
		case stubs >= c.maxStub:
			endedBy = "budget" // the stub-answer cap is part of the budget
		case session == "":
			endedBy = "error"
		}
		if endedBy != "" {
			break
		}
		stubs++
		msg = c.stub
	}
	minutes := time.Since(start).Minutes()
	emit(map[string]any{
		"type": "result", "subtype": "success", "is_error": turns == 0 || (endedBy == "error" && cost == 0),
		"total_cost_usd": cost, "usage": total, "result": last.Text, "session_id": session, "num_turns": turns,
		"adapter": map[string]any{"ended_by": endedBy, "turns": turns, "stub_answers": stubs, "arm": c.arm,
			"minutes": minutes, "last_subtype": last.Subtype, "last_is_error": last.IsError, "last_exit": last.Exit,
			"se_setup": setup, "adapter_version": adapterVersion, "background_waits": bgWaits,
			"max_results_per_run": maxResults},
	})
	fmt.Fprintf(os.Stderr, "scb adapter: ended_by=%s turns=%d cost=%.4f minutes=%.1f version=%s background_waits=%d\n",
		endedBy, turns, cost, minutes, adapterVersion, bgWaits)
}
