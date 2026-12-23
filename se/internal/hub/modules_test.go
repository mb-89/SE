package hub

import (
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/resolve"
)

// installedModule gives the files of an installed module that answers <name>/say with a command of its name.
func installedModule(fsys fstest.MapFS, name, short, contract string) {
	fsys[name+"/module.yaml"] = &fstest.MapFile{Data: []byte("template: manifest/1\nelement: " + name + "\nshort: " + short +
		"\ncommands:\n  - {name: " + name + ", purpose: a test, places: {shell: runs, tool: runs}, request: " + name + "/say}\n" +
		"ports:\n  say: {port: answer request answer, name: " + name + "/say}\n")}
	fsys[name+"/contract.cue"] = &fstest.MapFile{Data: []byte("package msg\n" + contract)}
}

// said is the contract of the request <name>/say.
func said(name string) string {
	return `#requests: "` + name + `/say": {asks: "request", answers: "answer", does: "a test", assume: args: {...}, guarantee: #Answer}` + "\n"
}

// MOD1.15 (Q17.a, Q17.d): an installed module brings its names and its ports with it, and the modules that show commands may
// ask for its command. One with a contract that does not compile, or with a port on a name that nobody has, is left out with
// its reason, and SE and the other modules stay.
func TestAnInstalledModuleBringsItsNames(t *testing.T) {
	fsys := fstest.MapFS{}
	installedModule(fsys, "ant", "ant", said("ant"))
	installedModule(fsys, "bee", "bee", "#requests: {\n")
	installedModule(fsys, "cow", "cow", "")
	installedModule(fsys, "gnu", "gnu", said("gnu"))
	c, err := With(resolve.ReadInstalled(fsys))
	if err != nil {
		t.Fatal(err)
	}
	names, err := c.Checker.Names()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"ant", "gnu"} {
		if _, ok := names[m+"/say"]; !ok {
			t.Errorf("the catalog lacks %s/say", m)
		}
		if l, ok := c.Wiring.Lead(m + "/say"); !ok || l.Instance != m {
			t.Errorf("%s/say is answered by %v", m, l)
		}
		asks := map[string]bool{}
		for _, r := range c.Wiring.Readers(m + "/say") {
			asks[r.Instance] = true
		}
		if !asks["shell"] || !asks["agent"] || len(asks) != 2 {
			t.Errorf("%s/say may be asked by %v; want the command line and the agent", m, asks)
		}
	}
	if len(c.Installed.Modules) != 2 || len(c.Installed.Broken) != 2 {
		t.Fatalf("%d modules and %d left out; want 2 and 2", len(c.Installed.Modules), len(c.Installed.Broken))
	}
	for i, name := range []string{"bee", "cow"} {
		f := unfit(c.Installed.Broken[i])
		if !strings.Contains(f.Cause, "the module "+name+" does not fit: ") || f.Remedy == "" || f.Rule != "hub-081" {
			t.Errorf("%+v; want a finding on %s", f, name)
		}
	}
	own, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	if again, err := With(resolve.Installed{}); err != nil || again.Checker.Hash() != own.Checker.Hash() || again.Checker.Hash() == c.Checker.Hash() {
		t.Error("the contracts with no installed module are not SE's own")
	}
}
