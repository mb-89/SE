package checks

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// The doors check, `se doors` and hygiene's check `doors`: every reach outside a declared door,
// refused, with no baseline and no shrink-only allowance (rule book des-004, one door per outside
// thing).
//
// Each door declares in a data file (`scripts/doors/<door>.toml`) what it guards: `door` (its
// name), `level`, `files` (its own files), `contract_tests`, `ground` (the scanned folders it
// checks, default all of them), and the reach patterns `commands`, `imports`, `calls`, `names` and
// `literals`, and `refused`, the raw writes the door refuses an agent's shell or tool call
// (`[[refused]]`, whose keys scripts/version_control.py owns and checks). Every key but `door` and
// `level` may be left out.
//
// The level is the rule's day-one path (no grandfathering): a new door starts at `warn` while the
// reaches it finds move behind it, and is set to `error` once they are gone.
//
//   - `error`: each reach outside the door is printed and refused.
//   - `warn`: the door's reaches are counted on one warning line (each one printed under
//     `--list`), and pass; a `warn` door that finds no reach is refused, naming the step left,
//     `level = "error"`, so no door stays a warning once its reaches are gone.
//
// `se doors [--root DIR] [--doors DIR] [--list] [--json]` reads the declarations (default: the
// root's `scripts/doors`) and scans the `.py` and `.go` files under scripts, tests and components
// of the root, skipping .venv, testdata and __pycache__ (Ground). A door's own `files` and its
// `contract_tests` are not scanned for that door. A source file that cannot be read or parsed is
// refused, as nothing in it can be checked. Exit code 0 passed, 1 refused, 2 a declaration cannot
// be read, naming it. `--json` prints each door with its level, contract tests and reaches, as the
// overhaul's facts read them (DoorRows).
//
// What a reach is (Reaches):
//
//   - Python, read by its syntax tree (Python's own parser, scripts/python_syntax.py, whose facts
//     this reads): a command is a list or tuple literal whose first element is the word, unless it
//     is an argument of a call named `reading`, or a `run`, `Popen`, `check_output`, `check_call`
//     or `call` whose first argument is a string that starts with the word and a space; an import
//     is `import x` or `from x import`, at the name or below it; a call is a call of the name, bare
//     or as an attribute, and a dotted name (`subprocess.run`) matches a call whose dotted callee
//     is it or ends with it; a name is a dotted reference (`os.environ`) used anywhere, called or
//     not, matched the same way; a literal is a string constant that contains the text.
//   - Go, read by line: `exec.Command` or `exec.CommandContext` of the word, a quoted import path
//     at or below the name, and a quoted string that contains the literal. Calls and names are
//     matched in Python only.

// Scanned are the folders of a checkout the doors and the git-door check read.
var Scanned = []string{"scripts", "tests", "components"}

// skipped are the folders under them no check reads.
var skipped = map[string]bool{".venv": true, "testdata": true, "__pycache__": true}

const (
	levelError = "error"
	levelWarn  = "warn"
)

var doorLists = []string{"files", "contract_tests", "ground", "commands", "imports", "calls", "names", "literals"}

// Declaration is one door's declaration.
type Declaration struct {
	Door, Level                               string
	Files, ContractTests, Ground              []string
	Commands, Imports, Calls, Names, Literals []string
}

// DeclarationError is a declaration that cannot be read; its message names the file and the key.
type DeclarationError struct{ Message string }

func (e *DeclarationError) Error() string { return e.Message }

func declarationError(format string, args ...any) error {
	return &DeclarationError{fmt.Sprintf(format, args...)}
}

// ParseDeclaration is the declaration data holds, as read from the file name; it refuses an
// unknown key (a `baseline` among them: there is none), a level that is not `warn` or `error`, and
// a list that is not a list of non-empty strings.
func ParseDeclaration(name string, data map[string]any) (Declaration, error) {
	known := map[string]bool{"door": true, "level": true, "refused": true}
	for _, key := range doorLists {
		known[key] = true
	}
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !known[key] {
			hint := ""
			if key == "baseline" {
				hint = `: a door keeps no baseline; set level = "warn" while its reaches move`
			}
			return Declaration{}, declarationError("%s: unknown key '%s'%s", name, key, hint)
		}
	}
	door, _ := data["door"].(string)
	if strings.TrimSpace(door) == "" {
		return Declaration{}, declarationError("%s: key 'door' must name the door", name)
	}
	level, _ := data["level"].(string)
	if level != levelError && level != levelWarn {
		return Declaration{}, declarationError("%s: key 'level' must be one of error, warn", name)
	}
	lists := map[string][]string{}
	for _, key := range doorLists {
		value, ok := data[key]
		if !ok {
			continue
		}
		items, ok := value.([]any)
		if !ok {
			return Declaration{}, declarationError("%s: key '%s' must be a list of non-empty strings", name, key)
		}
		for _, item := range items {
			text, ok := item.(string)
			if !ok || text == "" {
				return Declaration{}, declarationError("%s: key '%s' must be a list of non-empty strings", name, key)
			}
			lists[key] = append(lists[key], text)
		}
	}
	var unknown []string
	for _, folder := range lists["ground"] {
		if !contains(Scanned, folder) {
			unknown = append(unknown, folder)
		}
	}
	if len(unknown) > 0 {
		return Declaration{}, declarationError("%s: key 'ground' names %s, not one of %s", name,
			strings.Join(unknown, ", "), strings.Join(Scanned, ", "))
	}
	if value, ok := data["refused"]; ok {
		if _, ok := value.([]any); !ok {
			return Declaration{}, declarationError("%s: key 'refused' must be a list of tables", name)
		}
	}
	ground := lists["ground"]
	if len(ground) == 0 {
		ground = Scanned
	}
	return Declaration{Door: door, Level: level, Files: lists["files"], ContractTests: lists["contract_tests"],
		Ground: ground, Commands: lists["commands"], Imports: lists["imports"], Calls: lists["calls"],
		Names: lists["names"], Literals: lists["literals"]}, nil
}

// LoadDeclaration is the declaration in the TOML file path.
func LoadDeclaration(path string) (Declaration, error) {
	name := filepath.ToSlash(path)
	text, err := os.ReadFile(path)
	if err != nil {
		return Declaration{}, declarationError("%s: not read (%v)", name, err)
	}
	var data map[string]any
	if err := toml.Unmarshal(text, &data); err != nil {
		return Declaration{}, declarationError("%s: not read (%v)", name, err)
	}
	return ParseDeclaration(name, data)
}

// LoadDeclarations is every declaration in folder, by file name.
func LoadDeclarations(folder string) ([]Declaration, error) {
	paths, _ := filepath.Glob(filepath.Join(folder, "*.toml"))
	sort.Strings(paths)
	if len(paths) == 0 {
		return nil, declarationError("%s: no door declaration (*.toml)", filepath.ToSlash(folder))
	}
	var doors []Declaration
	for _, path := range paths {
		door, err := LoadDeclaration(path)
		if err != nil {
			return nil, err
		}
		doors = append(doors, door)
	}
	return doors, nil
}

// Reach is one reach outside a door.
type Reach struct {
	Path string
	Line int
	Kind string
	Word string
}

func (r Reach) String() string { return fmt.Sprintf("%s:%d: %s %s", r.Path, r.Line, r.Kind, r.Word) }

func sortReaches(found []Reach) {
	sort.Slice(found, func(i, j int) bool {
		a, b := found[i], found[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Word < b.Word
	})
}

// matches is whether the dotted value is the pattern word: a dotted word is the value or its end,
// a plain word the value's last part.
func matches(value, word string) bool {
	if strings.Contains(word, ".") {
		return value == word || strings.HasSuffix(value, "."+word)
	}
	parts := strings.Split(value, ".")
	return parts[len(parts)-1] == word
}

func atOrBelow(module, name string) bool {
	return module == name || strings.HasPrefix(module, name+".")
}

// PythonReaches are the reaches for door among the facts of the Python file path.
func PythonReaches(path string, facts []Fact, door Declaration) []Reach {
	var found []Reach
	add := func(line int, kind string, words []string, hit func(string) bool) {
		for _, word := range words {
			if hit(word) {
				found = append(found, Reach{path, line, kind, word})
			}
		}
	}
	for _, f := range facts {
		switch f.Kind {
		case "head":
			add(f.Line, "command", door.Commands, func(w string) bool { return f.Value == w })
		case "run":
			add(f.Line, "command", door.Commands, func(w string) bool { return strings.HasPrefix(f.Value, w+" ") })
		case "call":
			add(f.Line, "call", door.Calls, func(w string) bool { return matches(f.Value, w) })
			add(f.Line, "name", door.Names, func(w string) bool { return strings.Contains(w, ".") && matches(f.Value, w) })
		case "name":
			add(f.Line, "name", door.Names, func(w string) bool { return matches(f.Value, w) })
		case "import":
			add(f.Line, "import", door.Imports, func(w string) bool { return atOrBelow(f.Value, w) })
		case "string":
			add(f.Line, "literal", door.Literals, func(w string) bool { return strings.Contains(f.Value, w) })
		}
	}
	sortReaches(found)
	return found
}

var goString = regexp.MustCompile("\"(?:[^\"\\\\]|\\\\.)*\"|`[^`]*`")

// GoReaches are the reaches of the Go file path holding text for door, read by line.
func GoReaches(path, text string, door Declaration) []Reach {
	type pattern struct {
		word string
		re   *regexp.Regexp
	}
	var commands, imports []pattern
	for _, word := range door.Commands {
		commands = append(commands, pattern{word, regexp.MustCompile(`exec\.Command(?:Context)?\((?:\w+, )?"` + regexp.QuoteMeta(word) + `"`)})
	}
	for _, word := range door.Imports {
		imports = append(imports, pattern{word, regexp.MustCompile(`"` + regexp.QuoteMeta(word) + `(?:/[^"]*)?"`)})
	}
	var found []Reach
	for i, line := range splitLines(text) {
		number := i + 1
		for _, p := range commands {
			if p.re.MatchString(line) {
				found = append(found, Reach{path, number, "command", p.word})
			}
		}
		for _, p := range imports {
			if p.re.MatchString(line) {
				found = append(found, Reach{path, number, "import", p.word})
			}
		}
		strs := goString.FindAllString(line, -1)
		for _, word := range door.Literals {
			for _, s := range strs {
				if strings.Contains(s, word) {
					found = append(found, Reach{path, number, "literal", word})
					break
				}
			}
		}
	}
	return found
}

// DoorResult is one door's reaches outside it.
type DoorResult struct {
	Door    Declaration
	Reaches []Reach
}

// Refused is what this door refuses: each reach at `error`, its own clean state at `warn`.
func (r DoorResult) Refused() []string {
	if r.Door.Level == levelError {
		var lines []string
		for _, reach := range r.Reaches {
			lines = append(lines, fmt.Sprintf("%s outside the %s door", reach, r.Door.Door))
		}
		return lines
	}
	if len(r.Reaches) == 0 {
		return []string{fmt.Sprintf(`%s: no reach left outside the door at level warn: set level = "error" in scripts/doors/%s.toml`, r.Door.Door, r.Door.Door)}
	}
	return nil
}

// Warnings are the door's warning lines at `warn`: its count and, listed, each reach.
func (r DoorResult) Warnings(listed bool) []string {
	if r.Door.Level != levelWarn || len(r.Reaches) == 0 {
		return nil
	}
	lines := []string{fmt.Sprintf("warning: %s: %d reach(es) in %d file(s) outside the door, level warn while they move behind it (se doors --list names each)",
		r.Door.Door, len(r.Reaches), len(r.files()))}
	if listed {
		for _, reach := range r.Reaches {
			lines = append(lines, "warning: "+reach.String())
		}
	}
	return lines
}

func (r DoorResult) files() map[string]bool {
	files := map[string]bool{}
	for _, reach := range r.Reaches {
		files[reach.Path] = true
	}
	return files
}

// Source is the scanned files of a checkout: each text, the Python files' facts, and each file
// not read or parsed, with why.
type Source struct {
	Paths  []string // in Ground's order
	Texts  map[string]string
	Facts  map[string][]Fact
	Unread map[string]string
}

// Scan is each door's reaches outside it in source.
func Scan(source Source, doors []Declaration) []DoorResult {
	paths := sortedKeys(source.Texts)
	var results []DoorResult
	for _, door := range doors {
		var found []Reach
		for _, path := range paths {
			first, _, _ := strings.Cut(path, "/")
			if contains(door.Files, path) || contains(door.ContractTests, path) || !contains(door.Ground, first) {
				continue
			}
			if _, unread := source.Unread[path]; unread {
				continue
			}
			if strings.HasSuffix(path, ".py") {
				found = append(found, PythonReaches(path, source.Facts[path], door)...)
			} else {
				found = append(found, GoReaches(path, source.Texts[path], door)...)
			}
		}
		sortReaches(found)
		results = append(results, DoorResult{door, found})
	}
	return results
}

// CheckDoors is the check's lines and its refusals: each file not read or parsed, then each
// door's; its warnings are lines, not refusals.
func CheckDoors(source Source, doors []Declaration, listed bool) (lines, refused []string) {
	for _, path := range sortedKeys(source.Unread) {
		line := fmt.Sprintf("%s: not read (%s), so no door can check it", path, source.Unread[path])
		lines, refused = append(lines, line), append(refused, line)
	}
	for _, result := range Scan(source, doors) {
		lines = append(lines, result.Refused()...)
		refused = append(refused, result.Refused()...)
		lines = append(lines, result.Warnings(listed)...)
	}
	return lines, refused
}

// DoorRows are the doors the declarations in folder name, each with its reaches outside it in
// checkout, as `se doors --json` lists them and the overhaul's facts read them.
func DoorRows(ctx context.Context, run Run, se, checkout, folder string) ([]DoorRow, error) {
	declarations, err := LoadDeclarations(folder)
	if err != nil {
		return nil, err
	}
	source, err := ReadSource(ctx, run, se, checkout)
	if err != nil {
		return nil, err
	}
	return Rows(Scan(source, declarations)), nil
}

// DoorRow is one door as `se doors --json` lists it.
type DoorRow struct {
	Door          string   `json:"door"`
	Level         string   `json:"level"`
	ContractTests []string `json:"contract_tests"`
	Reaches       int      `json:"reaches"`
	Files         int      `json:"files"`
}

// Rows are each door with its level, contract tests and how many reaches in how many files.
func Rows(results []DoorResult) []DoorRow {
	rows := []DoorRow{}
	for _, result := range results {
		tests := result.Door.ContractTests
		if tests == nil {
			tests = []string{}
		}
		rows = append(rows, DoorRow{result.Door.Door, result.Door.Level, tests, len(result.Reaches), len(result.files())})
	}
	return rows
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// splitLines is Python's str.splitlines for the line ends source files hold.
func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
