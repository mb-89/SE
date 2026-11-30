package hook

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// The template gate's triggers (docs/templating.md "Templates"): which PreToolUse calls go to
// the template gate (components/template, gate.go), whose comments own what it judges. Every test here reads the
// payload in this process, so every other call costs what it did.

//go:embed triggers.toml
var triggersText []byte

// Triggers is triggers.toml, the lists the gate's triggers read.
type Triggers struct {
	GateTools       []string `toml:"gate_tools"`
	FileTools       []string `toml:"file_tools"`
	GitHubFileTools []string `toml:"github_file_tools"`
	SessionTools    []string `toml:"session_tools"`
	GitWrites       []string `toml:"git_writes"`
	VCTools         []string `toml:"vc_tools"`
	ShellKeys       []string `toml:"shell_keys"`
}

// Lists is the triggers the binary carries.
var Lists = mustTriggers()

func mustTriggers() Triggers {
	var t Triggers
	if err := toml.Unmarshal(triggersText, &t); err != nil {
		panic("hook: triggers.toml: " + err.Error())
	}
	return t
}

// GHWord is `gh` as a word followed by a space in a shell call's string: at its start, or after a
// space, `;`, `&`, `|`, `(`, `/`, a line break or a tab (the template gate's ghWord).
var GHWord = regexp.MustCompile(`(^|[ ;&|(/\n\t])gh `)

// GitWord is `git` as GHWord finds `gh`, `git.exe` too.
var GitWord = regexp.MustCompile(`(^|[ ;&|(/\n\t])git(\.exe)? `)

// Call is what the gate's triggers read of a PreToolUse payload.
type Call struct {
	// Tool is the payload's tool_name.
	Tool string
	// Server is the payload's mcp_server.name, where it names one.
	Server string
	// Shell is each string of a shell key (Triggers.ShellKeys) in the tool's input: tool_input's,
	// or the JSON object Copilot's toolArgs holds as a string.
	Shell []string
	// FilePath is tool_input's file_path; HasPath says it is a string.
	FilePath string
	HasPath  bool
}

// ReadCall reads the call of a payload, decoded from its JSON; a payload that is no object reads as
// no call.
func ReadCall(t Triggers, data map[string]any) Call {
	c := Call{}
	c.Tool, _ = data["tool_name"].(string)
	if server, ok := data["mcp_server"].(map[string]any); ok {
		c.Server, _ = server["name"].(string)
	}
	inputs := []map[string]any{}
	if input, ok := data["tool_input"].(map[string]any); ok {
		inputs = append(inputs, input)
		c.FilePath, c.HasPath = input["file_path"].(string)
	}
	if args, ok := data["toolArgs"].(string); ok {
		var input map[string]any
		if json.Unmarshal([]byte(args), &input) == nil {
			inputs = append(inputs, input)
		}
	}
	for _, input := range inputs {
		for _, key := range t.ShellKeys {
			if s, ok := input[key].(string); ok {
				c.Shell = append(c.Shell, s)
			}
		}
	}
	return c
}

// Claims is what SE's start left in <project>/.se/.runtime/templates-files: Claimed where its first
// line is `claimed`, then each glob the templates own (`se templates list --owned`).
type Claims struct {
	Claimed bool
	Globs   []string
}

// ReadClaims reads the text of templates-files.
func ReadClaims(text string) Claims {
	var c Claims
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if i == 0 {
			if line != "claimed" {
				return Claims{}
			}
			c.Claimed = true
		} else if line != "" {
			c.Globs = append(c.Globs, line)
		}
	}
	return c
}

// Gated says whether the call goes to the gate: the command layer's writes whatever the switch
// says (a `gh` shell call, a `git` write, a GitHub tool of VCTools), and with the template layer on
// (gateOff false) a guarded GitHub write, a file tool's write of a claimed path in project, and the
// host's create_session.
func (t Triggers) Gated(c Call, gateOff bool, project string, claims Claims) bool {
	if t.Shelled(c) || t.Committed(c) || t.Guarded(c, t.VCTools) {
		return true
	}
	return !gateOff && (t.Guarded(c, t.GateTools) || t.Filed(c, project, claims) || t.Spawned(c))
}

// Guarded says whether the call is one of tools on a GitHub server: the tool its name's last part
// after `__` (Claude Code, a plugin's server too), else after `/` (VS Code) or `-` (Copilot CLI),
// and its server part, or the payload's mcp_server.name, holding github in any case.
func (t Triggers) Guarded(c Call, tools []string) bool {
	var tool, server string
	switch name := c.Tool; {
	case strings.HasPrefix(name, "mcp__") && strings.Contains(name[len("mcp__"):], "__"):
		rest := name[len("mcp__"):]
		i := strings.LastIndex(rest, "__")
		server, tool = rest[:i], rest[i+2:]
	case strings.Contains(name, "/"):
		i := strings.LastIndex(name, "/")
		server, tool = name[:i], name[i+1:]
	case strings.Contains(name, "-"):
		i := strings.LastIndex(name, "-")
		server, tool = name[:i], name[i+1:]
	default:
		return false
	}
	if c.Server != "" {
		server = c.Server
	}
	return strings.Contains(strings.ToLower(server), "github") && slices.Contains(tools, tool)
}

// Filed says whether the call is a file tool's write the gate judges: only where a template
// claims a path; Claude Code's file tools by their whole name, whose file_path lies in project and,
// relative to it, matches an owned glob as a bash pattern, or must be resolved first (`..`, `.`,
// `//`), which the gate alone judges; and the GitHub file tools as Guarded reads them.
func (t Triggers) Filed(c Call, project string, claims Claims) bool {
	if !claims.Claimed {
		return false
	}
	if !slices.Contains(t.FileTools, c.Tool) {
		return t.Guarded(c, t.GitHubFileTools)
	}
	if !c.HasPath {
		return false
	}
	path := c.FilePath
	if !strings.HasPrefix(path, project+"/") && !strings.HasPrefix(path, project+`\`) {
		return false
	}
	path = strings.ReplaceAll(path[len(project)+1:], `\`, "/")
	if strings.Contains("/"+path+"/", "/../") || strings.Contains("/"+path+"/", "/./") || strings.Contains(path, "//") {
		return true
	}
	for _, glob := range claims.Globs {
		if BashMatch(glob, path) {
			return true
		}
	}
	return false
}

// Spawned says whether the call is the host's create_session, of any server.
func (t Triggers) Spawned(c Call) bool {
	for _, tool := range t.SessionTools {
		if strings.HasSuffix(c.Tool, "__"+tool) || strings.HasSuffix(c.Tool, "/"+tool) {
			return true
		}
	}
	return false
}

// Shelled says whether a shell string of the call names `gh` as a word.
func (t Triggers) Shelled(c Call) bool {
	return slices.ContainsFunc(c.Shell, GHWord.MatchString)
}

// Committed says whether a shell string of the call names `git` as a word and holds a word of
// GitWrites.
func (t Triggers) Committed(c Call) bool {
	return slices.ContainsFunc(c.Shell, func(s string) bool {
		return GitWord.MatchString(s) && slices.ContainsFunc(t.GitWrites, func(w string) bool { return strings.Contains(s, w) })
	})
}

// BashMatch says whether s matches pattern as bash's `[[ s == pattern ]]` does: `*` any run of
// characters, a `/` too, `?` one, `[...]` one of a class (`[!...]` or `[^...]` none of it), and a
// backslash the next character as it is.
func BashMatch(pattern, s string) bool {
	var re strings.Builder
	re.WriteString(`^(?s:`)
	for i := 0; i < len(pattern); i++ {
		switch ch := pattern[i]; ch {
		case '*':
			re.WriteString(`.*`)
		case '?':
			re.WriteString(`.`)
		case '\\':
			if i+1 < len(pattern) {
				i++
				re.WriteString(regexp.QuoteMeta(pattern[i : i+1]))
			} else {
				re.WriteString(`\\`)
			}
		case '[':
			end := strings.IndexByte(pattern[i+1:], ']')
			if end < 0 {
				re.WriteString(`\[`)
				continue
			}
			class := pattern[i+1 : i+1+end]
			if end == 0 { // `[]...]`: a `]` first is one of the class
				if next := strings.IndexByte(pattern[i+2:], ']'); next >= 0 {
					class = pattern[i+1 : i+2+next]
					end = next + 1
				}
			}
			negate := strings.HasPrefix(class, "!") || strings.HasPrefix(class, "^")
			if negate {
				class = class[1:]
			}
			re.WriteString("[")
			if negate {
				re.WriteString("^")
			}
			re.WriteString(strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`).Replace(class))
			re.WriteString("]")
			i += end + 1
		default:
			re.WriteString(regexp.QuoteMeta(string(ch)))
		}
	}
	re.WriteString(`)$`)
	matched, err := regexp.MatchString(re.String(), s)
	return err == nil && matched
}
