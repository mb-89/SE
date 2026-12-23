package api

import (
	"crypto/sha256"
	"encoding/hex"
)

// NoteID gives the number of the note text in session: "n-" and the first 12 hex digits of SHA-256 of the session, a newline and the
// text (N3). Who has the text can so tell whether the note is open, for the list of the open notes holds no text.
func NoteID(session, text string) string {
	sum := sha256.Sum256([]byte(session + "\n" + text))
	return "n-" + hex.EncodeToString(sum[:])[:12]
}
