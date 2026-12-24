package contract

import (
	"io/fs"
	"slices"
	"strings"

	"se/internal/errid"
	"se/internal/msg"
)

// Full compiles the catalog SE is built with and every examples file in root, the module root se/: the contracts
// with their examples, error cases and story lists. Only tests read them; SE embeds only the catalog.
func Full(root fs.FS) (*Checker, error) {
	// Each module's examples.cue (MOD1.4), and the shape of all of them in internal/msg. The patterns name no module (DEC-U88), and
	// they are valid, so Glob cannot fail.
	paths, _ := fs.Glob(root, "internal/*/examples.cue")
	io, _ := fs.Glob(root, "internal/io/*/examples.cue")
	var files []File
	for _, f := range slices.Sorted(slices.Values(append(paths, io...))) {
		b, err := fs.ReadFile(root, f)
		if err != nil {
			return nil, msg.Refuse(errid.MsgContractCompile, f+": "+err.Error(),
				"each examples.cue is readable", "check the file").See(msg.Contracts)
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
