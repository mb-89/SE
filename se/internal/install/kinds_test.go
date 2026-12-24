package install

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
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
func (b brokenFiles) List(p string) ([]string, error) {
	names, err := b.Files.List(p)
	return names, cmp.Or(b.at("list", p), err)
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

type noIdentity struct{ read, save error }

func (n noIdentity) Identity() (string, string, error) { return "", "", n.read }
func (n noIdentity) SetIdentity(string, string) error  { return n.save }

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
		{"install", "", "read /h/.se/apm.lock", "remove --yes", errid.InstallRecord, "cannot read /h/.se/apm.lock", repair},
		{"", "", "releases", "install", errid.InstallSource, "cannot read SE's releases", again},
		{"", "", "package git", "install", errid.InstallSource, "cannot find git in the release source", again},
		{"install", "", "program se", "install", errid.InstallSource, "cannot read SE's programs", again},
		{"", "", "packages", "install", errid.InstallPackages, "cannot list the packages of this machine", again},
		{"", "", "write /h/.se/apm.lock", "install", errid.InstallWrite, "cannot write the lockfile", again},
		{"", "", "write /h/.se/bin/", "install", errid.InstallWrite, "cannot write the installation", again},
		{"", "", "remove /h/.se/updates", "install", errid.InstallWrite, "it is broken", again},
		{"", "", "write " + hooks, "install", errid.InstallDoor, "cannot write the local door's hook.json", "--new-port"},
		{"", "", "write /h/.claude/", "install", errid.InstallRegister, "cannot register SE in claude", repair},
		{"install", "", "list /h/.claude/", "install", errid.InstallRegister, "cannot register SE in claude", repair},
		{"install", "/h/.claude/skills/se/skills/old/SKILL.md", "remove /h/.claude/", "install", errid.InstallRegister, "cannot register SE in claude", repair},
		{"install", "/h/.se/bin/se", "write /h/.se/bin/se", "repair", errid.InstallWrite, "cannot write bin/se", repair},
		{"install", hooks, "write " + hooks, "repair", errid.InstallDoor, "cannot write the local door's hook.json", repair},
		{"install", "/h/.claude/skills/se/hooks/hooks.json", "write /h/.claude/", "repair", errid.InstallRegister, "cannot register SE in claude", repair},
		{"install", "", "write /h/.se/apm.lock", "repair", errid.InstallWrite, "cannot write the lockfile", repair},
		{"install;remove git", "", "package git", "install git", errid.InstallSource, "cannot find git in the release source", again},
		{"install;remove git", "", "packages", "install git", errid.InstallPackages, "cannot list the packages", again},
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
		case "read", "write", "list", "remove":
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

// C21 error 3: a package manager that is not there or that refuses is named with the way out, and a removal that leaves the package
// keeps it on SE's list.
//
// serves: F17
func TestAPackageThatDoesNotMoveIsNamed(t *testing.T) {
	for _, one := range []func(o *osdoor.Fake) (errid.ID, string){
		func(o *osdoor.Fake) (errid.ID, string) { o.NoManager = true; return errid.InstallPackageRefused, "" },
		func(o *osdoor.Fake) (errid.ID, string) {
			o.Fail = []string{"install git"}
			return errid.InstallPackageFailed, "could not install git: "
		},
	} {
		x, o := machine(t)
		id, cause := one(o)
		if a, _ := run(x, "", "install"); a.Kind == cli.Done || a.Note.ID != id || !strings.HasPrefix(a.Note.Cause, cause) || a.Note.Remedy == "" {
			t.Errorf("%+v; want %v", a, id)
		}
	}
	x, o := machine(t)
	done(t, x, "install")
	o.Fail = []string{"remove git"}
	a := done(t, x, "remove", "--yes")
	if !strings.HasPrefix(a.Result, "removed every SE component but git,") || !warned(a, "could not remove git", "apt remove git") {
		t.Errorf("git does not go: %+v", a)
	}
	if a := done(t, x, "list"); !strings.HasPrefix(a.Result, "git 2.43 (apt)") {
		t.Errorf("what is left is not on the list: %q", a.Result)
	}
	o.Fail = nil
	if done(t, x, "remove", "--yes"); o.Installed["git"] != "" {
		t.Error("the second removal leaves git")
	}
	if a := done(t, x, "list"); a.Result != "no SE component installed" {
		t.Errorf("after it: %q", a.Result)
	}
}

// C21: the setup counts and names what it would upgrade, a yes takes all of it, and a no leaves each version. A package that was there
// before SE stays one that SE does not remove.
//
// serves: F1.e
func TestAnUpgradeIsAskedOnceForAll(t *testing.T) {
	for _, c := range []struct{ first, git, answer, asks, has string }{
		{"", "2.40", "y", "1 upgrade: git 2.40 -> 2.43. Go on?", "2.4.0 2.43"},
		{"", "2.40", "n", "1 upgrade: git 2.40 -> 2.43. Go on?", "2.4.0 2.40"},
		{"2.3.0", "2.40", "y", "2 upgrades: se 2.3.0 -> 2.4.0, git 2.40 -> 2.43. Go on?", "2.4.0 2.43"},
		{"2.3.0", "2.40", "n", "2 upgrades: se 2.3.0 -> 2.4.0, git 2.40 -> 2.43. Go on?", "2.3.0 2.40"},
		{"2.3.0", "2.43", "y", "1 upgrade: se 2.3.0 -> 2.4.0. Go on?", "2.4.0 2.43"},
		{"2.4.0", "2.43", "", "", "2.4.0 2.43"},
	} {
		x, o := machine(t)
		o.Installed["git"] = c.git
		if c.first != "" {
			x.Releases = releases.NewFake([]string{c.first}, nil)
			run(x, "n\n", "install")
		}
		x.Releases = releases.NewFake([]string{"2.4.0"}, nil)
		a, said := run(x, c.answer+"\n", "install")
		l := written(t, x)
		if a.Kind != cli.Done || !strings.Contains(said, c.asks) || strings.Contains(said, "[y/N]") != (c.asks != "") || fmt.Sprint(l.SE, " ", o.Installed["git"]) != c.has {
			t.Errorf("%+v: SE %s, git %s, said %q", c, l.SE, o.Installed["git"], said)
		}
		if done(t, x, "remove", "--yes"); o.Installed["git"] == "" {
			t.Errorf("%+v: the removal took the git of the person", c)
		}
	}
}

// C21 use 5: --version takes one release of those in the folder. An older one than the installed needs a yes, and an install with
// neither asks nothing more.
//
// serves: F1.e
func TestAVersionByItsNumber(t *testing.T) {
	x, _ := machine(t)
	x.Releases = releases.NewFake([]string{"2.3.0", "2.4.0"}, nil)
	for _, c := range []struct{ words, answer, has string }{
		{"install --version 2.4.0", "", "2.4.0"}, {"install --version 2.3.0", "n", "2.4.0"}, {"install --version 2.3.0", "y", "2.3.0"}, {"upgrade", "", "2.4.0"},
	} {
		a, said := run(x, c.answer+"\n", strings.Fields(c.words)...)
		asked := strings.Contains(said, "2.3.0 is older than 2.4.0: a fallback from a broken newer release. Go on? [y/N]")
		if a.Kind != cli.Done || written(t, x).SE != c.has || asked != (c.answer != "") {
			t.Errorf("%+v: SE %s, %+v, said %q", c, written(t, x).SE, a, said)
		}
	}
}

// record is the lockfile as another program reads it (C01): each field by its name in the file.
type record struct {
	Format, SE, From, Commit, Date string
	Harnesses                      []string
	Tested                         []string `json:"tested_on"`
	Components                     map[string]struct {
		Version, Source string
		Before          bool
	}
	Files map[string]string
}

func written(t *testing.T, x sio.IO) (r record) {
	t.Helper()
	b, err := x.Files.Read("/h/.se/apm.lock")
	if err == nil {
		err = json.Unmarshal(b, &r)
	}
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// C01: the lockfile says which SE is here, from which clone and commit, for whom, and each package with its version and source. The
// next install writes what is true then: a folder that is no clone has no commit.
//
// serves: F1.e
func TestTheLockfileSaysWhatIsHere(t *testing.T) {
	r := &sio.Result{}
	x, _ := cloned(t, r)
	head, _ := x.VCS.Head("HEAD")
	l := written(t, x)
	if l.Format != "apm-lock/1" || l.SE != releases.This() || l.From != "/c" || l.Commit != head.ID || l.Date != head.Date.UTC().Format("2006-01-02") ||
		!slices.Equal(l.Harnesses, []string{"claude"}) || !slices.Equal(l.Tested, []string{"linux"}) || fmt.Sprint(l.Components) != "map[git:{2.43 apt false}]" || l.Files["bin/se-hub"] == "" {
		t.Errorf("%+v", l)
	}
	if !Installed(x) {
		t.Error("SE is not installed")
	}
	x.At = func(string) sio.IO { y, _ := machine(t); y.VCS.(*vcs.Fake).Init("main"); return y }
	if done(t, x, "install"); written(t, x).Commit != "" || Date(x) != "" {
		t.Errorf("no clone any more: %+v", written(t, x))
	}
	if y, _ := machine(t); Installed(y) {
		t.Error("an empty machine has SE")
	}
}

// C21: the words of a setup command. Help changes nothing wherever it stands, and what SE does not know is refused before any act.
//
// serves: F8.g
func TestTheWordsOfTheSetup(t *testing.T) {
	x, o := machine(t)
	for _, words := range []string{"", "-h", "install --help", "remove --yes -h"} {
		if a, _ := run(x, "", strings.Fields(words)...); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "usage: RUNME setup <command>") {
			t.Errorf("%q: %+v", words, a)
		}
	}
	for words, cause := range map[string]string{"install git git": "unknown argument: git", "install --fast": "unknown argument: --fast", "upgrade --version": "unknown argument: --version",
		"install --git-name": "unknown argument: --git-name", "repair": "SE is not installed"} {
		if a, _ := run(x, "", strings.Fields(words)...); a.Kind != cli.Refusal || a.Note.Cause != cause || !strings.HasPrefix(a.Note.Remedy, "RUNME setup install") {
			t.Errorf("%q: %+v", words, a)
		}
	}
	if names, err := x.Files.List("/h/.se"); err == nil || len(o.Installed) > 0 {
		t.Errorf("the machine has %q and %v", names, o.Installed)
	}
}

// CR-13 #846: a name and an email that are given need no question, by the command line first, else by Git's variables. One that Git does
// not give or keep is a warning, and SE is installed all the same.
//
// serves: F1.a
func TestAnIdentityThatIsGiven(t *testing.T) {
	for _, c := range []struct{ words, env, saved string }{
		{"install --git-name Ada --git-email ada@x.org", "", "Ada <ada@x.org>"}, {"install", "Bob", "Bob <Bob@x.org>"}, {"install --git-name Ada", "Bob", "Ada <Bob@x.org>"},
	} {
		x, _ := machine(t)
		x.VCS.(*vcs.Fake).NoIdentity()
		x.Env = map[string]string{}
		if c.env != "" {
			x.Env = map[string]string{"GIT_AUTHOR_NAME": c.env, "GIT_AUTHOR_EMAIL": c.env + "@x.org"}
		}
		if _, out := run(x, "", strings.Fields(c.words)...); !strings.Contains(out, "Git identity saved: "+c.saved+" ") || strings.Contains(out, "Your name:") {
			t.Errorf("%+v: %q", c, out)
		}
	}
	for want, id := range map[string]noIdentity{"cannot read Git's identity (locked)": {read: errors.New("locked")}, "cannot save Git's identity (locked)": {save: errors.New("locked")}} {
		x, _ := machine(t)
		x.Identity = id
		if a, _ := run(x, "", "install", "--git-name", "Ada", "--git-email", "ada@x.org"); a.Kind != cli.Done || !warned(a, want, cli.IdentityRemedy) || !Installed(x) {
			t.Errorf("%s: %+v", want, a)
		}
	}
}

// H2: two people on one machine get two ports: the door starts at the port of the person's name, and takes the next one where
// something answers.
//
// serves: F1.e
func TestThePortOfThePerson(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		name string
	}{{map[string]string{"USER": "ada", "USERNAME": "bob"}, "ada"}, {map[string]string{"USERNAME": "bob"}, "bob"}, {nil, "/h"}} {
		first := localdoor.StartAt(c.name)
		for _, busy := range []int{0, first} {
			x, _ := machine(t)
			x.Env, x.Answers = c.env, func(p int) bool { return p == busy }
			done(t, x, "install")
			b, _ := x.Files.Read("/h/.config/se/hook.json")
			d, err := localdoor.Decode(b)
			if err != nil || (d.Port == first) != (busy == 0) {
				t.Errorf("%s, with %d taken: port %d, %v; the first of that name is %d", c.name, busy, d.Port, err, first)
			}
		}
	}
}

// C23: Copilot has files of its own: the start line names its agent, a repair brings a lost file back, and a removal leaves the
// files of the person.
//
// serves: F1.e
func TestCopilotAlone(t *testing.T) {
	x, _ := machine(t)
	p := programs.NewFake()
	p.TeachProgram("copilot", func([]string, string) sio.Result { return sio.Result{} })
	p.Headless, x.Programs = true, p
	const mine, ours = "/h/.copilot/agents/mine.md", "/h/.copilot/agents/se.md"
	_ = x.Files.Write(mine, []byte("mine"), files.Installer)
	if a := done(t, x, "install"); !strings.HasSuffix(a.Result, "start one with: copilot --agent se") {
		t.Errorf("%q", a.Result)
	}
	if v := Verify(x); len(v) > 0 {
		t.Errorf("after the install: %q", v)
	}
	_ = x.Files.Remove(ours, files.Installer)
	if a := done(t, x, "repair"); a.Result != "repaired: the registration in copilot" {
		t.Errorf("%q", a.Result)
	}
	if _, err := x.Files.Read(ours); err != nil {
		t.Error(err)
	}
	_ = x.Files.Remove(ours, files.Installer) // a file that is gone stops no removal
	done(t, x, "remove", "--yes")
	if _, err := x.Files.Read(mine); err != nil {
		t.Errorf("the file of the person: %v", err)
	}
	if _, err := x.Files.Read("/h/.copilot/agents/se-retro.md"); err == nil {
		t.Error("a file of SE stays")
	}
}

// An agent that does not start is a warning with the line that starts it; SE is installed.
//
// serves: F1.a
func TestAnAgentThatDoesNotStart(t *testing.T) {
	x, _ := machine(t)
	x.Programs = lost{x.Programs.(*programs.Fake)}
	if a, out := run(x, "", "install"); a.Kind != cli.Done || !strings.Contains(out, "installed for claude") || !warned(a, "cannot start claude (it is gone)", "claude --agent se:se") {
		t.Errorf("%+v %q", a, out)
	}
}

type lost struct{ *programs.Fake }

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
	if a := p.done("remove", "--yes"); !strings.Contains(a.Result, "kept: "+recordPath+" and "+sio.LocalFile+" of this project") {
		t.Errorf("%q", a.Result)
	}
	x, o := machine(t)
	o.Installed["git"] = "2.43"
	done(t, x, "install")
	if a := done(t, x, "remove", "--yes"); !strings.HasSuffix(a.Result, "\nkept: git (installed before SE)") {
		t.Errorf("%q", a.Result)
	}
}

// F11.j: each way in which an editable component does not get ready is named with its way on. Nothing of it stays.
//
// serves: F11.j
func TestWhyAComponentIsNotReady(t *testing.T) {
	for _, c := range []struct {
		do          func(p *project)
		says, helps string
	}{
		{func(p *project) { p.fail = "\n" }, "its RUNME.cmd failed: exit code 1", "/h/echo/RUNME.cmd install pass"},
		{func(p *project) { p.x.Programs = lost{p.x.Programs.(*programs.Fake)} }, "its RUNME.cmd does not start (it is gone)", "put RUNME.cmd there"},
		{func(p *project) { p.tree.Delete("/h/echo/.build/echo") }, "its program /h/echo/.build/echo is not there", "correct run: in its se.yaml"},
		{func(p *project) { p.write("/h/echo/module.yaml", "ports: [") }, "its module.yaml does not read (", "correct it"},
		{func(p *project) {
			p.write("/h/echo/se.yaml", "runme:\n  run: echod\n")
			p.x.Programs.(*programs.Fake).Missing("echod")
		}, "its program echod is not there", "open a new terminal"},
	} {
		p := editableWorld(t, echoList)
		c.do(p)
		a, _ := run(p.x, "", "install", "--editable", "/h/echo")
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "echo, editable from /h/echo: "+c.says) || !strings.Contains(a.Note.Remedy, c.helps) || !strings.HasSuffix(a.Note.Remedy, buildAgain) {
			t.Errorf("%+v; want %q", a, c.says)
		}
		if a, _ := run(p.x, "", "list"); strings.Contains(a.Result, "echo") {
			t.Errorf("%s: it stays: %q", c.says, a.Result)
		}
	}
	p := editableWorld(t, echoList) // a program that its RUNME.cmd puts into the folder of the person
	p.write("/h/echo/se.yaml", "runme:\n  run: echod\n")
	p.x.Programs.(*programs.Fake).Missing("echod")
	p.write("/h/.local/bin/echod", "program\n")
	if p.done("install", "--editable", "/h/echo"); p.record().Components[0].Program != "/h/.local/bin/echod" {
		t.Errorf("%+v", p.record())
	}
	p.write(recordPath, "{") // a record that does not read is made again, and said
	if a := p.done("upgrade"); !warned(a, recordPath+" cannot be read") || len(p.record().Components) != 1 {
		t.Errorf("%+v", a)
	}
	if a := p.done("remove", "echo"); !warned(a, "echo is missing now, and this project needs it", "--editable <the folder of echo>") {
		t.Errorf("%+v", a)
	}
}

// F11.j: in a folder that Git knows, the version is of the files that Git tracks or would track there: what a build writes changes
// none, and neither does a file beside the folder.
//
// serves: F11.j
func TestTheVersionIsOfWhatGitTracks(t *testing.T) {
	p := editableWorld(t, echoList)
	tree := files.NewFake(files.Rules{Repo: "/h", Owners: files.Owners{files.Root: "test"}, Local: []string{"echo/.build/"}})
	g := vcs.NewFake(tree)
	_ = g.Init("main")
	seed := func(path, text string) {
		if err := tree.Seed(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	version := func(path, text string) string {
		seed(path, text)
		p.done("upgrade")
		return p.record().Components[0].Version
	}
	seed("echo/main.go", "one")
	p.x.At = func(string) sio.IO { y := p.x; y.Files, y.VCS = tree, g; return y }
	if _, err := g.CommitAll("c", true); err != nil {
		t.Fatal(err)
	}
	p.done("install", "--editable", "/h/echo")
	first := p.record().Components[0].Version
	if got := version("other/main.go", "two"); got != first {
		t.Errorf("a file beside the folder: %s, then %s", first, got)
	}
	second := version("echo/new.go", "new")
	if second == first {
		t.Error("a new file changes no version")
	}
	if third := version("echo/main.go", "two"); third == second || third == first {
		t.Error("a changed file changes no version")
	}
}

func (lost) Interactive(string, []string, io.Reader, io.Writer, io.Writer) (int, error) {
	return 0, errors.New("it is gone")
}
func (l lost) Run(name string, args []string, in string) (sio.Result, error) {
	if name == "sh" {
		return sio.Result{}, errors.New("it is gone")
	}
	return l.Fake.Run(name, args, in)
}
