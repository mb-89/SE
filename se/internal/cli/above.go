package cli

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	sio "se/internal/io"
)

// InOption names, before the command, the project that a call of se is for, in a folder above several: se --in ant next. The
// hook of the agent writes it, after the guard of that project judged the call.
const InOption = "--in"

// reach says of how many projects a command is.
type reach int

const (
	ofNone  reach = iota // of no project, or not known here: it works where it stands
	ofOne                // of one
	ofOneIf              // of one where that is known, else it works where it stands
	ofEach               // of each
)

// reachOf gives the reach of the words after se.
func reachOf(words []string) reach {
	if len(words) == 0 || slices.ContainsFunc(words, HelpWord) {
		return ofNone
	}
	named := slices.ContainsFunc(words[1:], func(w string) bool { return !strings.HasPrefix(w, "-") })
	switch words[0] {
	case "status":
		return ofEach
	case "check", "findings":
		if !named {
			return ofEach
		}
		return ofOne
	case "cfg":
		if len(words) > 1 && words[1] == "get" {
			return ofOneIf
		}
		return ofOne
	case "id", "mode":
		return ofOneIf
	case "bench", "change", "config", "doc", "fits", "form", "next", "note", "push", "raid", "release", "requirements", "retro", "snapshot", "state",
		"step", "test", "trace", "trust":
		return ofOne
	}
	return ofNone
}

// OfProject says whether the command, by its words, can be for a project.
func OfProject(words []string) bool { return reachOf(words) != ofNone }

// Placed says whether the table of reachOf knows the command, by its first word: a command that is not there works where it stands.
func Placed(command string) bool {
	return reachOf([]string{command}) != ofNone || slices.Contains([]string{"cockpit", "help", "new", "pre-push", "services", "showcase", "tool", "update", "version"}, command)
}

// takesFiles says whether the words of the command can be files of the project: only these words name a project.
func takesFiles(command string) bool {
	return slices.Contains([]string{"check", "doc", "form", "test"}, command)
}

// Act says for which projects a call of se is, in a folder above several.
type Act struct {
	Projects []string // none: it works where it stands
	Why      string   // why this one, when the call names none
	Ask      bool     // it is for one of Projects, and nobody knows which
}

// ActOf decides for which of the projects ps, in the folder dir, the call of se with the words after se is. last is the
// repository in which the session worked last, "" when that is not known; same says whether two names are of one folder.
// It is the one decision: the hook asks it before the guard, which judges the call in these projects, and writes the answer
// into the call (InOption); a call with no hook asks it itself, with no last.
func ActOf(words []string, dir string, ps []sio.Checkout, last string, same func(a, b string) bool) Act {
	in, words := Options(words)
	is := func(n string) bool { return slices.ContainsFunc(ps, func(c sio.Checkout) bool { return c.Name == n }) }
	if !slices.ContainsFunc(ps, func(c sio.Checkout) bool { return c.SE }) {
		return Act{}
	}
	all := func(status bool) (out []string) {
		for _, c := range ps {
			if c.SE || status {
				out = append(out, c.Name)
			}
		}
		return out
	}
	r := reachOf(words)
	switch {
	case in != "" && is(in):
		return Act{Projects: []string{in}}
	case in != "":
		return Act{Projects: all(true), Ask: true}
	case r == ofNone:
		return Act{}
	case r == ofEach:
		return Act{Projects: all(words[0] == "status")}
	}
	var files []string
	for _, c := range ps {
		if slices.ContainsFunc(words, func(w string) bool { _, ok := inside(words, w, dir, c.Name); return ok }) {
			files = append(files, c.Name)
		}
	}
	if len(files) > 0 {
		return Act{Projects: files, Ask: len(files) > 1 && words[0] != "check"}
	}
	if last != "" {
		for _, c := range ps {
			top := path.Join(filepath.ToSlash(dir), c.Name)
			if top == filepath.ToSlash(last) || path.Base(filepath.ToSlash(last)) == c.Name && same != nil && same(top, last) {
				return Act{Projects: []string{c.Name}, Why: "this session worked there last"}
			}
		}
	}
	if len(ps) == 1 {
		return Act{Projects: []string{ps[0].Name}, Why: "it is the only project here"}
	}
	if r == ofOneIf || words[0] == "next" && slices.ContainsFunc(ps, func(c sio.Checkout) bool { return c.Flow }) {
		return Act{} // the flow comes before the next step: se next names its checkouts and the command that goes on with it
	}
	return Act{Projects: all(true), Ask: true}
}

// Options gives the project that InOption names among the options before the command, and the words from the command on.
func Options(words []string) (in string, rest []string) {
	for len(words) > 1 && (words[0] == "--chat" || words[0] == InOption) {
		if words[0] == InOption {
			in = words[1]
		}
		words = words[2:]
	}
	return in, words
}

// Within gives the words of a call in the folder dir for its project, one folder down: a file of the project as the project
// names it, from its top. The files of other projects go.
func Within(words []string, dir, project string, ps []sio.Checkout) []string {
	var out []string
	for i, w := range words {
		if i > 0 {
			if p, ok := inside(words, w, dir, project); ok {
				w = p
			} else if slices.ContainsFunc(ps, func(c sio.Checkout) bool { _, ok := inside(words, w, dir, c.Name); return ok }) {
				continue
			}
		}
		out = append(out, w)
	}
	return out
}

// inside gives the path in the project, from its top, that the word w of the call names from the folder dir; false for a word
// that names nothing there. The value of an option with a reason is a text.
func inside(words []string, w, dir, project string) (string, bool) {
	if len(words) < 2 || !takesFiles(words[0]) || w == "" || w == words[0] || strings.HasPrefix(w, "-") || strings.ContainsAny(w, " \t\n") {
		return "", false
	}
	if i := slices.Index(words, w); i > 0 && slices.Contains([]string{"--why", "--reason"}, words[i-1]) {
		return "", false
	}
	p, top := path.Clean(filepath.ToSlash(sio.IO{Dir: dir}.Path(w))), path.Join(filepath.ToSlash(dir), project)
	if p == top {
		return ".", words[0] == "check"
	}
	return strings.CutPrefix(p, top+"/")
}
