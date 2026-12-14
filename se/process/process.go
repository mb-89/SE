// Package processfiles holds SE's own process in CUE, embedded in the binary (PS1.1).
package processfiles

import "embed"

// Schema holds model/step.cue: the shape of every step.
//
//go:embed model/*.cue
var Schema embed.FS

// Installed holds the process of the installation (C42).
//
//go:embed installed/*.cue
var Installed embed.FS
