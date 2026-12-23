// Package std embeds se-std, SE's standard data module of templates (SET1.1, D2): the layout vocabulary
// (structure), the style tokens (style), the Pugh template (pugh), the templates of items (item, and the folders in it), the forms of
// the outputs of the steps (form, with a folder for each; TPL1), the record of a release (release) and the document of a
// retro (retro). It holds data only; SET1.3 loads it from remotes.
package std

import "embed"

// FS holds the files of se-std.
//
//go:embed structure style pugh item form release retro
var FS embed.FS

// Was holds each version of a template that a later one took the place of, in a folder was/<template>@<version>: a document of
// an older project stays on the version that it names, also where the project keeps no copy of it.
//
//go:embed was
var Was embed.FS
