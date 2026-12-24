package checks

import (
	sio "se/internal/io"
	"se/internal/sedoc/templates"
	"se/std"
)

// Patched says whether se doc patch can change the data of the file p of the project whose files f reaches: the
// sentinel refuses an edit of such a document by hand (docs.by-hand).
func Patched(f sio.Files, p string) bool {
	return (&templates.Service{Files: f, Std: std.FS}).Patches(p)
}
