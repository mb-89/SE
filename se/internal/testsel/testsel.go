// Package testsel is E7 Test selection (C19).
package testsel

import (
	"fmt"
	"path"
	"slices"

	"se/internal/cli"
	sio "se/internal/io"
)

// languages maps a file extension to its language.
var languages = map[string]string{
	".go": "go", ".py": "python", ".js": "javascript", ".jsx": "javascript", ".ts": "javascript", ".tsx": "javascript",
	".rs": "rust", ".java": "java", ".kt": "kotlin", ".c": "c", ".h": "c", ".cpp": "c++", ".cs": "c#", ".rb": "ruby",
	".swift": "swift", ".php": "php",
}

// selectors are the languages with a selector (C19 standard). Not built yet.
var selectors = map[string]bool{"go": true, "python": true, "javascript": true}

// Test is `se test`: it selects the tests the changed files affect. A language with no selector affects none of its
// tests (F29) and gets a warning (R4).
func Test(x sio.IO, args []string) cli.Answer {
	if len(args) > 0 {
		return cli.Stub // --all and patterns
	}
	changed, err := x.Git.Changed("HEAD")
	if err != nil {
		return cli.Refuse(err.Error(), "run se test in a Git repository with a commit")
	}
	var none []string
	for _, p := range changed {
		lang, ok := languages[path.Ext(p)]
		switch {
		case !ok:
		case selectors[lang]:
			return cli.Stub
		case !slices.Contains(none, lang):
			none = append(none, lang)
		}
	}
	files := "files"
	if len(changed) == 1 {
		files = "file"
	}
	a := cli.Result(fmt.Sprintf("0 selected (changed: %d %s)", len(changed), files))
	for _, l := range none {
		a = a.Warn("no selector for "+l+": its tests run in the release suite", "se test --all")
	}
	return a
}
