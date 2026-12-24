package port

import (
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ProjectFile is the settings file at the top of a repository (DEC-U13). Other tools keep a section in it too.
const ProjectFile = "se.yaml"

// LocalFile is the clone's own file: the editable tags (ST1.7). Git never takes it (files.Local).
const LocalFile = "se.local.yaml"

// The parts of Files that the functions of this package ask for.
type (
	Lister interface {
		List(dir string) ([]string, error)
	}
	Reader interface {
		Read(path string) ([]byte, error)
	}
	Tree interface {
		Lister
		Reader
	}
)

// Below gives the folders in the folder of f that is says yes to: one deep, in their order, with no hidden one.
func Below(f Lister, is func(dir string) bool) []string {
	names, _ := f.List(".") // a folder that cannot be listed has none to name
	return slices.DeleteFunc(slices.Clone(names), func(n string) bool { return strings.HasPrefix(n, ".") || !is(n) })
}

// Mark is what a se.yaml makes of its repository (C13).
type Mark int

const (
	Foreign  Mark = iota // no SE project: the file holds only sections of other tools
	Unmarked             // an SE project from before the key project: was the mark: SE works there and says what to add
	Marked               // an SE project: the file has the key project:
)

// MarkLine is the pattern of the line that marks an SE project, for a reader of lines: the status band asks it before the
// program has written a feed. It is a pattern of Go and of JavaScript.
const MarkLine = `^project[.:]`

// MarkOf gives the mark of the bytes of a se.yaml. A file that does not read keeps its project by its lines: a slip of
// the hand must not end the checks.
func MarkOf(data []byte) Mark {
	var top map[string]any
	if yaml.Unmarshal(data, &top) != nil {
		if !line(MarkLine, data) && line(`^runme[.:]`, data) {
			return Foreign
		}
		return Marked
	}
	mark := Foreign
	if len(top) == 0 {
		mark = Unmarked // se new once wrote an empty file
	}
	for k, v := range top {
		switch head, _, _ := strings.Cut(k, "."); {
		case head == "project":
			return Marked
		case ofSE(head, v):
			mark = Unmarked
		}
	}
	return mark
}

// ErrNoPlace says that keys do not fit at the end of a se.yaml.
const ErrNoPlace = Err("a line at the end of the file is not read as one of its keys")

// emptyMap is an empty map that is a whole file: a comment may stand around it.
var emptyMap = regexp.MustCompile(`(?m)^\{[ \t]*\}[ \t]*\r?\n?`)

// AddKeys gives old, the bytes of a se.yaml, with the lines of new top keys at the end. The rest of the file stays as it is,
// since other tools keep a section in it: only an empty map goes. ErrNoPlace: nobody would read the keys there.
func AddKeys(old []byte, lines string) ([]byte, error) {
	text := string(old)
	var was, keys, is map[string]any
	reads := yaml.Unmarshal(old, &was) == nil
	if reads && len(was) == 0 {
		text = emptyMap.ReplaceAllString(text, "")
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	out := []byte(text + lines)
	if !reads {
		return out, nil // what is broken stays for the person to see
	}
	if err := errors.Join(yaml.Unmarshal([]byte(lines), &keys), yaml.Unmarshal(out, &is)); err != nil || len(is) != len(was)+len(keys) {
		return nil, ErrNoPlace
	}
	return out, nil
}

// line says whether a line of data has the pattern.
func line(pattern string, data []byte) bool {
	return regexp.MustCompile(`(?m)` + pattern).Match(data)
}

// ofSE says whether the top key head, with the value v, was a key of SE before project: was the mark. The list does
// not grow: a project with a newer key has the mark.
func ofSE(head string, v any) bool {
	switch head {
	case "checks", "component", "finding", "guard", "ids", "learn", "plan", "private", "release", "rule", "steps",
		"template", "tests", "work":
		return true
	case "components": // SE's own entry, or a list of pins; another tool keeps its settings below its name here
		m, _ := v.(map[string]any)
		for name, e := range m {
			if name == "se" || pin(e) {
				return true
			}
		}
	}
	return false
}

// pin says whether e is an entry of the components list: a version, and no field but optional and dev.
func pin(e any) bool {
	m, _ := e.(map[string]any)
	for k := range m {
		if k != "version" && k != "optional" && k != "dev" {
			return false
		}
	}
	return m["version"] != nil
}

// IsProject says whether the files f are those of an SE project: its se.yaml says so (MarkOf). A se.yaml that cannot be read
// now, as when another program holds it, counts as one: the rules of the project stay, and the command that needs the file
// says why.
func IsProject(f Reader) bool {
	b, err := f.Read(ProjectFile)
	return err == nil && MarkOf(b) != Foreign || err != nil && !errors.Is(err, ErrNotFound)
}

// FlowTool is the tool of se-flow in a project: its setup commits the file, and the jobs on GitHub run it.
const FlowTool = ".flow/flow.html"

// HasFlow says whether the files hold the tool of se-flow: then the work of the project goes through issues.
func HasFlow(f Files) bool {
	names, err := f.List(path.Dir(FlowTool))
	return err == nil && slices.Contains(names, path.Base(FlowTool))
}
