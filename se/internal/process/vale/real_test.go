package vale

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/msg"
)

// The real suite of CK4.1 (SE_REAL=1): Vale itself, installed with InstallLine, reads SE's style.

// runner is a Port for the real suite: no settings (each rule at its default), and programs/run answered by
// PR1's element on the real programs module.
type runner struct{ r *programs.Runner }

func (runner) Read(string, ...string) (sio.Value, error) { return sio.Value{}, nil }
func (p runner) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if name != "programs/run" {
		return nil, msg.Refuse(errid.ID{}, "the real suite answers programs/run only: "+name, "", "")
	}
	return p.r.Run(ask)
}

// real gives a check on a temp project that holds project, with real files and the real Vale.
func real(t *testing.T, project map[string]string) Check {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real suite runs with SE_REAL=1")
	}
	if _, err := exec.LookPath("vale"); err != nil {
		t.Skip("Vale is not on the PATH; install it with: " + InstallLine())
	}
	root, temp := t.TempDir(), t.TempDir()
	for p, s := range project {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	door := programs.Real{List: programs.RunList(), Dir: root}
	return Check{Port: runner{programs.NewRunner(door)}, Files: files.Real{Root: root, Rules: files.Rules{Temp: temp}},
		Temp: temp}
}

func sample(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "samples", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// P-1 (the card): per rule, its sample gives one finding of the rule and no other; its counter-sample none.
func TestEachRuleFiresAndStaysQuiet(t *testing.T) {
	for _, r := range Rules() {
		name := strings.TrimPrefix(r.Check, "SE.")
		t.Run(name, func(t *testing.T) {
			c := real(t, map[string]string{"docs/bad.md": sample(t, name+".md"), "docs/good.md": sample(t, name+".ok.md")})
			fs, err := c.Run([]string{"docs/bad.md", "docs/good.md"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(fs) != 1 || fs[0].Rule != r.Name || fs[0].Path != "docs/bad.md" {
				t.Errorf("findings %+v; want one %s finding in docs/bad.md and none in docs/good.md", fs, r.Name)
			}
		})
	}
}

// P-4: code, front matter, a block quote and a <br> table cell are no prose; a table cell is a sentence of its own.
func TestScopes(t *testing.T) {
	c := real(t, map[string]string{"docs/scopes.md": func() string {
		b, err := os.ReadFile("testdata/scopes.md")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}()})
	fs, err := c.Run([]string{"docs/scopes.md"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 0 {
		t.Errorf("findings %+v; want none", fs)
	}
}

// The recorded output of the in-memory tests is what this Vale gives today.
func TestRecordedOutputHolds(t *testing.T) {
	c := real(t, map[string]string{"docs/plan.md": "# Plan\n\nThis plan has a sentence with many words in it, and it " +
		"goes on with more words, so that it has more than twenty five words.\n\nWe leverage the bus in order to win. " +
		"The run probably passes.\n"})
	got, err := c.Run([]string{"docs/plan.md"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want, err := Map(recorded(t), "/tmp/se-vale-rec/files/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("findings %+v; want %+v", got, want)
	}
	for i := range got {
		if got[i].ID != want[i].ID || got[i].Cause != want[i].Cause {
			t.Errorf("finding %d: %s %q; recorded %s %q", i, got[i].ID, got[i].Cause, want[i].ID, want[i].Cause)
		}
	}
}
