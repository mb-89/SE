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

// Chapters holds the chapters of SE's process (PS1.3, PS1.4): chapters/kickoff.cue and a folder per group of chapters.
//
//go:embed chapters
var Chapters embed.FS

// Guidance holds the installed guidance notes, guidance/**/*.md, and their pins, pins.cue (PS1.2).
//
//go:embed guidance pins.cue
var Guidance embed.FS
