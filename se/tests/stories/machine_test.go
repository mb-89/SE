package stories

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	kit "se/internal/testkit/real"
)

// exe is the ending of a program's file name.
var exe = map[bool]string{true: ".exe"}[runtime.GOOS == "windows"]

// Machine is a computer of a person who never saw SE: a home of its own, with Git, Go and the agent, and no SE.
type Machine struct {
	Home string
	Env  []string
	Real bool // the agent is the real one
	// Servers are MCP servers that each session gets beside SE's. With them a session is a plain one, as the cloud opens it: the
	// agent is the default one, and the servers of the project's .mcp.json run too.
	Servers map[string]server
	path    string
}

// NewMachine gives a machine with a clean home. It skips t where Git or Go is missing, as in a sealed run of se test.
func NewMachine(t testing.TB) *Machine { return machine(t, os.Getenv("SE_AGENT") != "recorded") }

// machine is NewMachine; real false keeps the stand-in.
func machine(t testing.TB, real bool) *Machine {
	t.Helper()
	if exe != "" {
		t.Skip("the walks were not tried on Windows yet")
	}
	for _, p := range []string{"git", "go"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Skipf("the installed program needs %s: SE_REAL=1 SE_AGENT=recorded se test se/tests/stories", p)
		}
	}
	// The home stays short: the hub keeps a socket path below it.
	home, err := os.MkdirTemp("", "se-home-")
	if err != nil {
		t.Fatal(err)
	}
	m := &Machine{Home: home}
	bin := filepath.Join(home, "agent-bin")
	_, err = exec.LookPath("claude")
	m.Real = real && kit.Paid() && err == nil
	if !m.Real { // the setup registers SE with an agent that it finds: a program that answers --version
		m.build(t, "../fake", filepath.Join(bin, "claude"+exe))
		if err := os.WriteFile(filepath.Join(bin, "claude.version"), []byte("2.1.0 (Claude Code)\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dirs := []string{filepath.Join(home, ".se", "bin"), bin}
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if _, err := os.Stat(filepath.Join(d, "se"+exe)); err != nil { // never the SE of the machine that runs the test
			dirs = append(dirs, d)
		}
	}
	m.path = strings.Join(dirs, string(os.PathListSeparator))
	m.Env = m.environment(t)
	t.Cleanup(func() { m.stop(t) })
	return m
}

// environment gives the variables of the machine: those of this process without SE's, the harness's session and the
// tokens of the person who runs the test, with every folder of the person's below the clean home.
func (m *Machine) environment(t testing.TB) []string {
	t.Helper()
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch {
		case strings.HasPrefix(k, "SE_"), strings.HasPrefix(k, "XDG_"), strings.HasPrefix(k, "GIT_"), k == "HOME", k == "USERPROFILE",
			k == "PATH", k == "LOCALAPPDATA", k == "CLAUDE_CONFIG_DIR", k == "CLAUDE_CODE_SESSION_ID", k == "CLAUDE_CODE_ENTRYPOINT", k == "CLAUDECODE", k == "CLAUDE_CODE_CHILD_SESSION",
			strings.HasPrefix(k, "GITHUB_"), strings.HasPrefix(k, "ACTIONS_"), strings.HasPrefix(k, "RUNNER_"), // of the job that runs the walk, not of the person
			k == "CI", k == "GH_TOKEN", k == "GOPATH", k == "GOCACHE", k == "GOMODCACHE", k == "GOFLAGS", k == "PWD":
			continue
		}
		env = append(env, kv)
	}
	run := filepath.Join(m.Home, "run")
	if err := os.MkdirAll(run, 0o700); err != nil {
		t.Fatal(err)
	}
	env = append(env, "PATH="+m.path, "HOME="+m.Home, "USERPROFILE="+m.Home, "LOCALAPPDATA="+filepath.Join(m.Home, "local"),
		"XDG_STATE_HOME="+filepath.Join(m.Home, "state"), "XDG_CACHE_HOME="+filepath.Join(m.Home, "cache"),
		"XDG_CONFIG_HOME="+filepath.Join(m.Home, "config"), "XDG_RUNTIME_DIR="+run)
	for _, k := range []string{"GOPATH", "GOCACHE", "GOMODCACHE"} { // Go builds with what this machine has already
		out, err := exec.Command("go", "env", k).Output()
		if err != nil {
			t.Fatalf("go env %s: %v", k, err)
		}
		env = append(env, k+"="+strings.TrimSpace(string(out)))
	}
	return env
}

// env gives the variable name of the machine.
func (m *Machine) env(name string) string {
	for _, kv := range slices.Backward(m.Env) {
		if v, ok := strings.CutPrefix(kv, name+"="); ok {
			return v
		}
	}
	return ""
}

func (m *Machine) build(t testing.TB, pkg, out string) {
	t.Helper()
	if b, err := exec.Command("go", "build", "-o", out, pkg).CombinedOutput(); err != nil {
		t.Fatalf("go build %s: %v\n%s", pkg, err, b)
	}
}

// stopHub ends the hub of the machine, and says whether one ran.
func (m *Machine) stopHub() bool {
	r := hub.Real{Dir: filepath.Join(m.Home, "run", "se"), Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
	st, err := r.Standing()
	if err == nil {
		kit.StopHub(st.Pid)
	}
	return err == nil
}

// hubTells says what the hub of the machine does, for a test that got no answer: whether it stands and runs, and the last lines
// of each log below the home.
func (m *Machine) hubTells() string {
	r := hub.Real{Dir: filepath.Join(m.Home, "run", "se"), Doors: hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}}
	st, err := r.Standing()
	out := fmt.Sprintf("the hub: %+v, %v\n", st, err)
	if ps, err := exec.Command("ps", "-eo", "pid,ppid,etimes,stat,args").Output(); err == nil {
		for l := range strings.Lines(string(ps)) {
			if strings.Contains(l, m.Home) {
				out += l
			}
		}
	}
	_ = filepath.WalkDir(m.Home, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".log") {
			b, _ := os.ReadFile(p)
			ls := strings.Split(strings.TrimSpace(string(b)), "\n")
			out += p + ":\n  " + strings.Join(ls[max(0, len(ls)-15):], "\n  ") + "\n"
		}
		return nil
	})
	return out
}

// stop ends the hub of the machine and removes the home.
func (m *Machine) stop(t testing.TB) {
	m.stopHub()
	_ = os.RemoveAll(filepath.Join(m.Home, ".se"))
	for i := 0; ; i++ {
		err := os.RemoveAll(m.Home)
		if err == nil {
			return
		}
		if i == 50 {
			t.Logf("the home %s stays: %v", m.Home, err)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Setup runs the line of the README, `RUNME setup <words>`, from the copy of SE that holds this test, and gives what it
// prints and its exit code. A machine with the stand-in agent has no network then, so each walk does not fetch obs.
func (m *Machine) Setup(t testing.TB, words ...string) (string, int) {
	t.Helper()
	if !m.Real {
		defer func(env []string) { m.Env = env }(m.Env)
		m.Env = append(slices.Clip(m.Env), kit.NoNetwork()...)
	}
	return m.Runme(t, append([]string{"setup"}, words...)...)
}

// withoutNetwork gives the command line words for a program that reaches no host.
func withoutNetwork(words ...string) []string {
	return append(append([]string{"env"}, kit.NoNetwork()...), words...)
}

// Runme runs RUNME of that copy with the words.
func (m *Machine) Runme(t testing.TB, words ...string) (string, int) {
	t.Helper()
	top, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	runme := filepath.Join(top, "RUNME.cmd")
	args := append([]string{runme}, words...)
	if runtime.GOOS == "windows" {
		args = append([]string{"cmd", "/c"}, args...)
	} else {
		args = append([]string{"sh"}, args...)
	}
	return m.Run(t, m.Home, "", args...)
}

// Run runs a program of the machine in the folder dir with stdin, and gives its output, with the errors, and its exit code.
// The terminal of the person hangs below nothing, also where an agent runs the walk: else SE sees the session above, and takes the
// person for the agent.
func (m *Machine) Run(t testing.TB, dir, stdin string, args ...string) (string, int) {
	t.Helper()
	at, err := os.MkdirTemp("", "terminal")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(at)
	in, out, end := filepath.Join(at, "in"), filepath.Join(at, "out"), filepath.Join(at, "end")
	if err := os.WriteFile(in, []byte(stdin), 0o600); err != nil {
		t.Fatal(err)
	}
	line := append([]string{m.find(args[0])}, args[1:]...)
	if _, err := exec.LookPath("setsid"); err != nil { // there SE does not see what stands above (Programs.Above)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		c := exec.CommandContext(ctx, line[0], line[1:]...)
		c.Dir, c.Env, c.Stdin = dir, m.Env, strings.NewReader(stdin)
		said, err := c.CombinedOutput()
		if c.ProcessState == nil {
			t.Fatalf("%s: %v", strings.Join(args, " "), err)
		}
		return string(said), c.ProcessState.ExitCode()
	}
	// the inner shell leads a group of its own, and its parent is gone at once
	const own = `at=$1; shift; echo $$ > "$at/group"; "$@" < "$at/in" > "$at/out" 2>&1; echo $? > "$at/code"; mv "$at/code" "$at/end"`
	c := exec.Command("sh", append([]string{"-c", `(setsid sh -c "$0" sh "$@" > /dev/null 2>&1 &)`, own, at}, line...)...)
	c.Dir, c.Env = dir, m.Env
	if said, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, said)
	}
	for until := time.Now().Add(5 * time.Minute); ; time.Sleep(5 * time.Millisecond) {
		b, err := os.ReadFile(end)
		if err == nil {
			code, err := strconv.Atoi(strings.TrimSpace(string(b)))
			said, no := os.ReadFile(out)
			if err != nil || no != nil {
				t.Fatalf("%s: %v, %v", strings.Join(args, " "), err, no)
			}
			return string(said), code
		}
		if time.Now().After(until) {
			group, _ := os.ReadFile(filepath.Join(at, "group"))
			_ = exec.Command("kill", "-9", "--", "-"+strings.TrimSpace(string(group))).Run()
			said, _ := os.ReadFile(out)
			t.Fatalf("%s: no end within 5 minutes\n%s", strings.Join(args, " "), said)
		}
	}
}

// find gives the program name on the PATH of the machine, not on the PATH of this process.
func (m *Machine) find(name string) string {
	if strings.ContainsAny(name, `/\`) {
		return name
	}
	for _, d := range filepath.SplitList(m.path) {
		for _, e := range []string{exe, ".cmd", ".bat", ""} {
			p := filepath.Join(d, name+e)
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p
			}
		}
	}
	return name
}

// plugin reads a JSON file of the installed plugin into v.
func (m *Machine) plugin(p string, v any) error {
	b, err := os.ReadFile(filepath.Join(m.Home, ".claude", "skills", "se", filepath.FromSlash(p)))
	if err != nil {
		return fmt.Errorf("the setup installed no plugin: %w", err)
	}
	return json.Unmarshal(b, v)
}
