package help

import (
	"io/fs"
	"path"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/keep"
	processfiles "se/process"
)

// methodsDir holds the method cards that come with a step; the other cards are in processfiles.Cards.
const methodsDir = "guidance/methods"

// MethodEntries gives one help entry per method card: its text, as a step brings it.
func MethodEntries() []Entry {
	var out []Entry
	add := func(fsys fs.FS, dir string) {
		names, _ := fs.Glob(fsys, path.Join(dir, "*.md")) // the pattern is right, and the files are in the program
		for _, n := range names {
			b, err := fs.ReadFile(fsys, n)
			if err != nil {
				continue
			}
			front, ok := keep.Cut(b)
			var h struct{ Name, Description string }
			if !ok || yaml.Unmarshal([]byte(front.Head), &h) != nil || h.Name == "" {
				continue
			}
			out = append(out, Entry{Topic: h.Name, Kind: "method", Purpose: h.Description, Text: processfiles.Called(strings.TrimSpace(keep.LF(front.Body)), "")})
		}
	}
	add(processfiles.Guidance, methodsDir)
	add(processfiles.Cards, "cards")
	return out
}
