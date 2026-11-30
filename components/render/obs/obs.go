// Package obs is the one door to obs, the renderer SE's pages and decks are built with: a separate
// product, reached by its command line alone (obs-document, obs-components) and by the machine
// folder obs documents its installed components in (obs's README "Installed components").
//
// The module is placed by SE's finder at the pin se.toml names (Dir); obs-document runs on obs's
// own environment's Python (Document), through the adapter component Adapter, which a build
// installs where it is missing, at the versions se.lock locks (Ready). Every program the door
// starts goes through its Run, which a test replaces by a fake; only the door's contract test runs
// the real obs.
package obs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"se/components/start"
)

// Adapter is the adapter component every build here runs through, docs, decks and the Timeline
// (obs's spec/design_input/components.md, Choosing); obs builds with no other.
const Adapter = "obs-html"

// AdapterRemedy is the command that installs it.
const AdapterRemedy = "obs-components install " + Adapter

// Variable names the obs module's directory already at its pin: Dir returns it without syncing
// again (SE's suite sets it once it has synced, so a test's builds run no git).
const Variable = "SE_OBS_DIR"

// PythonVersion is the Python SE's finder runs on.
const PythonVersion = "3.11"

// Call is one program the door starts: its folder, its words, its environment (nil: the door's
// own) and what it reads on stdin.
type Call struct {
	Dir   string
	Argv  []string
	Env   []string
	Stdin string
}

// Result is what a started program answered: its output, its exit code, and Err where it could not
// start at all.
type Result struct {
	Stdout, Stderr string
	Code           int
	Err            error
}

// Run starts one program and waits for it.
type Run func(ctx context.Context, c Call) Result

// Program is the Run that starts the program as a child process.
func Program(ctx context.Context, c Call) Result {
	cmd := exec.CommandContext(ctx, c.Argv[0], c.Argv[1:]...)
	cmd.Dir, cmd.Env = c.Dir, c.Env
	if c.Stdin != "" {
		cmd.Stdin = strings.NewReader(c.Stdin)
	}
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return Result{out.String(), errs.String(), exit.ExitCode(), nil}
	}
	if err != nil {
		return Result{out.String(), errs.String(), -1, err}
	}
	return Result{out.String(), errs.String(), 0, nil}
}

// Door is the door of one run: SE's checkout, the environment it runs in, where it says what it
// did, how it starts a program and how it waits.
type Door struct {
	SE     string
	Env    []string
	Stderr io.Writer
	Run    Run
	Sleep  func(time.Duration)

	mu     sync.Mutex
	python map[string]string
	ready  map[string]*Installed
}

// New is the door of SE's checkout se in the process's own environment, starting real programs.
func New(se string, stderr io.Writer) *Door {
	return &Door{SE: se, Env: os.Environ(), Stderr: stderr, Run: Program, Sleep: time.Sleep}
}

func (d *Door) getenv(name string) string {
	for i := len(d.Env) - 1; i >= 0; i-- {
		if key, value, ok := strings.Cut(d.Env[i], "="); ok && key == name {
			return value
		}
	}
	return ""
}

// ChildEnvironment is the environment obs runs in: its own synced project environment, not the
// caller's uv project context, with SE's own obs folder (start.ObsFolder) where the machine names
// none (SE#1991: one machine folder shared with another SE or project that locks other releases had
// each reinstall the other's).
func (d *Door) ChildEnvironment() []string {
	drop := map[string]bool{"VIRTUAL_ENV": true, "UV_PROJECT_ENVIRONMENT": true, "UV_NO_SYNC": true,
		"UV_NO_PROJECT": true, "UV_PROJECT": true, "UV_WORKING_DIR": true, "UV_ISOLATED": true, "UV_ENV_FILE": true}
	var env []string
	native, certs := false, false
	for _, entry := range d.Env {
		key, _, _ := strings.Cut(entry, "=")
		switch {
		case drop[key]:
		case key == "UV_NATIVE_TLS":
			native = true
		default:
			if key == "UV_SYSTEM_CERTS" {
				certs = true
			}
			env = append(env, entry)
		}
	}
	if native && !certs {
		env = append(env, "UV_SYSTEM_CERTS=1")
	}
	if d.getenv(start.ObsFolderVariable) == "" && d.SE != "" {
		env = append(env, start.ObsFolderVariable+"="+start.ObsFolder(d.SE))
	}
	return env
}

// finder is SE's finder, se_modules.py, with its arguments: Python where Go has no module finder yet.
func (d *Door) finder(args ...string) []string {
	return append([]string{"uv", "run", "--no-project", "--python", ">=" + PythonVersion, "python",
		filepath.Join(d.SE, "scripts", "se_modules.py")}, args...)
}

// Dir brings the obs module to its pin in se.toml and answers the directory it is used from: obs
// and its adapter with its own components, each at its pin and lock. Variable, where set, names it.
func (d *Door) Dir(ctx context.Context) (string, error) {
	if dir := d.getenv(Variable); dir != "" {
		return dir, nil
	}
	var said Result
	for _, command := range [][]string{{"sync", "obs", Adapter}, {"path", "obs"}} {
		said = d.Run(ctx, Call{Dir: d.SE, Argv: d.finder(command...), Env: d.Env})
		if said.Err != nil || said.Code != 0 {
			reason := said.Stderr + said.Stdout
			if said.Err != nil {
				reason = said.Err.Error()
			}
			return "", fmt.Errorf("se_modules.py %s failed:\n%s", strings.Join(command, " "), reason)
		}
	}
	lines := strings.Split(strings.TrimSpace(said.Stdout), "\n")
	return strings.TrimSpace(lines[len(lines)-1]), nil
}

// documentCommand is obs-document as obs's own environment's Python runs it, that environment
// synced first by `uv run`. Not `uv run obs-document`: uv sets VIRTUAL_ENV for it, obs passes its
// environment on to the adapter's own `uv run`, and uv warns there that the two environments differ.
func (d *Door) documentCommand(ctx context.Context, obs string) []string {
	d.mu.Lock()
	python, ok := d.python[obs]
	d.mu.Unlock()
	if !ok {
		said := d.Run(ctx, Call{Dir: d.SE, Env: d.ChildEnvironment(),
			Argv: []string{"uv", "run", "--quiet", "--project", obs, "python", "-c", "import sys; print(sys.executable)"}})
		lines := strings.Split(strings.TrimSpace(said.Stdout), "\n")
		if said.Err != nil || said.Code != 0 || lines[len(lines)-1] == "" {
			return []string{"uv", "run", "--quiet", "--project", obs, "obs-document"} // fails as obs says
		}
		python = strings.TrimSpace(lines[len(lines)-1])
		d.mu.Lock()
		if d.python == nil {
			d.python = map[string]string{}
		}
		d.python[obs] = python
		d.mu.Unlock()
	}
	return []string{python, "-m", "obs.document"}
}

// KnownWarnings are what an obs build may print that names no note to fix, so it fails no build:
// obs-html cannot name the commit it was installed at, as it reads it only from obs's own tree
// (its src/obs_html/render.py `_editable_source_commit`), and SE builds from a copy without Git.
var KnownWarnings = []string{"generation provenance: cannot resolve the generator commit"}

// Quoted are the warnings a build of text it quotes rather than authors allows: a retro's deck,
// which quotes the committed retro doc that the public check already passed. obs's long-paragraph
// lint (its input-model, Long paragraphs), which never changes the Document, and obs-html's
// provenance finding of an absolute path (its architecture.md, Provenance check), there a path a
// field report names; a timestamp (the deck writes times as `22 Nov 20:16`), a session id or a
// local term still warns.
var Quoted = []string{": long paragraph (", "carries provenance (absolute-path)"}

// Warnings are the lines of output that warn, except those KnownWarnings or allowed names.
func Warnings(output string, allowed ...string) []string {
	var found []string
	for _, line := range strings.Split(output, "\n") {
		if !strings.Contains(strings.ToLower(line), "warning") {
			continue
		}
		known := false
		for _, k := range append(append([]string{}, KnownWarnings...), allowed...) {
			if strings.Contains(line, k) {
				known = true
				break
			}
		}
		if !known {
			found = append(found, strings.TrimRight(line, "\r"))
		}
	}
	return found
}

// Options are how Document runs and judges one obs-document call.
type Options struct {
	// Tool names the command in what it prints.
	Tool string
	// NoAdapter parses into --document only, without the adapter.
	NoAdapter bool
	// Renamed is a copy's folder and its source's folder: obs's output names the source's files.
	Renamed [2]string
	// Allowed are warnings that fail nothing and are not printed (Quoted).
	Allowed []string
}

// Output runs obs-document with args, through the adapter unless without: its output, stdout then
// stderr, and its exit code; extra variables join the child's environment.
func (d *Door) Output(ctx context.Context, obs string, args []string, adapter bool, extra ...string) (string, int) {
	argv := d.documentCommand(ctx, obs)
	if adapter {
		argv = append(argv, "--adapter", Adapter)
	}
	argv = append(argv, args...)
	said := d.Run(ctx, Call{Dir: d.SE, Argv: argv, Env: append(d.ChildEnvironment(), extra...)})
	if said.Err != nil {
		return said.Stdout + said.Stderr + said.Err.Error() + "\n", 127
	}
	return said.Stdout + said.Stderr, said.Code
}

// Document runs obs-document with args through the adapter, installed first where it is missing
// (Ready; without the adapter where NoAdapter: a parse into --document only): 0, or 1 on a failure
// or any warning, and where no adapter can be installed, naming AdapterRemedy. Each warning is
// printed under the tool's name.
func (d *Door) Document(ctx context.Context, obs string, args []string, o Options) int {
	if !o.NoAdapter {
		if _, refusal := d.Ready(ctx, obs); refusal != "" {
			fmt.Fprintf(d.Stderr, "%s: %s\n", o.Tool, refusal)
			return 1
		}
	}
	output, code := d.Output(ctx, obs, args, !o.NoAdapter)
	if o.Renamed[0] != "" {
		output = strings.ReplaceAll(output, o.Renamed[0], o.Renamed[1])
	}
	warnings := Warnings(output, o.Allowed...)
	for _, line := range warnings {
		fmt.Fprintln(d.Stderr, line)
	}
	if code != 0 {
		fmt.Fprintf(d.Stderr, "%s: obs-document failed with exit code %d:\n%s\n", o.Tool, code, output)
		return 1
	}
	if len(warnings) > 0 {
		fmt.Fprintf(d.Stderr, "%s: %d obs warning(s); fix the notes named above\n", o.Tool, len(warnings))
		return 1
	}
	return 0
}

// LocalFolder is obs's machine folder as obs runs here: OBS_LOCAL_FOLDER where set and not empty,
// else SE's own (ChildEnvironment), else obs in the user's configuration folder (obs's
// components.py `local_folder`).
func (d *Door) LocalFolder() string {
	if folder := d.getenv(start.ObsFolderVariable); folder != "" {
		return folder
	}
	if d.SE != "" {
		return start.ObsFolder(d.SE)
	}
	home := d.getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	switch runtime.GOOS {
	case "windows":
		base := d.getenv("APPDATA")
		if base == "" {
			base = filepath.Join(d.getenv("USERPROFILE"), "AppData", "Roaming")
		}
		return filepath.Join(base, "obs")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "obs")
	}
	if base := d.getenv("XDG_CONFIG_HOME"); base != "" {
		return filepath.Join(base, "obs")
	}
	return filepath.Join(home, ".config", "obs")
}

// tableHeader is a `[components.<name>]` header of a se.toml, in the file's order.
var tableHeader = regexp.MustCompile(`(?m)^\[components\.([A-Za-z0-9_.-]+)\]`)

func sortStrings(list []string) { sort.Strings(list) }

func secondsDuration(seconds int) time.Duration { return time.Duration(seconds) * time.Second }
