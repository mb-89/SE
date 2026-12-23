package templates

import (
	"io/fs"
	"path"
	"regexp"
	"strings"

	"se/std"
)

// Document is a document template of se-std: its name, as se doc create takes it, and what it says of itself.
type Document struct{ Name, Says string }

// number is the number of a work package in a comment: nothing for a reader.
var number = regexp.MustCompile(` \([A-Z][^)]*\d[^)]*\)`)

// Documents gives the document templates that SE ships. The two bases, form and item, are no documents.
func Documents() []Document {
	var out []Document
	_ = fs.WalkDir(std.FS, ".", func(p string, _ fs.DirEntry, err error) error {
		name := path.Dir(p)
		if err != nil || path.Base(p) != "content.cue" || name == "form" || name == "item" {
			return err
		}
		b, err := fs.ReadFile(std.FS, p)
		if err != nil {
			return err
		}
		var says []string
		for l := range strings.Lines(string(b)) {
			l, comment := strings.CutPrefix(strings.TrimSpace(l), "//")
			if !comment {
				break
			}
			says = append(says, strings.TrimSpace(l))
		}
		out = append(out, Document{name, number.ReplaceAllString(strings.Join(says, " "), "")})
		return nil
	})
	return out
}
