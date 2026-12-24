// Package examples joins the contracts with the examples of each module, for the tests: SE embeds the contracts only.
package examples

import (
	"io/fs"
	"slices"

	"se/internal/errid"
	"se/internal/msg"
	"se/internal/msg/contract"
)

// Files reads the examples files below root, the module root se/ (MOD1.4), sorted: each module's examples.cue, and the
// shape of all of them in internal/msg. The patterns name no module (DEC-U88).
func Files(root fs.FS) ([]contract.File, error) {
	var names []string
	for _, p := range []string{"internal/*/examples.cue", "internal/io/*/examples.cue", "tools/*/examples.cue"} {
		m, _ := fs.Glob(root, p) // the patterns are valid, so Glob cannot fail
		names = append(names, m...)
	}
	slices.Sort(names)
	var files []contract.File
	for _, f := range names {
		b, err := fs.ReadFile(root, f)
		if err != nil {
			return nil, msg.Refuse(errid.MsgContractCompile, f+": "+err.Error(),
				"each examples.cue is readable", "check the file").See(msg.Contracts)
		}
		files = append(files, contract.File{Name: f, Src: string(b)})
	}
	return files, nil
}

// Full compiles the contracts SE is built with and every examples file in root: the contracts with their examples, error
// cases and story lists.
func Full(root fs.FS) (*contract.Checker, error) {
	files, err := Files(root)
	if err != nil {
		return nil, err
	}
	return contract.CompileWith(msg.ContractsCUE, append(contract.Own(), files...))
}
