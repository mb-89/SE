package help

import (
	"io/fs"
	"path"
	"strings"

	"go.yaml.in/yaml/v3"

	processfiles "se/process"
)

// methodsDir holds the notes of the methods that the steps of SE's process name.
const methodsDir = "guidance/methods"

// asksDir holds what a step does when it asks the person.
const asksDir = "guidance/asks"

// MethodEntries gives one help entry per method that a step of the process names: its text, as the step brings it. So a name that
// an agent reads there is found here too.
func MethodEntries() []Entry {
	var out []Entry
	names, _ := fs.Glob(processfiles.Guidance, path.Join(methodsDir, "*.md")) // the pattern is right, and the files are in the program
	asks, _ := fs.Glob(processfiles.Guidance, path.Join(asksDir, "*.md"))
	for _, n := range append(names, asks...) {
		b, err := fs.ReadFile(processfiles.Guidance, n)
		if err != nil {
			continue
		}
		head, text, ok := strings.Cut(strings.TrimPrefix(strings.ReplaceAll(string(b), "\r\n", "\n"), "---\n"), "\n---\n")
		var h struct{ Name, Description string }
		if !ok || yaml.Unmarshal([]byte(head), &h) != nil || h.Name == "" {
			continue
		}
		out = append(out, Entry{Topic: h.Name, Kind: "method", Purpose: h.Description, Text: h.Description + "\n" + strings.TrimSpace(text)})
	}
	return out
}
