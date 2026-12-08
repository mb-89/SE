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

// Test is `se test`: it selects the tests the changed files affect, and warns for each language with no selector (R4).
func Test(x sio.IO, args []string) cli.Answer {
	if len(args) > 0 {
		return cli.Stub // --all and patterns
	}
	changed, err := x.Git.Changed("HEAD")
	if err != nil {
		return cli.Refuse(err.Error(), "run se test in a Git repository with a commit")
	}
	if _, err := For(changed); err != nil {
		return cli.Stub
	}
	files := "files"
	if len(changed) == 1 {
		files = "file"
	}
	return Warn(cli.Result(fmt.Sprintf("0 selected (changed: %d %s)", len(changed), files)), changed)
}

// For gives the tests the changed files affect (C19 tests_for). A language with no selector affects none of its
// tests (F29). Built so far: the languages with no selector; a change in a language with one is not built yet.
func For(changed []string) ([]string, error) {
	for _, p := range changed {
		if selectors[languages[path.Ext(p)]] {
			return nil, sio.ErrNotImplemented
		}
	}
	return nil, nil
}

// Warn adds a warning for each language of the changed files that has no selector: its tests run in the release
// suite (R4).
func Warn(a cli.Answer, changed []string) cli.Answer {
	var none []string
	for _, p := range changed {
		lang, ok := languages[path.Ext(p)]
		if ok && !selectors[lang] && !slices.Contains(none, lang) {
			none = append(none, lang)
			a = a.Warn("no selector for "+lang+": its tests run in the release suite", "se test --all")
		}
	}
	return a
}
