package doors

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/sentinel/line"
)

// moveMark is the act that a tool call does when it moves the mark of the backlog, in or out (F53.a). The sentinel has it as
// sentinel.MoveMark.
const moveMark = "item/backlog"

// aMark is the line of the mark, as a shell line may write it.
var aMark = regexp.MustCompile(`state["']?\s*:\s*["'\\]*backlogged\b`)

// Reader reads the text of a page: whether it is an item, whether that is in the backlog, and why. The module of the items knows
// it (items.Mark), and the program that joins the modules gives it.
type Reader func(page []byte) (item bool, reason string, parked bool)

// Mark gives the reserved act that the tool call ev does on an item of the project with the files f: item/backlog, or "" for
// none. It reads the file that the call writes, and no other.
func Mark(f sio.Files, ev sio.Event, read Reader) string {
	if a, ok := Action(ev); ok && ev.Kind == "pre-tool" && shells()[ev.Name] != "" {
		return marked(f, a, func(t string) (string, bool) { p, ok := in(f, ev, t); return p, ok && strings.HasSuffix(p, ".md") }, read)
	}
	p, old, text, ok := edited(f, ev)
	if !ok || !strings.HasSuffix(p, ".md") {
		return ""
	}
	_, was, before := read([]byte(old))
	_, is, after := read([]byte(text))
	if before != after || is != was {
		return moveMark
	}
	return ""
}

// Edit gives the text of the file of the project as the tool call ev will leave it, "" for any other call and for a very long one.
// words: the edit leaves the data of a document as it is: its front matter and its blocks of SE (```se:). se doc patch changes the
// data and no word around it, so the sentinel lets such an edit through.
func Edit(f sio.Files, ev sio.Event) (text string, words bool) {
	p, old, text, ok := edited(f, ev)
	if len(text) > maxText {
		text = ""
	}
	return text, ok && strings.HasSuffix(p, ".md") && old != "" && dataIn(old) == dataIn(text)
}

// maxText bounds the text that goes to the sentinel.
const maxText = 1 << 20

// dataIn gives the lines of a document that hold its data, with their fences.
func dataIn(text string) string {
	var out strings.Builder
	front, block := false, false
	for i, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		at := strings.TrimRight(l, " \t")
		switch {
		case i == 0 && at == "---":
			front = true
		case front && at == "---":
			front = false
		case block && at == "```":
			block = false
		case !front && !block && strings.HasPrefix(at, "```se:"):
			block = true
		case !front && !block:
			continue
		}
		out.WriteString(l + "\n")
	}
	return out.String()
}

// in gives the file t of the project that the call ev names, as a path in it.
func in(f sio.Files, ev sio.Event, t string) (string, bool) {
	if !filepath.IsAbs(t) && !strings.HasPrefix(t, "/") {
		t = filepath.Join(ev.Cwd, t)
	}
	p, err := f.Rel(t)
	return p, err == nil
}

// edited gives the file that a tool of the harness writes, with its text before ("" for a new one) and after; false for any other call.
func edited(f sio.Files, ev sio.Event) (p, before, after string, ok bool) {
	var a struct {
		File    string  `json:"file_path"`
		Content *string `json:"content"`
		change
		Edits []change `json:"edits"`
	}
	if ev.Kind != "pre-tool" || json.Unmarshal([]byte(ev.Args), &a) != nil {
		return "", "", "", false
	}
	p, ok = in(f, ev, a.File)
	if a.File == "" || !ok {
		return "", "", "", false
	}
	b, _ := f.Read(p) // none: a new file
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	switch ev.Name {
	case "Write":
		if a.Content == nil {
			return "", "", "", false
		}
		text = *a.Content
	case "Edit":
		text = a.on(text)
	case "MultiEdit":
		for _, c := range a.Edits {
			text = c.on(text)
		}
	default:
		return "", "", "", false
	}
	return p, string(b), text, true
}

// change is one replacement of an edit.
type change struct {
	Old string `json:"old_string"`
	New string `json:"new_string"`
	All bool   `json:"replace_all"`
}

// maxPage bounds the text that an edit makes here: one that puts a long text in many places would fill the memory. What the text
// says of its mark stands in the first of them.
const maxPage = 16 << 20

// on gives the text s with the change.
func (c change) on(s string) string {
	n := 1
	if c.All {
		n = -1
	}
	if c.Old == "" && s != "" {
		return s
	}
	if n < 0 && len(c.New) > 0 {
		n = 1 + maxPage/len(c.New)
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
	for _, t := range line.Read(l, nil, rel, nil, nil).Targets {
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
