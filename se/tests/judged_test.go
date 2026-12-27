package tests

// se: reads judged/*

// The real harness, headless: the agent run (real_test.go) and the grader of the judged tests (R3). Both call
// `claude -p` with a scratch home and an environment that holds only what reaches the model. Each call costs model
// calls, so they belong to the release suite and run only with SE_SUITE=1.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	agentTimeout = 15 * time.Minute
	gradeTimeout = 5 * time.Minute
	judgedDir    = "judged" // grader.md (the fixed grading prompt) and last.json (the results of the last run)
)

// modelVars are the host variables a headless harness needs to reach the model: a key or token where the machine
// has one, the API's address, the proxy and its certificates. No other host variable reaches the harness.
var modelVars = []string{"ANTHROPIC_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_BASE_URL", "HTTPS_PROXY",
	"https_proxy", "NO_PROXY", "no_proxy", "NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE"}

func agentVars() []string {
	var out []string
	for _, k := range modelVars {
		if v, ok := os.LookupEnv(k); ok {
			out = append(out, k+"="+v)
		}
	}
	return out
}

// claudePath is the harness program: SE_CLAUDE, else claude on the host's PATH.
func claudePath() (string, error) {
	if p := os.Getenv("SE_CLAUDE"); p != "" {
		return p, nil
	}
	p, err := exec.LookPath("claude")
	if err != nil {
		return "", fmt.Errorf("no claude program: install Claude Code or set SE_CLAUDE (%v)", err)
	}
	return p, nil
}

// claude runs the harness in dir with exactly env (which names HOME) and gives stdout, stderr, the exit code and
// the time to its answer. The run ends at its answer: when stdout gives the result event ({"type":"result"}), the
// harness has a moment to exit, then it and its background jobs are stopped (the exit code then comes from the
// event's is_error). stdout is what came until the answer. err is for a harness that could not start or ran out of
// time.
func claude(dir string, env, args []string, stdin string, limit time.Duration) (string, string, int, time.Duration, error) {
	p, err := claudePath()
	if err != nil {
		return "", "", -1, 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, p, args...)
	cmd.Dir, cmd.Env = dir, env
	ownGroup(cmd)
	cmd.Cancel, cmd.WaitDelay = func() error { return killGroup(cmd) }, 5*time.Second
	var o, e bytes.Buffer
	cmd.Stderr, cmd.Stdin = &e, strings.NewReader(stdin)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", "", -1, 0, err
	}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return "", "", -1, 0, err
	}
	var answered time.Duration
	isError := false
	sc := bufio.NewScanner(pipe)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		o.Write(sc.Bytes())
		o.WriteByte('\n')
		var m struct {
			Type    string `json:"type"`
			IsError bool   `json:"is_error"`
		}
		if json.Unmarshal(sc.Bytes(), &m) == nil && m.Type == "result" {
			answered, isError = time.Since(start), m.IsError
			break
		}
	}
	go func() { _, _ = io.Copy(io.Discard, pipe) }()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var stopped bool
	if answered > 0 {
		select {
		case err = <-done:
		case <-time.After(3 * time.Second):
			_ = killGroup(cmd)
			err, stopped = <-done, true
		}
	} else {
		err = <-done
	}
	if ctx.Err() != nil {
		return o.String(), e.String(), -1, 0, fmt.Errorf("claude ran out of time (%v)", limit)
	}
	if stopped {
		return o.String(), e.String(), map[bool]int{true: 1}[isError], answered, nil
	}
	var x *exec.ExitError
	if errors.As(err, &x) {
		return o.String(), e.String(), x.ExitCode(), answered, nil
	}
	return o.String(), e.String(), 0, answered, err
}

// finalText gives the final answer of a stream-json transcript: the result of its last result line.
func finalText(transcript string) string {
	text := ""
	for _, l := range strings.Split(transcript, "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil && m["type"] == "result" {
			text = fmt.Sprint(m["result"])
		}
	}
	return text
}

// rubricOK checks a judged test before it runs: a rubric of one or more criteria and a pass rule ("all", or a
// number from 1 to the number of criteria).
func rubricOK(c Case) error {
	if len(c.Rubric) == 0 {
		return errors.New("no rubric")
	}
	if _, err := passNeeds(c); err != nil {
		return err
	}
	return nil
}

// passNeeds gives how many criteria must pass.
func passNeeds(c Case) (int, error) {
	switch p := c.Pass.(type) {
	case string:
		if p == "all" {
			return len(c.Rubric), nil
		}
	case float64:
		if n := int(p); float64(n) == p && n >= 1 && n <= len(c.Rubric) {
			return n, nil
		}
	}
	return 0, fmt.Errorf("pass %v: \"all\" or a number from 1 to %d", c.Pass, len(c.Rubric))
}

type verdict struct {
	Criterion string `json:"criterion"`
	Verdict   string `json:"verdict"` // pass or fail
	Reason    string `json:"reason"`
}

// judgedResult is one judged test in last.json.
type judgedResult struct {
	ID       string    `json:"id"`
	Passed   bool      `json:"passed"`
	Pass     any       `json:"pass"`
	Count    int       `json:"criteria_passed"`
	Verdicts []verdict `json:"verdicts"`
	Error    string    `json:"error,omitempty"`
}

// gradeCase asks the grader for one verdict per criterion and applies the pass rule. A want the case also names
// must hold as well.
func gradeCase(t *testing.T, c Case, run Run, r result, before, after *state) judgedResult {
	e := judgedResult{ID: c.ID, Pass: c.Pass}
	if len(c.Want) > 0 {
		if fails := check(c, before, after, r); len(fails) > 0 {
			e.Error = "want: " + strings.Join(fails, "; ")
			return e
		}
	}
	prompt, err := graderPrompt(c, run, r, before, after)
	if err != nil {
		e.Error = err.Error()
		return e
	}
	home, dir := t.TempDir(), t.TempDir()
	env := append([]string{"HOME=" + home, "PATH=/usr/bin:/bin"}, agentVars()...)
	out, stderr, code, _, err := claude(dir, env, []string{"-p", "--max-turns", "2", "--output-format", "json"}, prompt, gradeTimeout)
	if err != nil || code != 0 {
		e.Error = fmt.Sprintf("grader: exit %d, %v: %s", code, err, strings.TrimSpace(stderr))
		return e
	}
	var res struct {
		Result string `json:"result"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		e.Error = "grader output: " + err.Error()
		return e
	}
	text := res.Result
	i, j := strings.Index(text, "{"), strings.LastIndex(text, "}")
	var ans struct {
		Criteria []struct {
			Verdict string `json:"verdict"`
			Reason  string `json:"reason"`
		} `json:"criteria"`
	}
	if i < 0 || j < i || json.Unmarshal([]byte(text[i:j+1]), &ans) != nil || len(ans.Criteria) != len(c.Rubric) {
		e.Error = fmt.Sprintf("grader answer is not one verdict per criterion: %q", text)
		return e
	}
	for k, a := range ans.Criteria {
		v := strings.ToLower(strings.TrimSpace(a.Verdict))
		if v == "pass" {
			e.Count++
		}
		e.Verdicts = append(e.Verdicts, verdict{Criterion: c.Rubric[k], Verdict: v, Reason: a.Reason})
	}
	need, _ := passNeeds(c)
	e.Passed = e.Count >= need
	return e
}

// clip keeps the end of a long text: the end of a transcript or a file says most.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "[... " + fmt.Sprint(len(s)-n) + " bytes left out ...]\n" + s[len(s)-n:]
}

// headAndTail keeps the first head and the last tail bytes of a long text, with a line that says what was cut: the
// start of a transcript holds the agent's first answer, its end the result (CR-13 #832).
func headAndTail(s string, head, tail int) string {
	if len(s) <= head+tail {
		return s
	}
	return s[:head] + "\n[... " + fmt.Sprint(len(s)-head-tail) + " bytes left out ...]\n" + s[len(s)-tail:]
}

// graderPrompt is the fixed prompt of judged/grader.md, then the case, its rubric, the run, its output, the files
// it changed and the transcript.
func graderPrompt(c Case, run Run, r result, before, after *state) (string, error) {
	g, err := os.ReadFile(filepath.Join(judgedDir, "grader.md"))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.Write(g)
	fmt.Fprintf(&b, "\n\n# The case\n\n%s (%s): %s\n\n# The rubric\n\n", c.ID, c.Source, c.Text)
	for i, k := range c.Rubric {
		fmt.Fprintf(&b, "%d. %s\n", i+1, k)
	}
	runJSON, _ := json.Marshal(run)
	fmt.Fprintf(&b, "\n# The run\n\n```json\n%s\n```\n\nExit code: %d\n\n## stdout\n\n```\n%s\n```\n\n## stderr\n\n```\n%s\n```\n",
		runJSON, r.Exit, clip(r.Stdout, 20000), clip(r.Stderr, 8000))
	if r.Value != nil || r.Err != nil {
		v, _ := json.Marshal(r.Value)
		fmt.Fprintf(&b, "\n## Answer of the call\n\n```\n%s\nerror: %v\n```\n", v, r.Err)
	}
	b.WriteString("\n# What changed\n\n")
	ch := changed(before, after)
	if len(ch) == 0 {
		b.WriteString("Nothing in the work tree, the refs or the remotes.\n")
	}
	for _, p := range ch {
		text, ok := after.Files[p]
		_, was := before.Files[p]
		switch {
		case ok:
			fmt.Fprintf(&b, "\n## %s (%s)\n\n```\n%s\n```\n", p, map[bool]string{true: "changed", false: "new"}[was], clip(text, 8000))
		case was:
			fmt.Fprintf(&b, "\n## %s (removed)\n", p)
		default:
			fmt.Fprintf(&b, "\n## %s (a ref, HEAD or a remote branch)\n", p)
		}
	}
	if r.Transcript != "" {
		fmt.Fprintf(&b, "\n# The transcript (stream-json)\n\n```\n%s\n```\n", headAndTail(r.Transcript, 20000, 40000))
	}
	return b.String(), nil
}

// writeJudged keeps the results of this run in judged/last.json.
func writeJudged(t *testing.T, es []judgedResult) {
	b, err := json.MarshalIndent(map[string]any{"run": time.Now().UTC().Format(time.RFC3339), "cases": es}, "", " ")
	if err == nil {
		err = os.WriteFile(filepath.Join(judgedDir, "last.json"), append(b, '\n'), 0o644)
	}
	if err != nil {
		t.Errorf("judged results: %v", err)
	}
	n := 0
	for _, e := range es {
		if e.Passed {
			n++
		}
	}
	t.Logf("judged: %d of %d tests pass; results in %s", n, len(es), filepath.Join("tests", judgedDir, "last.json"))
}

// CR-13 #832: the judge sees the head and the tail of a long transcript, with a line that says what was cut.
func TestHeadAndTail(t *testing.T) {
	s := strings.Repeat("h", 20000) + strings.Repeat("m", 5) + strings.Repeat("t", 40000)
	got := headAndTail(s, 20000, 40000)
	if !strings.HasPrefix(got, strings.Repeat("h", 20000)+"\n[... 5 bytes left out ...]\n") || !strings.HasSuffix(got, strings.Repeat("t", 40000)) {
		t.Fatalf("%q", got[19990:20040])
	}
	if headAndTail("short", 2, 3) != "short" {
		t.Fatal("a short text is kept whole")
	}
}
