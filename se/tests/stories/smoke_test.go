package stories

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// pugh is the smallest draft of a document of the template pugh.
const pugh = `{"title":"Which pump?"}`

// shellSmoke gives, for each command of the shell, words that it answers in a new project. A command with no entry here
// fails the test: whoever adds a command says how it answers.
func shellSmoke() map[string][]string {
	return map[string][]string{
		"bench":                     {},
		"cfg get":                   {"process.size"},
		"cfg renew":                 {},
		"cfg reset":                 {"tests.quiet", "--project"},
		"cfg set":                   {"tests.quiet", "6", "--project"},
		"change":                    {"add", "a quieter pump", "--enters", "need"},
		"check":                     {"--all"},
		"cockpit":                   {},
		"doc create":                {"pugh", "docs/pump.md", "--draft", "--instance", pugh},
		"doc get":                   {"docs/pump.md"},
		"doc patch":                 {"docs/pump.md", "--patch", `[{"op":"replace","path":"/title","value":"Which pump of the two?"}]`},
		"doc render":                {"docs/pump.md"},
		"findings":                  {"--open"},
		"fits":                      {"R1", "--why", "the pump is the same"},
		"form":                      {"docs/pump.md"},
		"form wait":                 {"0"},
		"help":                      {"step"},
		"id":                        {"REQ"},
		"mode":                      {},
		"new":                       {}, // in a repository with no name: the files that an SE project lacks
		"next":                      {},
		"note":                      {"the pump is loud"},
		"note list":                 {},
		"note done":                 {"n-000000000000", "--why", "it is worked in"},
		"pre-push":                  {},
		"push":                      {},
		"raid":                      {"add", "risk", "the pump is late", "--p", "2", "--i", "3"},
		"requirements":              {"kind: functional"},
		"retro":                     {},
		"release":                   {},
		"showcase":                  {},
		"state":                     {},
		"services":                  {},
		"snapshot":                  {"form-requirement"},
		"status":                    {},
		"step":                      {"done", "need", "--reason", "it is written elsewhere"},
		"test":                      {},
		"tool call-listener check":  {},
		"tool call-listener map":    {"items.json", "call.txt"},
		"tool call-listener start":  {},
		"tool call-listener status": {},
		"tool call-listener stop":   {},
		"tool call-listener tasks":  {},
		"trace":                     {"R1"},
		"trust":                     {"acme@v1.0.0"},
		"update":                    {"now"}, // refused: a real one takes the new version in the clone that this test runs from
		"version":                   {},
	}
}

// person are the commands whose act a person proves at a terminal (F64.b): here, with none, the refusal is their answer.
func person() []string { return []string{"cfg set", "cfg reset", "cfg renew", "trust"} }

// toolSmoke gives the same for each tool of the agent. The agent changes no setting: that refusal is the answer.
func toolSmoke() map[string]map[string]any {
	return map[string]map[string]any{
		"se_cfg_get":      {"query": "process.size"},
		"se_cfg_set":      {"key": "tests.quiet", "value": "6"},
		"se_cockpit":      {},
		"se_doc_create":   {"template": "pugh", "path": "docs/tool.md", "instance": pugh},
		"se_doc_get":      {"path": "docs/tool.md"},
		"se_doc_patch":    {"path": "docs/tool.md", "patch": `[{"op":"replace","path":"/title","value":"Which tool?"}]`},
		"se_doc_render":   {"path": "docs/tool.md"},
		"se_form":         {"file": "docs/tool.md"},
		"se_help":         {"question": "step"},
		"se_id":           {"prefix": "RSK"},
		"se_new":          {},
		"se_next":         {},
		"se_note":         {"text": "the pump is loud"},
		"se_note_done":    {"ids": "n-000000000000", "why": "it is worked in"},
		"se_push":         {},
		"se_retro":        {},
		"se_release":      {},
		"se_services":     {},
		"se_snapshot":     {"page": "form-requirement"},
		"se_retro_answer": {"issue": 1},
	}
}

// refusals are the refusals that are the right answer here, by command or tool. A release takes no warning, and the
// documents of this test trace to nothing. No form is open that somebody could wait for. Nothing changed that rests on something, and the test works on main.
func refusals() map[string]string {
	const windows = "call-listener.unsupported-system" // these walks run on Linux alone
	return map[string]string{"tool call-listener check": windows, "tool call-listener start": windows,
		"tool call-listener status": windows, "tool call-listener stop": windows,
		"se_cfg_set": "/se:cfg set", "se_release": "no tag: ", "release": "no tag: ",
		"form wait":       "no form is open under this name",
		"se_retro_answer": "this project has no se-flow",
		"note done":       "no open note has the number", "se_note_done": "no open note has the number",
		"update": "takes no arguments",
		"fits":   "R1 has no open look", "step": "switch to a work branch"}
}

// dead says that nobody answers.
var dead = regexp.MustCompile(`not built yet|not implemented|no responder|did not answer|unknown command|hub\.unanswered`)

// Each command of the shell and each tool of the agent answers on the installed program, or SE does not offer it.
func TestEachCommandAndToolAnswers(t *testing.T) {
	t.Parallel()
	m := installed(t)
	dir := folder(t, m, "smoke")
	run := func(args ...string) (string, int) { t.Helper(); return m.Run(t, dir, "", args...) }
	if out, code := run("se", "new", "smoke"); code != 0 {
		t.Fatalf("se new: %d %s", code, out)
	}
	remote := filepath.Join(m.Home, "remote.git")
	for _, c := range [][]string{{"git", "init", "-q", "--bare", remote}, {"git", "remote", "add", "origin", remote}} {
		if out, code := run(c...); code != 0 {
			t.Fatalf("%v: %s", c, out)
		}
	}

	for name, text := range map[string]string{"items.json": `[{"id": "R1", "text": "The pump is quiet."}]`, "call.txt": "The pump should be quiet.\n",
		"raid/R1.md": "---\nid: R1\ntemplate: se-std/item/raid\ntype: risk\nprobability: 2\nimpact: 3\n---\n\nThe pump is late\n"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	list, code := run("se", "-h")
	if code != 0 {
		t.Fatalf("se -h: %d %s", code, list)
	}
	words := shellSmoke()
	var names []string
	for _, l := range regexp.MustCompile(`(?m)^  (\S+(?: \S+)*)  +\S`).FindAllStringSubmatch(list, -1) {
		names = append(names, l[1])
	}
	for _, name := range names { // in the order of the list: a document is made before it is read
		args, ok := words[name]
		if !ok {
			t.Errorf("se %s: the smoke test does not know the command; add how it answers", name)
			continue
		}
		delete(words, name)
		out, code := run(append(append([]string{"se"}, strings.Fields(name)...), args...)...)
		if proof := slices.Contains(person(), name); proof != (code == 2 && strings.Contains(out, "a reserved act of a person")) ||
			!proof && (code != 0) != (refusals()[name] != "") || !strings.Contains(out, refusals()[name]) || dead.MatchString(out) {
			t.Errorf("se %s %v: %d %s", name, args, code, out)
		}
	}
	for name := range words {
		t.Errorf("se -h does not offer %s any more: take it out of the smoke test", name)
	}

	a := newStandIn(t, m, dir, nil)
	defer a.End(t)
	tools, inputs := a.mcp.Tools(t), toolSmoke()
	for _, name := range tools {
		in, ok := inputs[name]
		if !ok {
			t.Errorf("%s: the smoke test does not know the tool; add how it answers", name)
			continue
		}
		delete(inputs, name)
		out, refused := a.mcp.call(t, name, in)
		want := refusals()[name]
		if refused != (want != "") || !strings.Contains(out, want) || dead.MatchString(out) {
			t.Errorf("%s %v: refused %v %s", name, in, refused, out)
		}
	}
	for name := range inputs {
		t.Errorf("the MCP server does not offer %s any more: take it out of the smoke test", name)
	}

	var skills []string // the /se: commands of the plugin
	found, _ := filepath.Glob(filepath.Join(m.Home, ".claude", "skills", "se", "skills", "*"))
	for _, s := range found {
		skills = append(skills, filepath.Base(s))
	}
	if !slices.Equal(skills, []string{"cfg", "cockpit", "help", "new", "next", "note", "release", "retro", "services", "status"}) {
		t.Errorf("the plugin offers /se: %v; each of them is a command that answers", skills)
	}
}

// /se:new, typed by the person, makes the project in the open session: no turn of the agent runs. The session then keeps
// notes there, and the MCP server knows its session: the note is found under it.
func TestTypedNewMakesTheProject(t *testing.T) {
	t.Parallel()
	m := installed(t)
	dir := folder(t, m, "typed")
	slowGit(t, m)
	a := newStandIn(t, m, dir, nil)
	defer a.End(t)
	if out, refused := a.mcp.call(t, "se_note", map[string]any{"text": "too early"}); !refused || !strings.Contains(out, "no SE project") {
		t.Errorf("se_note in a folder with no project: refused %v %s", refused, out)
	}
	a.Say(t, 1, "/se:new brake-test-rig")
	if last := a.Log()[len(a.Log())-1]; last.Kind != "answer" || !strings.Contains(last.Text, "new SE project brake-test-rig in this folder") {
		t.Fatalf("/se:new: %+v", last)
	}
	// Claude Code tells SE of the call first: the hub then opens the folder as the project that it is now.
	out, refused := a.call(t, 1, Act{Tool: "mcp__plugin_se_se__se_note", Input: map[string]any{"text": "the pump is loud"}})
	id := regexp.MustCompile(`n-[0-9a-f]{12}`).FindString(out)
	if want := noteID(a.chat, "the pump is loud"); refused || id != want {
		t.Errorf("se_note: refused %v %s; want the note %s of this session", refused, out, want)
	}
}

// slowGit makes each start of git on m take 0.3 s longer, as on a machine that scans each program at its start.
func slowGit(t *testing.T, m *Machine) {
	t.Helper()
	git, err := exec.LookPath("git")
	bin := filepath.Join(m.Home, "agent-bin")
	if err == nil {
		err = os.MkdirAll(bin, 0o755)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nsleep 0.3\nexec '"+git+"' \"$@\"\n"), 0o755)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// Two sessions and a shell in one project get one answer each from the one daemon, and see each other's work.
func TestTwoSessionsShareOneAnswer(t *testing.T) {
	t.Parallel()
	m := installed(t)
	dir := folder(t, m, "shared")
	if out, code := m.Run(t, dir, "", "se", "new", "shared"); code != 0 {
		t.Fatalf("se new: %d %s", code, out)
	}
	one, two := newStandIn(t, m, dir, nil), newStandIn(t, m, dir, nil)
	defer one.End(t)
	defer two.End(t)
	if out, refused := one.mcp.call(t, "se_note", map[string]any{"text": "from the first"}); refused {
		t.Fatalf("se_note: %s", out)
	}
	if out, refused := two.mcp.call(t, "se_note", map[string]any{"text": "from the second"}); refused {
		t.Fatalf("se_note: %s", out)
	}
	if out, code := m.Run(t, dir, "", "se", "note", "from the shell"); code != 0 {
		t.Fatalf("se note: %s", out)
	}
	if out, code := m.Run(t, dir, "", "se", "status", "N"); code != 0 || !strings.HasPrefix(out, "N03 ") {
		t.Errorf("se status N: %d %s; want the three notes, each once", code, out)
	}
	next, _ := one.mcp.call(t, "se_next", nil)
	if other, _ := two.mcp.call(t, "se_next", nil); next != other || !strings.HasPrefix(next, "next: need") {
		t.Errorf("the sessions get %q and %q", next, other)
	}
	if _, err := exec.LookPath("pgrep"); err == nil {
		if out, _ := exec.Command("pgrep", "-f", filepath.Join(m.Home, ".se", "bin", "se")+"[- ]hub").Output(); len(strings.Fields(string(out))) != 1 {
			t.Errorf("the hubs of the machine: %q; want one", out)
		}
	}
}

// noteID is the id that SE gives a note: it holds the session and the text (LN1.1 N3).
func noteID(session, text string) string {
	sum := sha256.Sum256([]byte(session + "\n" + text))
	return "n-" + hex.EncodeToString(sum[:])[:12]
}
