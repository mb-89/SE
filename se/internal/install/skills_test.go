package install

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
)

// brings puts files into the folder of the component comp in the installation, and into the lockfile, as its install does.
func brings(t *testing.T, x doorset.IO, comp string, fs map[string]string) {
	t.Helper()
	l, err := readLock(x)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := l.Components[comp]; !ok {
		l.Components[comp] = component{Version: "1.0.0", Source: "a repository"}
	}
	for p, text := range fs {
		p = componentsDir + comp + "/" + p
		if err := x.Files.Write(x.Install+"/"+p, []byte(text), filerules.Installer); err != nil {
			t.Fatal(err)
		}
		l.Files[p] = sum([]byte(text))
	}
	if err := writeLock(x, l); err != nil {
		t.Fatal(err)
	}
}

// inPlugin gives the files of the plugin on the test machine.
func inPlugin(t *testing.T, x doorset.IO) map[string]string {
	t.Helper()
	ps, err := below(x, claudePlugin)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, p := range ps {
		b, _ := x.Files.Read(claudePlugin + p)
		out[p] = string(b)
	}
	return out
}

func done(t *testing.T, x doorset.IO, args ...string) cli.Answer {
	t.Helper()
	a, _ := run(x, "", args...)
	if a.Kind != cli.Done {
		t.Fatalf("%v: %+v", args, a)
	}
	return a
}

// lintSkill is a skill with a second file, of a component that SE's code does not know.
func lintSkill() map[string]string {
	return map[string]string{"skills/lint/SKILL.md": "---\nname: lint\n---\nLint it.\r\n", "skills/lint/scripts/check.sh": "echo \x00\n", "README.md": "no skill\n"}
}

// Q17.d: the skill of a component is in SE's plugin byte for byte, and every other file of the plugin is as it was. No code
// of SE names the component.
func TestAComponentsSkillIsInThePlugin(t *testing.T) {
	x, _ := machine(t)
	done(t, x, "install")
	before := inPlugin(t, x)
	brings(t, x, "acme-lint", lintSkill())
	if v := Verify(x); len(v) != 1 || !strings.Contains(v[0], "not registered") {
		t.Errorf("a plugin without the skill: %q", v)
	}
	if a := done(t, x, "install"); len(a.Warnings) > 0 {
		t.Errorf("%+v", a)
	}
	after := inPlugin(t, x)
	for p, want := range map[string]string{"skills/lint/SKILL.md": lintSkill()["skills/lint/SKILL.md"], "skills/lint/scripts/check.sh": lintSkill()["skills/lint/scripts/check.sh"]} {
		if after[p] != want {
			t.Errorf("%s: %q, want %q", p, after[p], want)
		}
		delete(after, p)
	}
	if !maps.Equal(before, after) {
		t.Errorf("another file of the plugin changed: %q", slices.Sorted(maps.Keys(after)))
	}
	if v := Verify(x); len(v) != 0 {
		t.Errorf("after the install: %q", v)
	}
}

// F11.h: a skill goes with its component, in the same command, with its folder and the component's files. Nothing is
// written into the repository.
func TestASkillFollowsItsComponent(t *testing.T) {
	x, _ := machine(t)
	done(t, x, "install")
	repo := under(x, "")
	brings(t, x, "git", lintSkill())
	done(t, x, "install")
	done(t, x, "remove", "git")
	for p := range inPlugin(t, x) {
		if strings.Contains(p, "lint") {
			t.Errorf("%s is still in the plugin", p)
		}
	}
	if _, err := x.Files.List(claudePlugin + "skills/lint"); err == nil {
		t.Error("the folder of the skill is still in the plugin")
	}
	if rest := under(x, "/h/.se/components/git/"); len(rest) > 0 {
		t.Errorf("files of the component are left: %q", rest)
	}
	if v := Verify(x); len(v) != 0 {
		t.Errorf("after the removal: %q", v)
	}
	brings(t, x, "acme", lintSkill())
	done(t, x, "install", "git") // the install of one component brings every skill too
	if inPlugin(t, x)["skills/lint/SKILL.md"] == "" {
		t.Error("the install of one component left the skill out")
	}
	if now := under(x, ""); !slices.Equal(repo, now) {
		t.Errorf("written into the repository: %q", now)
	}
}

// under gives the files that the machine has below dir; "" is the repository.
func under(x doorset.IO, dir string) []string {
	var out []string
	for p := range x.Files.(*fakefiles.Fake).Snapshot() {
		if dir == "" && !strings.HasPrefix(p, "/") || dir != "" && strings.HasPrefix(p, dir) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// Q17.d: a skill that cannot be used is left out with a warning, and the install ends well. A command of SE keeps its name.
func TestABadSkillStopsNothing(t *testing.T) {
	good := map[string]string{"skills/ok/SKILL.md": "ok\n"}
	for name, c := range map[string]struct {
		files map[string]string
		do    func(x doorset.IO)
		cause string
	}{
		"a command of SE": {map[string]string{"skills/help/SKILL.md": "mine\n"}, nil, "/se:help is a command of SE"},
		"two of one name": {map[string]string{"skills/ok/SKILL.md": "the second\n"}, nil, "aaa brings one of that name"},
		"no SKILL.md":     {map[string]string{"skills/half/notes.md": "x\n"}, nil, "it has no SKILL.md"},
		"a bad name":      {map[string]string{"skills/My Skill/SKILL.md": "x\n"}, nil, "not lowercase words"},
		"a file that went": {map[string]string{"skills/gone/SKILL.md": "x\n"}, func(x doorset.IO) {
			_ = x.Files.Remove("/h/.se/components/bbb/skills/gone/SKILL.md", filerules.Installer)
		}, "cannot be read"},
		"a changed file": {map[string]string{"skills/odd/SKILL.md": "x\n"}, func(x doorset.IO) {
			_ = x.Files.Write("/h/.se/components/bbb/skills/odd/SKILL.md", []byte("y\n"), filerules.Installer)
		}, "differs from the lockfile"},
	} {
		x, _ := machine(t)
		done(t, x, "install")
		help := inPlugin(t, x)["skills/help/SKILL.md"]
		brings(t, x, "aaa", good)
		brings(t, x, "bbb", c.files)
		if c.do != nil {
			c.do(x)
		}
		a := done(t, x, "install")
		if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, " of bbb is left out: ") || !strings.Contains(a.Warnings[0].Cause, c.cause) || a.Warnings[0].Remedy == "" {
			t.Errorf("%s: %+v", name, a.Warnings)
		}
		now := inPlugin(t, x)
		if now["skills/ok/SKILL.md"] != "ok\n" || now["skills/help/SKILL.md"] != help || help == "" {
			t.Errorf("%s: the good skill or SE's own is not in place", name)
		}
	}
}

// F11.h: a damaged file of a component, which SE's release does not hold, does not stop the repair of SE's own.
func TestRepairGoesOnPastAComponentsFile(t *testing.T) {
	x, _ := machine(t)
	done(t, x, "install")
	brings(t, x, "acme-lint", lintSkill())
	done(t, x, "install")
	for _, p := range []string{"components/acme-lint/README.md", "bin/se"} {
		if err := x.Files.Write("/h/.se/"+p, []byte("damaged\n"), filerules.Installer); err != nil {
			t.Fatal(err)
		}
	}
	a := done(t, x, "repair")
	if a.Result != "repaired: bin/se" || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "components/acme-lint/README.md") ||
		!strings.Contains(a.Warnings[0].Remedy, "remove the component acme-lint") {
		t.Errorf("%+v", a)
	}
}

// F11.h: the list names each skill with its component, also one that SE's code does not know.
func TestTheListNamesTheSkills(t *testing.T) {
	x, _ := machine(t)
	done(t, x, "install")
	brings(t, x, "acme-lint", lintSkill())
	brings(t, x, "git", map[string]string{"skills/b/SKILL.md": "b\n", "skills/a/SKILL.md": "a\n"})
	if a := done(t, x, "list"); !strings.Contains(a.Result, "acme-lint 1.0.0 (a repository); skills: lint\n") || !strings.Contains(a.Result, "(apt); skills: a, b") {
		t.Errorf("%s", a.Result)
	}
}
