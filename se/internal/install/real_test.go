package install

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/resolve"
)

// built is a release source that offers this SE, Git 2.43 and this build's programs.
type built struct{ dir string }

func (built) SE() ([]string, error)                 { return []string{releases.This()}, nil }
func (built) Package(string) (string, error)        { return "2.43", nil }
func (built) Tools() ([]string, error)              { return nil, nil }
func (built) Tool(string) ([]byte, error)           { return nil, os.ErrNotExist }
func (b built) Program(name string) ([]byte, error) { return os.ReadFile(filepath.Join(b.dir, name)) }

// initLine is the init line of a Claude Code stream: what the session loaded.
type initLine struct {
	Subtype    string   `json:"subtype"`
	Agents     []string `json:"agents"`
	Tools      []string `json:"tools"`
	Skills     []string `json:"skills"`
	MCPServers []struct {
		Name, Status string
	} `json:"mcp_servers"`
	Plugins []struct{ Name, Source string } `json:"plugins"`
}

// R1 (SE_REAL=1, IF1.g demonstration): the installed plugin loads in a real Claude Code as se@skills-dir with the
// agent se:se, a skill per session word, the MCP server se connected and the hooks; after remove --all nothing of
// it loads. The model's address is a closed local port, so no model call is made.
func TestRealPluginLoads(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("SE_REAL=1 runs the real Claude Code")
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("no claude on the path")
	}
	bin := t.TempDir()
	build := exec.Command("go", "build", "-o", bin+"/", "se/cmd/se", "se/cmd/se-hub", "se/cmd/se-hook")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	home := t.TempDir()
	x, _ := machine(t)
	x.Home, x.Install = home, home+"/.se"
	x.Env = map[string]string{"CLAUDE_CONFIG_DIR": home + "/.claude"}
	x.Files = files.Real{Root: t.TempDir(), Rules: files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Install: x.Install, Home: home}}
	x.Releases = built{bin}
	if a, _ := run(x, "", "install"); a.Kind != cli.Done {
		t.Fatalf("install: %+v", a)
	}
	proj := t.TempDir()
	start := func(more ...string) (initLine, string) {
		cmd := exec.Command(claude, append([]string{"-p", "/se:cfg get guard.*", "--output-format", "stream-json", "--verbose",
			"--max-turns", "1"}, more...)...)
		cmd.Dir = proj
		cmd.Env = append(os.Environ(), "CLAUDE_CONFIG_DIR="+home+"/.claude", "ANTHROPIC_BASE_URL=http://127.0.0.1:9",
			"SE_HUB_OFF=1")
		cmd.Stdin = strings.NewReader("")
		pipe, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// The init line comes before any model call: the session stops there, so the closed port is never asked.
		var first initLine
		var out strings.Builder
		sc := bufio.NewScanner(pipe)
		sc.Buffer(nil, 1<<24)
		for sc.Scan() {
			out.WriteString(sc.Text() + "\n")
			var l initLine
			if json.Unmarshal(sc.Bytes(), &l) == nil && l.Subtype == "init" {
				first = l
				break
			}
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return first, out.String()
	}
	l, out := start()
	if !slices.ContainsFunc(l.Plugins, func(p struct{ Name, Source string }) bool { return p.Source == "se@skills-dir" }) {
		t.Fatalf("no plugin se@skills-dir: %+v\n%s", l.Plugins, out)
	}
	if !slices.Contains(l.Agents, "se:se") || !slices.Contains(l.Agents, "se:se-prose-review") {
		t.Errorf("agents %q; want se:se and se:se-prose-review", l.Agents)
	}
	// The agent of a retro has the tools of its line tools: and no other (LN2.11, F22.e).
	want := []string{"Glob", "Grep", "Read", "mcp__plugin_se_se__se_help", "mcp__plugin_se_se__se_retro"}
	r, _ := start("--agent", "se:se-retro")
	if slices.Sort(r.Tools); !slices.Equal(r.Tools, want) {
		t.Errorf("the tools of se:se-retro: %q; want %q", r.Tools, want)
	}
	for _, w := range []string{"cfg", "help", "next", "note", "retro"} {
		if !slices.Contains(l.Skills, "se:"+w) {
			t.Errorf("no skill se:%s in %q", w, l.Skills)
		}
	}
	i := slices.IndexFunc(l.MCPServers, func(s struct{ Name, Status string }) bool { return s.Name == "plugin:se:se" })
	if i < 0 || l.MCPServers[i].Status != "connected" {
		t.Errorf("MCP server plugin:se:se: %+v", l.MCPServers)
	}
	// The one command hook ran before the init line: the forwarder. With SE's hub off, a program of its own gives the start
	// report. The HTTP hooks are R-1 of se-hook (AB1.5).
	answered := map[string][]string{}
	for _, line := range strings.Split(out, "\n") {
		var h struct {
			Subtype, Output string
			Event           string `json:"hook_event"`
			Exit            int    `json:"exit_code"`
		}
		if json.Unmarshal([]byte(line), &h) == nil && h.Subtype == "hook_response" && h.Exit == 0 {
			answered[h.Event] = append(answered[h.Event], h.Output)
		}
	}
	if start := answered["SessionStart"]; len(start) != 1 || !strings.Contains(start[0], "mode: ") {
		t.Errorf("SessionStart: %q; want one answer, the start report (mode:)", start)
	}
	if a, _ := run(x, "y\n", "remove", "--all"); a.Kind != cli.Done {
		t.Fatalf("remove --all: %+v", a)
	}
	if _, err := os.Stat(home + "/.claude/skills/se"); !os.IsNotExist(err) {
		t.Errorf("the plugin folder after remove --all: %v", err)
	}
	if l, out := start(); slices.ContainsFunc(l.Plugins, func(p struct{ Name, Source string }) bool { return p.Name == "se" }) {
		t.Errorf("plugin se still loads after remove --all\n%s", out)
	}
}
