// Package std embeds se-std, SE's standard data module of templates (SET1.1, D2): the layout vocabulary
// (structure), the style tokens (style), the Pugh template (pugh), the item templates (item, with item/card) and the
// template of the document of a retro (retro) and the templates of the outputs of the steps (step, with one folder for each;
// TPL1). It holds data only; SET1.3 loads it from remotes.
package std

import "embed"

// FS holds the files of se-std.
//
//go:embed structure style pugh item retro step
var FS embed.FS
