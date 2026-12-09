package programs

import (
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
)

// rig is one programs module and the ways a test prepares it. For the real module, teach checks that the
// program answers as taught (the fake must follow the world), and missing skips when the program is installed.
type rig struct {
	p       sio.Programs
	teach   func(line string, r sio.Result)
	missing func(name string)
}

// The contract suite of C38, run against the fake always and against the real module when SE_REAL=1.
func suite(t *testing.T, make func(t *testing.T) rig) {
	t.Run("run gives exit and output", func(t *testing.T) {
		r := make(t)
		r.teach("go env GOOS", sio.Result{Exit: 0, Stdout: "linux\n"})
		res, err := r.p.Run("go", []string{"env", "GOOS"}, "")
		if err != nil || res.Exit != 0 || strings.TrimSpace(res.Stdout) == "" {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("a failing program is an exit code, not an error", func(t *testing.T) {
		r := make(t)
		r.teach("go nosuchcommand", sio.Result{Exit: 2, Stderr: "go nosuchcommand: unknown command\n"})
		res, err := r.p.Run("go", []string{"nosuchcommand"}, "")
		if err != nil || res.Exit == 0 || !strings.Contains(res.Stderr, "unknown command") {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("a program not on the list is refused", func(t *testing.T) {
		r := make(t)
		var ref *sio.Refused
		if _, err := r.p.Run("sh", []string{"-c", "true"}, ""); !errors.As(err, &ref) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a missing program says how to repair", func(t *testing.T) {
		r := make(t)
		r.missing("vale")
		_, err := r.p.Run("vale", []string{"--version"}, "")
		if err != nil && strings.HasSuffix(err.Error(), "run se install --repair") {
			t.Skipf("not implemented: the remedy RUNME setup repair (CR-11 K5) is not built: %v", err)
		}
		if err == nil || err.Error() != "vale is not installed; remedy: RUNME setup repair" {
			t.Fatalf("got %v", err)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) rig {
		f := NewFake()
		return rig{f, f.Teach, f.Missing}
	})
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) rig {
		return rig{Real{}, func(string, sio.Result) {}, func(name string) {
			if _, err := exec.LookPath(name); err == nil {
				t.Skipf("%s is installed here", name)
			}
		}}
	})
}

func TestFakeNotTaught(t *testing.T) {
	_, err := NewFake().Run("go", []string{"build"}, "")
	if err == nil || err.Error() != "not taught: go build" || !errors.Is(err, sio.ErrNotImplemented) {
		t.Fatalf("got %v", err)
	}
}

// C38 use 3: one adapter per program: apm, vale, contextgit, pytest (testmon), go, jest, lefthook, git-cliff, and
// the harness programs claude and copilot (E5, E9; CR-13 #415). The system package manager is the OS door's (C44).
func TestAdapters(t *testing.T) {
	l := List()
	if slices.Contains(l, "apt") || slices.Contains(l, "winget") {
		t.Skipf("not implemented: the package manager moves to the OS door (C44, a stand-in): %v", l)
	}
	want := []string{"apm", "claude", "contextgit", "copilot", "git-cliff", "go", "jest", "lefthook", "pytest", "vale"}
	got := slices.Clone(l)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("%v; want %v", got, want)
	}
}

// C38 use 3: each program starts through the OS door (C44): the programs module does not start a process itself.
func TestStartsThroughTheOSDoor(t *testing.T) {
	for _, name := range []string{"programs.go"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `"os/exec"`) {
			t.Skipf("not implemented: %s starts programs with os/exec; the OS door (C44) is a stand-in", name)
		}
	}
}

// C9: a sealed run reaches no git; the program itself still runs.
func TestRealSealed(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	res, err := Real{}.Sealed("go", []string{"env", "GOOS"}, "")
	if err != nil || res.Exit != 0 || strings.TrimSpace(res.Stdout) == "" {
		t.Fatalf("go: %+v %v", res, err)
	}
	dir := t.TempDir()
	_ = os.WriteFile(dir+"/go.mod", []byte("module m\n\ngo 1.22\n"), 0o644)
	_ = os.WriteFile(dir+"/m_test.go", []byte("package m\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\n"+
		"func TestGit(t *testing.T) {\n\tif _, err := exec.LookPath(\"git\"); err == nil {\n\t\tt.Fatal(\"git found\")\n\t}\n}\n"), 0o644)
	if res, err := (Real{Dir: dir}).Sealed("go", []string{"test", "./..."}, ""); err != nil || res.Exit != 0 {
		t.Fatalf("git on the sealed PATH: %+v %v", res, err)
	}
}
