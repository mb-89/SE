// Package internal gives the texts of the agents of every element (MOD1.7). They stand apart from the module files (package se): only the
// setup writes them, so a new sentence in one touches the tests of the setup, and not of all that reads a module file.
package internal

import (
	"embed"
	"io/fs"
)

// agents holds each element's agent files. The pattern names no module.
//
//go:embed */agents/*.md
var agents embed.FS

// Agents gives the agent files, at their paths below se/internal/.
func Agents() fs.FS { return agents }
