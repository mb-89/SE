package install

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
)

// windows is machine on Windows with winget: every system here is a stand-in, and nothing is installed.
func windows(t *testing.T) (sio.IO, *osdoor.Fake) {
	t.Helper()
	x, _ := machine(t)
	o := osdoor.NewFake("windows")
	o.Teach("winget", sio.Result{})
	o.Clock = x.Clock.(*clock.Fake)
	x.OS = o
	x.Env = map[string]string{"ProgramFiles": `C:\Program Files`, "LOCALAPPDATA": `C:\Users\p\AppData\Local`}
	return x, o
}

const powershell = "Microsoft.PowerShell"

// Q7: every dependency comes from winget or from the sources of the distribution, by its id there, and from nowhere else.
func TestDepsAreOfficial(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range dependencies() {
		if d.winget == "" && d.apt == "" || d.min == "" || d.used == "" || len(d.probe) == 0 || seen[d.name] {
			t.Errorf("%+v", d)
		}
		if d.winget != "" && (strings.Count(d.winget, ".") != 1 || strings.ContainsAny(d.winget, " /:")) || strings.ContainsAny(d.apt, " /:") {
			t.Errorf("%s: %q and %q are no ids", d.name, d.winget, d.apt)
		}
		seen[d.name] = true
	}
	if !seen["git"] || !seen["pwsh"] || len(seen) != 2 {
		t.Errorf("the dependencies: %v", seen)
	}
}

// IF2.a, F1.d: a Windows with nothing on it gets Git and PowerShell 7 without a question, each named before it comes.
func TestCleanWindowsInstallsGitAndPwsh(t *testing.T) {
	x, o := windows(t)
	a, out := run(x, "", "install")
	if a.Kind != cli.Done || o.Installed["Git.Git"] == "" || o.Installed[powershell] == "" || strings.Contains(out, "Go on?") {
		t.Fatalf("%+v %q %v", a, out, o.Installed)
	}
	if !strings.Contains(out, "installing PowerShell 7: winget install --id "+powershell) || !strings.Contains(out, "installing Git: winget install --id Git.Git") {
		t.Errorf("it does not say what it installs: %q", out)
	}
	l, _ := readLock(x)
	for name, v := range map[string]string{"git": o.Installed["Git.Git"], "pwsh": o.Installed[powershell]} {
		if l.Components[name] != (component{Version: v, Source: "winget"}) {
			t.Errorf("%s in the lock: %+v", name, l.Components[name])
		}
	}
	if a, _ := run(x, "", "list"); !strings.Contains(a.Result, "pwsh "+o.Installed[powershell]+" (winget)") {
		t.Errorf("list: %+v", a)
	}
	if a, _ := run(x, "", "install", "nothing"); a.Note.Remedy != "one of: git, pwsh" {
		t.Errorf("%+v", a)
	}
}

// IF2.a: Linux gets Git alone, with no version in the call: apt takes only the whole version of the distribution.
func TestCleanLinuxInstallsGitOnly(t *testing.T) {
	x, o := machine(t)
	if a, out := run(x, "", "install"); a.Kind != cli.Done || len(o.Installed) != 1 || o.Installed["git"] == "" || !strings.Contains(out, "installing Git: apt install -y git\n") {
		t.Fatalf("%+v %q %v", a, out, o.Installed)
	}
	if a, _ := run(x, "", "remove", "pwsh"); a.Kind != cli.Refusal || a.Note.Remedy != "one of: git; RUNME setup remove removes all of SE" {
		t.Errorf("%+v", a)
	}
}

// IF2.b, F1.c: an old PowerShell 7 is named, and changes only after a yes.
func TestPwshBelowMinimum(t *testing.T) {
	for stdin, want := range map[string]string{"n\n": "7.2.5", "y\n": "7.6.6"} {
		x, o := windows(t)
		o.Installed["Git.Git"], o.Installed[powershell] = "2.47", "7.2.5"
		a, out := run(x, stdin, "install")
		if a.Kind != cli.Done || !strings.Contains(out, "1 upgrade: pwsh 7.2.5 -> 7.3. Go on?") || o.Installed[powershell] != want {
			t.Errorf("%q: %+v %q %v", stdin, a, out, o.Installed)
		}
		if l, _ := readLock(x); l.Components["pwsh"] != (component{Version: want, Source: "winget", Before: true}) {
			t.Errorf("%q: the lock %+v", stdin, l.Components["pwsh"])
		}
	}
}

// D3, trap 1: winget changes no PATH of a program that runs. PowerShell 7 is then found where winget puts it: since 7.6 that
// is a link of Windows in the folder of the person, before it was the program folder.
func TestProbeMissesPathAfterWinget(t *testing.T) {
	for _, at := range []string{`C:\Users\p\AppData\Local\Microsoft\WindowsApps\pwsh.exe`, `C:\Program Files\PowerShell\7\pwsh.exe`} {
		x, o := windows(t)
		o.Installed["Git.Git"] = "2.47"
		x.OS = late{o, at, "PowerShell 7.4.20\n"}
		if a, _ := run(x, "", "install"); a.Kind != cli.Done {
			t.Errorf("%s: %+v", at, a)
		}
		if l, _ := readLock(x); l.Components["pwsh"].Version != "7.4.20" {
			t.Errorf("%s: the lock %+v", at, l.Components["pwsh"])
		}
	}
}

// late is a system whose list never has PowerShell 7: only the program at the path at answers, once winget brought it.
type late struct {
	*osdoor.Fake
	at, says string
}

func (l late) Packages() (map[string]string, error) {
	all, err := l.Fake.Packages()
	out := map[string]string{}
	for k, v := range all {
		if k != powershell {
			out[k] = v
		}
	}
	return out, err
}

func (l late) Start(program string, args []string, env map[string]string, dir string) (sio.Result, error) {
	if program == l.at && l.Installed[powershell] != "" {
		return sio.Result{Stdout: l.says}, nil
	}
	return sio.Result{}, fmt.Errorf("%s is not there", program)
}

// What the package manager brought and is too old, or cannot be seen, is no success: SE says so, with what helps.
func TestWhatCameIsLookedAt(t *testing.T) {
	x, o := windows(t)
	o.Installed["Git.Git"], o.Offers[powershell] = "2.47", "7.2.0"
	if a, _ := run(x, "", "install", "pwsh"); a.Kind == cli.Done || !strings.Contains(a.Note.Cause, "pwsh 7.2.0 is older than 7.3") || a.Note.Remedy != "winget upgrade --id "+powershell+", then RUNME setup install" {
		t.Errorf("too old: %+v", a)
	}
	x, o = windows(t)
	o.Installed["Git.Git"] = "2.47"
	x.OS = late{o, "nowhere", ""}
	if a, _ := run(x, "", "install", "pwsh"); a.Kind == cli.Done || !strings.Contains(a.Note.Cause, "does not answer") || !strings.Contains(a.Note.Remedy, "new terminal") {
		t.Errorf("not seen: %+v", a)
	}
	x, l := machine(t)
	l.Offers["git"] = "2.30"
	if a, _ := run(x, "", "install"); a.Kind == cli.Done || a.Note.Remedy != "sudo apt install --only-upgrade git, then RUNME setup install" {
		t.Errorf("an old distribution: %+v", a)
	}
}

// IF2: with no winget there is no Git, and SE cannot go without: the install stops and says what helps.
func TestNoManagerRefuses(t *testing.T) {
	x, o := windows(t)
	o.NoManager = true
	if a, _ := run(x, "", "install"); a.Kind != cli.Refusal || a.Note.Cause != sio.NoManager || !strings.Contains(a.Note.Remedy, "winget") {
		t.Errorf("%+v", a)
	}
}

// IF10: the table and its probes ask the system for its name, its packages and the versions, and for nothing else.
func TestReadsOnlySystemName(t *testing.T) {
	x, o := windows(t)
	c := &counted{Fake: o}
	x.OS = c
	for _, d := range deps(x) {
		if _, err := present(x, d); err != nil {
			t.Error(err)
		}
		if _, err := wanted(x, d); err != nil {
			t.Error(err)
		}
	}
	for _, call := range c.calls {
		if !slices.Contains([]string{"Name", "Packages", "Start"}, call) {
			t.Errorf("it calls %s", call)
		}
	}
	if len(c.calls) < 3 {
		t.Errorf("the calls: %v", c.calls)
	}
}

// counted notes the calls of the door.
type counted struct {
	*osdoor.Fake
	calls []string
}

func (c *counted) note(s string) { c.calls = append(c.calls, s) }

func (c *counted) Name() (string, string, error) { c.note("Name"); return c.Fake.Name() }
func (c *counted) Packages() (map[string]string, error) {
	c.note("Packages")
	return c.Fake.Packages()
}
func (c *counted) Start(p string, a []string, e map[string]string, d string) (sio.Result, error) {
	c.note("Start")
	return c.Fake.Start(p, a, e, d)
}
func (c *counted) Env(k string) (string, bool, error) { c.note("Env"); return c.Fake.Env(k) }
func (c *counted) Join(p ...string) (string, error)   { c.note("Join"); return c.Fake.Join(p...) }
func (c *counted) Abs(p string) (string, error)       { c.note("Abs"); return c.Fake.Abs(p) }
func (c *counted) Lock(p string) (func(), error)      { c.note("Lock"); return c.Fake.Lock(p) }
func (c *counted) Mode(p string, m uint32) error      { c.note("Mode"); return c.Fake.Mode(p, m) }
func (c *counted) Lines(b []byte) ([]string, error)   { c.note("Lines"); return c.Fake.Lines(b) }
func (c *counted) Install(p string) error             { c.note("Install"); return c.Fake.Install(p) }
func (c *counted) Remove(p string) error              { c.note("Remove"); return c.Fake.Remove(p) }

// F17: PowerShell 7 that SE brought can be in use for other things by now. It goes only on a yes of its own, and stays where
// nobody can be asked.
func TestRemovalAsksForPwsh(t *testing.T) {
	for _, c := range []struct {
		stdin string
		args  []string
		stays bool
	}{{"y\nn\n", []string{"remove"}, true}, {"y\ny\n", []string{"remove"}, false}, {"", []string{"remove", "--yes"}, true}, {"", []string{"remove", "pwsh"}, false}} {
		x, o := windows(t)
		run(x, "", "install")
		a, _ := run(x, c.stdin, c.args...)
		if stays := o.Installed[powershell] != ""; a.Kind != cli.Done || stays != c.stays {
			t.Errorf("%v %q: %+v, it stays: %v", c.args, c.stdin, a, stays)
		}
		if c.stays && !strings.Contains(a.Result, "kept: pwsh (other programs can use it; winget uninstall --id "+powershell+" removes it)") {
			t.Errorf("%v: it does not say so: %q", c.args, a.Result)
		}
	}
}

// OP1: SE does not bring Claude Code. It says how to get it, on each system.
func TestNoHarnessSaysHow(t *testing.T) {
	for os, how := range map[string]string{"windows": "winget install Anthropic.ClaudeCode", "linux": "https://code.claude.com/docs/en/setup"} {
		x, o := machine(t)
		if os == "windows" {
			x, o = windows(t)
		}
		x.Programs = programs.NewFake()
		a, _ := run(x, "", "install")
		if a.Kind != cli.Done || !strings.Contains(a.Result, "no harness found") || !strings.Contains(a.Result, how) || !strings.Contains(a.Result, "then run RUNME setup install again") {
			t.Errorf("%s: %+v", os, a)
		}
		for p := range o.Installed {
			if strings.Contains(strings.ToLower(p), "claude") {
				t.Errorf("%s: it installed %s", os, p)
			}
		}
	}
}

// SE runs without PowerShell 7. So where it cannot come (no winget, a policy, no network), SE is installed and upgraded all the
// same, and says what is missing and how to get it.
func TestNoPwshStopsNoInstall(t *testing.T) {
	for name, spoil := range map[string]func(*osdoor.Fake){
		"no winget": func(o *osdoor.Fake) { o.NoManager = true },
		"refused":   func(o *osdoor.Fake) { o.Fail = []string{"install " + powershell} },
	} {
		for _, word := range []string{"install", "upgrade"} {
			x, o := windows(t)
			o.Installed["Git.Git"] = "2.47"
			spoil(o)
			a, _ := run(x, "", word)
			l, _ := readLock(x)
			if a.Kind != cli.Done || l.SE == "" || l.Components["pwsh"] != (component{}) {
				t.Errorf("%s, %s: %+v, the lock %+v", name, word, a, l)
			}
			if said := fmt.Sprintf("%+v", a.Warnings); !strings.Contains(said, "PowerShell 7") || !strings.Contains(said, "install-powershell-on-windows") {
				t.Errorf("%s, %s: it does not say what is missing: %s", name, word, said)
			}
		}
	}
}

// An old PowerShell 7 that stands first on the PATH hides no new one, and neither does a program that fails. Windows does not
// look at the case of a variable's name, and the bash of Git, which starts RUNME, writes PROGRAMFILES.
func TestTheNewestPwshCounts(t *testing.T) {
	for _, c := range []struct {
		name, said string
		exit       int
		at         string
	}{
		{"an old one first", "PowerShell 7.2.5\n", 0, `C:\Users\p\AppData\Local\Microsoft\WindowsApps\pwsh.exe`},
		{"a new one first", "PowerShell 7.4.20\n", 0, ""},
		{"a broken one first", "PowerShell 7.9.9\n", 1, `C:\Program Files\PowerShell\7\pwsh.exe`},
	} {
		x, o := windows(t)
		x.Env = map[string]string{"PROGRAMFILES": `C:\Program Files`, "LOCALAPPDATA": `C:\Users\p\AppData\Local`}
		o.Installed["Git.Git"] = "2.47"
		o.Teach("pwsh --version", sio.Result{Stdout: c.said, Exit: c.exit})
		if c.at != "" {
			o.Teach(c.at+" --version", sio.Result{Stdout: "PowerShell 7.4.20\n"})
		}
		a, out := run(x, "", "install")
		if l, _ := readLock(x); a.Kind != cli.Done || l.Components["pwsh"].Version != "7.4.20" || strings.Contains(out, "Go on?") {
			t.Errorf("%s: %+v %q, the lock %+v", c.name, a, out, l.Components["pwsh"])
		}
	}
}

// The record of the installation follows a program that the person updates alone.
func TestTheRecordFollowsTheMachine(t *testing.T) {
	x, o := windows(t)
	o.Installed["Git.Git"], o.Installed[powershell] = "2.47", "7.2.5"
	run(x, "n\n", "install")
	o.Installed[powershell] = "7.4.20"
	run(x, "", "install")
	if l, _ := readLock(x); l.Components["pwsh"] != (component{Version: "7.4.20", Source: "winget", Before: true}) {
		t.Errorf("the lock: %+v", l.Components["pwsh"])
	}
}
