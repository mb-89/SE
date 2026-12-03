package template

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/pelletier/go-toml/v2"
)

// The command layer of SE's PreToolUse hook (the package doc, "The gate"), the shell door's
// enforcement of every door's forbid list. The session hook runs it first for every tool call
// (components/hook), before anything else it does; the template gate (gate.go) runs it too.
//
//   - A write or run a door declares refused (`[[refused]]` in scripts/doors/<door>.toml, whose
//     keys scripts/version_control.py's docstring owns and scripts/door_report.py checks) is
//     refused before it runs, naming the command that replaces it and the declaration.
//   - Inline code a shell call hands Python (`python -c`, a heredoc, a here-string or an `echo`
//     piped to it) that uses a call, a name or an import an `error` door owns (rule book des-018)
//     is refused, naming that door.
//
// A shell command is split by the shell reader (shell.go), each part's prefixes dropped and its
// launchers (`uv run`, `uvx`, `python -m`) read through to the program they start; a shell the
// shell door declares (`commands` of scripts/doors/shell.toml) started with a command (`-c`,
// `-Command`, `-EncodedCommand`, `/c`) is read as a shell call of its own, maxDepth deep; the first
// refused part is the answer. A command it cannot split passes. It reads files only.

// RefusedWrite is one raw write a door refuses, and the command that replaces it.
type RefusedWrite struct {
	Door    string
	Use     string   `toml:"use"`
	Shell   []string `toml:"shell"`
	Options []string `toml:"options"`
	API     string   `toml:"api"`
	Methods []string `toml:"methods"`
	GraphQL []string `toml:"graphql"`
	Tool    string   `toml:"tool"`
	api     *regexp.Regexp
}

// Forbidden is one entry of an `error` door's forbid list inline code may not use: a call, a name
// or an import (Kind), and the door's own files, the door to use instead.
type Forbidden struct {
	Door, Kind, Word string
	Files            []string
}

// Doors is what the command layer reads of the doors' declarations: every `[[refused]]` entry, the
// forbid lists of the `error` doors, and the shells the shell door declares.
type Doors struct {
	Refused   []RefusedWrite
	Forbidden []Forbidden
	Shells    []string
}

// GateServer is the server part of a GitHub tool's name, as the payload or the tool's name gives it.
const GateServer = "github"

// maxDepth is how many shells deep a shell call's command is read.
const maxDepth = 3

var (
	gitValued = []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--exec-path"}
	apiFields = []string{"-f", "--raw-field", "-F", "--field", "--input"}
	// GHAPIValues are gh api's options that take a value.
	GHAPIValues = []string{"-X", "--method", "-f", "--raw-field", "-F", "--field", "-H", "--header",
		"--input", "-q", "--jq", "-t", "--template", "--hostname", "--cache", "-p", "--preview"}
	reposPrefix = regexp.MustCompile(`^repos/[^/]+/[^/]+/?`)
	restHost    = regexp.MustCompile(`^https?://[^/]+/(?:api/v3/)?`)
	shortBundle = regexp.MustCompile(`^-[A-Za-z]+$`)
	pythonName  = regexp.MustCompile(`^(python[0-9.]*w?|py)$`)
	// uvValued are uv's options that take a value, before `uv run`'s command or uvx's tool.
	uvValued = []string{"--with", "--with-editable", "--with-requirements", "--python", "-p", "--project",
		"--directory", "--package", "--extra", "--group", "--only-group", "--no-group", "--env-file", "--index",
		"--default-index", "--index-url", "-i", "--extra-index-url", "--find-links", "-f", "--cache-dir",
		"--config-file", "--color", "--upgrade-package", "-P", "--reinstall-package", "--refresh-package",
		"--index-strategy", "--keyring-provider", "--resolution", "--prerelease", "--exclude-newer",
		"--link-mode", "--python-platform", "--allow-insecure-host", "--from"}
	pythonValued = []string{"-X", "-W", "-Q"}
	identifier   = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*(?:[ \t]*\.[ \t]*[A-Za-z_][A-Za-z0-9_]*)*`)
	fromImport   = regexp.MustCompile(`^from\s+([A-Za-z_][\w.]*)\s+import\s+\(?([^)]*)\)?$`)
	plainImport  = regexp.MustCompile(`^import\s+(.+)$`)
)

// ReadDoors is what the command layer reads of every declaration in folder, by file name.
func ReadDoors(folder string) (Doors, error) {
	paths, _ := filepath.Glob(filepath.Join(folder, "*.toml"))
	sort.Strings(paths)
	var found Doors
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return Doors{}, err
		}
		var declared struct {
			Door     string         `toml:"door"`
			Level    string         `toml:"level"`
			Files    []string       `toml:"files"`
			Commands []string       `toml:"commands"`
			Calls    []string       `toml:"calls"`
			Names    []string       `toml:"names"`
			Imports  []string       `toml:"imports"`
			Refused  []RefusedWrite `toml:"refused"`
		}
		if err := toml.Unmarshal(data, &declared); err != nil {
			return Doors{}, fmt.Errorf("%s: %v", filepath.Base(path), err)
		}
		door := declared.Door
		if door == "" {
			door = strings.TrimSuffix(filepath.Base(path), ".toml")
		}
		for _, entry := range declared.Refused {
			entry.Door, entry.Use = door, strip(entry.Use)
			if entry.API != "" {
				if entry.api, err = regexp.Compile(`^(?:` + entry.API + `)$`); err != nil {
					return Doors{}, fmt.Errorf("%s: api %q is no regex: %v", filepath.Base(path), entry.API, err)
				}
			}
			found.Refused = append(found.Refused, entry)
		}
		if door == "shell" {
			for _, command := range declared.Commands {
				found.Shells = append(found.Shells, program(command))
			}
		}
		if declared.Level != "error" {
			continue
		}
		for _, list := range []struct {
			kind  string
			words []string
		}{{"call", declared.Calls}, {"name", declared.Names}, {"import", declared.Imports}} {
			for _, word := range list.words {
				found.Forbidden = append(found.Forbidden, Forbidden{Door: door, Kind: list.kind, Word: word, Files: declared.Files})
			}
		}
	}
	return found, nil
}

// BlockList is every `[[refused]]` entry of every declaration in folder, by file name.
func BlockList(folder string) ([]RefusedWrite, error) {
	doors, err := ReadDoors(folder)
	return doors.Refused, err
}

// program is a command's program by its file name, without `.exe`, case-folded.
func program(word string) string {
	name := word
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	return strings.TrimSuffix(casefold(name), ".exe")
}

// launched is the program a launcher starts and its words: `uv run [options] <command>` (`-m`
// naming a module), `uvx [options] <tool>` and `python [options] -m <module>` are read through to
// the command, tool or module; any other program is itself.
func launched(name string, rest []string) (string, []string) {
	for {
		switch {
		case name == "uv" && len(rest) > 0 && rest[0] == "run", name == "uvx":
			if name == "uv" {
				rest = rest[1:]
			}
			for len(rest) > 0 && strings.HasPrefix(rest[0], "-") {
				option := rest[0]
				rest = rest[1:]
				if option == "--" {
					break
				}
				if (option == "-m" || option == "--module") && len(rest) > 0 {
					return program(rest[0]), rest[1:]
				}
				if in(option, uvValued) && len(rest) > 0 {
					rest = rest[1:]
				}
			}
			if len(rest) == 0 {
				return name, rest
			}
			name, rest = program(rest[0]), rest[1:]
		case pythonName.MatchString(name):
			i := 0
			for i < len(rest) && strings.HasPrefix(rest[i], "-") && rest[i] != "-m" && rest[i] != "-c" && rest[i] != "-" {
				if in(rest[i], pythonValued) {
					i++
				}
				i++
			}
			if i+1 < len(rest) && rest[i] == "-m" {
				name, rest = program(rest[i+1]), rest[i+2:]
				continue
			}
			return name, rest
		default:
			return name, rest
		}
	}
}

// commandWords are the words matched against `shell`: the program its launchers start, then (for
// git) its words after the options before its subcommand.
func commandWords(words []string) []string {
	if len(words) == 0 {
		return nil
	}
	name, rest := launched(program(words[0]), append([]string{}, words[1:]...))
	if name == "git" {
		for len(rest) > 0 && strings.HasPrefix(rest[0], "-") && rest[0] != "-" {
			option := rest[0]
			rest = rest[1:]
			if in(option, gitValued) && len(rest) > 0 {
				rest = rest[1:]
			}
		}
	}
	return append([]string{name}, rest...)
}

func hasOption(words, options []string) bool {
	for _, word := range words {
		for _, option := range options {
			if word == option || strings.HasPrefix(word, option+"=") {
				return true
			}
			if len(option) == 2 && option[0] == '-' && option[1] != '-' && shortBundle.MatchString(word) && strings.ContainsRune(word[1:], rune(option[1])) {
				return true
			}
		}
	}
	return false
}

func shellMatch(entry RefusedWrite, words []string) bool {
	if len(words) < len(entry.Shell) {
		return false
	}
	for i, want := range entry.Shell {
		if want != "*" && want != words[i] {
			return false
		}
	}
	return len(entry.Options) == 0 || hasOption(words[len(entry.Shell):], entry.Options)
}

// apiCall is a `gh api` call's endpoint, method and field values; ok false for any other command.
func apiCall(words []string) (endpoint, method string, fields []string, ok bool) {
	if len(words) < 2 || words[0] != "gh" || words[1] != "api" {
		return "", "", nil, false
	}
	body := false
	for index := 2; index < len(words); {
		word := words[index]
		index++
		name, value, joined := word, "", false
		if strings.HasPrefix(word, "--") {
			name, value, joined = strings.Cut(word, "=")
		}
		if strings.HasPrefix(word, "-X") && len(word) > 2 {
			method = word[2:]
			continue
		}
		if in(name, GHAPIValues) || in(word, GHAPIValues) {
			if !joined {
				value = ""
				if index < len(words) {
					value = words[index]
				}
				index++
			}
			option := word
			if joined {
				option = name
			}
			if option == "-X" || option == "--method" {
				method = value
			}
			if in(option, apiFields) {
				body = true
				fields = append(fields, value)
			}
			continue
		}
		if strings.HasPrefix(word, "-") {
			continue
		}
		if endpoint == "" {
			endpoint = word
		}
	}
	if method == "" {
		method = "GET"
		if body {
			method = "POST"
		}
	}
	return endpoint, strings.ToUpper(method), fields, true
}

func endpointPath(endpoint string) string {
	path := strings.TrimLeft(strings.SplitN(restHost.ReplaceAllString(endpoint, ""), "?", 2)[0], "/")
	if loc := reposPrefix.FindStringIndex(path); loc != nil {
		return path[loc[1]:]
	}
	return path
}

// nestedCommand is the command a shell the shell door declares is started with, and whether it is
// PowerShell's or cmd's (read without backslash escapes); ok false where words start no such shell
// with a command.
func nestedCommand(words, shells []string) (command string, powershell, ok bool) {
	if len(words) == 0 || !in(words[0], shells) {
		return "", false, false
	}
	ps, cmd := words[0] == "pwsh" || words[0] == "powershell", words[0] == "cmd"
	for i := 1; i < len(words); i++ {
		word := casefold(words[i])
		switch {
		case cmd && (word == "/c" || word == "/k" || word == "/r"):
			return strings.Join(words[i+1:], " "), true, true
		case ps && len(word) > 1 && strings.HasPrefix("-encodedcommand", word) && i+1 < len(words):
			decoded, ok := encodedCommand(words[i+1])
			return decoded, true, ok
		case ps && len(word) > 1 && strings.HasPrefix("-command", word):
			return strings.Join(words[i+1:], " "), true, true
		case !ps && !cmd && shortBundle.MatchString(word) && strings.ContainsRune(word[1:], 'c') && i+1 < len(words):
			return words[i+1], false, true
		}
	}
	return "", false, false
}

// encodedCommand is PowerShell's -EncodedCommand value: base64 of UTF-16LE.
func encodedCommand(value string) (string, bool) {
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(data)%2 != 0 {
		return "", false
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(data[2*i:])
	}
	return string(utf16.Decode(units)), true
}

// inlineCode is the Python code a part hands its interpreter: `-c`'s, else, where it reads its
// program from stdin, a heredoc's or the here-string or `echo` piped to it (previous, the part
// before).
func inlineCode(words []string, stdin Stdin, previous []string) (string, bool) {
	if len(words) == 0 || !pythonName.MatchString(words[0]) {
		return "", false
	}
	for i := 1; i < len(words); i++ {
		word := words[i]
		if word == "-c" && i+1 < len(words) {
			return words[i+1], true
		}
		if word == "-" {
			break
		}
		if !strings.HasPrefix(word, "-") {
			return "", false // a script's path
		}
		if in(word, pythonValued) {
			i++
		}
	}
	switch stdin.Kind {
	case "text":
		return stdin.Value, true
	case "pipe":
		if len(previous) == 1 && len(previous[0]) > 1 && strings.HasPrefix(previous[0], "@") && strings.HasSuffix(previous[0], "@") {
			return previous[0][1 : len(previous[0])-1], true
		}
		if len(previous) == 2 && in(casefold(previous[0]), []string{"echo", "write-output", "printf"}) {
			return previous[1], true
		}
	}
	return "", false
}

// pythonUses are the dotted names code uses, each with whether it is called, its imports resolved:
// `import a.b as c` makes `c.x` read `a.b.x`, `from a import b as c` makes `c` read `a.b`; and the
// modules it imports.
func pythonUses(code string) (names []string, called []bool, modules []string) {
	aliases := map[string]string{}
	for _, line := range strings.FieldsFunc(code, func(r rune) bool { return r == '\n' || r == ';' }) {
		line = strings.TrimSpace(line)
		if m := fromImport.FindStringSubmatch(line); m != nil {
			modules = append(modules, m[1])
			for _, item := range strings.Split(m[2], ",") {
				fields := strings.Fields(item)
				if len(fields) == 0 {
					continue
				}
				alias := fields[len(fields)-1]
				aliases[alias] = m[1] + "." + fields[0]
				modules = append(modules, m[1]+"."+fields[0])
			}
		} else if m := plainImport.FindStringSubmatch(line); m != nil {
			for _, item := range strings.Split(m[1], ",") {
				fields := strings.Fields(item)
				if len(fields) == 0 {
					continue
				}
				modules = append(modules, fields[0])
				if len(fields) == 3 && fields[1] == "as" {
					aliases[fields[2]] = fields[0]
				}
			}
		}
	}
	for _, loc := range identifier.FindAllStringIndex(code, -1) {
		name := strings.NewReplacer(" ", "", "\t", "").Replace(code[loc[0]:loc[1]])
		head, tail, _ := strings.Cut(name, ".")
		if full, ok := aliases[head]; ok {
			name = full
			if tail != "" {
				name += "." + tail
			}
		}
		names = append(names, name)
		called = append(called, strings.HasPrefix(strings.TrimLeft(code[loc[1]:], " \t"), "("))
	}
	return names, called, modules
}

// dotted says whether the dotted value is the forbid list's word, as the door check reads one: a
// dotted word is the value or its end, a plain word the value's last part.
func dotted(value, word string) bool {
	if strings.Contains(word, ".") {
		return value == word || strings.HasSuffix(value, "."+word)
	}
	return value[strings.LastIndex(value, ".")+1:] == word
}

// forbiddenUse is the first forbid list entry code uses, and the use as written.
func forbiddenUse(list []Forbidden, code string) (*Forbidden, string) {
	names, called, modules := pythonUses(code)
	for i := range list {
		entry := &list[i]
		switch entry.Kind {
		case "import":
			for _, module := range modules {
				if module == entry.Word || strings.HasPrefix(module, entry.Word+".") {
					return entry, "import " + module
				}
			}
		default:
			for j, name := range names {
				if (entry.Kind == "name" || called[j]) && dotted(name, entry.Word) {
					return entry, name
				}
			}
		}
	}
	return nil, ""
}

// partRefusal is the refusal of one part of a shell command, "" where it passes.
func partRefusal(doors Doors, part ShellPart, previous []string, depth int) string {
	words := commandWords(Unprefixed(part.Words))
	if len(words) == 0 {
		return ""
	}
	if command, powershell, ok := nestedCommand(words, doors.Shells); ok && depth < maxDepth {
		if said := commandRefusal(doors, command, powershell, depth+1); said != "" {
			return said
		}
	}
	if code, ok := inlineCode(words, part.Stdin, previous); ok {
		if entry, use := forbiddenUse(doors.Forbidden, code); entry != nil {
			return forbiddenReason(entry, words[0], use)
		}
	}
	endpoint, method, fields, isAPI := apiCall(words)
	for i := range doors.Refused {
		entry := &doors.Refused[i]
		if len(entry.Shell) > 0 && shellMatch(*entry, words) {
			typed := append([]string{}, words[:len(entry.Shell)]...)
			if len(entry.Options) > 0 {
				for _, word := range words[len(entry.Shell):] {
					if hasOption([]string{word}, entry.Options) {
						typed = append(typed, word)
						break
					}
				}
			}
			return refusalReason(entry, strings.Join(typed, " "))
		}
		if !isAPI {
			continue
		}
		if entry.api != nil && endpoint != "graphql" && in(method, entry.Methods) && entry.api.MatchString(endpointPath(endpoint)) {
			return refusalReason(entry, fmt.Sprintf("gh api -X %s %s", method, endpoint))
		}
		if endpoint == "graphql" {
			for _, name := range entry.GraphQL {
				word := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
				for _, field := range fields {
					if word.MatchString(field) {
						return refusalReason(entry, fmt.Sprintf("gh api graphql (%s)", name))
					}
				}
			}
		}
	}
	return ""
}

func commandRefusal(doors Doors, command string, powershell bool, depth int) string {
	if command == "" {
		return ""
	}
	parts, err := ShellParts(command, powershell)
	if err != nil {
		return ""
	}
	var previous []string
	for _, part := range parts {
		if said := partRefusal(doors, part, previous, depth); said != "" {
			return said
		}
		previous = part.Words
	}
	return ""
}

func refusalReason(entry *RefusedWrite, typed string) string {
	return fmt.Sprintf("`%s` is refused before it runs: the %s door owns it. Use instead: %s; it applies the repository's policy. The block list: scripts/doors/%s.toml [[refused]], whose format scripts/version_control.py owns.", typed, entry.Door, entry.Use, entry.Door)
}

func forbiddenReason(entry *Forbidden, typed, use string) string {
	through := "its own files"
	if len(entry.Files) > 0 {
		through = strings.Join(entry.Files, ", ")
	}
	return fmt.Sprintf("`%s` is refused before it runs: its inline code uses %s %s, which only the %s door may use (scripts/doors/%s.toml, rule book des-018). Use instead: the %s door (%s), or type the command in the shell itself, where the doors' block list judges it.", typed, entry.Kind, use, entry.Door, entry.Door, entry.Door, through)
}

// CommandRefusal is the command layer's answer for a tool call: the refusal's text, or "" where it
// passes.
func CommandRefusal(doors Doors, call ToolCall) string {
	if call.Tool != "" && strings.Contains(casefold(call.Server), GateServer) {
		for i := range doors.Refused {
			if doors.Refused[i].Tool != "" && doors.Refused[i].Tool == call.Tool {
				return refusalReason(&doors.Refused[i], call.Name)
			}
		}
	}
	command, ok := call.Shell()
	if !ok {
		return ""
	}
	return commandRefusal(doors, command, casefold(call.Name) == "powershell", 0)
}

// CommandLayer is the command layer's answer for a PreToolUse payload, by the declarations of the
// SE checkout se: the hook's deny, or "" where the call passes. Where the declarations cannot be
// read, a shell call and a GitHub tool's call are refused (it cannot decide them); a file tool's
// call passes, so the declaration can be fixed.
func CommandLayer(se string, payload []byte) string {
	var data map[string]any
	if se == "" || json.Unmarshal(payload, &data) != nil {
		return ""
	}
	call := ReadToolCall(data)
	doors, err := ReadDoors(filepath.Join(se, "scripts", "doors"))
	if err != nil {
		_, shell := call.Shell()
		if shell || call.Tool != "" && strings.Contains(casefold(call.Server), GateServer) {
			return deny(fmt.Sprintf("The doors' declarations cannot be read (scripts/doors/%v), so the command layer cannot decide this call and refuses it. Fix the declaration with a file tool (`se doors` names what is wrong), then run the call again.", err))
		}
		return ""
	}
	if said := CommandRefusal(doors, call); said != "" {
		return deny(said)
	}
	return ""
}
