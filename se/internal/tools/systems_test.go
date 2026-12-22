package tools

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
)

// The error line of a side tool on a system it does not support (DEC-U81): it checks first and fails at once.
const unsupported = "call-listener: error call-listener.unsupported-system: the call listener runs on Windows only, " +
	"and this system is linux; it records the Windows audio devices. Remedy: run it on a Windows computer.\n"

// E-2 (card, F62.d): the tool fails early on the faked system with its error line and exit 2. se gives exactly that
// line and that exit code, and adds no line of its own.
func TestFakedSystemNamesWhy(t *testing.T) {
	r := newRig(t)
	r.programs.TeachTool("call-listener", func([]string, string) sio.Result {
		return sio.Result{Exit: 2, Stderr: unsupported}
	})
	build := "se tool: building call-listener (first call after a change)\n"
	for i, want := range []string{build + unsupported, unsupported} {
		code, out, errs, err := r.launch(t, "call-listener", "start")
		if err != nil || code != 2 || out != "" || errs != want {
			t.Errorf("call %d: %d %q %q %v; want exit 2 and only the tool's line", i+1, code, out, errs, err)
		}
	}
}

// E-3 (DEC-U81), ER1.0 T8, new 6.5 sentence: the launcher's three errors carry the IDs tools.not-built, tools.no-go and
// tools.build-failed, each with a cause and a remedy.
func TestToolIDsRenamed(t *testing.T) {
	cases := map[string]func(r *rig) string{
		"tools.not-built": func(r *rig) string { return "nothing" },
		"tools.no-go": func(r *rig) string {
			r.programs.TeachProgram("go", func([]string, string) sio.Result { return sio.Result{Exit: 1, Stderr: "go: not found"} })
			return "demo"
		},
		"tools.build-failed": func(r *rig) string { r.broken = "main.go:3: syntax error"; return "demo" },
	}
	for id, set := range cases {
		r := newRig(t)
		_, _, _, err := r.launch(t, set(r))
		var ref *msg.Refusal
		if !errors.As(err, &ref) || ref.ID.String() != id || ref.Cause == "" || ref.Remedy == "" {
			t.Errorf("%s: %#v; want a refusal with that ID, a cause and a remedy", id, err)
		}
	}
	if !errors.Is(notBuilt("x"), sio.ErrNotImplemented) {
		t.Error("tools.not-built is no longer not built yet")
	}
}

// E-4 (DEC-U81): a search of the code for an ID finds the one place that gives it.
func TestIDsAreWrittenOnce(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var code strings.Builder
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		code.Write(b)
	}
	for _, id := range []string{"tools.not-built", "tools.no-go", "tools.build-failed"} {
		if n := strings.Count(code.String(), `"`+id+`"`); n != 1 {
			t.Errorf("%q is written %d times in the code of package tools; want once", id, n)
		}
	}
}
