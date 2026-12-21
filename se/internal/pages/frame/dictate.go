package frame

import (
	"bytes"
	_ "embed"
)

// DictateJS is the one source of SE's dictation script (PG16, IF4.g): a microphone bubble inside every field where a
// person writes, on the browser's own speech recognition, with a hint to the device's dictation where there is none.
// The cockpit holds a copy, which its page test holds equal to this file.
//
//go:embed dictate.js
var DictateJS string

// dictateMark names the script in a page, so a page gets it once.
const dictateMark = `<script id="se-dictate">`

// Dictate gives the page with the dictation script before its </body>, or at its end without one. A page that holds
// the script already is given back as it is. Inline code is no load from outside (F6).
func Dictate(page []byte) []byte {
	if bytes.Contains(page, []byte(dictateMark)) {
		return page
	}
	script := dictateMark + "\n" + DictateJS + "</script>"
	at := bytes.LastIndex(bytes.ToLower(page), []byte("</body>"))
	if at < 0 {
		return append(append([]byte{}, page...), script...)
	}
	out := make([]byte, 0, len(page)+len(script))
	out = append(out, page[:at]...)
	out = append(out, script...)
	return append(out, page[at:]...)
}
