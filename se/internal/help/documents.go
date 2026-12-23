package help

import (
	"io/fs"
	"path"
	"regexp"
	"strings"

	"se/internal/sedoc"
	"se/std"
)

// document is a document template of se-std: its name, as se doc create takes it, and what it says of itself.
type document struct{ Name, Says string }

// number is the number of a work package in a comment: nothing for a reader.
var number = regexp.MustCompile(` \([A-Z][^)]*\d[^)]*\)`)

// documents gives the document templates that SE ships. The base form is no document, and neither is the template of an item.
func documents() []document {
	var out []document
	_ = fs.WalkDir(std.FS, ".", func(p string, _ fs.DirEntry, err error) error {
		name := path.Dir(p)
		if _, item := sedoc.ItemName(sedoc.Module + "/" + name); err != nil || path.Base(p) != "content.cue" || name == "form" || item {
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
		out = append(out, document{name, number.ReplaceAllString(strings.Join(says, " "), "")})
		return nil
	})
	return out
}
