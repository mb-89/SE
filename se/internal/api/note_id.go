package api

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/msg"
)

// CommentsWait names the comments of reviews among the open notes: those that say on which file they are. With files, only the ones on
// these. "" for none.
func CommentsWait(open []*msg.Note, files ...string) string {
	on := map[string][]string{}
	for _, n := range open {
		if n.Path != "" && (len(files) == 0 || slices.Contains(files, n.Path)) {
			on[n.Path] = append(on[n.Path], n.ID)
		}
	}
	if len(on) == 0 {
		return ""
	}
	var out []string
	for _, p := range slices.Sorted(maps.Keys(on)) {
		out = append(out, fmt.Sprintf("%d on %s (%s)", len(on[p]), p, strings.Join(slices.Sorted(slices.Values(on[p])), ", ")))
	}
	return "comments wait: " + strings.Join(out, ", ") + `; the copy that came back has the words, and se form <the copy> names them again. Work each in with the person, then se note done <number> --why "<what became of it>"`
}

// NoteID gives the number of the note text in session: "n-" and the first 12 hex digits of SHA-256 of the session, a newline and the
// text (N3). Who has the text can so tell whether the note is open, for the list of the open notes holds no text.
func NoteID(session, text string) string {
	sum := sha256.Sum256([]byte(session + "\n" + text))
	return "n-" + hex.EncodeToString(sum[:])[:12]
}
