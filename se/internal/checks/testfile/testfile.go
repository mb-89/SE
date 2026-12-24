// Package testfile says what a file of the project is by its name and its first bytes: code, a test, or the work of a program. Who asks only
// that needs nothing else of the checks.
package testfile

import (
	"path"
	"regexp"
	"slices"
)

var (
	testPath = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|specs?|__tests__)/|(?:^|[/_.-])(?:test|spec)[_.-]|[_.-](?:tests?|spec)\.\w+$`)
	namedEnd = regexp.MustCompile(`Tests?\.\w+$`) // FeeTest.java
	// madeBy is the line of a file that a program wrote.
	madeBy = regexp.MustCompile(`Code generated .* DO NOT EDIT|@generated`)
)

// RetroOut is the remedy for a retro report in the repository: of the rule that finds one there, and of the commit that would add one.
const RetroOut = "take it out of the commit (git rm --cached <file>); SE keeps its retros in .se/retros/, which Git ignores"

// Code says whether p is a source file of a language (the trace and block-list rules read it).
func Code(p string) bool {
	return slices.Contains([]string{".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".rs", ".java", ".kt", ".c", ".h",
		".cpp", ".cs", ".rb", ".swift", ".php"}, path.Ext(p))
}

// Is says whether the code file p holds tests, by its name or its folder.
func Is(p string) bool { return Code(p) && (testPath.MatchString(p) || namedEnd.MatchString(p)) }

// Made says whether the file that starts so says that a program wrote it.
func Made(start []byte) bool { return madeBy.Match(start) }
