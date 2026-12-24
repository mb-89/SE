// Package codefile says what a file is by its name and its first bytes: code, a test, or the work of a program. It reads nothing.
package codefile

import (
	"path"
	"regexp"
	"slices"
)

// Manifest is the name of the manifest of a module of SE (manifest/1).
const Manifest = "module.yaml"

// JSTestAt reads the first line of a test of JavaScript, whose runner puts the names of the blocks around it before its name.
var JSTestAt = regexp.MustCompile("^(\\s*)(?:test|it)(?:\\.\\w+)*(?:\\(.*\\))?\\s*\\(\\s*(?:'([^']*)'|\"([^\"]*)\"|`([^`]*)`)")

// Is says whether p is a source file of a language.
func Is(p string) bool {
	return slices.Contains([]string{".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".rs", ".java", ".kt", ".c", ".h",
		".cpp", ".cs", ".rb", ".swift", ".php"}, path.Ext(p))
}

var (
	testPath = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|specs?|__tests__)/|(?:^|[/_.-])(?:test|spec)[_.-]|[_.-](?:tests?|spec)\.\w+$`)
	namedEnd = regexp.MustCompile(`Tests?\.\w+$`) // FeeTest.java
	goTestAt = regexp.MustCompile(`^()func (Test\w*)\(\w+ \*testing\.T\)`)
	pyTestAt = regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+(test\w*)\s*\(`)
	madeBy   = regexp.MustCompile(`Code generated .* DO NOT EDIT|@generated`)
)

// IsTest says whether the code file p holds tests, by its name or its folder.
func IsTest(p string) bool { return Is(p) && (testPath.MatchString(p) || namedEnd.MatchString(p)) }

// Made says whether the file that starts so says that a program wrote it.
func Made(start []byte) bool { return madeBy.Match(start) }

// TestAt gives the reading of a test's first line for the language of p: the indent and the name; nil for a language
// whose tests SE cannot tell apart.
func TestAt(p string) *regexp.Regexp {
	switch path.Ext(p) {
	case ".go":
		return goTestAt
	case ".py":
		return pyTestAt
	case ".js", ".jsx", ".ts", ".tsx":
		return JSTestAt
	}
	return nil
}

// CaseExt is the ending of a file of cases.
const CaseExt = ".yaml"

// testFolder is a folder of tests in a path.
var testFolder = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|specs?|__tests__)/`)

// HoldsCases says whether the file p can hold cases.
func HoldsCases(p string) bool { return path.Ext(p) == CaseExt && testFolder.MatchString(p) }
