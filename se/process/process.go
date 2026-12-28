// Package processfiles holds SE's own process in CUE, embedded in the binary (PS1.1).
package processfiles

import (
	"embed"
	"strings"
)

// Project stands for the name of the project in the texts of the process.
const Project = "{project}"

// Called gives the text with the name of the project in it; "this project" for one with no name.
func Called(text, name string) string {
	if name == "" {
		name = "this project"
	}
	return strings.ReplaceAll(text, Project, name)
}

// Schema holds model/step.cue: the shape of every step.
//
//go:embed model/*.cue
var Schema embed.FS

// Small holds the small process: the process of a new project (process.size: small).
//
//go:embed small/*.cue
var Small embed.FS

// Chapters holds the chapters of SE's process (PS1.3, PS1.4): chapters/kickoff.cue, a folder per group of chapters, and
// chapters/holds/ with what each step's output must say.
//
//go:embed chapters
var Chapters embed.FS

// Full holds the full process (process.size: full): the chapters, their gates (PS5.1) and the steps that several chapters
// can use.
//
//go:embed chapters gates steps
var Full embed.FS

// Guidance holds the installed guidance notes, guidance/**/*.md, and their pins, pins.cue (PS1.2).
//
//go:embed guidance pins.cue
var Guidance embed.FS

// Cards holds the method cards that no step names: se help finds them.
//
//go:embed cards/*.md
var Cards embed.FS
