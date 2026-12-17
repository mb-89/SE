package contract

import (
	"io/fs"
	"slices"
	"strings"

	"se/internal/msg"
)

// ExamplePatterns find the examples files below the module root se/ (MOD1.4): each module's examples.cue, and the
// shape of all of them in internal/msg. The patterns name no module (DEC-U88).
func ExamplePatterns() []string {
	return []string{"internal/*/examples.cue", "internal/io/*/examples.cue", "tools/*/examples.cue"}
}

// ExampleFiles gives the examples files in root, the module root se/, sorted.
func ExampleFiles(root fs.FS) []string {
	var out []string
	for _, p := range ExamplePatterns() {
		m, _ := fs.Glob(root, p) // the patterns are valid, so Glob cannot fail
		out = append(out, m...)
	}
	slices.Sort(out)
	return out
}

// Full compiles the catalog SE is built with and every examples file in root, the module root se/: the contracts
// with their examples, error cases and story lists. Only tests read them; SE embeds only the catalog.
func Full(root fs.FS) (*Checker, error) {
	var files []File
	for _, f := range ExampleFiles(root) {
		b, err := fs.ReadFile(root, f)
		if err != nil {
			return nil, &msg.Refusal{ID: IDCompile, Cause: f + ": " + err.Error(),
				Expectation: "each examples.cue is readable", Remedy: "check the file", Link: msg.Contracts}
		}
		files = append(files, File{Name: f, Src: string(b)})
	}
	return CompileWith(msg.ContractsCUE, files)
}

// File is one examples file: its path below se/ and its source.
type File struct{ Name, Src string }

// CompileWith compiles a catalog joined with examples files.
func CompileWith(catalog string, files []File) (*Checker, error) {
	src := []string{catalog}
	for _, f := range files {
		src = append(src, Join(f.Name, f.Src))
	}
	return Compile(strings.Join(src, "\n"))
}

// Join gives the source of an examples file to join to the catalog: its package clause becomes a comment that
// names the file, so that the joined source has one package clause.
func Join(name, src string) string {
	return strings.Replace(src, "\npackage msg\n", "\n// "+name+"\n", 1)
}
