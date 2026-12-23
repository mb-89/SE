package tests

// Real mode (SE_MODE=real): the same tables against the spawned `se` binary, a temp folder and real git. Each
// wave runs it once as its integration test. This file and judged_test.go (the grader and the agent's harness) are
// the only test files that touch the disk, spawn programs or run git outside the I/O modules.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/agent"
	"se/internal/api"
	"se/internal/app"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/testkit/cost"
	"se/tests/sandbox"
)

var bin string // folder with se and the harness stand-in

// tools are the host programs a case may need besides se and the stand-ins. The spawned se sees only these on
// PATH, not the host's PATH, so a case controls which harness and which tools exist (C21.u13: no harness).
var tools = []string{"git", "go", "sh"} // sh: the RAID check lines (F22)

// source is the root of the source checkout under test (SE as released before a release, CR-13 #823); a setup
// step reads it as $SE_SOURCE.
var source string

var exe = map[bool]string{true: ".exe"}[runtime.GOOS == "windows"]

// identity lets the real git of setup and of SE commit on any machine.
var identity = []string{"GIT_AUTHOR_NAME=SE Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
	"GIT_COMMITTER_NAME=SE Test", "GIT_COMMITTER_EMAIL=test@example.invalid"}

// realMain builds se and the harness stand-in, then runs the tests.
func realMain(m *testing.M) int {
	dir, err := os.MkdirTemp("", "se-bin-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	defer os.RemoveAll(dir)
	top, err := exec.Command("git", "-C", "..", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "the source checkout:", err)
		return 2
	}
	source = strings.TrimSpace(string(top))
	for _, b := range [][2]string{{"se" + exe, "./cmd/se"}, {"se-hub" + exe, "./cmd/se-hub"}, {"se-modules" + exe, "./cmd/se-modules"}, {"se-hook" + exe, "./cmd/se-hook"}, {"runme" + exe, "./cmd/runme"}, {"fake" + exe, "./tests/fake"}} {
		c := exec.Command("go", "build", "-o", filepath.Join(dir, b[0]), b[1])
		c.Dir = ".."
		if out, err := c.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "build %s: %v\n%s", b[1], err, out)
			return 2
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "tools"), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	for _, t := range tools {
		p, err := exec.LookPath(t)
		if err == nil {
			err = os.Symlink(p, filepath.Join(dir, "tools", filepath.Base(p)))
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "tool %s: %v\n", t, err)
			return 2
		}
	}
	bin = dir
	return m.Run()
}

// realWorld is a case's folder, and a folder outside it for the harness's env files.
type realWorld struct{ dir, harness string }

func newReal(t *testing.T) *realWorld { return &realWorld{dir: t.TempDir(), harness: t.TempDir()} }

func (w *realWorld) git(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = w.dir, append(os.Environ(), identity...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %v: %s", args, err, out)
	}
	return nil
}

func (w *realWorld) write(p, text string) error {
	full := filepath.Join(w.dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(text), 0o644)
}

func (w *realWorld) setup(c *Case, step string, v any) error {
	var err error
	switch step {
	case "repo", "se_project":
		branch := "main"
		if s, ok := v.(string); ok && s != "" {
			branch = s
		}
		if err = w.git("init", "-q", "-b", branch); err == nil {
			err = w.git("commit", "-q", "--allow-empty", "-m", "start")
		}
		if err == nil && step == "se_project" {
			if err = w.write("se.yaml", "project: {se: "+releases.This()+"}\n"); err == nil {
				if err = w.git("add", "se.yaml"); err == nil {
					err = w.git("commit", "-q", "-m", "se project")
				}
			}
		}
	case "file":
		m, _ := v.(map[string]any)
		err = w.write(fmt.Sprint(m["path"]), fmt.Sprint(m["text"]))
	case "commit":
		// git add -A but the local paths of C41, as the .gitignore of se new leaves them out
		add := []string{"add", "-A", "--", "."}
		for _, l := range resolve.BuiltinTable().Local {
			add = append(add, ":(exclude)"+l)
		}
		if err = w.git(add...); err == nil {
			err = w.git("commit", "-q", "--allow-empty", "-m", fmt.Sprint(v))
		}
	case "sandbox":
		// a clone of the SB1 sandbox at its seed, on main (AT1.1 A5): a bare sandbox beside the case folder, reset by
		// the code path of SB1's command
		bare := filepath.Join(w.harness, "sandbox.git")
		if err = exec.Command("git", "init", "-q", "--bare", "-b", "main", bare).Run(); err == nil {
			if err = w.git("init", "-q", "-b", "main"); err == nil {
				err = w.git("remote", "add", "origin", bare)
			}
		}
		if err == nil {
			o := sandbox.Real(w.dir, bare, identity...)
			defer o.Close()
			_, err = sandbox.Reset(o)
		}
	case "env":
		m, _ := v.(map[string]any)
		for k, x := range m {
			c.Extra[k] = fmt.Sprint(x)
		}
	case "chat":
		id, set := chatStep(v)
		args, stdin, e := sessionStart(id, w.dir)
		if e != nil {
			return e
		}
		if r := w.se(c, nil, stdin, args); r.Exit != 0 && !r.NotImplemented() {
			return fmt.Errorf("session start: exit %d %s", r.Exit, r.Stderr)
		}
		c.Chat = id
		if len(set) > 0 {
			p, text, line := chatFiles(id, set, clock.Real{}.Now())
			if err = w.write(p, text); err == nil {
				old, _ := os.ReadFile(filepath.Join(w.dir, ".se", "op.log"))
				err = w.write(".se/op.log", string(old)+line)
			}
		}
	case "transcript":
		chat, lines := transcriptStep(v)
		home := w.home(c)
		root, e := filepath.EvalSymlinks(w.dir) // git names the repository by its real path
		if e != nil {
			return e
		}
		dir := filepath.Join(home, ".claude", "projects", harness.ProjectFolder(root))
		if err = os.MkdirAll(dir, 0o755); err == nil {
			err = os.WriteFile(filepath.Join(dir, chat+".jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o600)
		}
	case "fake":
		name, version := fakeStep(v)
		b, e := os.ReadFile(filepath.Join(bin, "fake"+exe))
		if e == nil {
			fd := filepath.Join(w.dir, ".fakebin")
			_ = os.MkdirAll(fd, 0o755)
			e = os.WriteFile(filepath.Join(fd, name+exe), b, 0o755)
			if e == nil && version != "" {
				e = os.WriteFile(filepath.Join(fd, name+".version"), []byte(version+"\n"), 0o644)
			}
		}
		err = e
	case "home_file":
		// a file in the scratch home of the agent's harness (what an installer leaves there)
		m, _ := v.(map[string]any)
		home := w.home(c)
		full := filepath.Join(home, filepath.FromSlash(fmt.Sprint(m["path"])))
		if err = os.MkdirAll(filepath.Dir(full), 0o755); err == nil {
			err = os.WriteFile(full, []byte(fmt.Sprint(m["text"])), 0o644)
		}
	case "os":
		// the real operating system cannot be told to be another one, to fail a package operation, to have no package
		// manager, other packages or a slow operation (C44 fake)
		m, _ := v.(map[string]any)
		if name, fail := osStep(v); name != runtime.GOOS || len(fail) > 0 || len(m) > 1 {
			err = fmt.Errorf("%w: the os step %v needs the OS door's fake", errMemoryOnly, v)
		}
	case "terminal":
		if v != false { // a spawned program in a test never has a terminal
			err = fmt.Errorf("%w: a terminal needs the fake machine", errMemoryOnly)
		}
	case "git_identity":
		err = fmt.Errorf("%w: a Git with no identity needs the git fake", errMemoryOnly)
	case "missing":
		err = fmt.Errorf("%w: the missing step needs the fake machine (a real one may have %v)", errMemoryOnly, v)
	case "releases":
		err = fmt.Errorf("%w: the releases step needs the fake release source (C22)", errMemoryOnly)
	case "sh":
		cmd := exec.Command("sh", "-c", fmt.Sprint(v))
		cmd.Dir, cmd.Env = w.dir, append(os.Environ(), append(identity, "SE_SOURCE="+source)...)
		if out, e := cmd.CombinedOutput(); e != nil {
			err = fmt.Errorf("sh %v: %v: %s", v, e, out)
		}
	default:
		err = fmt.Errorf("unknown setup step %q", step)
	}
	return err
}

// home is the scratch home of the case, a folder outside the repository; every run of the case has it as HOME.
func (w *realWorld) home(c *Case) string {
	h := filepath.Join(w.harness, "home")
	c.Extra["HOME"], c.Extra["USERPROFILE"] = h, h
	return h
}

// harnessVars are the harness variables of the host, which no run inherits: a case sets them itself.
var harnessVars = []string{"SE_CHAT=", "SE_CHAT_ID=", "CLAUDE_ENV_FILE=", "CLAUDE_CONFIG_DIR="}

// env is the environment of a run: the case's variables and those of the call (the door's rewrite).
func (w *realWorld) env(c *Case, vars map[string]string) []string {
	w.home(c) // every run has the case's scratch home: an install never reaches the host's
	var e []string
	for _, kv := range os.Environ() {
		if !slices.ContainsFunc(harnessVars, func(p string) bool { return strings.HasPrefix(kv, p) }) {
			e = append(e, kv)
		}
	}
	e = append(e, identity...)
	path := []string{filepath.Join(w.dir, ".fakebin"), bin, filepath.Join(bin, "tools"), w.harnessBin()}
	e = append(e, "PATH="+strings.Join(path, string(os.PathListSeparator)))
	for k, v := range c.Extra {
		e = append(e, k+"="+v)
	}
	for k, v := range vars {
		e = append(e, k+"="+v)
	}
	return e
}

func (w *realWorld) se(c *Case, vars map[string]string, stdin string, args []string) result {
	cmd := exec.Command(filepath.Join(bin, "se"+exe), args...)
	cmd.Dir, cmd.Env = w.dir, w.env(c, vars)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr, cmd.Stdin = &o, &e, bytes.NewBufferString(stdin)
	err := cmd.Run()
	r := result{Stdout: o.String(), Stderr: e.String()}
	var x *exec.ExitError
	if errors.As(err, &x) {
		r.Exit = x.ExitCode()
	} else if err != nil {
		r.Exit, r.Err = -1, err
	}
	return r
}

// runme runs the RUNME program (C21) as se is run.
func (w *realWorld) runme(c *Case, vars map[string]string, stdin string, args []string) result {
	cmd := exec.Command(filepath.Join(bin, "runme"+exe), args...)
	cmd.Dir, cmd.Env = w.dir, w.env(c, vars)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr, cmd.Stdin = &o, &e, bytes.NewBufferString(stdin)
	err := cmd.Run()
	r := result{Stdout: o.String(), Stderr: e.String()}
	var x *exec.ExitError
	if errors.As(err, &x) {
		r.Exit = x.ExitCode()
	} else if err != nil {
		r.Exit, r.Err = -1, err
	}
	return r
}

// io is the real modules over the case's folder, for api calls (an in-process call has no binary to spawn).
func (w *realWorld) io(c *Case, vars map[string]string) sio.IO {
	env := map[string]string{}
	for k, v := range c.Extra {
		env[k] = v
	}
	for k, v := range vars {
		env[k] = v
	}
	return sio.IO{
		Files:    files.Real{Root: w.dir, Rules: files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Temp: os.TempDir()}},
		VCS:      &vcs.Real{Dir: w.dir, Env: identity},
		Identity: vcs.RealIdentity{Env: identity},
		Programs: programs.Real{Dir: w.dir, Env: w.env(c, nil)},
		Harness:  harness.Real{},
		Clock:    clock.Real{},
		OS:       osdoor.Real{},
		Env:      env,
	}
}

func (w *realWorld) run(t *testing.T, c *Case, r Run) result {
	switch {
	case len(r.Steps) > 0:
		if r.HasAgent() {
			w.withHarness(t, c)
		}
		var last result
		var stepFails []string
		for i, s := range r.Steps {
			start := time.Now()
			if last = w.run(t, c, s); last.NotImplemented() {
				return last // the later steps need what this one did not build: red for the right reason
			}
			if last.Elapsed == 0 { // want "within" times the last step (an agent step: to its answer)
				last.Elapsed = time.Since(start)
			}
			if i < len(r.Steps)-1 {
				if f := stepExit(i, s, last); f != "" {
					stepFails = append(stepFails, f)
				}
			}
		}
		last.StepFails = stepFails
		return last
	case r.Cmd != "" && r.ByWhom() == "agent":
		return agentCmd(c, r.Cmd, func(d Run) result { return w.run(t, c, d) }, func(cmd string, vars map[string]string) result {
			return w.cmd(t, c, cmd, r.Stdin, vars)
		})
	case r.Cmd != "":
		return w.cmd(t, c, r.Cmd, r.Stdin, nil)
	case r.Prompt != "":
		args, stdin := hookStdin(t, c, r, w.dir)
		return w.se(c, nil, stdin, args)
	case r.Hook != "":
		args, stdin := hookStdin(t, c, r, w.dir)
		if r.Hook == "PreToolUse" {
			return toolCall(t, w.io(c, nil), stdin)
		}
		return w.se(c, nil, stdin, args)
	case r.Suite != "":
		return runSuite(r.Suite, r.Test, true)
	case r.Call != "":
		var vars map[string]string
		if r.ByWhom() == "agent" { // an element's call inside an agent's se call: the variables the door gives that call
			agentCmd(c, "se state", func(d Run) result { return w.run(t, c, d) }, func(_ string, v map[string]string) result {
				vars = v
				return result{}
			})
		}
		v, err := api.Call(app.WithCalls(w.io(c, vars)), r.Call, r.Args)
		return result{Value: v, Err: err}
	case r.Agent != "":
		return w.agent(t, c, r)
	case r.Shell != "":
		home := w.home(c)
		line := strings.NewReplacer("{install}", filepath.Join(home, ".se"), "{home}", home).Replace(r.Shell)
		cmd := exec.Command("sh", "-c", line)
		cmd.Dir, cmd.Env = w.dir, w.env(c, nil)
		if r.NoSE {
			for i, kv := range cmd.Env {
				if strings.HasPrefix(kv, "PATH=") {
					cmd.Env[i] = "PATH=" + strings.Join([]string{filepath.Join(w.dir, ".fakebin"), filepath.Join(bin, "tools")}, string(os.PathListSeparator))
				}
			}
		}
		var o, e bytes.Buffer
		cmd.Stdout, cmd.Stderr, cmd.Stdin = &o, &e, bytes.NewBufferString(r.Stdin)
		err := cmd.Run()
		res := result{Stdout: o.String(), Stderr: e.String()}
		var x *exec.ExitError
		if errors.As(err, &x) {
			res.Exit = x.ExitCode()
		} else if err != nil {
			res.Exit, res.Err = -1, err
		}
		return res
	case r.File != nil:
		home := w.home(c)
		p, text := fileStep(r.File, filepath.Join(home, ".se"), home)
		if !filepath.IsAbs(p) {
			p = filepath.Join(w.dir, filepath.FromSlash(p))
		}
		if deletes(r.File) {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				t.Fatalf("file %s: %v", p, err)
			}
			return result{}
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("file %s: %v", p, err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatalf("file %s: %v", p, err)
		}
		return result{}
	}
	t.Fatalf("run has no cmd, prompt, hook, call, suite, agent, file, shell or steps")
	return result{}
}

// cmd runs a command line that starts with se or RUNME, with the variables of the call.
func (w *realWorld) cmd(t *testing.T, c *Case, line, stdin string, vars map[string]string) result {
	prog, args := program(t, line)
	if prog == "RUNME" {
		return w.runme(c, vars, stdin, args)
	}
	return w.se(c, vars, stdin, args)
}

// agentArgs are the arguments of an agent run. With SE installed in the home, the run picks the SE agent, as a
// person does (C21: claude --agent se:se).
func agentArgs(home, prompt, model string, turns int, allow []string, goesOn bool) []string {
	var args []string
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "se", "agents", "se.md")); err == nil {
		args = []string{"--agent", "se:se"} // the agent of SE's plugin (AB1.1)
	}
	if goesOn {
		args = append(args, "--continue") // the newest session of the case folder
	}
	args = append(args, "-p", prompt)
	if model != "" {
		args = append(args, "--model", model) // the case names the model (CR-13 #835); else the harness default
	}
	args = append(args, "--max-turns", strconv.Itoa(turns), "--output-format", "stream-json", "--verbose")
	if len(allow) > 0 {
		args = append(args, "--allowedTools", strings.Join(allow, ","))
	}
	return args
}

// harnessBin holds the real harness of an agent run, outside the work tree (the steps must not see it as a file).
func (w *realWorld) harnessBin() string { return filepath.Join(w.harness, "bin") }

// withHarness readies the steps of a run with an agent step: they see the real harness on PATH, as the agent
// does, so that RUNME setup install registers SE for it (in the case's scratch home, as every run).
func (w *realWorld) withHarness(t *testing.T, c *Case) {
	p, err := claudePath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(w.harnessBin(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(p, filepath.Join(w.harnessBin(), "claude"+exe)); err != nil && !os.IsExist(err) {
		t.Fatal(err)
	}
}

// agent runs the real harness headless in the case folder: `claude -p <prompt>` with the case's scratch home and
// only the tools the case allows. Its environment is the case's PATH (se, the stand-ins, the tools) and the
// system's basic programs, the case's variables, and the variables that reach the model (agentVars); nothing else
// of the host. The transcript (stream-json) is kept in the harness folder and in the result; stdout is the final
// answer.
func (w *realWorld) agent(t *testing.T, c *Case, r Run) result {
	home := w.home(c)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	turns := r.MaxTurns
	if turns == 0 {
		turns = 10
	}
	args := agentArgs(home, r.Agent, r.Model, turns, r.Allow, r.Goes)
	path := strings.Join([]string{filepath.Join(w.dir, ".fakebin"), bin, filepath.Join(bin, "tools"), "/usr/bin", "/bin"},
		string(os.PathListSeparator))
	env := append([]string{"PATH=" + path}, identity...)
	env = append(env, agentVars()...)
	for k, v := range c.Extra {
		env = append(env, k+"="+v)
	}
	out, stderr, code, answered, err := claude(w.dir, env, args, "", agentTimeout)
	if err != nil {
		t.Fatalf("agent: %v", err)
	}
	_ = os.WriteFile(filepath.Join(w.harness, "transcript.jsonl"), []byte(out), 0o644)
	if d := os.Getenv("SE_TRANSCRIPTS"); d != "" { // keep the transcript to read it after the run
		name := filepath.Join(d, c.ID+".jsonl")
		if r.Goes { // after the messages before it
			before, _ := os.ReadFile(name)
			_ = os.WriteFile(name, append(before, out...), 0o644)
		} else {
			_ = os.WriteFile(name, []byte(out), 0o644)
		}
	}
	record, err := agentRecord(home, w.dir, out, answered)
	if err != nil {
		t.Logf("no record of the agent run: %v", err)
	} else {
		t.Logf("the steps of the agent run:\n%s", record.Table())
		if d := os.Getenv("SE_TRANSCRIPTS"); d != "" {
			_ = os.WriteFile(filepath.Join(d, c.ID+".steps.tsv"), []byte(record.Table()), 0o644)
		}
	}
	return result{Exit: code, Stdout: finalText(out), Stderr: stderr, Transcript: out, Elapsed: answered, Agent: record}
}

// agentRecord gives the record of the agent run whose stream is out (CK5.7), from the transcript that the harness keeps in
// the home, for only that has the time of each step, and from SE's load ledger in the project dir. The run took wall.
func agentRecord(home, dir, out string, wall time.Duration) (*cost.AgentRun, error) {
	r := &cost.AgentRun{Wall: wall}
	session := ""
	for l := range strings.Lines(out) {
		var e struct {
			Type    string  `json:"type"`
			Session string  `json:"session_id"`
			API     float64 `json:"duration_api_ms"`
		}
		if json.Unmarshal([]byte(l), &e) != nil {
			continue
		}
		session = cmp.Or(session, e.Session)
		if e.Type == "result" {
			r.Model = time.Duration(e.API * float64(time.Millisecond))
		}
	}
	found, err := filepath.Glob(filepath.Join(home, ".claude", "projects", "*", session+".jsonl"))
	if err != nil || session == "" || len(found) == 0 {
		return nil, fmt.Errorf("the harness kept no transcript of the session %q", session)
	}
	b, err := os.ReadFile(found[0])
	if err != nil {
		return nil, err
	}
	entries, _, err := agent.Read(agent.Harness, strings.Split(strings.TrimSpace(string(b)), "\n"))
	if err != nil {
		return nil, err
	}
	r.Steps = cost.AgentRecord(entries)
	if b, err := os.ReadFile(filepath.Join(dir, ".se", "load-ledger")); err == nil {
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") { // ledger/1: chat, step, kind, name, why, source
			if f := strings.Split(l, "\t"); len(f) == 6 {
				r.Loaded = append(r.Loaded, fmt.Sprintf("%s %s (step %s)", f[2], f[3], cmp.Or(f[1], "-")))
			}
		}
	}
	return r, nil
}

// treeOf reads the files of a commit, path to text: git ls-tree -r for the paths and their blobs, then one git
// cat-file --batch for the texts. gitDir names a bare repository, or "" for the case's own.
func treeOf(dir, gitDir, id string) map[string]string {
	out := map[string]string{}
	pre := []string{}
	if gitDir != "" {
		pre = []string{"--git-dir=" + gitDir}
	}
	ls := exec.Command("git", append(pre, "ls-tree", "-r", "-z", id)...)
	ls.Dir = dir
	b, err := ls.Output()
	if err != nil {
		return out
	}
	var paths, blobs []string
	for _, e := range strings.Split(string(b), "\x00") {
		meta, p, ok := strings.Cut(e, "\t")
		if f := strings.Fields(meta); ok && len(f) == 3 && f[1] == "blob" {
			paths, blobs = append(paths, p), append(blobs, f[2])
		}
	}
	cat := exec.Command("git", append(pre, "cat-file", "--batch")...)
	cat.Dir, cat.Stdin = dir, strings.NewReader(strings.Join(blobs, "\n")+"\n")
	all, err := cat.Output()
	if err != nil {
		return out
	}
	for i := range blobs { // each: "<id> blob <size>\n<content>\n"
		head, rest, _ := bytes.Cut(all, []byte("\n"))
		f := strings.Fields(string(head))
		n := 0
		if len(f) == 3 {
			n, _ = strconv.Atoi(f[2])
		}
		if n > len(rest) {
			break
		}
		out[paths[i]] = string(rest[:n])
		all = rest[min(n+1, len(rest)):]
	}
	return out
}

// state reads the case folder: the work tree (no .git, no .fakebin), the refs with real git, HEAD, and the
// branches of each remote that is a folder (the bare repositories of setup).
func (w *realWorld) state() *state {
	st := newState()
	_ = filepath.WalkDir(w.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(w.dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == ".git" || rel == ".fakebin" {
				return filepath.SkipDir
			}
			return nil
		}
		if b, err := os.ReadFile(p); err == nil {
			st.Files[rel] = string(b)
		}
		return nil
	})
	home := filepath.Join(w.harness, "home")
	walk := func(root string, into map[string]string) {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if b, err := os.ReadFile(p); err == nil {
					rel, _ := filepath.Rel(root, p)
					into[filepath.ToSlash(rel)] = string(b)
				}
			}
			return nil
		})
	}
	walk(home, st.Home)
	walk(filepath.Join(home, ".se"), st.Inst)
	// the open findings live in the hub of the case's folder (CK1.5): se findings --open reads them; "?" while no
	// check wrote them. A test outside the real run built no se (bin): it must not ask one that the PATH names.
	if bin != "" {
		switch r := w.se(&Case{Extra: map[string]string{}}, nil, "", []string{"findings", "--open"}); {
		case r.Err != nil:
			st.Files[hubFindings] = "se findings --open did not run: " + r.Err.Error()
		case !strings.HasPrefix(r.Stdout, "? open"):
			st.Files[hubFindings] = r.Stdout
		}
	}
	git := func(args ...string) (string, bool) {
		cmd := exec.Command("git", args...)
		cmd.Dir = w.dir
		out, err := cmd.Output()
		return string(out), err == nil
	}
	read := func(gitDir, id string) ref {
		args := []string{"log", "--format=%H%x00%B%x1e", id, "--"}
		if gitDir != "" {
			args = append([]string{"--git-dir=" + gitDir}, args...)
		}
		out, _ := git(args...)
		r := ref{ID: id, IDs: map[string]bool{}, Tree: treeOf(w.dir, gitDir, id)}
		var b strings.Builder
		for i, part := range strings.Split(out, "\x1e") {
			h, msg, ok := strings.Cut(strings.TrimLeft(part, "\n"), "\x00")
			if !ok {
				continue
			}
			msg = strings.TrimSpace(msg)
			if i == 0 {
				r.Msg = msg
			}
			r.IDs[h] = true
			b.WriteString(msg + "\n\n")
		}
		r.Log = b.String()
		return r
	}
	refs := func(gitDir string, pattern ...string) map[string]string {
		args := append([]string{"for-each-ref", "--format=%(refname) %(objectname) %(*objectname)"}, pattern...)
		if gitDir != "" {
			args = append([]string{"--git-dir=" + gitDir}, args...)
		}
		out, _ := git(args...)
		m := map[string]string{}
		for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
			if f := strings.Fields(l); len(f) >= 2 {
				m[f[0]] = f[len(f)-1] // an annotated tag: the commit it points to
			}
		}
		return m
	}
	for n, id := range refs("") {
		st.Refs[n] = read("", id)
	}
	if id, ok := git("rev-parse", "-q", "--verify", "HEAD^{commit}"); ok {
		st.Refs["HEAD"] = read("", strings.TrimSpace(id))
	}
	if b, ok := git("symbolic-ref", "-q", "--short", "HEAD"); ok {
		st.Head = strings.TrimSpace(b)
	} else if _, ok := st.Refs["HEAD"]; ok {
		st.Head = "HEAD"
	}
	names, _ := git("remote")
	for _, n := range strings.Fields(names) {
		url, _ := git("remote", "get-url", n)
		url = strings.TrimSpace(url)
		if !filepath.IsAbs(url) {
			url = filepath.Join(w.dir, url)
		}
		if fi, err := os.Stat(url); err != nil || !fi.IsDir() {
			continue
		}
		for name, id := range refs(url, "refs/heads") {
			st.Remote[n+"/"+strings.TrimPrefix(name, "refs/heads/")] = read(url, id)
		}
		for name, id := range refs(url, "refs/tags") {
			st.RTags[n+"/"+strings.TrimPrefix(name, "refs/tags/")] = read(url, id)
		}
	}
	return st
}

// T11 (AT1.1 A5), real: the sandbox step with real git gives the same clone as in memory. Door suite: SE_REAL=1.
func TestRealSandboxStep(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: SE_REAL=1")
	}
	w := newReal(t)
	if err := w.setup(&Case{Extra: map[string]string{}}, "sandbox", map[string]any{}); err != nil {
		t.Fatalf("sandbox: %v", err)
	}
	checkSandbox(t, w.state())
}
