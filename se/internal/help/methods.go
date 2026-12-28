package help

import (
	"io/fs"
	"path"
	"strings"

	"go.yaml.in/yaml/v3"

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
			head, text, ok := strings.Cut(strings.TrimPrefix(strings.ReplaceAll(string(b), "\r\n", "\n"), "---\n"), "\n---\n")
			var h struct{ Name, Description string }
			if !ok || yaml.Unmarshal([]byte(head), &h) != nil || h.Name == "" {
				continue
			}
			out = append(out, Entry{Topic: h.Name, Kind: "method", Purpose: h.Description, Text: processfiles.Called(strings.TrimSpace(text), "")})
		}
	}
	add(processfiles.Guidance, methodsDir)
	add(processfiles.Cards, "cards")
	return out
}
