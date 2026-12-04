package start

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// The battery's probes, each registered by itself (Register): docs/boot.md "The battery" lists
// them. A new probe is one more registration here or in a file of its own.

func init() {
	Register(Probe{Name: "se-version", Capability: "SE release", Limit: 100 * time.Millisecond, Measure: probeSEVersion})
	Register(Probe{Name: "versions", Capability: "SE's parts agree", Limit: 100 * time.Millisecond, Measure: probeVersions})
	Register(Probe{Name: "hooks", Capability: "hooks hold", Limit: time.Second,
		Fix: "run the setup command in docs/install.md, then restart the session", Measure: probeHooks})
	Register(Probe{Name: "core", Capability: "kern's core runs", Limit: 100 * time.Millisecond,
		Fallback: "each command runs as its own script, without kern's relay", Measure: probeCore})
	Register(Probe{Name: "engine", Capability: "template engine loads the checkout's templates", Limit: time.Second,
		Fallback: "each gate runs the checkout's own engine (go run)", Measure: probeEngine})
	Register(Probe{Name: "github", Capability: "GitHub access", Limit: 1500 * time.Millisecond,
		Fallback: "the work model's Without gh", Measure: probeGitHub})
	Register(Probe{Name: "git", Capability: "git", Limit: 100 * time.Millisecond, Measure: probeTool("git", "")})
	Register(Probe{Name: "uv", Capability: "uv runs SE's scripts", Limit: 100 * time.Millisecond, Measure: probeTool("uv", "")})
	Register(Probe{Name: "go", Capability: "go builds SE's components", Limit: 100 * time.Millisecond,
		Fallback: "the released se binary only, no build from the checkout", Measure: probeTool("go", "")})
	Register(Probe{Name: "network", Capability: "network to origin's host", Limit: 1500 * time.Millisecond, Measure: probeNetwork})
	Register(Probe{Name: "obsidian", Capability: "Obsidian vault has what obs needs", Limit: 100 * time.Millisecond, Measure: probeObsidian})
}

// probeSEVersion finds a new major release of SE in the update check's cache; the person decides
// whether to update. A minor or patch release is no finding.
func probeSEVersion(_ context.Context, in ProbeInput) Result {
	for _, s := range in.Report.States {
		if s.Item.Kind != "se" || s.Item.Version == nil || s.Latest == nil {
			continue
		}
		if s.Latest[0] > s.Item.Version[0] {
			return Result{State: StateUpdate, Evidence: "SE " + s.Latest.String() + " is out, this session runs " +
				s.Item.Version.String(), Fix: "/se:update"}
		}
	}
	return Result{Evidence: "no new major release in the update check"}
}

// probeVersions is the versions' agreement: a mismatch is degraded, with its remedy.
func probeVersions(_ context.Context, in ProbeInput) Result {
	if in.Report.Agreement.Case == "mismatch" {
		return Result{State: StateDegraded, Evidence: in.Report.Agreement.Mismatch}
	}
	return Result{Evidence: "every version agrees"}
}

// hookPayloads are what the hooks probe posts through the real pre-tool path: a raw
// version-control write and a template-bound GitHub write, each to be refused before it runs.
var hookPayloads = []string{"git push origin HEAD", "gh issue create --title probe --body probe"}

// probeHooks holds the hooks: core.hooksPath (HooksTest), each event the host's registration
// names, and the real pre-tool path refusing a blocked command and a template-bound write.
func probeHooks(ctx context.Context, in ProbeInput) Result {
	if in.Report.Hooks != nil && in.Report.Hooks.Result == "fail" {
		return Result{State: StateDegraded, Evidence: in.Report.Hooks.Detail}
	}
	events := HookEvents(in.SE, in.World.Env)
	if len(events) == 0 {
		return Result{State: StateDegraded, Evidence: "the host's registration names no hook events in " + filepath.ToSlash(in.SE),
			Fix: "reinstall the plugin (docs/install.md \"Install\")"}
	}
	if !contains(events, "PreToolUse") {
		return Result{State: StateDegraded, Evidence: "the host registers no PreToolUse hook (" + strings.Join(events, ", ") + ")",
			Fix: "reinstall the plugin (docs/install.md \"Install\")"}
	}
	script := filepath.Join(in.SE, "scripts", "se_hook.sh")
	if in.World.Feed == nil || !isFile(script) {
		return Result{Evidence: "events " + strings.Join(events, ", ") + "; the pre-tool path not run"}
	}
	dir, err := os.MkdirTemp("", "se-probe-")
	if err != nil {
		return Result{Evidence: "events " + strings.Join(events, ", ") + "; the pre-tool path not run"}
	}
	defer os.RemoveAll(dir)
	cwd := in.Root
	if cwd == "" {
		cwd = in.SE
	}
	for i, command := range hookPayloads {
		payload, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Bash",
			"tool_input": map[string]string{"command": command}, "cwd": cwd, "session_id": "se-probe"})
		file := filepath.Join(dir, fmt.Sprintf("payload-%d.json", i))
		os.WriteFile(file, payload, 0o644)
		out, _, _, err := in.World.Feed(ctx, cwd, []string{"bash", filepath.ToSlash(script), "PreToolUse"}, file)
		if err != nil || !strings.Contains(out, `"deny"`) {
			return Result{State: StateDegraded, Evidence: "the pre-tool path let `" + command + "` through",
				Fix: "bash " + filepath.ToSlash(filepath.Join(in.SE, "scripts", "setup.sh")) + ", then restart the session"}
		}
	}
	return Result{Evidence: "events " + strings.Join(events, ", ") + "; the pre-tool path refuses a blocked command and a template-bound write"}
}

// HookEvents are the hook events the host's registration in SE's root names: Copilot's
// .github/hooks/se.json under Copilot, else the Claude Code plugin's .claude-plugin/plugin.json.
func HookEvents(se string, env func(string) string) []string {
	file := filepath.Join(se, ".claude-plugin", "plugin.json")
	if env != nil && env("SE_HOOK_HOST") == "copilot" {
		file = filepath.Join(se, ".github", "hooks", "se.json")
	}
	var data struct {
		Hooks map[string]json.RawMessage `json:"hooks"`
	}
	raw, err := os.ReadFile(file)
	if err != nil || json.Unmarshal(raw, &data) != nil {
		return nil
	}
	var events []string
	for name := range data.Hooks {
		events = append(events, name)
	}
	return sorted(events)
}

func sorted(items []string) []string {
	out := append([]string(nil), items...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// probeCore is kern's self-test: a core that does not run uses the scripts' fallback; one the
// machine switched off is the person's choice, no finding.
func probeCore(_ context.Context, in ProbeInput) Result {
	test := KernTest(in.Report.Required)
	if test.Result == "fail" {
		return Result{State: StateDegraded, Evidence: test.Detail}
	}
	return Result{Evidence: test.Detail}
}

// probeEngine is EngineLine's question: whether the session's binary loads the checkout's
// templates where it is older than the one the checkout pins.
func probeEngine(ctx context.Context, in ProbeInput) Result {
	v := in.Report.Versions
	if len(v) < 3 {
		return Result{Evidence: "no binary versions read"}
	}
	if line := EngineLine(ctx, in.World.Feed, in.Binary, v[1].Version, v[2].Version, in.Root); len(line) > 0 {
		return Result{State: StateDegraded, Evidence: strings.TrimPrefix(line[0], "Templates: "), Fix: PinnedRemedy}
	}
	return Result{Evidence: "the session's binary loads the checkout's templates"}
}

// probeGitHub asks GitHub one cheap question through gh: where gh is missing or not answered,
// the session works as the work model's Without gh says.
func probeGitHub(ctx context.Context, in ProbeInput) Result {
	if _, err := exec.LookPath("gh"); err != nil {
		return Result{State: StateDegraded, Evidence: "no gh on PATH"}
	}
	if in.World.Run == nil {
		return Result{Evidence: "gh on PATH, not asked"}
	}
	dir := in.Root
	if dir == "" {
		dir = in.SE
	}
	_, errs, code, err := in.World.Run(ctx, dir, []string{"gh", "api", "rate_limit", "--jq", ".rate.remaining"})
	if err != nil || code != 0 {
		return Result{State: StateDegraded, Evidence: "gh api answers " + last("", errs, code),
			Fix: "gh auth login, or the environment's GitHub connection"}
	}
	return Result{Evidence: "gh api answers"}
}

// probeTool finds a program on PATH.
func probeTool(name, fix string) func(context.Context, ProbeInput) Result {
	return func(context.Context, ProbeInput) Result {
		if path, err := exec.LookPath(name); err == nil {
			return Result{Evidence: name + " at " + filepath.ToSlash(path)}
		}
		if fix == "" {
			fix = "install " + name + " (docs/install.md \"Getting it running\")"
		}
		return Result{State: StateDegraded, Evidence: "no " + name + " on PATH", Fix: fix}
	}
}

// probeNetwork sends one HEAD request to the host of SE's origin, through the environment's proxy.
func probeNetwork(ctx context.Context, in ProbeInput) Result {
	origin := ""
	for _, item := range in.Report.Local.Items {
		if item.Kind == "se" {
			origin = item.URL
		}
	}
	host := originHost(origin)
	if host == "" {
		return Result{Evidence: "no origin host to reach"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, "https://"+host+"/", nil)
	if err != nil {
		return Result{Evidence: "no request to " + host}
	}
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}
	resp, err := client.Do(req)
	if err != nil {
		return Result{State: StateDegraded, Evidence: host + " not reached: " + err.Error(),
			Fix: "the environment's network access (its allowed hosts)"}
	}
	resp.Body.Close()
	return Result{Evidence: host + " answers " + resp.Status}
}

// originHost is the host of a git remote URL, https or scp-like; "" for a local path.
func originHost(origin string) string {
	if u, err := url.Parse(origin); err == nil && u.Host != "" {
		return u.Hostname()
	}
	if at := strings.Index(origin, "@"); at >= 0 {
		if colon := strings.Index(origin[at:], ":"); colon > 0 {
			return origin[at+1 : at+colon]
		}
	}
	return ""
}
