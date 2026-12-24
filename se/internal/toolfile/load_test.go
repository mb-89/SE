package toolfile

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/msg"
	"se/internal/resolve"
)

// sample gives the sample tool file.
func sample(t testing.TB) string {
	t.Helper()
	b, err := os.ReadFile("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// Story 3.1: the help has a whole tool file, and SE takes it as it stands there.
//
// serves: F11.h
func TestTheExampleOfTheHelpIsAToolFile(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(ms, func(m *resolve.Manifest) bool { return m.Element == "toolfile" })
	var file []string
	for _, l := range strings.Split(ms[at].Help[0].Text, "\n") {
		if l = strings.TrimPrefix(l, "    "); l == "<!--" || len(file) > 0 {
			file = append(file, l)
		}
		if l == "//-->" {
			break
		}
	}
	m, broken := manifestOf([]byte(strings.Join(file, "\n") + "\n"))
	if broken != "" || m.Version != "1.0.0" || !m.Commands[0].ForAgent() {
		t.Errorf("%s: %+v\n%s", broken, m, strings.Join(file, "\n"))
	}
}

// entry is the entry of se.yaml for the file text at tools/<name>.html.
func entry(name, text string) string {
	return fmt.Sprintf("  %s:\n    source: tools/%s.html\n    version: 1.2.0\n    sha256: %s\n", name, name, hashOf([]byte(text)))
}

// tree gives a project whose se.yaml pins the texts, by the names of the tools.
func tree(t testing.TB, texts map[string]string) *fakefiles.Fake {
	t.Helper()
	f := fakefiles.NewFake(filerules.Rules{})
	yaml := "project:\n  name: p\ncomponents:\n  se:\n    connect: {}\n"
	for n, text := range texts {
		yaml += entry(n, text)
		if err := f.Seed("tools/"+n+".html", []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Seed("se.yaml", []byte(yaml)); err != nil {
		t.Fatal(err)
	}
	return f
}

// refusedAs checks that l took no tool name, for the reason id, whose words hold each of want.
func refusedAs(t *testing.T, l Loaded, name string, id errid.ID, want ...string) {
	t.Helper()
	tool, why := l.Get(name)
	if tool != nil || why == nil || why.ID != id {
		t.Fatalf("%s: %+v %v; want the refusal %s", name, tool, why, id)
	}
	for _, w := range want {
		if !strings.Contains(why.Error(), w) {
			t.Errorf("the refusal %q does not name %q", why.Error(), w)
		}
	}
}

func TestAToolFileIsTaken(t *testing.T) {
	l := Load(tree(t, map[string]string{"greeter": sample(t)}), nil)
	tool, why := l.Get("greeter")
	if tool == nil {
		t.Fatalf("not taken: %v", why)
	}
	want := map[string][]string{"greet": {resolve.PlaceShell, resolve.PlaceSession, resolve.PlaceTool}, "sign": {resolve.PlaceShell},
		"fail": {resolve.PlaceShell, resolve.PlaceSession, resolve.PlaceTool}}
	ms := l.Manifests()
	if len(ms) != 1 || len(ms[0].Commands) != len(want) {
		t.Fatalf("the manifests: %+v; want one with the commands %v, and not serve", ms, want)
	}
	for _, c := range ms[0].Commands {
		name := strings.TrimPrefix(c.Name, "tool greeter ")
		for _, p := range []string{resolve.PlaceShell, resolve.PlaceSession, resolve.PlaceTool} {
			if _, ok := c.Places[p]; ok != slices.Contains(want[name], p) {
				t.Errorf("%s in the place %s: %v", name, p, ok)
			}
		}
	}
	if _, err := resolve.New(ms); err != nil {
		t.Errorf("the registry does not take them: %v", err)
	}
}

// The agent gets no command twice: where .mcp.json starts the same file as a server, SE gives it none.
func TestAServedFileIsNoSecondTool(t *testing.T) {
	f := tree(t, map[string]string{"greeter": sample(t), "other": sample(t)})
	_ = f.Seed(".mcp.json", []byte(`{"mcpServers": {"g": {"command": "node", "args": ["${CLAUDE_PROJECT_DIR:-.}/tools/greeter.html", "mcp"]}}}`))
	for _, m := range Load(f, nil).Manifests() {
		for _, c := range m.Commands {
			if strings.HasSuffix(c.Name, " sign") {
				continue // only the person's
			}
			if _, ok := c.Places[resolve.PlaceTool]; ok == (m.Element == "greeter") {
				t.Errorf("%s as a tool of the agent: %v", c.Name, ok)
			}
			if c.Name == "tool greeter greet" && c.Places[resolve.PlaceSession] == "" {
				t.Error("the session command went too")
			}
		}
	}
}

// T3 (F66.d): a file with another hash is refused with both hashes, and the other tool stays.
// serves: F66.d
func TestAnotherHashIsRefused(t *testing.T) {
	text := sample(t)
	f := tree(t, map[string]string{"greeter": text, "other": text})
	_ = f.Seed("tools/greeter.html", []byte(text+" "))
	l := Load(f, nil)
	refusedAs(t, l, "greeter", errid.ToolfileHash, hashOf([]byte(text)), hashOf([]byte(text+" ")), "write its hash")
	if tool, why := l.Get("other"); tool == nil {
		t.Errorf("the second tool went too: %v", why)
	}
	crlf := strings.ReplaceAll(text, "\n", "\r\n")
	_ = f.Seed("tools/greeter.html", []byte(crlf))
	refusedAs(t, Load(f, nil), "greeter", errid.ToolfileHash, "only the ends of its lines differ", "tools/greeter.html -text in .gitattributes")
}

// T5 (F65.d, F65.e): one planted fault for each rule, and the refusal names the rule.
func TestTheBrokenRuleIsNamed(t *testing.T) {
	const page, end = "<p>A sample of a tool file.</p>", "\n//-->"
	for _, c := range []struct{ what, old, new, want string }{
		{"the first lines", "<!--\n/*-->", "", "does not start as a page and a script"},
		{"no page", "<!doctype html>", "", "does not start as a page and a script"},
		{"the page ends the comment", page, page + "*/", "its page holds */"},
		{"no script", "<!--*/", "<!--", "holds no script"},
		{"the script ends the page", "'use strict';", "'use strict'; // -->", "its script holds -->"},
		{"the other end of a comment", "'use strict';", "'use strict'; // --!>", "its script holds --!>"},
		{"no last line", end, "", "its script holds -->"},
		{"more after the last line", end, end + "\nx", "its script holds -->"},
		{"no manifest", `id="flow-manifest"`, `id="other"`, "holds 0 manifests"},
		{"two manifests", page, `<script type="application/json" id="flow-manifest">{}</script>`, "holds 2 manifests"},
		{"no JSON", `{"name": "se-sample",`, `{name`, "is no JSON"},
		{"another loader", `"loader": 1`, `"loader": 2`, "loader 2"},
		{"no command word", `"name": "greet"`, `"name": "Greet me"`, "is no command word"},
		{"a command twice", `"name": "fail"`, `"name": "greet"`, "greet twice"},
		{"a command that says nothing", `"Signs as the person."`, `""`, "does not say what it does"},
	} {
		text := sample(t)
		if !strings.Contains(text, c.old) {
			t.Fatalf("%s: the sample holds no %q", c.what, c.old)
		}
		text = strings.Replace(text, c.old, c.new, 1)
		t.Run(c.what, func(t *testing.T) {
			refusedAs(t, Load(tree(t, map[string]string{"greeter": text}), nil), "greeter", errid.ToolfileRule, c.want)
		})
	}
}

func TestABadEntryIsRefused(t *testing.T) {
	text := sample(t)
	hash := hashOf([]byte(text))
	for _, c := range []struct {
		what, name, yaml string
		id               errid.ID
		want             string
	}{
		{"another version", "greeter", "source: tools/a.html\n    version: 9.0.0\n    sha256: " + hash, errid.ToolfileVersion, "write version: 1.2.0"},
		{"no version", "greeter", "source: tools/a.html\n    sha256: " + hash, errid.ToolfileEntry, "lacks its source, its version"},
		{"a cut hash", "greeter", "source: tools/a.html\n    version: 1.2.0\n    sha256: abc", errid.ToolfileEntry, "a whole hash"},
		{"a file outside", "greeter", "source: ../a.html\n    version: 1.2.0\n    sha256: " + hash, errid.ToolfileEntry, "no path inside the project"},
		{"no file", "greeter", "source: tools/none.html\n    version: 1.2.0\n    sha256: " + hash, errid.ToolfileMissing, "cannot be read"},
		{"a command of SE", "note", "source: tools/a.html\n    version: 1.2.0\n    sha256: " + hash, errid.ToolfileName, "the command se note"},
		{"a tool of SE", "undo", "source: tools/a.html\n    version: 1.2.0\n    sha256: " + hash, errid.ToolfileName, "a tool of SE's own"},
		{"a name that leaves its folder", `"../x"`, "source: tools/a.html\n    version: 1.2.0\n    sha256: " + hash, errid.ToolfileEntry, "is no command word"},
	} {
		t.Run(c.what, func(t *testing.T) {
			f := fakefiles.NewFake(filerules.Rules{})
			_ = f.Seed("tools/a.html", []byte(text))
			_ = f.Seed("se.yaml", []byte("components:\n  "+c.name+":\n    "+c.yaml+"\n"))
			l := Load(f, func(n string) bool { return n == "undo" })
			if len(l.Tools) != 0 || len(l.Refused) != 1 {
				t.Fatalf("%+v; want one refusal", l)
			}
			refusedAs(t, l, strings.Trim(c.name, `"`), c.id, c.want)
		})
	}
}

// A project with no tool file costs one read of se.yaml.
func TestAProjectWithNoToolFile(t *testing.T) {
	f := fakefiles.NewFake(filerules.Rules{})
	_ = f.Seed("se.yaml", []byte("components:\n  se: {connect: {}}\n  other: {version: ^1.0}\n"))
	if l := Load(f, func(string) bool { t.Error("it asks for a tool"); return false }); len(l.Tools)+len(l.Refused) != 0 {
		t.Errorf("%+v", l)
	}
}

func TestWho(t *testing.T) {
	for w, want := range map[string][2]bool{"person": {true, false}, "person, agent": {true, true}, "everyone": {false, true}, "integrator": {false, true},
		"runner": {false, false}, "tool": {false, false}, "person, agent, runner": {true, true}} {
		if p, a := who(w); [2]bool{p, a} != want {
			t.Errorf("%s: person %v, agent %v; want %v", w, p, a, want)
		}
	}
}

func TestTheRefusalOfATool(t *testing.T) {
	c, e, r := parts(`flow: how: no role "x"; expected one of a, b; remedy: node flow.html how <role>`)
	if c != `flow: how: no role "x"` || e != "one of a, b" || r != "node flow.html how <role>" {
		t.Errorf("%q %q %q", c, e, r)
	}
	_, err := answerOf("flow", "round", []byte(`{"id":1,"ok":false,"answer":{"done":1},"error":"one failed"}`))
	if err == nil || !strings.Contains(err.Error(), "one failed") || !strings.Contains(err.Error(), `{"done":1}`) {
		t.Errorf("an answer beside an error: %v; want both", err)
	}
	if _, err := answerOf("flow", "round", []byte("Segmentation fault")); err == nil || err.(*msg.Refusal).ID != errid.ToolfileAnswer {
		t.Errorf("a line that is no JSON: %v", err)
	}
}
