// Package codefile says what a file is by its name and its first bytes: code, a test, or the work of a program. It reads nothing.
package codefile

import (
	"path"
	"regexp"
	"slices"
)

// Is says whether p is a source file of a language.
func Is(p string) bool {
	return slices.Contains([]string{".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".rs", ".java", ".kt", ".c", ".h",
		".cpp", ".cs", ".rb", ".swift", ".php"}, path.Ext(p))
}

var (
	testPath = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|specs?|__tests__)/|(?:^|[/_.-])(?:test|spec)[_.-]|[_.-](?:tests?|spec)\.\w+$`)
	namedEnd = regexp.MustCompile(`Tests?\.\w+$`) // FeeTest.java
	madeBy   = regexp.MustCompile(`Code generated .* DO NOT EDIT|@generated`)
)

// IsTest says whether the code file p holds tests, by its name or its folder.
func IsTest(p string) bool { return Is(p) && (testPath.MatchString(p) || namedEnd.MatchString(p)) }

// Made says whether the file that starts so says that a program wrote it.
func Made(start []byte) bool { return madeBy.Match(start) }
