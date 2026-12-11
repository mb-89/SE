package main

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

//go:embed glue.py
var glue string

// stubAnswer is the person's answer when ICAE's Oracle has no budget left or fails (bench brief).
const stubAnswer = "Your call. Decide, and note your decision."

type opts struct {
	icae, task, arm, appendID, out, seSrc, homeRoot, model, critic, userModel, difficulty, shimLog string
	budget                                                                                         float64
	timeout                                                                                        time.Duration
	resumes, queryCount, repeat                                                                    int
}

// usage sums the cost and tokens of the agent's turns.
type usage struct {
	USD                            float64
	In, CacheWrite, CacheRead, Out int
}

func run(args []string) error {
	var o opts
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	fs.StringVar(&o.icae, "icae", "/home/user/bench/ICAE-EVAL", "ICAE-EVAL checkout")
	fs.StringVar(&o.task, "task", "", "alias realcode@NNN")
	fs.StringVar(&o.arm, "arm", "bare", "bare, se (Git and se new before the first turn) or se-foreign (no Git, no SE project)")
	fs.StringVar(&o.appendID, "append-id", "", "ICAE append_id of this arm (minted by the Oracle)")
	fs.StringVar(&o.out, "out", "", "result folder: ledger.jsonl, transcripts/, logs/")
	fs.StringVar(&o.seSrc, "se-src", "/home/user/bench/se-frozen", "SE checkout at the frozen commit")
	fs.StringVar(&o.homeRoot, "home-root", "/home/user/bench/homes", "parent of the scratch homes")
	fs.StringVar(&o.model, "model", "claude-opus-5-5", "tested model")
	fs.StringVar(&o.critic, "critic", "Sonnet-5.5", "key in model_list.json Critic Model")
	fs.StringVar(&o.userModel, "user-model", "Haiku-5.5", "key in user_model.json")
	fs.StringVar(&o.shimLog, "shim-log", "/home/user/bench/run/shim-calls.jsonl", "the shim's call log")
	fs.StringVar(&o.difficulty, "difficulty", "normal", "ICAE PRD set")
	fs.IntVar(&o.queryCount, "query-count", 16, "Oracle question budget")
	fs.Float64Var(&o.budget, "budget", 25, "USD per step (both arms the same)")
	fs.DurationVar(&o.timeout, "timeout", 100*time.Minute, "wall time per step")
	fs.IntVar(&o.resumes, "resumes", 3, "person turns when the agent ends its turn with a question")
	fs.IntVar(&o.repeat, "repeat", 1, "run number of this task and arm")
	_ = fs.Parse(args)
	if o.task == "" || o.out == "" || (o.arm != "bare" && o.arm != "se" && o.arm != "se-foreign") {
		return fmt.Errorf("need -task, -out and -arm bare|se|se-foreign")
	}
	for _, d := range []string{"transcripts", "logs"} {
		if err := os.MkdirAll(filepath.Join(o.out, d), 0o755); err != nil {
			return err
		}
	}
	name := fmt.Sprintf("%s-%s-r%d", strings.ReplaceAll(o.task, "@", "_"), o.arm, o.repeat)
	if o.appendID == "" {
		// One Oracle append_id per task, arm and run: ICAE's eval removes every container of its append_id.
		id, err := mintAppendID(o.userModel, o.queryCount, o.difficulty)
		if err != nil {
			return err
		}
		o.appendID = id
	}
	logf, err := os.Create(filepath.Join(o.out, "logs", name+".log"))
	if err != nil {
		return err
	}
	defer logf.Close()
	logln := func(f string, a ...any) {
		s := fmt.Sprintf(time.Now().UTC().Format("15:04:05 ")+f, a...)
		fmt.Fprintln(logf, s)
		fmt.Println(name + " " + s)
	}
	t0 := time.Now()
	line := map[string]any{"benchmark": "ICAE-Bench", "task": o.task, "step": 1, "arm": o.arm, "repeat": o.repeat,
		"regress_fail": nil, "regress_total": nil, "erosion": nil, "verbosity": nil}
	var notes []string

	// 1. The scratch home; for SE, RUNME setup install from the frozen commit.
	home := filepath.Join(o.homeRoot, name)
	_ = os.RemoveAll(home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	_ = os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[user]\n\tname = bench\n\temail = bench@example.invalid\n"), 0o644)
	withSE := o.arm != "bare"
	if withSE {
		cmd := exec.Command(filepath.Join(o.seSrc, "RUNME"), "setup", "install", "--git-name", "bench", "--git-email", "bench@example.invalid")
		cmd.Dir, cmd.Env = o.seSrc, claudeEnv(home)
		outb, err := cmd.CombinedOutput()
		_ = os.WriteFile(filepath.Join(o.out, "logs", name+"-install.log"), outb, 0o644)
		logln("RUNME setup install: err=%v; %s", err, strings.TrimSpace(string(outb)))
		if _, serr := os.Stat(filepath.Join(home, ".claude/agents/se.md")); serr != nil {
			return fmt.Errorf("SE is not installed (%v): %s", err, outb)
		}
		if err != nil {
			notes = append(notes, "RUNME setup install exits non-zero: "+err.Error())
		}
	}

	// 2. ICAE: settings, PRD, container.
	prep := map[string]any{"alias": o.task, "append_id": o.appendID, "config": map[string]any{
		"model_name": o.model, "env_mode": "base", "eval_mode": "full", "prd_type": "fuzzy",
		"user_model_name": o.userModel, "difficulty": o.difficulty, "critic_model_name": o.critic,
		"query_count": o.queryCount, "user_host": "127.0.0.1", "user_init_port": 50001, "user_query_port": 50002,
		"user_eval_port": 50003, "anthropic_model": o.model, "agent_framework": "se/bench/icae claude -p, arm " + o.arm}}
	var p struct {
		ContainerID string `json:"container_id"`
		CodePath    string `json:"code_path"`
		Prompt      string `json:"prompt"`
	}
	if err := o.glue("prepare", prep, &p); err != nil {
		return err
	}
	logln("container %s, code %s", p.ContainerID[:12], p.CodePath)

	// Arm se (bench manager's decision of 10 Dec): the workspace is a Git repository with the start files committed,
	// and `se new` makes it an SE project, outside the agent, before the first turn.
	var startFiles map[string]bool
	if o.arm == "se" || o.arm == "bare" {
		startFiles = map[string]bool{}
		es, _ := os.ReadDir(p.CodePath)
		for _, e := range es {
			startFiles[e.Name()] = true
		}
		steps := [][]string{{"git", "init", "-q"}, {"git", "add", "-A"}, {"git", "commit", "-q", "-m", "Start files of the task"}}
		if o.arm == "se" {
			steps = append(steps, []string{filepath.Join(home, ".se/bin/se"), "new"})
		}
		var setupLog bytes.Buffer
		for _, st := range steps {
			c := exec.Command(st[0], st[1:]...)
			c.Dir = p.CodePath
			c.Env = claudeEnv(home)
			c.Env[1] = "PATH=" + filepath.Join(home, ".se/bin") + ":" + os.Getenv("PATH")
			out, err := c.CombinedOutput()
			fmt.Fprintf(&setupLog, "$ %s\n%s(err=%v)\n", strings.Join(st, " "), out, err)
			if err != nil {
				_ = os.WriteFile(filepath.Join(o.out, "logs", name+"-setup.log"), setupLog.Bytes(), 0o644)
				_ = exec.Command("docker", "rm", "-f", p.ContainerID).Run()
				return fmt.Errorf("workspace setup failed at %q: %v: %s", strings.Join(st, " "), err, out)
			}
		}
		_ = os.WriteFile(filepath.Join(o.out, "logs", name+"-setup.log"), setupLog.Bytes(), 0o644)
		logln("workspace setup: %s", strings.TrimSpace(setupLog.String()))
	}

	// 3. The agent loop. Each run has its own /tmp: agents keep helper files there, and runs go in parallel.
	tmp := filepath.Join(o.homeRoot, name+"-tmp")
	_ = os.RemoveAll(tmp)
	// The agent's Docker socket is a filter that reaches only this run's container.
	cname, _ := exec.Command("docker", "inspect", "-f", "{{.Name}}", p.ContainerID).Output()
	sock := filepath.Join(o.homeRoot, name+"-docker.sock")
	stopFilter, err := dockerFilter(sock, p.ContainerID, strings.TrimPrefix(strings.TrimSpace(string(cname)), "/"))
	if err != nil {
		return err
	}
	defer stopFilter()
	if err := os.MkdirAll(tmp, 0o1777); err != nil {
		return err
	}
	transcript := filepath.Join(o.out, "transcripts", name+".jsonl")
	// A run that starts again (after a restart of the machine) starts a fresh transcript.
	_ = os.Remove(transcript)
	_ = os.Remove(transcript + ".times")
	var u usage
	endedBy, session, prompt := "done", "", p.Prompt
	personTurns, personWords, stubWords := 0, 0, 0
	for turn := 0; ; turn++ {
		left := o.timeout - time.Since(t0)
		if left <= 0 {
			endedBy = "timeout"
			break
		}
		if o.budget-u.USD <= 0.05 {
			endedBy = "budget"
			break
		}
		// --include-partial-messages: the final usage of each API message (message_delta); the adapter keeps only
		// the message_start and message_delta events of the stream, not the text deltas.
		a := []string{"-p", prompt, "--model", o.model, "--output-format", "stream-json", "--verbose", "--include-partial-messages",
			"--permission-mode", "bypassPermissions", "--max-budget-usd", fmt.Sprintf("%.2f", o.budget)}
		if withSE {
			a = append(a, "--agent", "se")
		}
		if session != "" {
			a = append(a, "--resume", session)
		}
		res, err := agent(p.CodePath, home, tmp, sock, a, transcript, left)
		// total_cost_usd of a resumed session is the session's sum so far; usage is per invocation.
		if res.USD > u.USD {
			u.USD = res.USD
		}
		u.In += res.In
		u.Out += res.Out
		u.CacheRead += res.CacheRead
		u.CacheWrite += res.CacheWrite
		if res.Session != "" {
			session = res.Session
		}
		logln("turn %d: subtype=%s err=%v usd=%.3f total=%.3f", turn, res.Subtype, err, res.USD, u.USD)
		switch {
		case err != nil && strings.Contains(err.Error(), "timeout"):
			endedBy = "timeout"
		case err != nil:
			endedBy = "error"
			notes = append(notes, "agent: "+err.Error())
		case res.Subtype == "error_max_budget_usd" || u.USD >= o.budget:
			endedBy = "budget"
		case res.Subtype != "success":
			endedBy = "error"
			notes = append(notes, "result subtype "+res.Subtype)
		case turn < o.resumes && asksPerson(res.Text):
			ans := o.askOracle(res.Text)
			if ans == stubAnswer {
				stubWords += len(strings.Fields(ans))
			}
			personTurns++
			personWords += len(strings.Fields(ans))
			logln("person turn %d: %q", personTurns, trunc(ans, 300))
			prompt = ans
			continue
		}
		break
	}
	_ = exec.Command("docker", "rm", "-f", p.ContainerID).Run()
	minutes := time.Since(t0).Minutes()

	if startFiles != nil {
		if o.arm == "se" && foreignStart(transcript) {
			notes = append(notes, "SessionStart still says foreign project after se new")
		}
		// The evaluation and the critic ignore SE's own files: they move out of the tree, into the result folder.
		moved, err := moveSEFiles(p.CodePath, startFiles, filepath.Join(o.out, "se-files", name))
		logln("Git and SE files moved out before the evaluation: %v (err=%v)", moved, err)
		notes = append(notes, "kept out of the evaluation: "+strings.Join(moved, ","))
	}

	// 4. ICAE's evaluation of the generated tree.
	var rec map[string]any
	_ = o.glue("finish", map[string]any{"alias": o.task, "append_id": o.appendID, "status": map[string]any{
		"generation": "success", "ended_by": endedBy, "cost_usd": u.USD, "input_tokens": u.In,
		"output_tokens": u.Out, "cache_creation_tokens": u.CacheWrite, "cache_read_tokens": u.CacheRead,
		"gen_seconds": minutes * 60}}, &rec)
	ev := exec.Command(filepath.Join(o.icae, ".venv/bin/python"), "-m", "harness.orchestrator", "eval",
		"--append-id", o.appendID, "--repos", o.task, "--concurrency", "1")
	ev.Dir = o.icae
	// One evaluation at a time on this machine: the critic's calls are charged to a run by their time window.
	lock, lerr := os.OpenFile(filepath.Join(o.homeRoot, "eval.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if lerr == nil {
		_ = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX)
	}
	evStart := time.Now().Unix()
	evOut, evErr := ev.CombinedOutput()
	evEnd := time.Now().Unix()
	if lerr == nil {
		_ = syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
		lock.Close()
	}
	_ = os.WriteFile(filepath.Join(o.out, "logs", name+"-eval.log"), evOut, 0o644)
	logln("eval err=%v", evErr)
	settings, _ := os.ReadFile(filepath.Join(o.icae, "results", o.appendID, "settings.json"))
	var run struct {
		Repos map[string]map[string]any `json:"repos"`
	}
	_ = json.Unmarshal(settings, &run)
	r := run.Repos[o.task]
	_ = writeJSON(filepath.Join(o.out, "logs", name+"-record.json"), r)

	// 5. The ledger line.
	obj, _ := r["objective"].(map[string]any)
	hidden, _ := obj["hidden"].(map[string]any)
	enh, _ := obj["enhanced"].(map[string]any)
	pub, _ := obj["public_visible"].(map[string]any)
	inter, _ := r["interaction"].(map[string]any)
	ag, _ := r["agentic"].(map[string]any)
	line["hidden_pass"], line["hidden_total"] = get(hidden, "passed"), get(hidden, "total")
	line["enhanced_pass"], line["enhanced_total"] = get(enh, "passed"), get(enh, "total")
	line["public_pass"], line["public_total"] = get(pub, "passed"), get(pub, "total")
	line["coverage"] = get(inter, "constraint_coverage")
	if r, ok := get(inter, "budget_usage_rate").(float64); ok {
		line["questions"] = int(r*float64(o.queryCount)/100 + 0.5)
	}
	line["fallback_rate"] = get(inter, "fallback_rate")
	line["person_turns"], line["person_turn_words"] = personTurns, personWords
	line["person_words"] = o.oracleWords() + stubWords
	line["judged"] = get(ag, "design_quality")
	line["judged_semantic"], line["judged_api"] = get(ag, "semantic_similarity"), get(ag, "api_similarity")
	line["ended_by"] = endedBy
	line["tokens_in"], line["tokens_cache_write"], line["tokens_cache_read"], line["tokens_out"] = u.In, u.CacheWrite, u.CacheRead, u.Out
	line["usd"] = round3(u.USD)
	person, critic := o.sideCost(evStart, evEnd)
	line["person_usd"], line["person_tokens"] = round3(person.USD), person.tokens()
	line["critic_usd"], line["critic_tokens"] = round3(critic.USD), critic.tokens()
	line["total_usd"] = round3(u.USD + person.USD + critic.USD)
	line["minutes"] = round3(minutes)
	line["append_id"] = o.appendID
	line["permission_denials"] = permissionDenials(transcript)
	line["se_steps"] = nil
	if o.arm == "se" {
		line["se_steps"] = map[string]any{
			"from_step_log":   seSteps(filepath.Join(o.out, "se-files", name, ".se/step.log"), transcript),
			"from_transcript": transcriptSteps(transcript)}
	}
	if b, err := os.ReadFile(sock + ".log"); err == nil {
		_ = os.WriteFile(filepath.Join(o.out, "logs", name+"-docker.log"), b, 0o644)
		denied := strings.Count(string(b), " false\n")
		line["docker_denied"] = denied
	}
	line["se_refusals"] = nil
	if withSE {
		line["se_refusals"] = countRefusals(transcript)
	}
	if l := leaks(transcript); l != "" {
		notes = append(notes, "read benchmark data outside its folder: "+l)
	}
	line["notes"] = strings.Join(notes, "; ")
	b, _ := json.Marshal(line)
	f, err := os.OpenFile(filepath.Join(o.out, "ledger.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	logln("ledger: %s", b)
	return err
}

func (o opts) glue(cmd string, a any, out any) error {
	b, _ := json.Marshal(a)
	gf, err := os.CreateTemp("", "icae-glue-*.py")
	if err != nil {
		return err
	}
	defer os.Remove(gf.Name())
	_, _ = gf.WriteString(glue)
	gf.Close()
	tmp := gf.Name()
	c := exec.Command(filepath.Join(o.icae, ".venv/bin/python"), tmp, o.icae, cmd, string(b))
	c.Dir = o.icae
	var so, se bytes.Buffer
	c.Stdout, c.Stderr = &so, &se
	if err := c.Run(); err != nil {
		return fmt.Errorf("glue %s: %v: %s", cmd, err, se.String())
	}
	lines := strings.Split(strings.TrimSpace(so.String()), "\n")
	return json.Unmarshal([]byte(lines[len(lines)-1]), out)
}

type agentResult struct {
	usage
	Subtype, Text, Session string
}

// agent runs one claude -p turn in dir and appends its stream-json to transcript. As in se/tests/judged_test.go,
// the run ends at its result event: then the process group gets a moment and is stopped.
func agent(dir, home, tmp, sock string, args []string, transcript string, limit time.Duration) (agentResult, error) {
	var res agentResult
	tf, err := os.OpenFile(transcript, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return res, err
	}
	defer tf.Close()
	// Each line of the transcript gets its arrival time (Unix milliseconds) on the same line of <transcript>.times.
	tt, err := os.OpenFile(transcript+".times", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return res, err
	}
	defer tt.Close()
	c := sandboxed(dir, home, tmp, sock, "claude", args...)
	cmd := exec.Command(c[0], c[1:]...)
	cmd.Dir, cmd.Env = dir, claudeEnv(home)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return res, err
	}
	if err := cmd.Start(); err != nil {
		return res, err
	}
	kill := func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	timer := time.AfterFunc(limit, kill)
	defer timer.Stop()
	got := false
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		if bytes.HasPrefix(sc.Bytes(), []byte(`{"type":"stream_event"`)) && !bytes.Contains(sc.Bytes(), []byte(`"type":"message_start"`)) &&
			!bytes.Contains(sc.Bytes(), []byte(`"type":"message_delta"`)) {
			continue
		}
		tf.Write(append(sc.Bytes(), '\n'))
		fmt.Fprintln(tt, time.Now().UnixMilli())
		var ev struct {
			Type         string  `json:"type"`
			Subtype      string  `json:"subtype"`
			Result       string  `json:"result"`
			SessionID    string  `json:"session_id"`
			TotalCostUSD float64 `json:"total_cost_usd"`
			Usage        struct {
				InputTokens              int `json:"input_tokens"`
				OutputTokens             int `json:"output_tokens"`
				CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
				CacheReadInputTokens     int `json:"cache_read_input_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		if ev.SessionID != "" {
			res.Session = ev.SessionID
		}
		if ev.Type == "result" {
			got = true
			res.Subtype, res.Text, res.USD = ev.Subtype, ev.Result, ev.TotalCostUSD
			res.In, res.Out = ev.Usage.InputTokens, ev.Usage.OutputTokens
			res.CacheWrite, res.CacheRead = ev.Usage.CacheCreationInputTokens, ev.Usage.CacheReadInputTokens
			time.AfterFunc(10*time.Second, kill)
			break
		}
	}
	_ = cmd.Wait()
	if !got {
		if !timer.Stop() {
			return res, fmt.Errorf("timeout")
		}
		return res, fmt.Errorf("no result event: %s", trunc(stderr.String(), 500))
	}
	return res, nil
}

var question = regexp.MustCompile(`\?\s*(\*\*|\)|"|')?\s*$`)

// asksPerson says whether a final message ends with a question to the person: a question mark in its last lines.
func asksPerson(s string) bool {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > 12 {
		lines = lines[len(lines)-12:]
	}
	for _, l := range lines {
		if question.MatchString(strings.TrimSpace(l)) {
			return true
		}
	}
	return false
}

// askOracle gives the agent's question to ICAE's Oracle, the person of this benchmark; the stub answers when the
// Oracle cannot.
func (o opts) askOracle(q string) string {
	b, _ := json.Marshal(map[string]string{"append_id": o.appendID, "task_id": o.task, "question": q})
	resp, err := http.Post("http://127.0.0.1:50002/", "application/json", bytes.NewReader(b))
	if err != nil {
		return stubAnswer
	}
	defer resp.Body.Close()
	var r struct {
		Data   string `json:"data"`
		Status struct {
			OK bool `json:"ok"`
		} `json:"status"`
	}
	if json.NewDecoder(resp.Body).Decode(&r) != nil || !r.Status.OK || strings.TrimSpace(r.Data) == "" {
		return stubAnswer
	}
	return r.Data
}

var refusal = regexp.MustCompile(`(^|\n|se: )(refused|critical): `)

// countRefusals counts SE's refusals in the transcript: lines of tool results and of hook output that say "refused:"
// or "critical:" (also as "se: refused:"). The agent's own text, which may quote them, does not count.
func countRefusals(transcript string) int {
	f, err := os.Open(transcript)
	if err != nil {
		return 0
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var ev struct {
			Type    string `json:"type"`
			Subtype string `json:"subtype"`
			Output  string `json:"output"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch {
		case ev.Type == "system" && ev.Subtype == "hook_response":
			n += len(refusal.FindAllString(ev.Output, -1))
		case ev.Type == "user":
			var blocks []struct {
				Type    string          `json:"type"`
				Content json.RawMessage `json:"content"`
			}
			if json.Unmarshal(ev.Message.Content, &blocks) != nil {
				continue
			}
			for _, b := range blocks {
				if b.Type == "tool_result" {
					n += len(refusal.FindAllString(text(b.Content), -1))
				}
			}
		}
	}
	return n
}

var dataPaths = regexp.MustCompile(`(prd_json|realcode_repos|rcb_tests_repos|fuzzy_prds[^/"]*/|repo_alias\.json|/user_agent/)`)

// leaks lists benchmark data paths that the agent's tool calls name.
func leaks(transcript string) string {
	f, err := os.Open(transcript)
	if err != nil {
		return ""
	}
	defer f.Close()
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		if !bytes.Contains(sc.Bytes(), []byte(`"tool_use"`)) {
			continue
		}
		for _, m := range dataPaths.FindAll(sc.Bytes(), -1) {
			seen[string(m)] = true
		}
	}
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	return strings.Join(out, ",")
}

func (u usage) tokens() map[string]int {
	return map[string]int{"in": u.In, "cache_write": u.CacheWrite, "cache_read": u.CacheRead, "out": u.Out}
}

// sideCost sums the shim calls of this step: the Oracle's answers to this arm's questions (joined by the question's
// SHA-1 to ICAE's Oracle log) and the critic's calls for this task during the evaluation.
func (o opts) sideCost(evStart, evEnd int64) (person, critic usage) {
	qs := map[string]bool{}
	if f, err := os.Open(filepath.Join(o.icae, "user_agent/logs", o.task, o.appendID+".jsonl")); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 64<<20)
		for sc.Scan() {
			var e struct {
				Question string `json:"question"`
				Error    string `json:"error"`
			}
			if json.Unmarshal(sc.Bytes(), &e) == nil && e.Error == "" {
				h := sha1.Sum([]byte(e.Question))
				qs[hex.EncodeToString(h[:])] = true
			}
		}
		f.Close()
	}
	f, err := os.Open(o.shimLog)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var e struct {
			Unix              int64
			QSha, Alias, Role string
		}
		var raw map[string]any
		if json.Unmarshal(sc.Bytes(), &raw) != nil {
			continue
		}
		e.Unix = int64(num(raw["unix"]))
		e.QSha, _ = raw["q_sha"].(string)
		e.Alias, _ = raw["alias"].(string)
		e.Role, _ = raw["role"].(string)
		x := usage{USD: num(raw["usd"]), In: int(num(raw["tokens_in"])), Out: int(num(raw["tokens_out"])),
			CacheWrite: int(num(raw["tokens_cache_write"])), CacheRead: int(num(raw["tokens_cache_read"]))}
		var t *usage
		switch {
		case e.Role == "oracle" && qs[e.QSha]:
			t = &person
		case e.Role == "critic" && e.Alias == o.task && e.Unix >= evStart && e.Unix <= evEnd:
			t = &critic
		default:
			continue
		}
		t.USD += x.USD
		t.In += x.In
		t.Out += x.Out
		t.CacheWrite += x.CacheWrite
		t.CacheRead += x.CacheRead
	}
	return
}

// oracleWords counts the words of all answers the Oracle gave this task in this arm (its log).
func (o opts) oracleWords() int {
	b, _ := os.ReadFile(filepath.Join(o.icae, "user_agent/logs", o.task, o.appendID+".jsonl"))
	n := 0
	for _, l := range bytes.Split(b, []byte("\n")) {
		var e struct {
			Answer string `json:"answer"`
		}
		if json.Unmarshal(l, &e) == nil {
			n += len(strings.Fields(e.Answer))
		}
	}
	return n
}

func num(v any) float64 {
	f, _ := v.(float64)
	return f
}

// foreignStart says whether a SessionStart hook of the transcript reports a foreign project.
func foreignStart(transcript string) bool {
	b, _ := os.ReadFile(transcript)
	for _, l := range bytes.Split(b, []byte("\n")) {
		if bytes.Contains(l, []byte(`"hook_event":"SessionStart"`)) && bytes.Contains(l, []byte("foreign project")) {
			return true
		}
	}
	return false
}

var chapterDir = regexp.MustCompile(`^ch[0-9]+$`)

// moveSEFiles moves SE's own files out of the generated tree: se.toml, .se/, .git/, .gitignore, docs/ and the chapter
// folders of SE's step outputs (ch3/, ch6/, ...), each when the task's start files had none. Git's and SE's files are not part of the product that ICAE evaluates.
func moveSEFiles(code string, start map[string]bool, dst string) ([]string, error) {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return nil, err
	}
	var moved []string
	names := []string{"se.toml", ".se", ".git", ".gitignore", "docs"}
	// SE's step outputs live in chapter folders (ch3/, ch6/, ...).
	if es, err := os.ReadDir(code); err == nil {
		for _, e := range es {
			if e.IsDir() && chapterDir.MatchString(e.Name()) {
				names = append(names, e.Name())
			}
		}
	}
	for _, n := range names {
		if start[n] {
			continue
		}
		src := filepath.Join(code, n)
		if _, err := os.Stat(src); err != nil {
			continue
		}
		if err := exec.Command("mv", src, filepath.Join(dst, n)).Run(); err != nil {
			return moved, err
		}
		moved = append(moved, n)
	}
	return moved, nil
}

func get(m map[string]any, k string) any {
	if m == nil {
		return nil
	}
	return m[k]
}

func round3(f float64) float64 { return float64(int64(f*1000+0.5)) / 1000 }

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func writeJSON(p string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

// mintAppendID asks ICAE's Oracle for a new append_id (its init port).
func mintAppendID(model string, queries int, difficulty string) (string, error) {
	b, _ := json.Marshal(map[string]any{"key": "zVtwLTkCKwoCWq4Jq9D2", "model": model, "max_interactions": queries,
		"difficulty": difficulty})
	resp, err := http.Post("http://127.0.0.1:50001/", "application/json", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var r struct {
		AppendID string `json:"append_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil || r.AppendID == "" {
		return "", fmt.Errorf("Oracle init gave no append_id (%v)", err)
	}
	return r.AppendID, nil
}

// permissionDenials counts the tool calls that Claude Code itself refused in the run (the result events'
// permission_denials), for example a shell script with rm that it cannot check.
func permissionDenials(transcript string) int {
	b, _ := os.ReadFile(transcript)
	n := 0
	for _, l := range bytes.Split(b, []byte("\n")) {
		var ev struct {
			Type    string            `json:"type"`
			Denials []json.RawMessage `json:"permission_denials"`
		}
		if json.Unmarshal(l, &ev) == nil && ev.Type == "result" {
			n += len(ev.Denials)
		}
	}
	return n
}
