// Package programs is the programs I/O module (C38). Real runs a program with os/exec; Fake answers from a table of
// taught commands and fails on a command nobody taught. Both refuse a program that is not on the list.
package programs

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

// List gives the programs SE may run (C38): one adapter each. A new program is a new adapter here.
// claude and copilot are the harness programs (E5 delegation, E9 retro). sh runs the check lines of the RAID
// register, which the person writes (F22; the list guards against mistakes, not against the person). obs-document
// and obs-html make SE's pages (PG1.1 F9). uv and npm install a worktree's dependencies from its lock files
// (WE1.1 W6). node runs the page test kit's browser script (PG1.5 K2)
// and the tool files of a project (node.go).
func List() []string {
	return []string{"apm", "winget", "apt", "contextgit", "pytest", "go", "jest", "claude", "copilot", "sh",
		"obs-document", "obs-html", "uv", "npm", "node"}
}

// joins says whether the program name runs SE, which joins the hub: an agent, or the shell with a check that a person
// wrote. Any other program gets no variable of the hub. A test above all: with the token of the person, it would write
// into the person's workspace.
func joins(name string) bool { return slices.Contains([]string{"claude", "copilot", "sh"}, name) }

func onList(list []string, name string) error {
	if slices.Contains(list, name) {
		return nil
	}
	return &sio.Refused{Msg: name + " is not on the program list of SE; a new program needs a new adapter in SE"}
}

// shellBeside gives the sh.exe that a program of the PATH brings: Git for Windows has Git\cmd or Git\mingw64\bin on
// it, and its shell in Git\bin. "" for none.
func shellBeside(path string) string {
	for _, d := range filepath.SplitList(path) {
		for _, top := range []string{filepath.Dir(d), filepath.Dir(filepath.Dir(d))} {
			if p, err := exec.LookPath(filepath.Join(top, "bin", "sh.exe")); err == nil {
				return p
			}
		}
	}
	return ""
}

func missing(name string) error {
	return fmt.Errorf("%s %w; remedy: RUNME setup repair", name, sio.ErrNotInstalled)
}

// Real runs programs on this machine. Env, if set, is the whole environment of the program.
type Real struct {
	List []string // nil: the default List
	Dir  string
	Env  []string
	// Tools is the cache of built side tools (absolute): Tool runs only a program inside it (TL1.1 L7). "": none.
	Tools string
	// Hub, if set, gives SE_WORKSPACE_TOKEN and SE_WORKSPACE of the open bus; every program that joins the hub gets
	// them in place of inherited ones (HUB1.2 finding, PR1 P6).
	Hub func() map[string]string
	// limit is the time that a program of Run has; 0: none.
	limit time.Duration
}

// Within gives r with a limit for each program of Run: one that takes longer is ended with the programs that it started (*sio.Late).
func (r Real) Within(limit time.Duration) sio.Programs {
	r.limit = limit
	return r
}

// Among gives r with those variables alone whose names keep takes.
func (r Real) Among(keep func(name string) bool) sio.Programs {
	if r.Env == nil {
		r.Env = os.Environ()
	}
	r.Env = slices.DeleteFunc(slices.Clone(r.Env), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return k != "" && !keep(k) // Windows has names that are empty: =C:=C:\x
	})
	return r
}

// On gives r with the PATH path: its programs are found on it, and get it.
func (r Real) On(path string) Real {
	if r.Env == nil {
		r.Env = os.Environ()
	}
	r.Env = append(slices.DeleteFunc(slices.Clone(r.Env), isPath), "PATH="+path)
	return r
}

// isPath says whether kv is the PATH of an environment: Windows writes the name as Path too.
func isPath(kv string) bool {
	k, _, _ := strings.Cut(kv, "=")
	return strings.EqualFold(k, "PATH")
}

// look finds the program name on the PATH of Env, else on that of this process; a name with a folder is its path. On
// Windows, Git brings sh and leaves it off the PATH.
func (r Real) look(name string) (string, error) {
	if filepath.Base(name) != name {
		return exec.LookPath(name)
	}
	if p, ok := ofObs(name, r.variables()); ok {
		return p, nil
	}
	path := os.Getenv("PATH")
	find := exec.LookPath
	if i := slices.IndexFunc(r.Env, isPath); i >= 0 {
		_, path, _ = strings.Cut(r.Env[i], "=")
		find = func(name string) (string, error) { return on(path, name) }
	}
	p, err := find(name)
	if err != nil && name == "sh" {
		if beside := shellBeside(path); beside != "" {
			return beside, nil
		}
	}
	return p, err
}

// variables gives the environment of r's programs by name.
func (r Real) variables() map[string]string {
	env := r.Env
	if env == nil {
		env = os.Environ()
	}
	out := make(map[string]string, len(env))
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			out[k] = v
		}
	}
	return out
}

// ofObs gives the program name of the obs that SE installed for the person of env (DEC-U92). It goes before one on the PATH,
// which can be of another version, and the PATH need not name its folder.
func ofObs(name string, env map[string]string) (string, bool) {
	if !slices.Contains([]string{"obs-document", "obs-html"}, name) {
		return "", false
	}
	p, err := exec.LookPath(filepath.Join(sio.ObsBin(env), name))
	return p, err == nil
}

// on finds the program name in a folder of path. It takes no relative folder.
func on(path, name string) (string, error) {
	for _, d := range filepath.SplitList(path) {
		if !filepath.IsAbs(d) {
			continue
		}
		if p, err := exec.LookPath(filepath.Join(d, name)); err == nil {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

func (r Real) Run(name string, args []string, stdin string) (sio.Result, error) {
	return r.run(name, args, stdin, nil)
}

// Interactive: see sio.Programs. The streams are the caller's: a terminal the caller hands over (os.Stdin and
// os.Stdout) reaches the program as it is.
func (r Real) Interactive(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if err := onList(r.list(), name); err != nil {
		return 0, err
	}
	p, err := r.look(name)
	if err != nil {
		return 0, missing(name)
	}
	c, err := r.command(name, p, args, nil, joins(name))
	if err != nil {
		return 0, err
	}
	c.Stdin, c.Stdout, c.Stderr = stdin, stdout, stderr
	return exitOf(c.Run())
}

// exitOf gives the exit code of a program that ran to its end and failed, else 0 and the error of the run: a
// failing program is an exit code, not an error.
func exitOf(err error) (int, error) {
	var x *exec.ExitError
	if errors.As(err, &x) {
		return x.ExitCode(), nil
	}
	return 0, err
}

// Tool: see sio.Programs. The program's own name is its file name; the build is SE's, so no list holds it.
func (r Real) Tool(path string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if err := inCache(r.Tools, path); err != nil {
		return 0, err
	}
	c, err := r.command(filepath.Base(path), path, args, nil, true)
	if err != nil {
		return 0, err
	}
	c.Dir = "" // the caller's own folder: a side tool runs where the person called it (F62.a)
	c.Stdin, c.Stdout, c.Stderr = stdin, stdout, stderr
	c.WaitDelay = time.Second // a reader that is no file may give nothing more, and hold the end of the program
	return exitOf(c.Run())
}

// inCache refuses a path that is not a file below the tool cache: a relative path, a path that climbs out with ..,
// the cache itself, and any path where the door has no cache (TL1.1 L7).
func inCache(cache, p string) error {
	refused := &sio.Refused{Msg: p + " is not a program in the tool cache of SE (" + cache + "); se tool runs only the " +
		"side tools it built"}
	if cache == "" || !filepath.IsAbs(cache) || !filepath.IsAbs(p) {
		return refused
	}
	rel, err := filepath.Rel(filepath.Clean(cache), filepath.Clean(p))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return refused
	}
	return nil
}

// Terminal: see sio.Programs. stdin is a terminal when it is a file with terminal settings, such as os.Stdin in a
// terminal; /dev/null, a pipe and a reader are none.
func (Real) Terminal(stdin io.Reader) bool {
	f, ok := stdin.(*os.File)
	return ok && isTerminal(f.Fd())
}

// Where: see sio.Programs.
func (r Real) Where(name string) (string, bool) {
	p, err := r.look(name)
	if err == nil {
		p, err = filepath.Abs(p)
	}
	return filepath.ToSlash(p), err == nil
}

// File: see sio.Programs.
func (Real) File(name string) string { return name + Exe(runtime.GOOS) }

// Exe gives the suffix of a program file on the system goos: .exe on Windows, else none (CI1.2).
func Exe(goos string) string {
	if goos == "windows" {
		return ".exe"
	}
	return ""
}

// OnPath: see sio.Programs. The programs of the obs that SE installed count too. A folder of the PATH holds the program as a file that runs: on Windows its ending says so
// (a mode there has no such bit), else its mode. Windows writes the name of the variable as Path too.
func (Real) OnPath(name string, env map[string]string) bool {
	if _, ok := ofObs(name, env); ok {
		return true
	}
	windows, path := runtime.GOOS == "windows", env["PATH"]
	names := []string{name, name + ".exe"}
	if windows {
		names = []string{name + ".exe", name + ".cmd", name + ".bat"}
		for k, v := range env {
			if path == "" && strings.EqualFold(k, "PATH") {
				path = v
			}
		}
	}
	for _, d := range filepath.SplitList(path) {
		for _, n := range names {
			if st, err := os.Stat(filepath.Join(d, n)); err == nil && !st.IsDir() && (windows || st.Mode()&0o111 != 0) {
				return true
			}
		}
	}
	return false
}

// NoRoute is a proxy address where nothing listens: a sealed program reaches no host through it.
const NoRoute = "http://127.0.0.1:9"

// Sealed runs the program with a PATH that holds only the program itself (no git), every proxy variable set to
// NoRoute and cgo off (C9). Programs that open sockets without a proxy are not cut off: the sandbox is the sentinel.
func (r Real) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	p, err := r.look(name)
	if err != nil || onList(r.list(), name) != nil {
		return r.Run(name, args, stdin) // the same refusal or missing program as Run
	}
	dir, err := os.MkdirTemp("", "se-sealed-")
	if err != nil {
		return sio.Result{}, err
	}
	defer os.RemoveAll(dir)
	if err := os.Symlink(p, filepath.Join(dir, filepath.Base(p))); err != nil {
		return sio.Result{}, err
	}
	env := r.Env
	if env == nil {
		env = os.Environ()
	}
	env = slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return k == "PATH" || k == "CGO_ENABLED" || strings.HasSuffix(strings.ToLower(k), "_proxy")
	})
	env = append(env, "PATH="+dir, "CGO_ENABLED=0", "NO_PROXY=", "no_proxy=")
	for _, k := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		env = append(env, k+"="+NoRoute)
	}
	return r.run(name, args, stdin, env)
}

// Detach starts this program with the arguments in its own process group, its output discarded, and does not wait.
func (r Real) Detach(args []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	c, err := r.command("se", self, args, nil, true)
	if err != nil {
		return err
	}
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

// sessionVars are the variables that say which session of Claude Code a program runs in, and on which surface. An agent that
// gets them passes for that session: SE would keep its work under the wrong chat, and show it the band of another surface.
func sessionVars() []string {
	return append(sio.Marks(), "CLAUDECODE", "CLAUDE_CODE_ENTRYPOINT")
}

// command is the one place that builds a process (PR1): an argument list, never a shell. It refuses an argument
// with a NUL byte and, on Windows, a batch file; it sets the Windows command line from WindowsCommandLine. env, if
// set, is the whole environment, else Env, else the process environment. A program that joins the hub gets the bus's token
// and workspace on top; any other one gets no variable of the hub.
func (r Real) command(name, path string, args []string, env []string, joins bool) (*exec.Cmd, error) {
	if err := checkArgs(name, args); err != nil {
		return nil, err
	}
	c := exec.Command(path, args...)
	c.Dir = r.Dir
	if env == nil {
		env = r.Env
	}
	c.Env = env
	if slices.Contains([]string{"claude", "copilot"}, name) { // a session of its own, also where a session starts it
		c.Env = slices.DeleteFunc(c.Environ(), func(kv string) bool {
			k, _, _ := strings.Cut(kv, "=")
			return slices.Contains(sessionVars(), k)
		})
	}
	switch {
	case !joins:
		c.Env = slices.DeleteFunc(c.Environ(), func(kv string) bool {
			k, _, _ := strings.Cut(kv, "=")
			return slices.Contains([]string{sio.HubTokenEnv, sio.HubWorkspaceEnv, sio.HubDirEnv}, k)
		})
	case r.Hub != nil:
		if hub := r.Hub(); len(hub) > 0 {
			c.Env = ChildEnv(c.Environ(), hub)
		}
	}
	if err := prepare(name, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (r Real) list() []string {
	if r.List == nil {
		return List()
	}
	return r.List
}

// afterEnd is how long a program with a limit is read after its end: one that it left behind can hold its output open for ever.
const afterEnd = 10 * time.Second

// run runs the program; env, if set, is its whole environment.
func (r Real) run(name string, args []string, stdin string, env []string) (sio.Result, error) {
	if err := onList(r.list(), name); err != nil {
		return sio.Result{}, err
	}
	p, err := r.look(name)
	if err != nil {
		return sio.Result{}, missing(name)
	}
	c, err := r.command(name, p, args, env, joins(name))
	if err != nil {
		return sio.Result{}, err
	}
	c.Stdin = strings.NewReader(stdin)
	var o, e bytes.Buffer
	c.Stdout, c.Stderr = &o, &e
	if r.limit > 0 {
		c.WaitDelay = afterEnd
	}
	if err := c.Start(); err != nil { // no right to run it, or its interpreter is not there
		return sio.Result{}, noStart{fmt.Errorf("%s does not start: %w", name, err)}
	}
	late := func() bool { return false }
	if r.limit > 0 {
		t := time.AfterFunc(r.limit, func() { endTree(c.Process) })
		late = func() bool { return !t.Stop() }
	}
	exit, err := exitOf(c.Wait())
	if late() {
		err = &sio.Late{Limit: r.limit}
	}
	return sio.Result{Exit: exit, Stdout: o.String(), Stderr: e.String()}, err
}

// Program is a taught program that answers any arguments.
type Program func(args []string, stdin string) sio.Result

// Fake answers from what the test taught it. It behaves like Real for the list and for a missing program. Sealed
// answers as Run does and keeps its command line in SealedLines; Detach keeps its arguments in Detached.
type Fake struct {
	Over         []sio.Running // the programs above (Above)
	List         []string      // nil: the default List
	Headless     bool          // Terminal answers false: no terminal (a benchmark)
	SealedLines  []string      // the command lines run sealed
	Interactives []string      // the command lines run with the terminal handed over
	sealing      int           // the Sealed calls that run: a taught program reads it with InSealed
	Detached     [][]string
	// Tools is the cache of built side tools: Tool runs only a program inside it. ToolLines are the command lines
	// Tool ran (the path, then the arguments).
	Tools     string
	ToolLines []string
	tools     map[string]Program
	mu        *sync.Mutex // held for what a call keeps or reads, never while a taught program runs
	lines     map[string]sio.Result
	programs  map[string]Program
	missing   map[string]bool
	// GOOS is the system the fake stands for, for File: "" is a system with no suffix.
	GOOS string
}

// NewFake gives a world with no program. Its go, once taught, stands on a machine with no setting of Go.
func NewFake() *Fake {
	return &Fake{lines: map[string]sio.Result{"go env -json GOFLAGS GOOS GOARCH GOHOSTOS GOHOSTARCH": {
		Stdout: `{"GOFLAGS": "", "GOOS": "linux", "GOARCH": "amd64", "GOHOSTOS": "linux", "GOHOSTARCH": "amd64"}`}}, programs: map[string]Program{}, missing: map[string]bool{},
		tools: map[string]Program{}, mu: &sync.Mutex{}}
}

// Line is the command line as the fake keys it: the name and the arguments, joined by spaces.
func Line(name string, args []string) string {
	return strings.TrimSpace(name + " " + strings.Join(args, " "))
}

// Teach gives the answer to one command line ("go version").
func (f *Fake) Teach(line string, r sio.Result) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lines[line] = r
}

// TeachProgram gives a program that answers every command line of that name.
func (f *Fake) TeachProgram(name string, p Program) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.programs[name] = p
}

// Missing marks a program as not installed.
func (f *Fake) Missing(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.missing[name] = true
}

func (f *Fake) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	seal := func(n int) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.sealing += n
	}
	f.keep(&f.SealedLines, Line(name, args))
	seal(1)
	defer seal(-1)
	return f.Run(name, args, stdin)
}

// InSealed says whether the running call came through Sealed: a taught program that reaches git or the network
// fails there, as the real one would (C9).
func (f *Fake) InSealed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sealing > 0
}

// keep adds the line to the lines that the fake keeps.
func (f *Fake) keep(lines *[]string, line string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	*lines = append(*lines, line)
}

// Terminal is the stdin a taught program sees in an interactive run: the terminal was handed over (CR-13 #845).
const Terminal = "<terminal>"

// Interactive answers as Run does, with the stdin Terminal, writes the answer's output to the streams and keeps the
// command line in Interactives.
func (f *Fake) Interactive(name string, args []string, _ io.Reader, stdout, stderr io.Writer) (int, error) {
	r, err := f.Run(name, args, Terminal)
	if err != nil {
		return 0, err
	}
	f.keep(&f.Interactives, Line(name, args))
	write(r, stdout, stderr)
	return r.Exit, nil
}

// Script answers as the program node does with the file and the arguments, with the stdin Terminal.
func (f *Fake) Script(file string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	return f.Interactive(node, append([]string{file}, args...), stdin, stdout, stderr)
}

// write writes the output of r to the streams; a nil stream takes nothing, as os/exec does.
func write(r sio.Result, stdout, stderr io.Writer) {
	if stdout != nil {
		_, _ = io.WriteString(stdout, r.Stdout)
	}
	if stderr != nil {
		_, _ = io.WriteString(stderr, r.Stderr)
	}
}

// TeachTool gives the program that answers Tool for every built program of that file name (a path ends in /name).
func (f *Fake) TeachTool(name string, p Program) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tools[name] = p
}

// Tool answers as the taught tool does, with the stdin Terminal, and keeps the command line in ToolLines. It
// refuses a path outside Tools as Real does. Calls at the same time are safe.
func (f *Fake) Tool(path string, args []string, _ io.Reader, stdout, stderr io.Writer) (int, error) {
	if err := inCache(f.Tools, path); err != nil {
		return 0, err
	}
	f.mu.Lock()
	p, ok := f.tools[filepath.Base(path)]
	f.mu.Unlock()
	if !ok {
		return 0, notTaught(Line(path, args))
	}
	r := p(args, Terminal)
	f.keep(&f.ToolLines, Line(path, args))
	write(r, stdout, stderr)
	return r.Exit, nil
}

// Above answers Over.
func (f *Fake) Above() []sio.Running { return f.Over }

// Terminal answers true but for a headless fake.
func (f *Fake) Terminal(io.Reader) bool { return !f.Headless }

// OnPath answers true for every program not marked missing: the fake machine has the programs a test needs.
func (f *Fake) OnPath(name string, _ map[string]string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.missing[name]
}

// Where: see sio.Programs; each program that is not missing is in /bin.
func (f *Fake) Where(name string) (string, bool) {
	if !f.OnPath(name, nil) {
		return "", false
	}
	return "/bin/" + f.File(name), true
}

// File: see sio.Programs; the fake's system is GOOS.
func (f *Fake) File(name string) string { return name + Exe(f.GOOS) }

func (f *Fake) Detach(args []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Detached = append(f.Detached, args)
	return nil
}

func (f *Fake) Run(name string, args []string, stdin string) (sio.Result, error) {
	list := f.List
	if list == nil {
		list = List()
	}
	if err := onList(list, name); err != nil {
		return sio.Result{}, err
	}
	line := Line(name, args)
	f.mu.Lock()
	gone := f.missing[name]
	r, taught := f.lines[line]
	p, ok := f.programs[name]
	f.mu.Unlock()
	switch {
	case gone:
		return sio.Result{}, missing(name)
	case taught:
		return r, nil
	case ok:
		return p(args, stdin), nil
	}
	return sio.Result{}, notTaught(line)
}

// notTaught is the answer to a command nobody taught: the fake world does not have it, so it is "not implemented"
// there (sio.ErrNotImplemented); a case that needs the real program runs in real mode.
type notTaught string

func (n notTaught) Error() string { return "not taught: " + string(n) }
func (n notTaught) Unwrap() error { return sio.ErrNotImplemented }
