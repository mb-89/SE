package doors

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/process/guards/line"
)

// The acts that a tool call does when it moves the mark of the backlog by hand (F53.a).
const (
	backlogAct   = "work/backlog"
	unbacklogAct = "work/unbacklog"
)

// aMark is the line of the mark, as a shell line may write it.
var aMark = regexp.MustCompile(`state["']?\s*:\s*["'\\]*backlogged\b`)

// Mark gives the reserved act that the tool call ev does on an item of the project with the files f: work/backlog,
// work/unbacklog, or "" for none. It reads the file that the call writes, and no other.
func Mark(f sio.Files, ev sio.Event) string {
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
	if shells()[ev.Name] != "" {
		return marked(f, in.Command, rel)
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
	was, before := items.Backlog(old)
	is, after := items.Backlog([]byte(text))
	switch {
	case after && (!before || is != was):
		return backlogAct
	case before && !after:
		return unbacklogAct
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
func marked(f sio.Files, command string, rel func(string) (string, bool)) string {
	if !strings.Contains(command, "backlogged") {
		return ""
	}
	for _, t := range line.Read(command, nil, rel, nil, nil).Targets {
		p, ok := rel(t)
		if !ok {
			continue
		}
		b, err := f.Read(p)
		if _, in := items.Backlog(b); in {
			return unbacklogAct
		}
		if err == nil && items.IsItem(b) || aMark.MatchString(command) {
			return backlogAct
		}
	}
	return ""
}
