package template

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// The command layer of SE's PreToolUse hook, what scripts/version_control.py's `refusal` did: a raw
// version-control write the doors declare refused (`[[refused]]` in scripts/doors/<door>.toml, whose
// keys scripts/version_control.py's docstring owns and scripts/door_report.py checks) is refused
// before it runs, naming the command that replaces it and the declaration. It comes before the
// template gate (gate.go). A shell command is split by the shell reader (shell.go), each part's
// prefixes dropped, `sh -c`/`bash -c` read one level deep; the first refused part is the answer. A
// command it cannot split passes. It reads files only.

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

// GateServer is the server part of a GitHub tool's name, as the payload or the tool's name gives it.
const GateServer = "github"

var (
	shells    = []string{"sh", "bash", "zsh", "dash"}
	gitValued = []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--exec-path"}
	apiFields = []string{"-f", "--raw-field", "-F", "--field", "--input"}
	// GHAPIValues are gh api's options that take a value.
	GHAPIValues = []string{"-X", "--method", "-f", "--raw-field", "-F", "--field", "-H", "--header",
		"--input", "-q", "--jq", "-t", "--template", "--hostname", "--cache", "-p", "--preview"}
	reposPrefix = regexp.MustCompile(`^repos/[^/]+/[^/]+/?`)
	restHost    = regexp.MustCompile(`^https?://[^/]+/(?:api/v3/)?`)
	shortBundle = regexp.MustCompile(`^-[A-Za-z]+$`)
)

// BlockList is every `[[refused]]` entry of every declaration in folder, by file name.
func BlockList(folder string) ([]RefusedWrite, error) {
	paths, _ := filepath.Glob(filepath.Join(folder, "*.toml"))
	sort.Strings(paths)
	var found []RefusedWrite
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var declared struct {
			Door    string         `toml:"door"`
			Refused []RefusedWrite `toml:"refused"`
		}
		if err := toml.Unmarshal(data, &declared); err != nil {
			return nil, fmt.Errorf("%s: %v", filepath.Base(path), err)
		}
		door := declared.Door
		if door == "" {
			door = strings.TrimSuffix(filepath.Base(path), ".toml")
		}
		for _, entry := range declared.Refused {
			entry.Door, entry.Use = door, strip(entry.Use)
			if entry.API != "" {
				if entry.api, err = regexp.Compile(`^(?:` + entry.API + `)$`); err != nil {
					return nil, fmt.Errorf("%s: api %q is no regex: %v", filepath.Base(path), entry.API, err)
				}
			}
			found = append(found, entry)
		}
	}
	return found, nil
}

// program is a command's program by its file name, without `.exe`, case-folded.
func program(word string) string {
	name := word
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	return strings.TrimSuffix(casefold(name), ".exe")
}

// commandWords are the words matched against `shell`: the program, then (for git) its words after
// the options before its subcommand.
func commandWords(words []string) []string {
	if len(words) == 0 {
		return nil
	}
	name, rest := program(words[0]), append([]string{}, words[1:]...)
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

// partRefusal is the entry that refuses one part of a shell command and the write as typed.
func partRefusal(entries []RefusedWrite, words []string, depth int) (*RefusedWrite, string) {
	words = commandWords(Unprefixed(words))
	if len(words) == 0 {
		return nil, ""
	}
	if in(words[0], shells) && depth == 0 && len(words) > 2 {
		for i := 1; i < len(words)-1; i++ {
			if words[i] == "-c" {
				return commandRefusal(entries, words[i+1], false, 1)
			}
		}
	}
	endpoint, method, fields, isAPI := apiCall(words)
	for i := range entries {
		entry := &entries[i]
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
			return entry, strings.Join(typed, " ")
		}
		if !isAPI {
			continue
		}
		if entry.api != nil && endpoint != "graphql" && in(method, entry.Methods) && entry.api.MatchString(endpointPath(endpoint)) {
			return entry, fmt.Sprintf("gh api -X %s %s", method, endpoint)
		}
		if endpoint == "graphql" {
			for _, name := range entry.GraphQL {
				word := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
				for _, field := range fields {
					if word.MatchString(field) {
						return entry, fmt.Sprintf("gh api graphql (%s)", name)
					}
				}
			}
		}
	}
	return nil, ""
}

func commandRefusal(entries []RefusedWrite, command string, powershell bool, depth int) (*RefusedWrite, string) {
	parts, err := ShellParts(command, powershell)
	if err != nil {
		return nil, ""
	}
	for _, part := range parts {
		if entry, typed := partRefusal(entries, part.Words, depth); entry != nil {
			return entry, typed
		}
	}
	return nil, ""
}

func refusalReason(entry *RefusedWrite, typed string) string {
	return fmt.Sprintf("`%s` is a raw version-control write, refused before it runs. Use instead: %s; it applies the repository's policy. The block list: scripts/doors/%s.toml [[refused]], read by scripts/version_control.py.", typed, entry.Use, entry.Door)
}

// CommandRefusal is the command layer's answer for a tool call: the refusal's text, or "" where it
// passes.
func CommandRefusal(entries []RefusedWrite, call ToolCall) string {
	if call.Tool != "" && strings.Contains(casefold(call.Server), GateServer) {
		for i := range entries {
			if entries[i].Tool != "" && entries[i].Tool == call.Tool {
				return refusalReason(&entries[i], call.Name)
			}
		}
	}
	command, ok := call.Shell()
	if !ok {
		return ""
	}
	if entry, typed := commandRefusal(entries, command, casefold(call.Name) == "powershell", 0); entry != nil {
		return refusalReason(entry, typed)
	}
	return ""
}
