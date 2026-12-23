package data

import (
	"bytes"
	_ "embed"
)

//go:embed dictate.js
var dictation string

// Dictate puts the dictation of SE's pages into the finished page, once (IF4.g): a microphone in each field where a person
// writes. The script finds the fields by itself, also those that a page shows later. It sends nothing to SE.
func Dictate(page []byte) []byte {
	if bytes.Contains(page, []byte(`id="se-dictate"`)) {
		return page
	}
	i := bytes.LastIndex(page, []byte("</body>"))
	if i < 0 {
		i = len(page)
	}
	return bytes.Join([][]byte{page[:i], []byte("<script id=\"se-dictate\">\n" + dictation + "</script>\n"), page[i:]}, nil)
}
