// Package templates holds SE's item templates as CUE files. The Go package only embeds them; the template model
// that reads them is se/internal/templates (PS2.1).
package templates

import (
	"embed"
	"io/fs"
)

//go:embed *.cue work-item/*.cue requirement/*.cue
var files embed.FS

// FS gives the embedded template files.
func FS() fs.FS { return files }
