package plugin

import (
	"cmp"
	"encoding/json"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/agent/statusbar"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// token is the door's token of the tests: 64 hex.
var token = strings.Repeat("0f", 32)

// generate gives the plugin of in, failing t on an error.
func generate(t *testing.T, in Input) map[string][]byte {
	t.Helper()
	out, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func input(t *testing.T) Input {
	t.Helper()
	reg, err := resolve.Default()
	if err != nil {
		t.Fatal(err)
	}
	return Input{Tools: reg.Tools(), Version: "1.2.3", Install: "/h/.se", Updates: "/h/.se/updates", Folders: "/h/.se/folders.json", Door: Door{Port: 27190, Token: token}, Hooks: resolve.BuiltinTable().Hooks,
		Agents: map[string][]byte{"se.md": []byte("---\nname: se\n---\nthe agent\n"), "se-prose-review.md": []byte("---\nname: se-prose-review\n---\nx\n")}}
}

// sessionWords gives the first words of the registry's session commands, sorted.
func sessionWords(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	for _, tl := range input(t).Tools {
		if tl.In(resolve.PlaceSession) {
			seen[strings.Fields(tl.Name)[0]] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// G1 (card, IF1.g): the plugin is generated from the registry, with the MCP entry and the agent files.
func TestThePluginIsGeneratedFromTheRegistry(t *testing.T) {
	in := input(t)
	out := generate(t, in)
	var manifest struct {
		Name, Version, Description string
		MCPServers                 map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(out[".claude-plugin/plugin.json"], &manifest); err != nil {
		t.Fatalf("plugin.json: %v: %s", err, out[".claude-plugin/plugin.json"])
	}
	if manifest.Name != "se" || manifest.Version != "1.2.3" || manifest.Description == "" {
		t.Errorf("plugin.json: %+v", manifest)
	}
	if s := manifest.MCPServers["se"]; s.Command != "/h/.se/bin/se" || !slices.Equal(s.Args, []string{"mcp"}) {
		t.Errorf("MCP entry se: %+v; want /h/.se/bin/se mcp", s)
	}
	var skills []string
	for p := range out {
		if w, ok := strings.CutPrefix(p, "skills/"); ok {
			skills = append(skills, strings.TrimSuffix(w, "/SKILL.md"))
		}
	}
	slices.Sort(skills)
	if want := sessionWords(t); len(want) == 0 || !slices.Equal(skills, want) {
		t.Errorf("skills %v; want one per session word %v", skills, want)
	}
	for _, tl := range in.Tools {
		if tl.In(resolve.PlaceSession) {
			w := strings.Fields(tl.Name)[0]
			if b := string(out["skills/"+w+"/SKILL.md"]); !strings.Contains(b, tl.Purpose) {
				t.Errorf("skill %s does not hold the purpose of %q: %s", w, tl.Name, b)
			}
		}
	}
	for name, b := range in.Agents {
		if got := out["agents/"+name]; string(got) != string(b) {
			t.Errorf("agents/%s: %q; want the release's file", name, got)
		}
	}
}

// G2: hooks.json holds exactly the rows of table H: the forwarder of SessionStart, the only event that starts a program,
// as a command hook, the rest as HTTP hooks to the local door with the token, a timeout, and the role and package headers.
func TestTheHookTable(t *testing.T) {
	out := generate(t, input(t))
	var got struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type, Command, URL string
				Timeout            int
				Headers            map[string]string
				AllowedEnvVars     []string `json:"allowedEnvVars"`
			}
		} `json:"hooks"`
	}
	if err := json.Unmarshal(out["hooks/hooks.json"], &got); err != nil {
		t.Fatalf("hooks.json: %v", err)
	}
	const fwd, url = "/h/.se/bin/se-hook --harness claude", "http://127.0.0.1:27190/hook/claude"
	want := map[string][]string{
		"SessionStart":        {"|command " + fwd},
		"UserPromptExpansion": {"|http " + url},
		"UserPromptSubmit":    {"|http " + url},
		"PreToolUse":          {"|http " + url}, // T4 (PS3.7): every tool posts
		"PostToolUse":         {"Write|Edit|MultiEdit|http " + url, "Bash|PowerShell|Monitor|mcp__.*__se_new|http " + url},
		"PostToolUseFailure":  {"Bash|PowerShell|Monitor|http " + url}, // a line that gives an error did its work all the same
		"PreCompact":          {"|http " + url},
		"SessionEnd":          {"|http " + url},
		"Stop":                {"|http " + url}, // F32.h: the last message of a turn
	}
	if !slices.Equal(slices.Sorted(maps.Keys(got.Hooks)), slices.Sorted(maps.Keys(want))) {
		t.Fatalf("events %v; want %v", slices.Sorted(maps.Keys(got.Hooks)), slices.Sorted(maps.Keys(want)))
	}
	for ev, rows := range got.Hooks {
		var have []string
		for _, r := range rows {
			for _, h := range r.Hooks {
				switch h.Type {
				case "command":
					have = append(have, r.Matcher+"|command "+h.Command)
				case "http":
					have = append(have, r.Matcher+"|http "+h.URL)
					wait := map[string]int{"SessionEnd": 1, "PostToolUse": 12, "PreCompact": 10, "UserPromptExpansion": 10}[ev]
					wait = cmp.Or(wait, 2)
					if h.Timeout != wait || h.Headers["Authorization"] != "Bearer "+token ||
						h.Headers["X-SE-Role"] != "$SE_ROLE" || h.Headers["X-SE-Package"] != "$SE_PACKAGE" ||
						!slices.Equal(h.AllowedEnvVars, []string{"SE_PACKAGE", "SE_ROLE"}) {
						t.Errorf("%s: %+v; want timeout %d, the token and the role and package headers", ev, h, wait)
					}
				default:
					t.Errorf("%s: type %q", ev, h.Type)
				}
			}
		}
		if !slices.Equal(have, want[ev]) {
			t.Errorf("%s: %q; want %q", ev, have, want[ev])
		}
	}
}

// H-8 (card): each bad entry is refused with agent.hook.invalid, and no file is given to write.
func TestHooksFileChecked(t *testing.T) {
	good := Door{Port: 27190, Token: token}
	for _, c := range []struct {
		what string
		rows []Hook
		door Door
	}{
		{"an HTTP SessionStart", []Hook{{Event: "SessionStart", HTTP: true}}, good},
		{"an HTTP Setup", []Hook{{Event: "Setup", HTTP: true}}, good},
		{"an unknown event", []Hook{{Event: "PreToolUsed", HTTP: true}}, good},
		{"an unknown command event", []Hook{{Event: "Nope", Command: "/h/.se/bin/se-hook"}}, good},
		{"a command hook with no command", []Hook{{Event: "Stop"}}, good},
		{"no port", []Hook{{Event: "PreToolUse", HTTP: true}}, Door{Token: token}},
		{"a port out of the range", []Hook{{Event: "PreToolUse", HTTP: true}}, Door{Port: 8080, Token: token}},
		{"a short token", []Hook{{Event: "PreToolUse", HTTP: true}}, Door{Port: 27190, Token: "0f"}},
		{"a variable in the token", []Hook{{Event: "PreToolUse", HTTP: true}}, Door{Port: 27190, Token: "$SE_TOKEN" + token[9:]}},
		{"a bad matcher", []Hook{{Event: "PreToolUse", Matcher: "(", HTTP: true}}, good},
	} {
		b, err := HooksFile(c.rows, c.door)
		if err == nil || b != nil || !strings.Contains(err.Error(), errid.AgentHookInvalid.String()) {
			t.Errorf("%s: %q, %v; want no file and the error %s", c.what, b, err, errid.AgentHookInvalid)
		}
	}
	in := input(t)
	in.Door.Port = 0
	if out, err := Generate(in); err == nil || out != nil {
		t.Errorf("Generate with no port: %d files, %v; want none and an error", len(out), err)
	}
}

// G3: the plugin is generated whole: the same input gives the same bytes, and a changed purpose changes its skill
// and nothing else.
func TestEveryFileIsGenerated(t *testing.T) {
	in := input(t)
	a, b := generate(t, in), generate(t, in)
	if _, ok := a["skills/cfg/SKILL.md"]; !ok {
		t.Fatalf("no skills/cfg/SKILL.md among %d files", len(a))
	}
	if !maps.EqualFunc(a, b, func(x, y []byte) bool { return string(x) == string(y) }) {
		t.Fatal("two runs give different files")
	}
	i := slices.IndexFunc(in.Tools, func(tl resolve.Tool) bool { return tl.Name == "cfg set" })
	if i < 0 {
		t.Fatal("no cfg set in the registry")
	}
	in.Tools = slices.Clone(in.Tools)
	in.Tools[i].Purpose = "a changed purpose"
	c := generate(t, in)
	for p := range a {
		if changed := string(a[p]) != string(c[p]); changed != (p == "skills/cfg/SKILL.md") {
			t.Errorf("%s changed: %v", p, changed)
		}
	}
	if len(a) != len(c) {
		t.Errorf("%d files, then %d", len(a), len(c))
	}
}

// G4: the skill tells the agent which MCP tool to call, with the typed arguments.
func TestSkillBody(t *testing.T) {
	b := string(generate(t, input(t))["skills/cfg/SKILL.md"])
	for _, want := range []string{"name: cfg\n", "se_cfg_get", "se_cfg_set", "$ARGUMENTS"} {
		if !strings.Contains(b, want) {
			t.Errorf("skills/cfg/SKILL.md has no %q:\n%s", want, b)
		}
	}
}

// G5 (AB5): the plugin carries the status band: the band's mod as its hooks module, its types, and the skill
// status that the band's dashboard names. The mod reads the feed that the hook client writes.
func TestThePluginCarriesTheBand(t *testing.T) {
	out := generate(t, input(t))
	var hooks struct {
		Modules []string `json:"modules"`
	}
	if err := json.Unmarshal(out["hooks/hooks.json"], &hooks); err != nil || !slices.Equal(hooks.Modules, []string{"./register.tsx"}) {
		t.Errorf("hooks.json modules %v (%v); want [./register.tsx]", hooks.Modules, err)
	}
	var manifest struct{ Types string }
	if err := json.Unmarshal(out[".claude-plugin/plugin.json"], &manifest); err != nil || manifest.Types != "./types/index.d.ts" {
		t.Errorf("plugin.json types %q (%v); want ./types/index.d.ts", manifest.Types, err)
	}
	m := statusbar.Mod()
	for _, p := range []string{"hooks/register.tsx", "types/index.d.ts"} {
		want, err := fs.ReadFile(m, p)
		if err != nil || len(want) == 0 || string(out[p]) != strings.NewReplacer("const VERSION = ''", "const VERSION = '"+input(t).Version+"'",
			"const NO_MARKER = ''", "const NO_MARKER = '"+msg.NoMarker+"'",
			"const MARKER = ''", "const MARKER = '"+sio.MarkLine+"'", "const UPDATES = ''", "const UPDATES = '"+input(t).Updates+"'", "const FOLDERS = ''", "const FOLDERS = '"+input(t).Folders+"'").Replace(string(want)) {
			t.Errorf("%s: %d bytes; want the embedded mod's file with SE's version (%v)", p, len(out[p]), err)
		}
	}
	if _, ok := out["skills/status/SKILL.md"]; !ok {
		t.Error("no skills/status/SKILL.md: the band's dashboard names /se:status")
	}
}

// T8 of PS3.8 (IF1.b): the plugin brings no rule of its own beside the sentinel: no shell script, no list of blocked
// commands, and no file that names one.
func TestThePluginBringsNoRuleOfItsOwn(t *testing.T) {
	for p, b := range generate(t, input(t)) {
		if strings.HasSuffix(p, ".sh") || strings.HasPrefix(p, "checks/") || strings.Contains(string(b), "pre.sh") {
			t.Errorf("%s: a rule beside the sentinel", p)
		}
	}
}

// TF2: the session command of a tool file is known by its text, which depends on its name alone.
func TestToolSkill(t *testing.T) {
	p, b := ToolSkill("greeter")
	if p != "skills/greeter/SKILL.md" || !strings.Contains(string(b), "se_tool_greeter_<command>") || !strings.HasPrefix(string(b), "---\nname: greeter\n") {
		t.Errorf("%s:\n%s", p, b)
	}
	if !IsToolSkill(p, b) || IsToolSkill("skills/other/SKILL.md", b) || IsToolSkill(p, append(b, 'x')) || IsToolSkill("hooks/hooks.json", b) {
		t.Error("IsToolSkill knows only the text of its own name")
	}
}
