// Package terms holds what both sides of the local door agree on (AB1.5): hook.json with the port and the token, the headers of a hook, how
// long each side waits, and the names of files between an editor and SE. It opens no port and posts nothing, so who writes a hook or
// reads an answer imports this package and not the door.
package terms

import (
	"cmp"
	"encoding/hex"
	"encoding/json"
	"hash/fnv"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// The port range of the door (H2): under the ephemeral ranges of Linux (32768) and Windows (49152).
const (
	First = 27183
	Last  = 27214
)

// MaxBody is the largest body the door reads (H6). The hook of an edit holds the file before and after it.
const MaxBody = 64 << 20

// Remedy is what the person does when the port is taken or none is free.
const Remedy = "run RUNME setup install --new-port; it takes another free port and writes the hooks again"

// Config is hook.json: the door's port and token (H3).
type Config struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
	Was   int    `json:"-"` // the port before this one, which another program held; 0: none
}

// Bytes gives hook.json.
func (c Config) Bytes() []byte {
	b, _ := json.MarshalIndent(c, "", "  ")
	return append(b, '\n')
}

// Decode reads hook.json; a broken file, no port or no token is the error errid.HubPortConfig.
func Decode(b []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(b, &c); err != nil || c.Port <= 0 || c.Port > 65535 || c.Token == "" {
		cause := "hook.json names no port and token"
		if err != nil {
			cause = "hook.json is broken: " + err.Error()
		}
		return Config{}, msg.Refuse(errid.HubPortConfig, cause, `hook.json is {"port": <1..65535>, "token": "<hex>"}`,
			"run RUNME setup install --new-port; it writes hook.json again")
	}
	return c, nil
}

// ConfigPath gives the path of hook.json: in SE_HUB_DIR when it is set, else in SE's folder of the user config
// folder of the system goos (Go's os.UserConfigDir, with the home folder home).
func ConfigPath(env map[string]string, goos, home string) string {
	if d := env[sio.HubDirEnv]; d != "" {
		return d + "/hook.json"
	}
	var dir string
	switch goos {
	case "windows":
		dir = env["APPDATA"]
		if dir == "" {
			dir = home + "/AppData/Roaming"
		}
	case "darwin", "ios":
		dir = home + "/Library/Application Support"
	default:
		dir = env["XDG_CONFIG_HOME"]
		if dir == "" {
			dir = home + "/.config"
		}
	}
	return dir + "/se/hook.json"
}

// HooksPath gives the path of the file in which Claude Code reads the hooks of SE, with the home folder home.
func HooksPath(env map[string]string, home string) string {
	return cmp.Or(strings.TrimSuffix(env["CLAUDE_CONFIG_DIR"], "/"), home+"/.claude") + "/skills/se/hooks/hooks.json"
}

// StartAt gives the first port to try for the user: the range's start plus a hash of the name, mod the range.
func StartAt(user string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(user))
	return First + int(h.Sum32()%uint32(Last-First+1))
}

// Choose gives the first port of the range, from the port from on and round the range, that is not taken; none: the error
// errid.HubPortNone.
func Choose(from int, taken func(port int) bool) (int, error) {
	n := Last - First + 1
	s := max(from-First, 0)
	for i := range n {
		if p := First + (s+i)%n; !taken(p) {
			return p, nil
		}
	}
	return 0, msg.Refuse(errid.HubPortNone, "every port of "+strconv.Itoa(First)+" to "+strconv.Itoa(Last)+" answers",
		"a free loopback port for SE's local door", "stop a program that holds these ports, then "+Remedy)
}

// NewToken gives a token of 32 random bytes from r, as hex (H5).
func NewToken(r io.Reader) (string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Addr is the loopback address of the port: the door listens on no other.
func Addr(port int) string { return "127.0.0.1:" + strconv.Itoa(port) }

// Wait is how long the harness waits for the answer to a hook event. A call or a prompt of the agent waits for SE no
// longer than 2 s (H10). The hooks of a session's end share 1.5 s. An event that is rare, or whose answer the agent
// needs, has the time that git and the checks need on a slow machine. For an edit and a compaction it is shorter, as the
// harness waits all of it for a hub that hangs: their work goes on after it, and the next start waits for that. A typed
// command is rare too, and the person waits for its answer: /se:new makes a repository, with nine starts of git.
func Wait(event string) time.Duration {
	switch event {
	case "SessionStart":
		return 30 * time.Second
	case "PostToolUse":
		return 12 * time.Second
	case "PreCompact", "UserPromptExpansion":
		return 10 * time.Second
	case "SessionEnd":
		return time.Second
	}
	return HookWait
}

// StartWait is how long a SessionStart waits for the hub that it started. Nearly each hub stands by then. On a busy
// machine one takes longer (hub.startWait), but the person waits for this hook: it says NoAnswer, and the hub comes.
const StartWait = 4 * time.Second

// HookWait is how long each other hook waits for a hub that starts.
const HookWait = 2 * time.Second

// The headers of a hook that carry the harness's variables (H5 and H10): the role and package of a session that SE
// started, the entry point and the version of Claude Code, and, for a session start, the PATH of the session and the
// file that sets it for the agent's shell. Claude Code's HTTP hooks fill the first two; the forwarder fills all.
const (
	RoleHeader       = "X-SE-Role"
	PackageHeader    = "X-SE-Package"
	EntrypointHeader = "X-SE-Entrypoint"
	AgentHeader      = "X-SE-Agent"
	PathHeader       = "X-SE-Path"
	EnvFileHeader    = "X-SE-Env-File"
)

// Headers maps each header to the variable it carries.
func Headers() map[string]string {
	return map[string]string{RoleHeader: "SE_ROLE", PackageHeader: "SE_PACKAGE", EntrypointHeader: "CLAUDE_CODE_ENTRYPOINT",
		AgentHeader: "AI_AGENT", PathHeader: "PATH", EnvFileHeader: "CLAUDE_ENV_FILE"}
}

// NoAnswer is the notice of a SessionStart that no daemon answers in time (PS3.7): every call passes (DEC-U84) until one
// does. A slow hub can still come, so the notice speaks of now.
const NoAnswer = "SE does not answer yet: until it does, the sentinel checks no tool call; " +
	"remedy: run se status, which starts SE; if it is refused, RUNME setup repair"

// Unescape gives the value that a header of a hook carries. The harness writes a value as it is.
func Unescape(s string) string {
	if v, err := url.PathUnescape(s); err == nil {
		return v
	}
	return s
}

// Event gives the name of the hook event in; "" when it is none.
func Event(in []byte) string {
	var m struct {
		Hook string `json:"hook_event_name"`
	}
	_ = json.Unmarshal(in, &m)
	return m.Hook
}

// Nobody is in each answer that the hub gives in place of the program that runs the door. The transcript of a session keeps it.
const Nobody = "its parts start, or do not come back"
