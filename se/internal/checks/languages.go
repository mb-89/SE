package checks

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks/finds"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
)

// This file is the rule of the languages of a project. Each language brings a compiler or a runtime to each machine that builds the
// project, so a new one is a decision, and no side effect of a change.

// languagesKey is the setting that names them; "" asks for no check.
const languagesKey = "checks.languages"

// languagesOf gives the languages of which the file at p needs one, by its ending or as the build file of a tool; none for any other.
func languagesOf(p string) []string {
	switch path.Base(p) {
	case "CMakeLists.txt":
		return []string{"c", "c++"}
	case "build.zig":
		return []string{"zig"}
	case "Cargo.toml":
		return []string{"rust"}
	case "pom.xml", "build.gradle", "build.gradle.kts":
		return []string{"java", "kotlin"}
	}
	if path.Ext(p) == ".h" {
		return []string{"c", "c++"}
	}
	if l := map[string]string{".go": "go", ".py": "python", ".js": "javascript", ".jsx": "javascript", ".mjs": "javascript", ".cjs": "javascript",
		".ts": "typescript", ".tsx": "typescript", ".rs": "rust", ".java": "java", ".kt": "kotlin", ".c": "c", ".cc": "c++", ".cpp": "c++",
		".hpp": "c++", ".zig": "zig", ".cs": "csharp", ".rb": "ruby", ".swift": "swift", ".php": "php"}[path.Ext(p)]; l != "" {
		return []string{l}
	}
	return nil
}

// languages gives the languages that the project names, read once for a run; a value of a chat does not count.
func (t *checkRun) languages() []string {
	if t.project.languages == nil {
		v, _ := state.Read(t.X, state.Schema{languagesKey: ""}, "").Get(languagesKey)
		text, _ := v.Value.(string)
		t.project.languages = append([]string{}, strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return r == ',' || r == ' ' })...)
	}
	return t.project.languages
}

// needsC is the import by which a Go file needs a C compiler.
var needsC = regexp.MustCompile(`(?m)^(?:import\s+|\s+)"C"\s*(?://.*|/\*.*)?$`)

// newLanguage gives the finding of a file whose language the project does not name.
func newLanguage(_ sio.IO, t *checkRun, p string, b []byte) []finds.Finding {
	named := t.languages()
	if len(named) == 0 || items.Planted(p) {
		return nil
	}
	is := func(l, why string) []finds.Finding {
		return []finds.Finding{{Line: 1, Cause: why + ", and the languages of this project are " + strings.Join(named, ", "),
			Remedy: "write it in one of these; or let the person decide, record the decision and add " + l + " to the setting " + languagesKey}}
	}
	ls := languagesOf(p)
	has := func(l string) bool { return slices.Contains(named, l) }
	switch {
	case !slices.ContainsFunc(ls, has):
		l := strings.Join(ls, " or ")
		return is(l, p+" needs "+l)
	case ls[0] == "go" && !has("c") && needsC.Match(b):
		return is("c", p+` imports "C", which needs a C compiler`)
	}
	return nil
}
