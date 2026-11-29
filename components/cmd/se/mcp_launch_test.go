package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The MCP door's launch (mcp_launch.go), in-process: what scripts/se_mcp.sh and se_mcp.ps1 hand
// over is decided here, on folders in the test's own temporary folder. The launchers' one entry
// test each is tests/test_se_mcp.py's.

// real is a folder's physical path, as the launch names it.
func real(t *testing.T, path string) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func mkdir(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func write(t *testing.T, path, text string, mode os.FileMode) string {
	t.Helper()
	mkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

// seCopy is an SE folder of the two launchers and this SE's release pin; with checkout, a .git.
func seCopy(t *testing.T, folder string, checkout bool) string {
	t.Helper()
	pin, err := os.ReadFile(filepath.Join("..", "..", "release.toml"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(folder, "scripts", "se_mcp.sh"), "", 0o755)
	write(t, filepath.Join(folder, "scripts", "se_mcp.ps1"), "", 0o644)
	write(t, filepath.Join(folder, "components", "release.toml"), string(pin), 0o644)
	if checkout {
		mkdir(t, filepath.Join(folder, ".git"))
	}
	return folder
}

// repository is a checkout of no SE, with a subfolder.
func repository(t *testing.T, folder string) string {
	t.Helper()
	mkdir(t, filepath.Join(folder, ".git"))
	mkdir(t, filepath.Join(folder, "sub"))
	return folder
}

// fixture is a test's temporary folder with a home in it.
type fixture struct{ tmp, home string }

func newFixture(t *testing.T) fixture {
	tmp := real(t, t.TempDir())
	return fixture{tmp: tmp, home: mkdir(t, filepath.Join(tmp, "home"))}
}

// run is the launch of the SE folder se with --root root, started in wd, with env.
func (f fixture) run(se, root, wd string, env map[string]string) launch {
	if env == nil {
		env = map[string]string{}
	}
	return launch{SE: se, Root: root, Wd: wd, Launcher: "sh", Shell: "/bin/bash", Home: f.home,
		Tmp: filepath.Join(f.tmp, "tmp"), Env: env, OS: runtime.GOOS}
}

// plugin is a plugin install's launch: PLUGIN_ROOT the plugin folder unless env names it, --root .
// and the working directory the plugin folder.
func (f fixture) plugin(plugin string, env map[string]string) launch {
	if env == nil {
		env = map[string]string{}
	}
	if _, ok := env["PLUGIN_ROOT"]; !ok {
		env["PLUGIN_ROOT"] = plugin
	}
	return f.run(plugin, ".", plugin, env)
}

// decision is the plan's plugin line.
func decision(t *testing.T, p plan) string {
	t.Helper()
	for _, n := range p.Notes {
		if strings.Contains(n, ": root ") {
			return n
		}
	}
	t.Fatalf("no plugin line in %q", p.Notes)
	return ""
}

func logged(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func runtimeLog(folder string) string { return filepath.Join(folder, ".se", ".runtime", "mcp.log") }

// carried runs the plan with a door that writes beside the protocol and echoes its input.
func carried(t *testing.T, p plan, se, input string) (args []string, out string, code int) {
	t.Helper()
	t.Setenv(pluginFolderEnv, "")
	var stdout bytes.Buffer
	door := func(a []string, o, e io.Writer) int {
		args = a
		io.WriteString(e, "said beside the protocol\n")
		io.WriteString(o, input)
		return 0
	}
	started := func(path string, a []string, stderr io.Writer) int { t.Fatalf("started %s", path); return 1 }
	code = carry(p, se, "sh", strings.NewReader(input), &stdout, door, started, time.Unix(0, 0))
	return args, stdout.String(), code
}

func assertEqual[T comparable](t *testing.T, got, want T, what string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}

func TestTheNotInstalledDoorAnswersAtOnceNamingTheSetup(t *testing.T) {
	f := newFixture(t)
	project := mkdir(t, filepath.Join(f.tmp, "project"))
	p := decide(f.run(seCopy(t, filepath.Join(f.tmp, "se"), true), project, f.tmp, nil))
	if !strings.Contains(p.Missing, "is not in place at") || !strings.Contains(p.Remedy, "scripts/bootstrap.sh") {
		t.Fatalf("missing %q, remedy %q", p.Missing, p.Remedy)
	}
	session := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":"c","method":"tools/call","params":{"name":"status","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"resources/list"}`, ""}, "\n")
	t.Setenv(pluginFolderEnv, "")
	var out bytes.Buffer
	if code := carry(p, "se", "sh", strings.NewReader(session), &out, nil, nil, time.Unix(0, 0)); code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := map[string]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil || m["jsonrpc"] != "2.0" {
			t.Fatalf("not one JSON-RPC message: %s", line)
		}
		got[strings.Trim(string(must(json.Marshal(m["id"]))), `"`)] = m
	}
	if len(got) != 4 {
		t.Fatalf("answers %v, and wants 1, 2, c and 4: the notification has no answer", got)
	}
	init := got["1"]["result"].(map[string]any)
	assertEqual(t, init["serverInfo"].(map[string]any)["name"], any("se"), "server name")
	assertEqual(t, init["protocolVersion"], any("2025-06-18"), "protocol")
	tools := got["2"]["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 1 || tools[0].(map[string]any)["name"] != "status" {
		t.Fatalf("tools %v, and wants status alone", tools)
	}
	call := got["c"]["result"].(map[string]any)
	structured := call["structuredContent"].(map[string]any)
	assertEqual(t, call["isError"], any(true), "isError")
	assertEqual(t, structured["error"], any("not-installed"), "error")
	if !strings.HasPrefix(call["content"].([]any)[0].(map[string]any)["text"].(string), "not-installed: ") {
		t.Fatalf("call text %v", call["content"])
	}
	assertEqual(t, got["4"]["error"].(map[string]any)["code"], any(float64(-32601)), "unknown method")
	if !strings.Contains(logged(t, runtimeLog(project)), "not installed: se ") {
		t.Fatal("the log names no missing binary")
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestAReleaseBeingFetchedSaysSo(t *testing.T) {
	f := newFixture(t)
	se := seCopy(t, filepath.Join(f.tmp, "se"), true)
	project := mkdir(t, filepath.Join(f.tmp, "project"))
	write(t, filepath.Join(f.home, ".se", "bin", "se-"+pinned(filepath.Join(se, "components", "release.toml"))+".SHA256SUMS"),
		"0  se.tar.gz\n", 0o644)
	if p := decide(f.run(se, project, f.tmp, nil)); !strings.Contains(p.Missing, "SE's start found its release and fetches it") {
		t.Fatalf("missing %q", p.Missing)
	}
}

func TestAnOverrideNamingNoBinaryIsAnsweredNotRun(t *testing.T) {
	f := newFixture(t)
	project := mkdir(t, filepath.Join(f.tmp, "project"))
	p := decide(f.run(seCopy(t, filepath.Join(f.tmp, "se"), true), project, f.tmp,
		map[string]string{"SE_MCP_BIN": filepath.Join(f.tmp, "none")}))
	if !strings.Contains(p.Missing, "SE_MCP_BIN names") {
		t.Fatalf("missing %q", p.Missing)
	}
}

func TestWithoutAPinTheDoorSaysSo(t *testing.T) {
	f := newFixture(t)
	project := mkdir(t, filepath.Join(f.tmp, "project"))
	if p := decide(f.run(mkdir(t, filepath.Join(f.tmp, "bare")), project, f.tmp, nil)); !strings.HasPrefix(p.Missing, "no release pin at ") {
		t.Fatalf("missing %q", p.Missing)
	}
}

// binary is a file SE_MCP_BIN can name.
func binary(t *testing.T, f fixture) string {
	return write(t, filepath.Join(f.tmp, "bin", "se"), "", 0o755)
}

func TestTheDoorGetsTheProjectAndThisSEAndOnlyItsProtocolReachesStdout(t *testing.T) {
	f := newFixture(t)
	se := seCopy(t, filepath.Join(f.tmp, "se"), true)
	project := mkdir(t, filepath.Join(f.tmp, "project"))
	p := decide(f.run(se, project, f.tmp, map[string]string{"SE_MCP_BIN": binary(t, f)}))
	assertEqual(t, p.Missing, "", "missing")
	line := `{"jsonrpc":"2.0","id":2,"method":"tools/list"}` + "\n"
	args, out, code := carried(t, p, se, line)
	assertEqual(t, code, 0, "exit")
	assertEqual(t, out, line, "stdout")
	assertEqual(t, strings.Join(args, " "), "mcp --root "+project+" --home "+se, "the door's arguments")
	log := logged(t, runtimeLog(project))
	if !strings.Contains(log, "said beside the protocol") || !strings.Contains(log, "starting ") {
		t.Fatalf("log %q", log)
	}
}

func TestAProjectItCannotWriteLogsToTheTemporaryFolder(t *testing.T) {
	f := newFixture(t)
	project := mkdir(t, filepath.Join(f.tmp, "project"))
	write(t, filepath.Join(project, ".se"), "a file, so no folder goes under it", 0o644)
	l := f.run(seCopy(t, filepath.Join(f.tmp, "se"), true), project, f.tmp, nil)
	mkdir(t, l.Tmp)
	p := decide(l)
	assertEqual(t, p.Log, filepath.Join(l.Tmp, "se-mcp.log"), "the log")
	carried(t, p, l.SE, "")
	if !strings.Contains(logged(t, p.Log), "not installed") {
		t.Fatal("the temporary log names no missing binary")
	}
}

// A plugin install (docs/start.md "The MCP door"): Copilot runs the launcher in the plugin folder with
// --root ., PLUGIN_ROOT the plugin folder; the launch serves the session's repository instead.

func TestAPluginInstallServesTheCheckoutOfTheSessionFolder(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	p := decide(f.plugin(plugin, map[string]string{"COPILOT_SESSION_CWD": filepath.Join(repo, "sub")}))
	assertEqual(t, p.Root, repo, "root")
	assertEqual(t, p.Log, runtimeLog(repo), "log")
	if !strings.Contains(p.Remedy, "cd '"+repo+"'") {
		t.Fatalf("remedy %q", p.Remedy)
	}
	line := decision(t, p)
	if !strings.Contains(line, "COPILOT_SESSION_CWD="+filepath.Join(repo, "sub")) || !strings.Contains(line, "plugin "+plugin) {
		t.Fatalf("decision %q", line)
	}
}

func TestTheSESessionFolderWinsOverCopilots(t *testing.T) {
	f := newFixture(t)
	plugin := seCopy(t, filepath.Join(f.tmp, "plugin"), false)
	first, second := repository(t, filepath.Join(f.tmp, "first")), repository(t, filepath.Join(f.tmp, "second"))
	p := decide(f.plugin(plugin, map[string]string{"SE_SESSION_CWD": first, "COPILOT_SESSION_CWD": second}))
	assertEqual(t, p.Root, first, "root")
}

func TestAnEmptyOrUnexpandedSESessionFolderIsIgnored(t *testing.T) {
	for _, value := range []string{"", "${COPILOT_SESSION_CWD}"} {
		f := newFixture(t)
		plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
		p := decide(f.plugin(plugin, map[string]string{"SE_SESSION_CWD": value, "COPILOT_SESSION_CWD": filepath.Join(repo, "sub")}))
		assertEqual(t, p.Root, repo, "root for SE_SESSION_CWD "+value)
	}
}

func TestHookVariablesAreNoSource(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	p := decide(f.plugin(plugin, map[string]string{"CLAUDE_PROJECT_DIR": repo, "COPILOT_PROJECT_DIR": repo}))
	assertEqual(t, p.Root, plugin, "root")
	assertEqual(t, p.Log, runtimeLog(plugin), "log")
	if !strings.Contains(decision(t, p), "from no variable set") {
		t.Fatalf("decision %q", decision(t, p))
	}
}

func TestWithNoSourceTheDoorIsToldThePluginFolder(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	p := decide(f.plugin(plugin, map[string]string{"CLAUDE_PROJECT_DIR": repo, "COPILOT_PROJECT_DIR": repo,
		"SE_MCP_BIN": binary(t, f)}))
	assertEqual(t, p.Root, plugin, "root")
	assertEqual(t, p.Folder, plugin, "SE_MCP_PLUGIN_FOLDER")
	carried(t, p, plugin, "")
	assertEqual(t, os.Getenv(pluginFolderEnv), plugin, "the door's SE_MCP_PLUGIN_FOLDER")
}

// withParent is the launch with the parent-cwd backstop answering dir.
func withParent(l launch, dir string) launch {
	l.ParentCwd = func() string { return dir }
	return l
}

func TestWithNoVariableTheParentProcessFolderDecides(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	p := decide(withParent(f.plugin(plugin, map[string]string{"SE_MCP_BIN": binary(t, f)}), filepath.Join(repo, "sub")))
	assertEqual(t, p.Root, repo, "root")
	assertEqual(t, p.Folder, "", "SE_MCP_PLUGIN_FOLDER")
	assertEqual(t, p.Log, runtimeLog(repo), "log")
	if !strings.Contains(decision(t, p), "from parent cwd") {
		t.Fatalf("decision %q", decision(t, p))
	}
	off := decide(withParent(f.plugin(plugin, map[string]string{pluginProjectEnv: "off"}), filepath.Join(repo, "sub")))
	assertEqual(t, off.Root, plugin, "root with SE_MCP_PLUGIN_PROJECT=off")
	assertEqual(t, off.Folder, "", "SE_MCP_PLUGIN_FOLDER with SE_MCP_PLUGIN_PROJECT=off")
}

func TestThePlatformsReadTheParentsFolder(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("/proc is Linux's; macOS asks lsof, a process")
	}
	wd, _ := os.Getwd()
	assertEqual(t, parentCwd("linux", os.Getpid()), wd, "this process's folder")
	assertEqual(t, parentCwd("windows", os.Getpid()), "", "no backstop on Windows")
}

func TestAPluginFolderThatIsTheSessionCheckoutStaysTheRootWithNoSignal(t *testing.T) {
	f := newFixture(t)
	plugin := seCopy(t, filepath.Join(f.tmp, "plugin"), true)
	p := decide(f.plugin(plugin, map[string]string{"COPILOT_SESSION_CWD": plugin}))
	assertEqual(t, p.Root, plugin, "root")
	assertEqual(t, p.Folder, "", "SE_MCP_PLUGIN_FOLDER")
}

func TestAPluginCheckoutRunFromItselfStaysTheRootWithNoSignal(t *testing.T) {
	f := newFixture(t)
	plugin := seCopy(t, filepath.Join(f.tmp, "plugin"), true)
	p := decide(withParent(f.plugin(plugin, nil), plugin))
	assertEqual(t, p.Root, plugin, "root")
	assertEqual(t, p.Folder, "", "SE_MCP_PLUGIN_FOLDER")
}

func TestASessionFolderInsideAPlainPluginFolderGetsNoSignal(t *testing.T) {
	f := newFixture(t)
	plugin := seCopy(t, filepath.Join(f.tmp, "plugin"), false)
	p := decide(f.plugin(plugin, map[string]string{"COPILOT_SESSION_CWD": plugin}))
	assertEqual(t, p.Root, plugin, "root")
	assertEqual(t, p.Folder, "", "SE_MCP_PLUGIN_FOLDER")
}

func TestAnotherSECheckoutIsServedByItsOwnLauncher(t *testing.T) {
	for _, kind := range []string{"sh", "ps1"} {
		f := newFixture(t)
		plugin, other := seCopy(t, filepath.Join(f.tmp, "plugin"), false), seCopy(t, filepath.Join(f.tmp, "other"), true)
		l := f.plugin(plugin, map[string]string{"COPILOT_SESSION_CWD": mkdir(t, filepath.Join(other, "sub"))})
		l.Launcher, l.Shell = kind, "/bin/shell"
		p := decide(l)
		want := "/bin/shell " + filepath.Join(other, "scripts", "se_mcp.sh") + " --root " + other
		if kind == "ps1" {
			want = "/bin/shell -NoProfile -ExecutionPolicy Bypass -File " + filepath.Join(other, "scripts", "se_mcp.ps1") + " --root " + other
		}
		assertEqual(t, strings.Join(p.Handover, " "), want, kind+": the hand-over")
		t.Setenv(pluginFolderEnv, "")
		var ran []string
		start := func(path string, args []string, stderr io.Writer) int {
			ran = append([]string{path}, args...)
			return 3
		}
		assertEqual(t, carry(p, plugin, kind, strings.NewReader(""), io.Discard, nil, start, time.Unix(0, 0)), 3, kind+": exit")
		assertEqual(t, strings.Join(ran, " "), want, kind+": started")
		if log := logged(t, runtimeLog(other)); strings.Contains(log, "starting") || !strings.Contains(log, ": root "+other) {
			t.Fatalf("%s: the hand-over's log %q", kind, log)
		}
		// The other checkout's own launcher: the gate shut, its own door at its own root.
		own := decide(f.run(other, other, other, map[string]string{"PLUGIN_ROOT": plugin}))
		assertEqual(t, own.Root, other, kind+": the other's root")
		assertEqual(t, own.Log, runtimeLog(other), kind+": the other's log")
		if !strings.Contains(own.Remedy, "'"+other+"'") || own.Missing == "" {
			t.Fatalf("%s: the other's door %q, %q", kind, own.Missing, own.Remedy)
		}
	}
}

func TestOutsideTheGateTheDoorGetsTodaysArguments(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	other := mkdir(t, filepath.Join(f.tmp, "other"))
	session := func(more map[string]string) map[string]string {
		env := map[string]string{"COPILOT_SESSION_CWD": filepath.Join(repo, "sub")}
		for k, v := range more {
			env[k] = v
		}
		return env
	}
	noPlugin := f.run(plugin, ".", plugin, session(nil))
	otherRoot := f.plugin(plugin, session(nil))
	otherRoot.Root = other
	for _, c := range []struct {
		name string
		l    launch
		root string
	}{
		{"no PLUGIN_ROOT", noPlugin, plugin},
		{"another root", otherRoot, other},
		{"another plugin root", f.plugin(plugin, session(map[string]string{"PLUGIN_ROOT": other})), plugin},
		{"SE_MCP_PLUGIN_PROJECT=off", f.plugin(plugin, session(map[string]string{pluginProjectEnv: "off"})), plugin},
		{"no PLUGIN_ROOT and no session", f.run(plugin, ".", plugin, nil), plugin},
	} {
		p := decide(c.l)
		assertEqual(t, p.Root, c.root, c.name+": root")
		assertEqual(t, p.Folder, "", c.name+": SE_MCP_PLUGIN_FOLDER")
		assertEqual(t, len(p.Notes), 1, c.name+": no plugin line")
	}
}

func TestTheEscapeSwitchKeepsThePluginFolder(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	p := decide(f.plugin(plugin, map[string]string{"COPILOT_SESSION_CWD": filepath.Join(repo, "sub"), pluginProjectEnv: "off"}))
	assertEqual(t, p.Root, plugin, "root")
	if exists(filepath.Join(repo, ".se")) {
		t.Fatal("the session's repository got a .se")
	}
}

func TestAnUnsetHomeIsTakenFromTheAccount(t *testing.T) {
	account := func() string { return "/account/home" }
	assertEqual(t, homeOf(map[string]string{}, "linux", account), "/account/home", "unset HOME")
	assertEqual(t, homeOf(map[string]string{"HOME": "/set"}, "linux", account), "/set", "HOME")
	assertEqual(t, homeOf(map[string]string{"HOME": "/set"}, "windows", account), "/account/home", "Windows without USERPROFILE")
	f := newFixture(t)
	project := mkdir(t, filepath.Join(f.tmp, "project"))
	l := f.run(seCopy(t, filepath.Join(f.tmp, "se"), true), project, f.tmp, nil)
	l.Home = homeOf(map[string]string{}, "linux", func() string { return f.home })
	assertEqual(t, decide(l).Root, project, "root")
}

// declaredEnv is the env of the se server a generated MCP config of this checkout declares, each
// value expanded by host, or left as written where host is nil.
func declaredEnv(t *testing.T, config string, host map[string]string) map[string]string {
	t.Helper()
	var file struct {
		MCPServers map[string]struct {
			Env map[string]string `json:"env"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(must(os.ReadFile(filepath.Join("..", "..", "..", config))), &file); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{}
	for name, value := range file.MCPServers["se"].Env {
		for k, v := range host {
			value = strings.ReplaceAll(value, "${"+k+"}", v)
		}
		env[name] = value
	}
	return env
}

// The launch as the generated Copilot plugin config runs it (tests/test_se_mcp.py holds its args): its
// env, cwd the plugin folder, --root .; a host that leaves ${COPILOT_SESSION_CWD} unexpanded still sets
// the variable itself.
func TestThePluginConfigServesTheSessionCheckout(t *testing.T) {
	for _, expanded := range []bool{true, false} {
		f := newFixture(t)
		plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
		host := map[string]string{"PLUGIN_ROOT": plugin, "COPILOT_SESSION_CWD": filepath.Join(repo, "sub")}
		var env map[string]string
		if expanded {
			env = declaredEnv(t, filepath.Join(".github", "plugin", "plugin.json"), host)
		} else {
			env = declaredEnv(t, filepath.Join(".github", "plugin", "plugin.json"), nil)
		}
		for k, v := range host {
			env[k] = v
		}
		p := decide(f.plugin(plugin, env))
		assertEqual(t, p.Root, repo, "root")
		assertEqual(t, p.Folder, "", "SE_MCP_PLUGIN_FOLDER")
	}
}

// .github/mcp.json runs the launcher of the checkout itself, no PLUGIN_ROOT: the gate stays shut, so
// its SE_SESSION_CWD changes nothing.
func TestTheCheckoutsOwnConfigKeepsItsRootWhateverTheSessionFolder(t *testing.T) {
	f := newFixture(t)
	checkout, repo := seCopy(t, filepath.Join(f.tmp, "checkout"), true), repository(t, filepath.Join(f.tmp, "repo"))
	env := declaredEnv(t, filepath.Join(".github", "mcp.json"), map[string]string{"COPILOT_SESSION_CWD": repo})
	if env["SE_SESSION_CWD"] != repo {
		t.Fatalf("the checkout's config declares %v", env)
	}
	env["COPILOT_SESSION_CWD"] = repo
	p := decide(f.run(checkout, ".", checkout, env))
	assertEqual(t, p.Root, checkout, "root")
	assertEqual(t, p.Folder, "", "SE_MCP_PLUGIN_FOLDER")
}

// A session folder that is no checkout (docs/start.md "The MCP door"): the plugin case keeps it as the
// root, and the launch logs at home, so that folder gets no .se.

func sessionFolder(t *testing.T, f fixture) string {
	t.Helper()
	folder := mkdir(t, filepath.Join(f.tmp, "session"))
	for dir := folder; ; dir = filepath.Dir(dir) {
		if exists(filepath.Join(dir, ".git")) {
			t.Skip("the temporary folder lies in a checkout")
		}
		if filepath.Dir(dir) == dir {
			return folder
		}
	}
}

func TestASessionFolderThatIsNoCheckoutGetsNoSEAndTheLogIsAtHome(t *testing.T) {
	f := newFixture(t)
	plugin, session := seCopy(t, filepath.Join(f.tmp, "plugin"), false), sessionFolder(t, f)
	p := decide(f.plugin(plugin, map[string]string{"SE_SESSION_CWD": session}))
	assertEqual(t, p.Root, session, "root")
	assertEqual(t, p.Log, runtimeLog(f.home), "log")
	carried(t, p, plugin, "")
	if exists(filepath.Join(session, ".se")) {
		t.Fatal("the session folder got a .se")
	}
	log := logged(t, p.Log)
	if !strings.Contains(log, "from SE_SESSION_CWD="+session) || !strings.Contains(log, "not installed: ") {
		t.Fatalf("home log %q", log)
	}
}

func TestASessionFolderThatIsARepositorysRootLogsThere(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	p := decide(f.plugin(plugin, map[string]string{"SE_SESSION_CWD": repo}))
	assertEqual(t, p.Root, repo, "root")
	carried(t, p, plugin, "")
	if !strings.Contains(logged(t, runtimeLog(repo)), ": root ") {
		t.Fatal("the repository's log has no plugin line")
	}
	if exists(filepath.Join(f.home, ".se", ".runtime")) {
		t.Fatal("the home got a log")
	}
}

func TestTheDoorGetsTheSessionFolderAndItsStderrLandsInTheHomeLog(t *testing.T) {
	f := newFixture(t)
	plugin, session := seCopy(t, filepath.Join(f.tmp, "plugin"), false), sessionFolder(t, f)
	p := decide(f.plugin(plugin, map[string]string{"SE_SESSION_CWD": session, "SE_MCP_BIN": binary(t, f)}))
	args, _, _ := carried(t, p, plugin, "")
	assertEqual(t, strings.Join(args, " "), "mcp --root "+session+" --home "+plugin, "the door's arguments")
	if !strings.Contains(logged(t, runtimeLog(f.home)), "said beside the protocol") {
		t.Fatal("the door's stderr is not in the home log")
	}
	if exists(filepath.Join(session, ".se")) {
		t.Fatal("the session folder got a .se")
	}
}

func TestAParentFolderThatIsNoCheckoutGetsNoSE(t *testing.T) {
	f := newFixture(t)
	plugin, session := seCopy(t, filepath.Join(f.tmp, "plugin"), false), sessionFolder(t, f)
	p := decide(withParent(f.plugin(plugin, nil), session))
	assertEqual(t, p.Root, session, "root")
	assertEqual(t, p.Folder, "", "SE_MCP_PLUGIN_FOLDER")
	carried(t, p, plugin, "")
	if exists(filepath.Join(session, ".se")) {
		t.Fatal("the session folder got a .se")
	}
	if !strings.Contains(logged(t, runtimeLog(f.home)), "from parent cwd") {
		t.Fatal("the home log names no parent cwd")
	}
}

// Claude Code's plugin install (docs/start.md "The MCP door"): .claude-plugin/plugin.json runs the
// launcher from ${CLAUDE_PLUGIN_ROOT} with --root .; Claude Code sets CLAUDE_PLUGIN_ROOT and
// CLAUDE_PROJECT_DIR in the server's environment and starts it in the project
// (scripts/host-limits.toml).

func TestAClaudePluginRunFromItsFolderServesTheProjectDir(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	p := decide(f.plugin(plugin, map[string]string{"PLUGIN_ROOT": "", "CLAUDE_PLUGIN_ROOT": plugin,
		"CLAUDE_PROJECT_DIR": filepath.Join(repo, "sub"), "COPILOT_SESSION_CWD": f.tmp}))
	assertEqual(t, p.Root, repo, "root")
	assertEqual(t, p.Log, runtimeLog(repo), "log")
	if !strings.Contains(decision(t, p), "from CLAUDE_PROJECT_DIR="+filepath.Join(repo, "sub")) {
		t.Fatalf("decision %q", decision(t, p))
	}
}

func TestUnderClaudeCodeTheSESessionFolderStillWinsAndCopilotsIsNoSource(t *testing.T) {
	f := newFixture(t)
	plugin := seCopy(t, filepath.Join(f.tmp, "plugin"), false)
	first, second := repository(t, filepath.Join(f.tmp, "first")), repository(t, filepath.Join(f.tmp, "second"))
	p := decide(f.plugin(plugin, map[string]string{"PLUGIN_ROOT": "", "CLAUDE_PLUGIN_ROOT": plugin,
		"SE_SESSION_CWD": first, "CLAUDE_PROJECT_DIR": second}))
	assertEqual(t, p.Root, first, "root")
	plain := seCopy(t, filepath.Join(f.tmp, "plain"), false)
	alone := decide(f.plugin(plain, map[string]string{"PLUGIN_ROOT": "", "CLAUDE_PLUGIN_ROOT": plain, "COPILOT_SESSION_CWD": second}))
	assertEqual(t, alone.Root, plain, "root with Copilot's folder alone")
}

// The server a build with [plugin] claude_mcp on declares (tests/test_se_mcp.py holds it), started as
// Claude Code 2.1.330 starts it: cwd the project, CLAUDE_PLUGIN_ROOT and CLAUDE_PROJECT_DIR set; and
// a host that starts it in the plugin.
func TestTheClaudeManifestsDoorAsClaudeCodeStartsItServesTheProject(t *testing.T) {
	f := newFixture(t)
	plugin, repo := seCopy(t, filepath.Join(f.tmp, "plugin"), false), repository(t, filepath.Join(f.tmp, "repo"))
	for _, wd := range []string{repo, plugin} {
		p := decide(f.run(plugin, ".", wd, map[string]string{"CLAUDE_PLUGIN_ROOT": plugin, "CLAUDE_PROJECT_DIR": repo,
			"SE_MCP_BIN": binary(t, f)}))
		assertEqual(t, p.Root, repo, "root started in "+wd)
		assertEqual(t, p.Folder, "", "SE_MCP_PLUGIN_FOLDER started in "+wd)
		args, _, _ := carried(t, p, plugin, "")
		assertEqual(t, strings.Join(args, " "), "mcp --root "+repo+" --home "+plugin, "the door's arguments started in "+wd)
	}
}
