// Package std embeds se-std, SE's standard data module of templates (SET1.1, D2): the layout vocabulary
// (structure), the style tokens (style), the Pugh template (pugh), the templates of items (item, and the folders in
// it), those of the outputs of the steps (step, with one folder for each; TPL1) and that of the record of a release
// (release). It holds data only; SET1.3 loads it from remotes.
package std

import "embed"

// FS holds the files of se-std.
//
//go:embed structure style pugh item step release
var FS embed.FS
