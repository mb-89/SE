package programs

import (
	"errors"
	"os"
	"os/exec"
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
		if err == nil || err.Error() != "vale is not installed; run se install --repair" {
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
