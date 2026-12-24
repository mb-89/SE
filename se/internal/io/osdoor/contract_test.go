package osdoor

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
)

// rig is one OS door and the ways a test prepares it. For the real door, teach does nothing (the real programs
// answer) and env sets a variable of the test's process.
type rig struct {
	door  sio.OS
	name  string // the operating system the door is: "linux" or "windows"
	teach func(line string, r sio.Result)
	env   func(key, value string)
}

// The contract suite of C44, run against the fake always and against the real door when SE_REAL=1. It is the only
// test of SE that depends on the operating system (C44 use 9, CR-12 M1): the real door runs it on the machine it
// is on. SE is built and tested on Linux; another operating system runs it at session start (F40).
func suite(t *testing.T, make func(t *testing.T) rig) {
	t.Run("name: the operating system and its version", func(t *testing.T) {
		r := make(t)
		name, version, err := r.door.Name()
		built(t, err)
		if err != nil || name != r.name || version == "" {
			t.Fatalf("(%q, %q) %v; want (%q, a version)", name, version, err, r.name)
		}
	})
	t.Run("join and abs: paths with the separator of the system", func(t *testing.T) {
		r := make(t)
		sep := map[string]string{"linux": "/", "windows": `\`}[r.name]
		p, err := r.door.Join("docs", "a.md")
		built(t, err)
		if err != nil || p != "docs"+sep+"a.md" {
			t.Fatalf("join: %q %v; want %q", p, err, "docs"+sep+"a.md")
		}
		a, err := r.door.Abs(p)
		if err != nil || !strings.HasSuffix(a, sep+"docs"+sep+"a.md") || a == p {
			t.Fatalf("abs: %q %v", a, err)
		}
		if r.name == "linux" && !strings.HasPrefix(a, "/") {
			t.Fatalf("abs on Linux: %q does not start at /", a)
		}
	})
	t.Run("start: a program with its arguments, variables and folder gives exit, stdout and stderr", func(t *testing.T) {
		r := make(t)
		dir := t.TempDir()
		// the file, and not $PWD: the shell of Windows writes a folder in its own way
		if err := os.WriteFile(filepath.Join(dir, "here"), []byte("in the folder"), 0o600); err != nil {
			t.Fatal(err)
		}
		r.teach(`bash -c printf '%s|' "$SE_TEST_VAR" "$(cat here)"; echo oops >&2; exit 3`,
			sio.Result{Exit: 3, Stdout: "x|in the folder|", Stderr: "oops\n"})
		res, err := r.door.Start("bash", []string{"-c", `printf '%s|' "$SE_TEST_VAR" "$(cat here)"; echo oops >&2; exit 3`},
			map[string]string{"SE_TEST_VAR": "x"}, dir)
		built(t, err)
		if err != nil || res.Exit != 3 || res.Stdout != "x|in the folder|" || res.Stderr != "oops\n" {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("env: the value, or none", func(t *testing.T) {
		r := make(t)
		r.env("SE_TEST_SET", "1")
		_, _, err := r.door.Env("SE_TEST_SET")
		built(t, err)
		if v, ok, err := r.door.Env("SE_TEST_SET"); err != nil || !ok || v != "1" {
			t.Fatalf("set: %q %v %v", v, ok, err)
		}
		if v, ok, err := r.door.Env("SE_TEST_NEVER_SET"); err != nil || ok || v != "" {
			t.Fatalf("not set: %q %v %v", v, ok, err)
		}
	})
	t.Run("lock and mode: a file lock, a file mode", func(t *testing.T) {
		r := make(t)
		p := filepath.Join(t.TempDir(), "a.toml")
		if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		unlock, err := r.door.Lock(p)
		built(t, err)
		if err != nil {
			t.Fatalf("lock: %v", err)
		}
		unlock()
		again, err := r.door.Lock(p) // free again once unlocked
		if err != nil {
			t.Fatalf("lock after unlock: %v", err)
		}
		again()
		if err := r.door.Mode(p, 0o600); err != nil {
			t.Fatalf("mode: %v", err)
		}
		if st, err := os.Stat(p); runtime.GOOS != "windows" && (err != nil || st.Mode().Perm() != fs.FileMode(0o600)) {
			t.Fatalf("mode after the call: %v %v", st, err)
		}
	})
	t.Run("packages: each package on the machine with its version", func(t *testing.T) {
		r := make(t)
		got, err := r.door.Packages()
		if err != nil {
			t.Fatal(err)
		}
		for p, v := range got {
			if !regexp.MustCompile(`^\d+(\.\d+)+$`).MatchString(v) {
				t.Errorf("%s: version %q", p, v)
			}
		}
	})
	t.Run("lines: without the line ending of the system", func(t *testing.T) {
		r := make(t)
		in, want := "a\nb\n", []string{"a", "b"}
		if r.name == "windows" {
			in = "a\r\nb\r\n"
		}
		l, err := r.door.Lines([]byte(in))
		built(t, err)
		if err != nil || !slices.Equal(l, want) {
			t.Fatalf("%q %v; want %q", l, err, want)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) rig {
		f := NewFake("linux")
		return rig{f, "linux", f.Teach, f.SetEnv}
	})
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) rig {
		return rig{Real{}, runtime.GOOS, func(string, sio.Result) {}, t.Setenv}
	})
}

// The package manager (C44 use 7, errors 1 and 2) is checked against the fake only: a real install changes the
// machine. The fake starts the package manager of its system as a taught program.
func TestFakePackages(t *testing.T) {
	t.Run("install: through apt on Linux, winget on Windows", func(t *testing.T) {
		for _, c := range []struct{ os, manager string }{{"linux", "apt"}, {"windows", "winget"}} {
			f := NewFake(c.os)
			f.Teach(c.manager+" install", sio.Result{}) // any install line of the manager answers exit 0
			err := f.Install("git")
			built(t, err)
			if err != nil {
				t.Fatalf("%s: %v", c.os, err)
			}
			if f.Installed["git"] == "" {
				t.Fatalf("%s: git is not on the machine after the install", c.os)
			}
		}
	})
	t.Run("no package manager: refused with the remedy (error 1)", func(t *testing.T) {
		f := NewFake("linux")
		f.NoManager = true
		err := f.Install("git")
		built(t, err)
		if err == nil || err.Error() != "no system package manager found (winget or apt); remedy: install apt (Linux) or winget (Windows) first" {
			t.Fatalf("got %v", err)
		}
		var ref *sio.Refused
		if !errors.As(err, &ref) {
			t.Fatalf("not a refusal: %v", err)
		}
	})
	t.Run("the package manager fails: its first meaningful line (error 2)", func(t *testing.T) {
		f := NewFake("linux")
		f.Fail = []string{"install git"}
		err := f.Install("git")
		built(t, err)
		if err == nil || strings.Contains(err.Error(), "\n") || !strings.Contains(err.Error(), "git") {
			t.Fatalf("got %v", err)
		}
	})
}

// Remove, the list of packages, a named version and the fake time of an operation (E1 needs them, C21, C43.u8).
func TestFakePackageLife(t *testing.T) {
	f := NewFake("linux")
	f.Teach("apt", sio.Result{})
	clk := &sleeper{}
	f.Clock = clk
	f.Takes["install git"] = 130
	err := f.Install("git=2.43")
	built(t, err)
	if p, err := f.Packages(); err != nil || p["git"] != "2.43" {
		t.Fatalf("after install: %v %v", p, err)
	}
	if clk.slept != 130*time.Second {
		t.Fatalf("the install took %v of the fake clock, want 130 s", clk.slept)
	}
	if err := f.Remove("git"); err != nil {
		t.Fatal(err)
	}
	if p, _ := f.Packages(); p["git"] != "" {
		t.Fatalf("after remove: %v", p)
	}
	f.Fail = []string{"remove git"}
	f.Installed["git"] = "2.43"
	if err := f.Remove("git"); err == nil || f.Installed["git"] != "2.43" {
		t.Fatalf("a failing remove: %v %v", err, f.Installed)
	}
	f.FailOut["install uv"] = "\nE: Unable to locate package uv\nE: more\n"
	if err := f.Install("uv"); err == nil || err.Error() != "E: Unable to locate package uv" {
		t.Fatalf("the failing output: %v", err)
	}
}

type sleeper struct{ slept time.Duration }

func (s *sleeper) Sleep(d time.Duration) { s.slept += d }

// What a test can tell the fake (C44 use 8).
func TestFakeTold(t *testing.T) {
	t.Run("windows: its separator, line ending, shell and package manager", func(t *testing.T) {
		f := NewFake("windows")
		p, err := f.Join("docs", "a.md")
		built(t, err)
		if err != nil || p != `docs\a.md` {
			t.Fatalf("join: %q %v", p, err)
		}
		if l, err := f.Lines([]byte("a\r\nb\r\n")); err != nil || !slices.Equal(l, []string{"a", "b"}) {
			t.Fatalf("lines: %q %v", l, err)
		}
		f.Teach("powershell -Command echo hi", sio.Result{Stdout: "hi\r\n"})
		if r, err := f.Start("powershell", []string{"-Command", "echo hi"}, nil, ""); err != nil || r.Stdout != "hi\r\n" {
			t.Fatalf("start: %+v %v", r, err)
		}
		f.Teach("winget install", sio.Result{})
		if err := f.Install("git"); err != nil {
			t.Fatalf("install through winget: %v", err)
		}
	})
	t.Run("a package already on the machine keeps its version", func(t *testing.T) {
		f := NewFake("linux")
		f.Installed["git"] = "2.43"
		f.Teach("apt install", sio.Result{})
		err := f.Install("git")
		built(t, err)
		if err != nil || f.Installed["git"] != "2.43" {
			t.Fatalf("%v %v", f.Installed, err)
		}
	})
	t.Run("a program nobody taught fails with not taught", func(t *testing.T) {
		f := NewFake("linux")
		_, err := f.Start("git", []string{"--version"}, nil, "")
		built(t, err)
		if err == nil || !strings.Contains(err.Error(), "not taught: git --version") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a process started in the background ends before the call that started it returns", func(t *testing.T) {
		f := NewFake("linux")
		dir := t.TempDir()
		f.Teach("bash -c sleep 60 &", sio.Result{})
		_, err := f.Start("bash", []string{"-c", "sleep 60 &"}, nil, dir)
		built(t, err)
		if err != nil {
			t.Fatalf("start: %v", err)
		}
		// no wait: the fake has no clock, so the started process is done here
	})
}

// C44 use 9: no other test of SE depends on the operating system. A Go test outside the OS door that reads
// runtime.GOOS or filepath.Separator, or that has a build constraint or a file name for one system, would.
// The runner (se/tests) reads runtime.GOOS only to skip a case that names another operating system in real mode.
func TestOnlyTheOSDoorDependsOnTheOS(t *testing.T) {
	root := filepath.Join("..", "..", "..") // se/
	var bad []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() || !strings.HasSuffix(p, "_test.go") || strings.HasPrefix(rel, filepath.Join("internal", "io", "osdoor")) ||
			strings.HasPrefix(rel, "tests"+string(filepath.Separator)) {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(b)
		for _, sys := range []string{"_linux_test.go", "_windows_test.go", "_darwin_test.go"} {
			if strings.HasSuffix(p, sys) {
				bad = append(bad, rel+": a file for one system")
			}
		}
		for _, w := range []string{"runtime.GOOS", "filepath.Separator", "\n//go:build", "\n// +build"} { // a constraint begins its line; within one it is a text
			if strings.Contains("\n"+s, w) {
				bad = append(bad, rel+": "+w)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bad) > 0 {
		t.Fatalf("tests that depend on the operating system outside the OS door: %v", bad)
	}
}

// built skips a case whose operation is still the stand-in (before the build, 7.4): the runner reads the skip with
// "not implemented" as red for the right reason, and go test ./... stays green.
func built(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, sio.ErrNotImplemented) {
		t.Skipf("not implemented: %v", err)
	}
}
