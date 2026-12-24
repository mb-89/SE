package install

import (
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/port"
	"se/internal/io/programs"
)

// told keeps the command lines that the setup starts, and their variables; it can say no to some.
type told struct {
	*osdoor.Fake
	lines *[]string
	env   *map[string]string
	no    func(line string) bool
}

func (o told) Start(program string, args []string, env map[string]string, dir string) (sio.Result, error) {
	line := program + " " + strings.Join(args, " ")
	*o.lines, *o.env = append(*o.lines, line), env
	if o.no != nil && o.no(line) {
		return sio.Result{Exit: 1, Stderr: "one\ncould not connect\n\nhint: look at your network\n"}, nil
	}
	if strings.Contains(program, "/uv") || program == "sh" {
		return sio.Result{}, nil
	}
	return o.Fake.Start(program, args, env, dir)
}

func obsMachine(t *testing.T) (sio.IO, *told) {
	x, o := machine(t)
	x.Programs.(*programs.Fake).Headless = true // so the answer holds the report
	d := &told{Fake: o, lines: &[]string{}, env: &map[string]string{}}
	x.OS = d
	return x, d
}

// DEC-U92: the setup brings obs, obs-html and the style of the pages, each at its one commit and all of it in SE's folder. The
// next setup starts nothing for it, so it needs no network; the obs of another SE is replaced.
func TestTheSetupBringsObsAtItsVersions(t *testing.T) {
	x, o := obsMachine(t)
	if a, said := run(x, "", "install"); a.Kind != cli.Done || len(a.Warnings) > 0 || !strings.Contains(a.Result, "installed obs, which draws SE's pages") || said != obsSays+"\n" {
		t.Fatalf("%q %+v", said, a)
	}
	all := strings.Join(*o.lines, "\n")
	for _, want := range []string{"git+https://github.com/mb-89/obs-html@" + port.ObsHTMLCommit + " --with-executables-from obs --overrides /h/.se/obs/pins.txt --exclude-newer " + port.ObsPackages,
		"git -C /h/.se/obs/style fetch -q --depth 1 https://github.com/mb-89/obs-html-style-generic " + port.ObsStyleCommit,
		"git -C /h/.se/obs/style checkout -q -f " + port.ObsStyleCommit} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in\n%s", want, all)
		}
	}
	if b, _ := x.Files.Read("/h/.se/obs/pins.txt"); string(b) != "obs @ git+https://github.com/mb-89/obs@"+port.ObsCommit+"\n" {
		t.Errorf("the pin of obs: %q", b)
	}
	for k, want := range map[string]string{"UV_TOOL_DIR": "/h/.se/obs/tools", "UV_TOOL_BIN_DIR": "/h/.se/obs/bin", "UV_PYTHON_INSTALL_DIR": "/h/.se/obs/python", "UV_CACHE_DIR": "/h/.se/obs/cache", "GIT_TERMINAL_PROMPT": "0"} {
		if (*o.env)[k] != want {
			t.Errorf("%s is %q; want %q", k, (*o.env)[k], want)
		}
	}
	*o.lines = nil
	for _, args := range [][]string{{"install"}, {"upgrade"}, {"install", "obs"}, {"repair"}} {
		if a, _ := run(x, "", args...); a.Kind != cli.Done || len(*o.lines) > 0 {
			t.Errorf("RUNME setup %v starts %q, %+v", args, *o.lines, a)
		}
	}
	if err := x.Files.Write("/h/.se/obs/version", []byte("an older one\n"), files.Installer); err != nil {
		t.Fatal(err)
	}
	if a, _ := run(x, "", "upgrade"); !strings.Contains(a.Result, "installed obs") || !hasObs(x) {
		t.Errorf("the obs of another SE stays: %+v", a)
	}
}

// With no network the setup installs SE all the same: exit 0 and one warning with what to do. A later setup tries again. By its
// name obs is asked for, so there the failure is one.
func TestASetupWithNoNetworkInstallsSE(t *testing.T) {
	x, o := obsMachine(t)
	o.no = func(line string) bool { return strings.Contains(line, "://") }
	a, _ := run(x, "", "install")
	if a.Kind != cli.Done || !strings.Contains(a.Result, "installed for claude") || strings.Contains(a.Result, "installed obs") ||
		!warned(a, "obs, which draws SE's pages, is not installed (could not connect); all else works", "RUNME setup install obs, once the cause is fixed") {
		t.Errorf("%+v", a)
	}
	if l, _ := readLock(x); l.SE == "" || l.Components[obs].Version != "" || hasObs(x) || len(Verify(x)) > 0 {
		t.Errorf("the record: %+v, %q", l, Verify(x))
	}
	if a, _ := run(x, "", "install", "obs"); a.Kind == cli.Done || a.Note.ID != errid.InstallPackageFailed || !strings.Contains(a.Note.Cause, "could not connect") {
		t.Errorf("asked by name: %+v", a)
	}
	if a, _ := run(x, "", "list"); !strings.Contains(a.Result, "to add: obs (RUNME setup install obs)") {
		t.Errorf("the list: %q", a.Result)
	}
	o.no = nil
	if a, _ := run(x, "", "upgrade"); len(a.Warnings) > 0 || !hasObs(x) {
		t.Errorf("the network is back: %+v", a)
	}
}

// A machine without uv gets one: from its release channel into SE's folder, or on Windows from winget. SE changes no settings
// of the shell for it.
func TestAMachineWithoutUvGetsOne(t *testing.T) {
	x, o := obsMachine(t)
	got := false
	o.no = func(line string) bool {
		got = got || strings.HasPrefix(line, "sh -c ") && strings.Contains(line, uvFrom) && strings.HasSuffix(line, " /h/.se/obs/uv "+uvFrom)
		return !got && strings.HasSuffix(line, "--version") || strings.HasPrefix(line, "uv ")
	}
	if a, _ := run(x, "", "install"); len(a.Warnings) > 0 || !slices.ContainsFunc(*o.lines, func(l string) bool { return strings.HasPrefix(l, "/h/.se/obs/uv/uv tool install ") }) {
		t.Errorf("%+v\n%s", a, strings.Join(*o.lines, "\n"))
	}
	x, o = obsMachine(t)
	o.no = func(line string) bool { return strings.Contains(line, "uv") }
	if a, _ := run(x, "", "install"); !warned(a, "obs, which draws SE's pages, is not installed (uv, which installs obs, is missing: sh: could not connect); all else works", sio.GetObs+", once the cause is fixed") {
		t.Errorf("no uv: %+v", a.Warnings)
	}
	x, o = obsMachine(t)
	o.OS = "windows"
	x.Env = map[string]string{"LOCALAPPDATA": `C:\u\Local`}
	o.no = func(line string) bool {
		return strings.HasSuffix(line, "--version") && (o.Installed["uv"] == "" || !strings.HasPrefix(line, "C:/u/Local/Microsoft/WinGet/Links/uv.exe"))
	}
	if a, _ := run(x, "", "install", "obs"); a.Kind != cli.Done || o.Installed["uv"] == "" {
		t.Errorf("Windows: %+v, %v", a, o.Installed)
	}
}

// A test or development SE fetches nothing by itself. A lost folder of obs comes back with the repair.
func TestObsOfADevelopmentSEAndItsRepair(t *testing.T) {
	x, o := obsMachine(t)
	x.Env = map[string]string{sio.HubDirEnv: "/tmp/hub"}
	if a, _ := run(x, "", "install"); a.Kind != cli.Done || len(a.Warnings) > 0 || len(*o.lines) > 0 {
		t.Errorf("a development SE: %+v, %q", a, *o.lines)
	}
	x, o = obsMachine(t)
	run(x, "", "install")
	_ = x.Files.RemoveAll("/h/.se/obs", files.Installer)
	o.no = func(string) bool { return true }
	if a, _ := run(x, "", "repair"); a.Kind != cli.Done || len(a.Warnings) != 1 {
		t.Errorf("a repair with no network: %+v", a)
	}
	o.no = nil
	if a, _ := run(x, "", "repair"); !strings.Contains(a.Result, obs) || !hasObs(x) {
		t.Errorf("a repair: %+v", a)
	}
	if a, _ := run(x, "", "remove", "obs"); a.Kind != cli.Done || hasObs(x) {
		t.Errorf("a removal: %+v", a)
	}
	if a, _ := run(x, "", "remove", "obs"); a.Note.ID != errid.InstallComponentNone {
		t.Errorf("a removal of nothing: %+v", a)
	}
}

// The build of obs-html needs npm: a machine without it gets a Node into the folder of obs for the build, and on Windows from
// winget. Where that fails, the warning says why.
func TestAMachineWithoutNpmGetsIt(t *testing.T) {
	x, o := obsMachine(t)
	x.Env = map[string]string{"PATH": "/bin"}
	o.no = func(line string) bool { return line == "npm --version" }
	if a, _ := run(x, "", "install"); len(a.Warnings) > 0 || !hasObs(x) || (*o.env)["PATH"] != "/h/.se/obs/node/bin:/bin" ||
		!slices.Contains(*o.lines, "sh -c "+getNode+" /h/.se/obs/node "+nodeFrom) {
		t.Errorf("%+v, %q", a, (*o.env)["PATH"])
	}
	x, o = obsMachine(t)
	o.no = func(line string) bool { return line == "npm --version" || strings.Contains(line, nodeFrom) }
	if a, _ := run(x, "", "install"); a.Kind != cli.Done || !warned(a, "obs, which draws SE's pages, is not installed (npm, which the build of obs-html needs, is missing: sh: could not connect); all else works", sio.GetObs+", once the cause is fixed") {
		t.Errorf("%+v", a.Warnings)
	}
	x, o = obsMachine(t)
	o.OS = "windows"
	o.no = func(line string) bool { return line == "npm --version" }
	if a, _ := run(x, "", "install", "obs"); a.Kind != cli.Done || o.Installed["npm"] == "" {
		t.Errorf("Windows: %+v, %v", a, o.Installed)
	}
}

// A network that does not answer: one short question finds it out before git waits for minutes. The setup that starts a session asks
// once a day; an upgrade and obs by its name ask each time.
func TestASilentNetworkHoldsUpOneStartADay(t *testing.T) {
	x, o := obsMachine(t)
	o.no = func(line string) bool { return strings.HasPrefix(line, "curl ") }
	asked := func(args ...string) int {
		t.Helper()
		*o.lines = nil
		if a, _ := run(x, "", args...); len(a.Warnings) != 1 && a.Kind == cli.Done {
			t.Errorf("RUNME setup %v: %+v", args, a)
		}
		return len(*o.lines)
	}
	for _, c := range []struct {
		args string
		want int
	}{{"install", 1}, {"install", 0}, {"upgrade", 1}, {"install obs", 1}} {
		if got := asked(strings.Fields(c.args)...); got != c.want {
			t.Errorf("RUNME setup %s starts %d programs for obs: %q; want %d", c.args, got, *o.lines, c.want)
		}
	}
	x.Clock.Sleep(24 * time.Hour)
	if got := asked("install"); got != 1 {
		t.Errorf("the next day it starts %d programs; want 1", got)
	}
	o.no = nil
	x.Clock.Sleep(24 * time.Hour)
	if a, _ := run(x, "", "install"); len(a.Warnings) > 0 || !hasObs(x) {
		t.Errorf("the network is back: %+v", a)
	}
}
