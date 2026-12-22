// Package se is the module root. It gives the module files of every element (MOD1.3, DEC-U88).
//
// traces: DEC-U88
package se

import (
	"embed"
	"io/fs"
)

// modules holds each element's module.yaml and its agent files (MOD1.7). The pattern names no module.
//
//go:embed internal/*/module.yaml internal/io/*/module.yaml tools/*/module.yaml internal/*/agents/*.md
var modules embed.FS

// core holds the module.yaml of the hub and of its doors: the parts the hub needs to run at all (MOD1.11). They are
// no modules: no component list names them.
//
//go:embed internal/hub/module.yaml internal/io/*/module.yaml
var core embed.FS

// components is the default component list: SE's own modules.
//
//go:embed components.yaml
var components []byte

// Modules gives the module files, at their paths below the module root se/. The installer writes them as installed
// module folders; the hub reads those folders, never this file system (MOD1.11).
func Modules() fs.FS { return modules }

// Core gives the files of the hub and its doors, at their paths below the module root se/.
func Core() fs.FS { return core }

// Components gives the default entries of a project's component list, components.yaml.
func Components() []byte { return components }
