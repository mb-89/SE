package checks

import (
	sio "se/internal/io"
	"se/internal/sedoc"
	"se/std"
)

// Patched says whether se doc patch can change the file p of the project whose files f reaches, and lose nothing of it: the
// guard refuses an edit of such a document by hand (docs.by-hand).
func Patched(f sio.Files, p string) bool {
	return (&sedoc.Service{Files: f, Std: std.FS}).Patches(p)
}
