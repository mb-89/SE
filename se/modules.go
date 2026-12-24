// Package se is the module root. It gives the module files of every element (MOD1.3, DEC-U88).
//
// traces: DEC-U88
package se

import (
	"embed"
	"io/fs"
)

// modules holds each element's module.yaml and its contract.cue (MOD1.4). The pattern names no module.
//
//go:embed internal/*/module.yaml internal/io/*/module.yaml tools/*/module.yaml internal/*/contract.cue internal/io/*/contract.cue tools/*/contract.cue
var modules embed.FS

// Modules gives the module files, at their paths below the module root se/.
func Modules() fs.FS { return modules }
