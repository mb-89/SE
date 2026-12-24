package keep

import (
	"path"
	"regexp"
	"slices"
)

// This file asks of a path what it is, before a word of the file is read, and of the first words who wrote it. Who writes or reads a project for a person asks it.

var (
	testPath = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|specs?|__tests__)/|(?:^|[/_.-])(?:test|spec)[_.-]|[_.-](?:tests?|spec)\.\w+$`)
	namedEnd = regexp.MustCompile(`Tests?\.\w+$`) // FeeTest.java
	// madeBy is the line of a file that a program wrote.
	madeBy = regexp.MustCompile(`Code generated .* DO NOT EDIT|@generated`)
)

// IsCode says whether p is a source file of a language (the trace and block-list rules read it).
func IsCode(p string) bool {
	return slices.Contains([]string{".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".rs", ".java", ".kt", ".c", ".h",
		".cpp", ".cs", ".rb", ".swift", ".php"}, path.Ext(p))
}

// IsTest says whether the code file p holds tests, by its name or its folder.
func IsTest(p string) bool { return IsCode(p) && (testPath.MatchString(p) || namedEnd.MatchString(p)) }

// Made says whether the file that starts so says that a program wrote it.
func Made(start []byte) bool { return madeBy.Match(start) }
