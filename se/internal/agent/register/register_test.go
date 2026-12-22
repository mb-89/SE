package register

import (
	"os"
	"slices"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/resolve"
)

// machine is a Linux machine with Claude Code, and no installer.
func machine(t *testing.T) sio.IO {
	t.Helper()
	p := programs.NewFake()
	p.TeachProgram("claude", func([]string, string) sio.Result { return sio.Result{} })
	return sio.IO{Programs: p, OS: osdoor.NewFake("linux"), Home: "/h", Install: "/h/.se",
		Files: files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Install: "/h/.se", Home: "/h", Repo: "/w"})}
}

// The registration needs no installer and no lock file: Write puts it in force, InForce sees each change, and Remove
// takes it out and leaves the person's own files.
func TestRegisterWithNoInstaller(t *testing.T) {
	x := machine(t)
	if got := Found(x.Programs); !slices.Equal(got, []string{"claude"}) {
		t.Fatalf("found %v; want claude", got)
	}
	mine := "/h/.claude/skills/mine/SKILL.md"
	if err := x.Files.Write(mine, []byte("mine"), files.Installer); err != nil {
		t.Fatal(err)
	}
	if err := EnsureDoor(x, false); err != nil {
		t.Fatal(err)
	}
	for _, h := range Harnesses() {
		if InForce(x, h, "7.2.0") {
			t.Errorf("%s: in force before the write", h)
		}
		if err := Write(x, h, "7.2.0"); err != nil {
			t.Fatalf("%s: %v", h, err)
		}
		if !InForce(x, h, "7.2.0") {
			t.Errorf("%s: not in force after the write", h)
		}
	}
	if InForce(x, "claude", "7.3.0") {
		t.Error("the plugin of 7.2.0 is in force for 7.3.0")
	}
	for _, h := range Harnesses() {
		if err := Remove(x, h); err != nil {
			t.Fatalf("%s: %v", h, err)
		}
	}
	if left := below(x, "/h/"); !slices.Equal(left, []string{".claude/skills/mine/SKILL.md"}) {
		t.Errorf("left after the removal: %v; want the person's skill only", left)
	}
}

// T3 of MOD1.7: the plugin's agent files are the modules' files, byte for byte.
func TestAgentFilesFromModules(t *testing.T) {
	got := agents()
	for n, p := range map[string]string{"se.md": "../agents/se.md", "se-prose-review.md": "../../process/agents/se-prose-review.md"} {
		want, err := os.ReadFile(p)
		if err != nil || len(want) == 0 || string(got[n]) != string(want) {
			t.Errorf("%s: %d bytes; want the %d of %s (%v)", n, len(got[n]), len(want), p, err)
		}
	}
	if len(got) != 2 {
		t.Errorf("agent files %v; want se.md and se-prose-review.md", got)
	}
}
