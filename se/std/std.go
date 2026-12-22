// Package std embeds se-std, SE's standard data module of templates (SET1.1, D2): the layout vocabulary
// (structure), the style tokens (style), the Pugh template (pugh) and the templates of items (item, and the folders in
// it). It holds data only; SET1.3 loads it from remotes.
package std

import "embed"

// FS holds the files of se-std.
//
//go:embed structure style pugh item
var FS embed.FS
