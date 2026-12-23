package doors

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process/guards/line"
)

// moveMark is the act that a tool call does when it moves the mark of the backlog, in or out (F53.a). The guard has it as
// guard.MoveMark.
const moveMark = "item/backlog"

// aMark is the line of the mark, as a shell line may write it.
var aMark = regexp.MustCompile(`state["']?\s*:\s*["'\\]*backlogged\b`)

// Reader reads the text of a page: whether it is an item, whether that is in the backlog, and why. The module of the items knows
// it (items.Mark), and the program that joins the modules gives it.
type Reader func(page []byte) (item bool, reason string, parked bool)

// Mark gives the reserved act that the tool call ev does on an item of the project with the files f: item/backlog, or "" for
// none. It reads the file that the call writes, and no other.
func Mark(f sio.Files, ev sio.Event, read Reader) string {
	var in struct {
		Command string  `json:"command"`
		File    string  `json:"file_path"`
		Content *string `json:"content"`
		change
		Edits []change `json:"edits"`
	}
	if ev.Kind != "pre-tool" || json.Unmarshal([]byte(ev.Args), &in) != nil {
		return ""
	}
	rel := func(t string) (string, bool) {
		if !filepath.IsAbs(t) && !strings.HasPrefix(t, "/") {
			t = filepath.Join(ev.Cwd, t)
		}
		p, err := f.Rel(t)
		return p, err == nil && strings.HasSuffix(p, ".md")
	}
	if a, ok := Action(ev); ok && shells()[ev.Name] != "" {
		return marked(f, a, rel, read)
	}
	p, ok := rel(in.File)
	if in.File == "" || !ok {
		return ""
	}
	old, _ := f.Read(p) // none: a new file
	text := strings.ReplaceAll(string(old), "\r\n", "\n")
	switch ev.Name {
	case "Write":
		if in.Content == nil {
			return ""
		}
		text = *in.Content
	case "Edit":
		text = in.on(text)
	case "MultiEdit":
		for _, c := range in.Edits {
			text = c.on(text)
		}
	default:
		return ""
	}
	_, was, before := read(old)
	_, is, after := read([]byte(text))
	if before != after || is != was {
		return moveMark
	}
	return ""
}

// change is one replacement of an edit.
type change struct {
	Old string `json:"old_string"`
	New string `json:"new_string"`
	All bool   `json:"replace_all"`
}

// on gives the text s with the change.
func (c change) on(s string) string {
	n := 1
	if c.All {
		n = -1
	}
	if c.Old == "" && s != "" {
		return s
	}
	return strings.Replace(s, c.Old, c.New, n)
}

// marked gives the act of a shell line that names the mark and writes a page: of an item, or any page when the line holds
// the whole mark.
func marked(f sio.Files, a *msg.Action, rel func(string) (string, bool), read Reader) string {
	l, ok := line.Of(a)
	if !ok || !strings.Contains(l.Text, "backlogged") {
		return ""
	}
	for _, t := range line.Read(l, nil, rel, nil, nil, nil).Targets {
		p, ok := rel(t)
		if !ok {
			continue
		}
		if aMark.MatchString(l.Text) {
			return moveMark
		}
		if b, err := f.Read(p); err == nil {
			if item, _, _ := read(b); item {
				return moveMark
			}
		}
	}
	return ""
}
