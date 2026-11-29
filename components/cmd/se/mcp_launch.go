package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"kern/v4/cli"
)

// The MCP door's launch (docs/start.md "The MCP door"): SE's launchers, scripts/se_mcp.sh and its
// PowerShell twin se_mcp.ps1, find the binary and hand over to `se mcp-launch` with the raw
// signals, the host's arguments and environment. Every decision is here: the root a plugin
// install serves, where the door logs, the hand-over to another SE checkout's own launcher, and
// the not-installed door where the binary the launcher's SE pins is not in place. decide is the
// choice, run on what launchFrom reads; runMCPLaunch carries it out.

// pluginFolderEnv names the plugin folder to the door where a plugin install found no session
// folder and the plugin folder is no checkout.
const pluginFolderEnv = "SE_MCP_PLUGIN_FOLDER"

// pluginProjectEnv off keeps a plugin install's folder as the root.
const pluginProjectEnv = "SE_MCP_PLUGIN_PROJECT"

// mcpLaunchVerb is what the launchers exec.
var mcpLaunchVerb = cli.Verb{
	Name:  "mcp-launch",
	Args:  "--se DIR [--launcher sh|ps1] [--shell FILE] [--root DIR]",
	Hosts: true,
	Doc: "SE's MCP launchers (scripts/se_mcp.sh, se_mcp.ps1): choose the root and the log, then serve se mcp, " +
		"hand over to another SE checkout's launcher, or answer that the pinned binary is not installed",
	Flags: func(fs *flag.FlagSet) {
		fs.String("se", "", "the SE folder whose launcher ran")
		fs.String("launcher", "sh", "the launcher that ran: sh (se_mcp.sh) or ps1 (se_mcp.ps1)")
		fs.String("shell", "", "the launcher's interpreter, which a hand-over runs the other checkout's launcher with")
		fs.String("root", "", "the root the host gave; default: the working directory")
	},
	Run: runMCPLaunch,
}

// launch is what a launcher hands over: the raw signals decide reads.
type launch struct {
	SE       string            // the SE folder whose launcher ran
	Root     string            // --root as the host gave it, "" for none
	Wd       string            // the working directory the host started the launcher in
	Launcher string            // sh or ps1
	Shell    string            // the launcher's interpreter
	Home     string            // the account's home
	Tmp      string            // the system's temporary folder
	Env      map[string]string // the environment
	OS       string            // runtime.GOOS
	// ParentCwd answers the working directory of the launcher's parent, the host, "" where it is
	// unknown; nil where there is no backstop (se_mcp.ps1, and every system but Linux and macOS).
	ParentCwd func() string
}

// plan is what decide chose.
type plan struct {
	Root     string   // the root the door serves
	Log      string   // the file the launch and the door log to
	Notes    []string // the lines the launch logs
	Folder   string   // SE_MCP_PLUGIN_FOLDER for the door, "" for none
	Handover []string // another SE checkout's launcher to run instead, nil for none
	Version  string   // the release the launcher's SE pins
	Missing  string   // why the pinned binary is not in place, "" where it is
	Remedy   string   // what to run where it is missing
}

// launchFrom reads the signals of this process: its flags, environment and parent.
func launchFrom(c *cli.Call) launch {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	wd, _ := os.Getwd()
	l := launch{SE: c.String("se"), Root: c.String("root"), Wd: wd, Launcher: c.String("launcher"),
		Shell: c.String("shell"), Tmp: os.TempDir(), Env: env, OS: runtime.GOOS}
	l.Home = homeOf(env, l.OS, account)
	if l.Launcher == "sh" && (l.OS == "linux" || l.OS == "darwin") {
		ppid := os.Getppid() // the launcher execs this binary, so its parent is the launcher's
		l.ParentCwd = func() string { return parentCwd(l.OS, ppid) }
	}
	return l
}

// homeOf is the account's home: $HOME where it is set, else the account's own (an unset HOME is
// taken from the account); on Windows the user profile, as PowerShell's $HOME.
func homeOf(env map[string]string, goos string, account func() string) string {
	if goos == "windows" {
		if v := env["USERPROFILE"]; v != "" {
			return v
		}
		return account()
	}
	if v, ok := env["HOME"]; ok {
		return v
	}
	return account()
}

// account is the home the account database names.
func account() string {
	if u, err := user.Current(); err == nil {
		return u.HomeDir
	}
	return ""
}

// parentCwd is the working directory of process pid: Linux's /proc, macOS's lsof.
func parentCwd(goos string, pid int) string {
	switch goos {
	case "linux":
		dir, _ := os.Readlink("/proc/" + strconv.Itoa(pid) + "/cwd")
		return dir
	case "darwin":
		out, err := exec.Command("lsof", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fn").Output()
		if err != nil {
			return ""
		}
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "n") {
				return strings.TrimSpace(line[1:])
			}
		}
	}
	return ""
}

// decide chooses the root, the log and what runs. Its one write is the log's folder.
func decide(l launch) plan {
	root := l.Wd
	if l.Root != "" {
		given := l.Root
		if !filepath.IsAbs(given) {
			given = filepath.Join(l.Wd, given)
		}
		if isDir(given) {
			root = filepath.Clean(given)
		}
	}
	var p plan
	p.Folder = l.Env[pluginFolderEnv]
	session := false
	// A plugin install: only where the plugin's root, this SE and the root are one physical folder,
	// the door serves the session's repository instead.
	pluginRoot, names := l.Env["PLUGIN_ROOT"], []string{"SE_SESSION_CWD", "COPILOT_SESSION_CWD"}
	if pluginRoot == "" && l.Env["CLAUDE_PLUGIN_ROOT"] != "" {
		pluginRoot, names = l.Env["CLAUDE_PLUGIN_ROOT"], []string{"SE_SESSION_CWD", "CLAUDE_PROJECT_DIR"}
	}
	var note string
	if pluginRoot != "" && l.Env[pluginProjectEnv] != "off" {
		plugin := l.phys(pluginRoot)
		if plugin != "" && l.same(plugin, l.phys(l.SE)) && l.same(plugin, l.phys(root)) {
			p.Folder = ""
			chosen, source, found := l.pluginProject(plugin, names)
			note = "plugin " + plugin + ": root " + chosen + " from " + source
			if found && !l.same(chosen, plugin) {
				root, session = chosen, l.sessionFolder(chosen, plugin)
				next := filepath.Join(chosen, "scripts", l.launcherFile())
				if isFile(next) && isFile(filepath.Join(chosen, "components", "release.toml")) {
					p.Handover = l.handover(next, chosen)
				}
			} else if !found && !exists(filepath.Join(plugin, ".git")) {
				p.Folder = plugin
			}
		}
	}
	p.Root = root
	p.Log = logFile(root, session, l.Home, l.Tmp)
	if note != "" {
		p.Notes = append(p.Notes, note)
	}
	if p.Handover != nil {
		p.Notes = append(p.Notes, "handing over to "+strings.Join(p.Handover, " "))
		return p
	}
	l.binary(&p)
	return p
}

// binary says whether the binary the launcher's SE pins is in place, and why not.
func (l launch) binary(p *plan) {
	pin := filepath.Join(l.SE, "components", "release.toml")
	p.Version = pinned(pin)
	suffix := ""
	if l.OS == "windows" {
		suffix = ".exe"
	}
	bins := filepath.Join(l.Home, ".se", "bin")
	override := l.Env["SE_MCP_BIN"]
	bin := override
	if bin == "" {
		bin = filepath.Join(bins, "se-"+p.Version+suffix)
	}
	if (p.Version != "" || override != "") && executable(bin, l.OS) {
		p.Notes = append(p.Notes, "starting se mcp --root "+p.Root+" --home "+l.SE)
		return
	}
	switch {
	case p.Version == "":
		p.Missing = "no release pin at " + pin
	case override != "":
		p.Missing = "SE_MCP_BIN names " + bin + ", which is no executable"
	case exists(filepath.Join(bins, "se-"+p.Version+".SHA256SUMS")):
		p.Missing = "se " + p.Version + " is not in place at " + bin + " yet; SE's start found its release and fetches it"
	default:
		p.Missing = "se " + p.Version + " is not in place at " + bin
	}
	bootstrap := filepath.ToSlash(filepath.Join(l.SE, "scripts", "bootstrap.sh"))
	if l.Launcher == "ps1" {
		p.Remedy = "run setup in the project: cd '" + p.Root + "'; bash '" + bootstrap + "' --hook, then restart the se MCP server"
	} else {
		p.Remedy = "run setup in the project: cd '" + p.Root + "' && bash '" + bootstrap + "' --hook </dev/null, then restart the se MCP server"
	}
	p.Notes = append(p.Notes, "not installed: "+p.Missing)
}

// pluginProject is the root a plugin install serves: the first of names that is an absolute
// existing folder, else the parent's working directory outside the plugin; found where one counts.
// A source outside the plugin is walked up to the nearest .git, else kept.
func (l launch) pluginProject(plugin string, names []string) (chosen, source string, found bool) {
	dir := ""
	for _, name := range names {
		if value := l.Env[name]; usable(value) {
			if dir = l.phys(value); dir != "" {
				source = name + "=" + value
				break
			}
		}
	}
	if source == "" && l.ParentCwd != nil {
		if value := l.ParentCwd(); usable(value) {
			if dir = l.phys(value); dir != "" && !l.inside(dir, plugin) {
				source = "parent cwd " + value
			}
		}
	}
	if source == "" {
		source = "no variable set (" + strings.Join(names, ", ") + ")"
		if l.ParentCwd != nil {
			source = "no variable set (" + strings.Join(names, ", ") + ") and no parent cwd outside the plugin"
		}
		return plugin, source, false
	}
	if l.inside(dir, plugin) {
		return plugin, source, true
	}
	for chosen = dir; !exists(filepath.Join(chosen, ".git")); {
		up := filepath.Dir(chosen)
		if up == chosen {
			return dir, source, true
		}
		chosen = up
	}
	return chosen, source, true
}

// sessionFolder: the plugin case's root is a session folder, no checkout, which gets no .se.
func (l launch) sessionFolder(root, plugin string) bool {
	return !l.same(root, plugin) && !exists(filepath.Join(root, ".git"))
}

func (l launch) launcherFile() string {
	if l.Launcher == "ps1" {
		return "se_mcp.ps1"
	}
	return "se_mcp.sh"
}

// handover is the command line of another SE checkout's own launcher, run with this one's shell.
func (l launch) handover(next, root string) []string {
	shell := l.Shell
	if l.Launcher == "ps1" {
		if shell == "" {
			shell = "powershell"
		}
		return []string{shell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", next, "--root", root}
	}
	if shell == "" {
		shell = "bash"
	}
	return []string{shell, next, "--root", root}
}

// phys is a folder's physical path, "" where it is none.
func (l launch) phys(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil || !isDir(real) {
		return ""
	}
	return filepath.Clean(real)
}

// same compares two paths as the system does: on Windows without case.
func (l launch) same(a, b string) bool {
	if l.OS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// inside: path is folder or lies inside it.
func (l launch) inside(path, folder string) bool {
	sep := string(filepath.Separator)
	p, f := strings.TrimRight(path, sep)+sep, strings.TrimRight(folder, sep)+sep
	if l.OS == "windows" {
		p, f = strings.ToLower(p), strings.ToLower(f)
	}
	return strings.HasPrefix(p, f)
}

var drive = regexp.MustCompile(`^[A-Za-z]:[\\/]`)

// usable: a session variable counts only as an absolute existing folder, so an empty or
// unexpanded value (`${COPILOT_SESSION_CWD}`) is no source.
func usable(value string) bool {
	return (strings.HasPrefix(value, "/") || drive.MatchString(value)) && isDir(value)
}

var versionLine = regexp.MustCompile(`^version\s*=\s*"([^"]*)"`)

// pinned is the version the release pin names, "" where it names none.
func pinned(pin string) string {
	data, err := os.ReadFile(pin)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if m := versionLine.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil {
			return m[1]
		}
	}
	return ""
}

// logFile is the log for root: <root>/.se/.runtime/mcp.log, at home for a session folder, else the
// temporary folder's se-mcp.log where that folder cannot be written.
func logFile(root string, session bool, home, tmp string) string {
	base := root
	if session {
		base = home
	}
	log := filepath.Join(base, ".se", ".runtime", "mcp.log")
	if os.MkdirAll(filepath.Dir(log), 0o755) == nil {
		if f, err := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			f.Close()
			return log
		}
	}
	return filepath.Join(tmp, "se-mcp.log")
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func isDir(path string) bool { st, err := os.Stat(path); return err == nil && st.IsDir() }

func isFile(path string) bool { st, err := os.Stat(path); return err == nil && st.Mode().IsRegular() }

// executable: a file the launcher can run; on Windows any file.
func executable(path, goos string) bool {
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		return false
	}
	return goos == "windows" || st.Mode().Perm()&0o111 != 0
}

// runMCPLaunch decides on this process's signals and carries the plan out.
func runMCPLaunch(c *cli.Call) int {
	if c.String("se") == "" {
		fmt.Fprintln(c.Stderr, "se mcp-launch: --se names the SE folder whose launcher ran")
		return 2
	}
	door := func(args []string, stdout, stderr io.Writer) int { return cli.Run(c.Name, args, stdout, stderr) }
	return carry(decide(launchFrom(c)), c.String("se"), c.String("launcher"), c.Stdin, c.Stdout, door, start, time.Now())
}

// carry carries out the plan: it logs its notes, then runs door (kern's `mcp`) with its stderr in the
// log, starts the hand-over, or answers as the not-installed door.
func carry(p plan, se, launcher string, stdin io.Reader, stdout io.Writer,
	door func(args []string, stdout, stderr io.Writer) int, start func(path string, args []string, stderr io.Writer) int,
	now time.Time) int {
	var logw io.Writer = io.Discard
	if log, err := os.OpenFile(p.Log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		defer log.Close()
		logw = log
	}
	writeNotes(logw, p.Notes, now)
	if p.Folder != "" {
		os.Setenv(pluginFolderEnv, p.Folder)
	} else {
		os.Unsetenv(pluginFolderEnv)
	}
	switch {
	case p.Handover != nil:
		return start(p.Handover[0], p.Handover[1:], logw)
	case p.Missing != "":
		return notInstalled(stdin, stdout, p, launch{Launcher: launcher}.launcherFile())
	}
	return door([]string{"mcp", "--root", p.Root, "--home", se}, stdout, logw)
}

// writeNotes logs each line, stamped.
func writeNotes(w io.Writer, notes []string, now time.Time) {
	for _, n := range notes {
		fmt.Fprintf(w, "%s se mcp-launch: %s\n", now.UTC().Format("2006-01-02T15:04:05Z"), n)
	}
}

// notInstalled answers as a door of one tool, status, whose every call says the binary is not
// installed and names the setup to run, until the host hangs up.
func notInstalled(in io.Reader, out io.Writer, p plan, launcher string) int {
	text := "not-installed: " + p.Missing + ". Remedy: " + p.Remedy + "."
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	for scanner.Scan() {
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				ProtocolVersion string `json:"protocolVersion"`
			} `json:"params"`
		}
		if json.Unmarshal(bytes.TrimSpace(scanner.Bytes()), &m) != nil || m.Method == "" {
			continue
		}
		if len(m.ID) == 0 || string(m.ID) == "null" {
			continue // a notification
		}
		answer := map[string]any{"jsonrpc": "2.0", "id": m.ID}
		switch m.Method {
		case "initialize":
			protocol := m.Params.ProtocolVersion
			if protocol == "" {
				protocol = "2025-06-18"
			}
			answer["result"] = map[string]any{"protocolVersion": protocol, "capabilities": map[string]any{"tools": map[string]any{}},
				"serverInfo": map[string]any{"name": "se", "version": p.Version}, "instructions": text}
		case "tools/list":
			answer["result"] = map[string]any{"tools": []any{map[string]any{"name": "status", "title": "status",
				"description": "Whether SE's core runs. SE's binary is not installed here: every call says what to run.",
				"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false},
				"annotations": map[string]any{"readOnlyHint": true}}}}
		case "tools/call":
			answer["result"] = map[string]any{"isError": true, "content": []any{map[string]any{"type": "text", "text": text}},
				"structuredContent": map[string]any{"error": "not-installed", "message": p.Missing, "remedy": p.Remedy}}
		case "ping":
			answer["result"] = map[string]any{}
		default:
			answer["error"] = map[string]any{"code": -32601, "message": launcher + " offers no " + m.Method + " while SE's binary is not installed"}
		}
		if err := enc.Encode(answer); err != nil {
			return 1
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		return 1
	}
	return 0
}
