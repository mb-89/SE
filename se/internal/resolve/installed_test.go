package resolve_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/resolve"
)

// folder gives a folder of installed modules, each a module.yaml and more files.
func folder(files map[string]string) fs.FS {
	out := fstest.MapFS{}
	for p, text := range files {
		out[p] = &fstest.MapFile{Data: []byte(text)}
	}
	return out
}

// module gives the module.yaml of a module with a command of its name.
func module(name, short, command string) string {
	return "template: manifest/1\nelement: " + name + "\nshort: " + short + "\ncommands:\n  - {name: " + command +
		", purpose: a test, places: {shell: runs}, request: " + name + "/run}\n"
}

func elements(ms []*resolve.Manifest) (out []string) {
	for _, m := range ms {
		out = append(out, m.Element)
	}
	return out
}

// MOD1.15 (Q17.a): each folder of the installation with a module.yaml is a module. One that does not read, has the name of
// another folder, or declares what SE or another module has is left out, with its reason, and the others stay. A folder
// that a dot starts is one on its way.
func TestTheInstalledModules(t *testing.T) {
	in := resolve.ReadInstalled(folder(map[string]string{
		"ant/module.yaml":      module("ant", "ant", "ant"),
		"ant/contract.cue":     "package msg\n",
		"bee/module.yaml":      "template: manifest/1\nelement: bee\n",
		"cat/module.yaml":      module("dog", "dog", "dog"),
		"cow/module.yaml":      module("cow", "cow", "ant"),
		"eel/module.yaml":      module("eel", "eel", "status"),
		"fox/other.txt":        "x",
		"gnu/module.yaml":      module("gnu", "gnu", "gnu"),
		".hen.new/module.yaml": module("hen", "hen", "hen"),
		"readme.md":            "x",
	}))
	if got := elements(in.Modules); !slices.Equal(got, []string{"ant", "gnu"}) {
		t.Errorf("the modules %v; want ant and gnu", got)
	}
	if len(in.Contracts) != 1 || in.Contracts["ant"] == "" {
		t.Errorf("the contracts %v; want that of ant", in.Contracts)
	}
	var causes []string
	for _, r := range in.Broken {
		causes = append(causes, r.Cause)
		if r.Remedy == "" {
			t.Errorf("%s has no remedy", r.Cause)
		}
	}
	all := strings.Join(causes, "\n")
	for _, want := range []string{"bee/module.yaml: short", "the module dog is in the folder cat", `cow/module.yaml: the command "ant"`,
		`eel/module.yaml: the command "status"`, "fox"} {
		if !strings.Contains(all, want) {
			t.Errorf("no cause has %q:\n%s", want, all)
		}
	}
	if len(causes) != 5 {
		t.Errorf("%d modules left out; want 5:\n%s", len(causes), all)
	}
	if none := resolve.ReadInstalled(nil); len(none.Modules)+len(none.Broken) != 0 {
		t.Errorf("no folder gives %+v", none)
	}
}

// MOD1.15 (Q17.a): a project has the installed modules that its se.yaml names under components, and no other.
func TestAProjectHasTheModulesThatItNames(t *testing.T) {
	installed := folder(map[string]string{"ant/module.yaml": module("ant", "ant", "ant"), "gnu/module.yaml": module("gnu", "gnu", "gnu")})
	own, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	for project, want := range map[string][]string{
		"":                                 nil,
		"project:\n":                       nil,
		"components: {se: {config: {}}}\n": nil,
		"components: {ant: {}}\n":          {"ant"},
		"components:\n  gnu:\n  ant:\n  gone: {}": {"ant", "gnu"},
		"components: [\n":                         nil,
	} {
		ms, more, err := resolve.OfProject(installed, []byte(project))
		if err != nil {
			t.Fatal(err)
		}
		if got := elements(ms)[len(own):]; !slices.Equal(got, want) || more != (len(want) > 0) {
			t.Errorf("%q: the modules %v (more %v); want %v", project, got, more, want)
		}
		reg, err := resolve.RegistryOf(installed, []byte(project))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := reg.Get("ant"); ok != slices.Contains(want, "ant") {
			t.Errorf("%q: the command ant is there: %v", project, ok)
		}
	}
}

// A module that was made before the reasons lists its outside things only. It stays a module, by the strict reading too.
func TestAModuleWithTheOldListOfThingsStays(t *testing.T) {
	for list, things := range map[string]int{"[]": 0, "[project-files read-only, go]": 2, "{go: the tests}": 1} {
		text := module("ant", "ant", "ant") + "io: " + list + "\n"
		reg, err := resolve.RegistryOf(folder(map[string]string{"ant/module.yaml": text}), []byte("components: {ant: {}}\n"))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := reg.Get("ant"); !ok {
			t.Errorf("io: %s: the module is gone", list)
		}
		if m, err := resolve.Parse("ant/module.yaml", []byte(text)); err != nil || len(m.IO) != things {
			t.Errorf("io: %s: %+v, %v", list, m, err)
		}
	}
}
