package install

import (
	"cmp"
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/port"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
)

// The tests of this file go through `RUNME setup` alone: what a person types, what they read, and what the machine holds then.

// broken is what is out of order on a machine: the act before the blank fails at each path that begins with the rest, and nowhere else.
type broken string

func (b broken) at(act, at string) error {
	if verb, p, _ := strings.Cut(string(b), " "); verb == act && strings.HasPrefix(at, p) {
		return errors.New("it is broken")
	}
	return nil
}

type brokenFiles struct {
	sio.Files
	broken
}

func (b brokenFiles) Read(p string) ([]byte, error) {
	if err := b.at("read", p); err != nil {
		return nil, err
	}
	return b.Files.Read(p)
}

func (b brokenFiles) Write(p string, text []byte, by string) error {
	return cmp.Or(b.at("write", p), b.Files.Write(p, text, by))
}
func (b brokenFiles) Remove(p, by string) error {
	return cmp.Or(b.at("remove", p), b.Files.Remove(p, by))
}

type brokenOS struct {
	sio.OS
	broken
}

func (b brokenOS) Packages() (map[string]string, error) { return nil, b.at("packages", "") }

type brokenSource struct{ broken }

func (b brokenSource) SE() ([]string, error)            { return []string{releases.This()}, b.at("releases", "") }
func (b brokenSource) Package(n string) (string, error) { return "2.43", b.at("package", n) }
func (b brokenSource) Program(n string) ([]byte, error) { return []byte(n), b.at("program", n) }

// C43: whatever is broken on the machine, the answer names the thing and the line that helps, and "installed", "repaired" and
// "removed" are not said.
//
// serves: F1.e
func TestTheAnswerNamesWhatIsBroken(t *testing.T) {
	const hooks = "/h/.config/se/hook.json"
	for _, c := range []struct {
		before      string // commands on a sound machine, with ; between them
		gone        string // a file that is damaged then
		on          string // what is broken now
		run         string
		id          errid.ID
		says, helps string
	}{
		{"install", "", "read /h/.se/apm.lock", "list", errid.InstallRecord, "cannot read /h/.se/apm.lock", repair},
		{"", "", "releases", "install", errid.InstallSource, "cannot read SE's releases", again},
		{"", "", "package git", "install", errid.InstallSource, "cannot find git in the release source", again},
		{"install", "", "program se", "install", errid.InstallSource, "cannot read SE's programs", again},
		{"", "", "packages", "install", errid.InstallPackages, "cannot list the packages of this machine", again},
		{"", "", "write /h/.se/apm.lock", "install", errid.InstallWrite, "cannot write the lockfile", again},
		{"", "", "write /h/.se/bin/", "install", errid.InstallWrite, "cannot write the installation", again},
		{"", "", "remove /h/.se/updates", "install", errid.InstallWrite, "it is broken", again},
		{"", "", "write " + hooks, "install", errid.InstallDoor, "cannot write the local door's hook.json", "--new-port"},
		{"", "", "write /h/.claude/", "install", errid.InstallRegister, "cannot register SE in claude", repair},
		{"install", "/h/.claude/skills/se/skills/old/SKILL.md", "remove /h/.claude/", "install", errid.InstallRegister, "cannot register SE in claude", repair},
		{"install", "/h/.se/bin/se", "write /h/.se/bin/se", "repair", errid.InstallWrite, "cannot write bin/se", repair},
		{"install", hooks, "write " + hooks, "repair", errid.InstallDoor, "cannot write the local door's hook.json", repair},
		{"install", "/h/.claude/skills/se/hooks/hooks.json", "write /h/.claude/", "repair", errid.InstallRegister, "cannot register SE in claude", repair},
		{"install", "", "write /h/.se/apm.lock", "repair", errid.InstallWrite, "cannot write the lockfile", repair},
		{"install;remove git", "", "write /h/.se/apm.lock", "install git", errid.InstallWrite, "cannot write the lockfile", again},
		{"install;remove git", "", "write /h/.claude/", "install git", errid.InstallRegister, "cannot bring the skills of git to the agent", repair},
		{"install", "", "write /h/.claude/", "remove git", errid.InstallRegister, "git is removed, and its skills are still in the agent", repair},
		{"install", "", "write /h/.se/apm.lock", "remove git", errid.InstallRemove, "could not remove git: cannot write the lockfile", "apt remove git"},
		{"install", "", "remove " + hooks, "remove --yes", errid.InstallRemove, "cannot remove SE from claude", "RUNME setup remove"},
		{"install", "", "remove /h/.copilot/", "remove --yes", errid.InstallRemove, "cannot remove SE from copilot", "RUNME setup remove"},
		{"install", "", "remove /h/.se/bin/se", "remove --yes", errid.InstallRemove, "cannot remove the installation", "RUNME setup remove"},
	} {
		x, _ := machine(t)
		x.Programs.(*programs.Fake).TeachProgram("copilot", func([]string, string) sio.Result { return sio.Result{} })
		if c.before != "" {
			for _, words := range strings.Split(c.before, ";") {
				done(t, x, strings.Fields(words)...)
			}
		}
		if c.gone != "" {
			_ = x.Files.Write(c.gone, []byte("damaged"), files.Installer)
		}
		switch verb, _, _ := strings.Cut(c.on, " "); verb {
		case "read", "write", "remove":
			x.Files = brokenFiles{x.Files, broken(c.on)}
		case "packages":
			x.OS = brokenOS{x.OS, broken(c.on)}
		default:
			x.Releases = brokenSource{broken(c.on)}
		}
		a, _ := run(x, "", strings.Fields(c.run)...)
		if a.Kind != cli.Critical || a.Note.ID != c.id || !strings.Contains(a.Note.Cause, c.says) || !strings.Contains(a.Note.Cause, "it is broken") || !strings.Contains(a.Note.Remedy, c.helps) {
			t.Errorf("%s, with %q broken: %+v; want %q and the way on %q", c.run, c.on, a, c.says, c.helps)
		}
	}
}

// Each plain run, word for word: what the person reads, with nothing that only another run has to say, and the record that the next
// program reads (C01).
//
// serves: F1.e
func TestThePlainRunsOfTheSetup(t *testing.T) {
	x, o := machine(t)
	x.Programs.(*programs.Fake).Headless = true
	se := releases.This()
	const headless = "\nno terminal: no session started; start one with: claude --agent se:se"
	for _, c := range [][2]string{
		{"install", "installed git 2.43 (apt)\ninstalled obs, which draws SE's pages\nSE " + se + " installed for claude" + headless},
		{"install", "SE " + se + " installed for claude" + headless},
		{"upgrade", "SE " + se + " installed for claude"},
		{"remove git", "removed git; used by: every element (SE keeps its state in Git)"},
		{"install git", "installed git 2.43 (apt)"},
		{"install git", ""},
		{"install obs", ""},
		{"remove obs", "removed obs; used by: the pages of SE (the documentation, the process, a review copy, the report of a retro)"},
		{"install obs", "installed obs, which draws SE's pages"},
		{"repair", "nothing to repair"},
		{"remove --yes -h", help},
		{"remove --yes", "removed every SE component, with SE's settings, logs and notes; your project files are unchanged"},
		{"list", "no SE component installed"},
		{"remove", "SE is not installed; nothing of it is left"},
	} {
		if a, said := run(x, "", strings.Fields(c[0])...); a.Kind != cli.Done || a.Result != c[1] || strings.TrimPrefix(said, obsSays+"\n") != "" || len(a.Warnings) > 0 {
			t.Errorf("RUNME setup %s: %q %q %+v\nwant %q", c[0], a.Result, said, a.Warnings, c[1])
		}
	}
	x.VCS.(*vcs.Fake).NoIdentity()
	if a, said := run(x, "", "install", "--git-name", "Ada", "--git-email", "ada@x.org"); said != obsSays+"\n" || !strings.Contains(a.Result, "\nGit identity saved: Ada <ada@x.org> (git config --global)\ninstalled obs, which draws SE's pages\nSE ") {
		t.Errorf("a name in the command: %q %q", a.Result, said)
	}
	run(x, "", "remove", "--yes")
	o.Installed["git"] = "2.44"
	p := programs.NewFake()
	p.TeachProgram("copilot", func([]string, string) sio.Result { return sio.Result{} })
	p.Headless, x.Programs = true, p
	if a, _ := run(x, "", "install"); a.Result != "installed obs, which draws SE's pages\nSE "+se+" installed for copilot\nno terminal: no session started; start one with: copilot --agent se" || len(Verify(x)) > 0 {
		t.Errorf("Copilot: %q %q", a.Result, Verify(x))
	}
	b, _ := x.Files.Read("/h/.se/apm.lock")
	head, _, _ := strings.Cut(string(b), " \"files\"")
	if want := "{\n \"format\": \"apm-lock/1\",\n \"se\": \"" + se + "\",\n \"harnesses\": [\n  \"copilot\"\n ],\n \"tested_on\": [\n  \"linux\"\n ],\n \"components\": {\n" +
		"  \"git\": {\n   \"version\": \"2.44\",\n   \"source\": \"apt\",\n   \"before\": true\n  },\n" +
		"  \"obs\": {\n   \"version\": \"" + port.ObsVersion() + "\",\n   \"source\": \"uv\"\n  }\n },\n"; head != want {
		t.Errorf("the record:\n%s\nwant\n%s", head, want)
	}
	if a, _ := run(x, "", "remove", "--yes"); !strings.HasSuffix(a.Result, "unchanged\nkept: git (installed before SE)") {
		t.Errorf("%q", a.Result)
	}
	o.Fail = []string{"remove git", "install git"} // the package manager says no
	delete(o.Installed, "git")
	if a, _ := run(x, "", "install"); a.Note.ID != errid.InstallPackageFailed || !strings.HasPrefix(a.Note.Cause, "could not install git: ") {
		t.Errorf("%+v", a)
	}
	o.Fail = o.Fail[:1]
	run(x, "", "install")
	if a, _ := run(x, "", "remove", "--yes"); !strings.HasPrefix(a.Result, "removed every SE component but git,") || !warned(a, "could not remove git", "apt remove git") {
		t.Errorf("git does not go: %+v", a)
	}
	if a, _ := run(x, "", "list"); a.Result != "git 2.43 (apt)" {
		t.Errorf("what is left is not on the list: %q", a.Result)
	}
}

// hubOf is a machine whose hub ends after some looks at its lock.
type hubOf struct {
	*osdoor.Fake
	looks *int
	ends  int
	freed *bool
}

func (h hubOf) TryLock(string) (func(), bool, error) {
	if *h.looks++; *h.looks < h.ends {
		return nil, true, nil
	}
	return func() { *h.freed = true }, false, nil
}

// F17: a removal waits for the hub that runs to end, but not for ever, and for none where no hub is. It names what of the project it
// leaves.
//
// serves: F17
func TestTheRemovalWaitsForTheHub(t *testing.T) {
	for _, c := range []struct {
		hub            bool
		ends, min, max int
	}{{false, 1, 0, 0}, {true, 1, 1, 1}, {true, 4, 4, 4}, {true, 1 << 20, 100, 200}} {
		x, o := machine(t)
		x.Own = []string{"/h/run/se"}
		done(t, x, "install")
		if c.hub {
			_ = x.Files.Write("/h/run/se/hub.lock", nil, files.Installer)
		}
		looks, freed := 0, false
		x.OS = hubOf{o, &looks, c.ends, &freed}
		done(t, x, "remove", "--yes")
		if looks < c.min || looks > c.max || freed != (looks == c.ends) {
			t.Errorf("%+v: %d looks, unlocked %v", c, looks, freed)
		}
	}
	p := editableWorld(t, echoList)
	p.done("install")
	p.done("install", "--editable", "/h/echo")
	for _, says := range []string{"removed every SE component", "SE is not installed"} { // the second time SE is gone, and the project's files are not
		if a := p.done("remove", "--yes"); !strings.HasPrefix(a.Result, says) || strings.Contains(a.Result, "nothing of it is left") ||
			!strings.Contains(a.Result, "\nkept: "+recordPath+" and "+sio.LocalFile+" of this project") {
			t.Errorf("%q", a.Result)
		}
	}
	_ = p.x.Files.Remove(recordPath, files.Installer)
	if a := p.done("remove", "--yes"); !strings.HasPrefix(a.Result, "SE is not installed\nkept: "+sio.LocalFile+" of this project") {
		t.Errorf("with the local settings alone: %q", a.Result)
	}
	x, o := machine(t)
	x.Files = stuckFolder{x.Files}
	if a, _ := run(x, "", "remove", "--yes"); a.Result != "SE is not installed" || !warned(a, "could not remove /h/.se", "RUNME setup remove") {
		t.Errorf("a folder that does not go: %+v", a)
	}
	x, o = machine(t) // git does not go, and the list of what is left cannot be written
	done(t, x, "install")
	o.Fail = []string{"remove git"}
	x.Files = brokenFiles{x.Files, broken("write /h/.se/apm.lock")}
	if a, _ := run(x, "", "remove", "--yes"); a.Kind != cli.Critical || !strings.Contains(a.Note.Cause, "cannot write the lockfile") {
		t.Errorf("the list of what is left is lost: %+v", a)
	}
}

// stuckFolder keeps each folder that somebody wants to remove.
type stuckFolder struct{ sio.Files }

func (stuckFolder) RemoveAll(string, string) error { return errors.New("a program uses it") }
