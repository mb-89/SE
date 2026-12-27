package programs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
)

// T10 (TL1.1 L7): Tool runs only a program inside the door's tool cache. A path outside it, one that climbs out with
// .., a relative path and a door with no cache are refused before anything runs; the fake and the real door alike.
func TestToolPathOnly(t *testing.T) {
	cache := filepath.Join(t.TempDir(), ".build", "tools")
	outside := []string{"/bin/sh", filepath.Join(cache, "..", "evil"), filepath.Join(cache, "undo", "..", "..", "x"),
		"undo/abc/undo", cache}
	f := NewFake()
	f.Tools = cache
	f.TeachTool("sh", func([]string, string) sio.Result { return sio.Result{} })
	f.TeachTool("evil", func([]string, string) sio.Result { return sio.Result{} })
	for name, door := range map[string]sio.Programs{"fake": f, "real": Real{Tools: cache}} {
		for _, p := range outside {
			_, err := door.Tool(p, nil, nil, nil, nil)
			var r *sio.Refused
			if !errors.As(err, &r) || !strings.Contains(r.Msg, "tool cache") {
				t.Errorf("%s: Tool(%q): %v; want a refusal that names the tool cache", name, p, err)
			}
		}
	}
	for name, door := range map[string]sio.Programs{"fake": NewFake(), "real": Real{}} {
		if _, err := door.Tool(filepath.Join(cache, "undo", "k", "undo"), nil, nil, nil, nil); !errors.As(err, new(*sio.Refused)) {
			t.Errorf("%s: a door with no tool cache ran a tool: %v", name, err)
		}
	}
	if len(f.ToolLines) != 0 {
		t.Errorf("the fake ran %q", f.ToolLines)
	}
}

// The cache folder and the program can be written in two ways that name the same place: Windows takes both separators, and
// a drive letter and a name in either case. The systems differ in filepath, so each one runs its own lines.
func TestInCacheAsTheSystemWritesPaths(t *testing.T) {
	type line struct {
		cache, p string
		in       bool
	}
	table := []line{{"/opt/se/tools", "/opt/se/tools/undo/k/undo", true}, {"/opt/se/tools/", "/opt/se/tools/undo", true},
		{"/opt/se/tools", "/opt/se/tools2/undo", false}, {"/opt/se/tools", "/opt/SE/tools/undo", false}, {"/opt/se/tools", "tools/undo", false}}
	if filepath.VolumeName(`C:\`) != "" { // the paths of this system have drives
		table = []line{{`C:\se\tools`, `C:\se\tools\undo\k\undo.exe`, true}, {"C:/se/tools", `C:\se\tools\undo.exe`, true},
			{`C:\se\tools`, "C:/se/tools/undo.exe", true}, {`c:\se\tools`, `C:\SE\Tools\undo.exe`, true},
			{`C:\se\tools`, `C:\se\tools2\undo.exe`, false}, {`C:\se\tools`, `D:\se\tools\undo.exe`, false},
			{"/se/tools", `\se\tools\undo.exe`, false}} // with no drive a path names no fixed place
	}
	for _, l := range table {
		if err := inCache(l.cache, l.p); (err == nil) != l.in {
			t.Errorf("the cache %s, the program %s: %v; want inside %t", l.cache, l.p, err, l.in)
		}
	}
}

// T10, the fake: a taught tool inside the cache answers with its output and exit code, and the line is kept. The
// paths are built with filepath, so they are absolute on Windows too (CI1.4).
func TestFakeTool(t *testing.T) {
	f := NewFake()
	f.Tools = filepath.Join(t.TempDir(), ".build", "tools")
	f.TeachTool("undo", func(args []string, stdin string) sio.Result {
		return sio.Result{Exit: 4, Stdout: strings.Join(args, "|") + " " + stdin, Stderr: "e"}
	})
	var out, errs strings.Builder
	undo := filepath.Join(f.Tools, "undo", "k1", "undo")
	code, err := f.Tool(undo, []string{"a b", "c"}, nil, &out, &errs)
	if err != nil || code != 4 || out.String() != "a b|c "+Terminal || errs.String() != "e" ||
		len(f.ToolLines) != 1 || f.ToolLines[0] != undo+" a b c" {
		t.Fatalf("%d %v %q %q %q", code, err, out.String(), errs.String(), f.ToolLines)
	}
	if _, err := f.Tool(filepath.Join(f.Tools, "other", "k1", "other"), nil, nil, nil, nil); !errors.Is(err, sio.ErrNotImplemented) {
		t.Fatalf("an untaught tool: %v; want not taught", err)
	}
}

// T10, the real door (SE_REAL=1): a program in the cache runs with the terminal's streams and its exit code. The
// program is a copy of this test binary, so it runs on each system.
func TestRealTool(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	cache := filepath.Join(t.TempDir(), ".build", "tools")
	p := filepath.Join(cache, "echo", "k1", Real{}.File("echo"))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(toolEnv, "1")
	var out, errs strings.Builder
	code, err := Real{Tools: cache}.Tool(p, []string{"a b", "c"}, strings.NewReader("in\n"), &out, &errs)
	if err != nil || code != 4 || out.String() != "a b|c|" || errs.String() != "in" {
		t.Fatalf("%d %v %q %q", code, err, out.String(), errs.String())
	}
}
