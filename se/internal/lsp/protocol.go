package lsp

import (
	"strings"
	"unicode/utf16"

	"se/internal/msg"
)

// The forms of the protocol: a finding as a diagnostic, and the place of a file in a folder.

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type span struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type diagnostic struct {
	Range    span   `json:"range"`
	Severity int    `json:"severity"`
	Code     string `json:"code"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

// lineEnd stands for the end of a line whose text the server does not know: a position behind the end is the end.
const lineEnd = 1<<31 - 1

// diagnosticOf gives the finding as a diagnostic on its whole line; line 0 is the first one. lines are the text in the
// editor, nil when it is not open: a line behind its end is its last one.
func diagnosticOf(f msg.Finding, lines []string) diagnostic {
	at, end := max(f.Line-1, 0), lineEnd
	if lines != nil {
		at = min(at, len(lines)-1)
		end = len(utf16.Encode([]rune(strings.TrimSuffix(lines[at], "\r"))))
	}
	d := diagnostic{Range: span{position{at, 0}, position{at, end}}, Severity: severity(f.Severity), Code: f.Rule, Source: "se",
		Message: f.Cause}
	if f.Remedy != "" {
		d.Message += "\n" + f.Remedy
	}
	return d
}

// severity gives the severity of the protocol: 1 is an error, 2 a warning, 3 an information.
func severity(s string) int {
	switch s {
	case "critical", "error":
		return 1
	case "warning":
		return 2
	}
	return 3
}

// slashed gives a path with slashes, without one at its end.
func slashed(p string) string {
	p = strings.ReplaceAll(p, `\`, "/")
	if len(p) > 1 {
		p = strings.TrimSuffix(p, "/")
	}
	return p
}

// drive says whether the path starts with a drive of Windows: C:/work.
func drive(p string) bool {
	return len(p) >= 2 && p[1] == ':' && (p[0]|0x20) >= 'a' && (p[0]|0x20) <= 'z'
}

// below gives the path of the file in the folder top; false when it is not in it. Windows takes a letter in any case.
func below(top, file string) (string, bool) {
	top = strings.TrimSuffix(top, "/") + "/"
	if len(file) <= len(top) {
		return "", false
	}
	head := file[:len(top)]
	if head == top || (drive(top) || strings.HasPrefix(top, "//")) && strings.EqualFold(head, top) {
		return file[len(top):], true
	}
	return "", false
}
