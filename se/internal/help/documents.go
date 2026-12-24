package help

import (
	"io/fs"
	"path"
	"regexp"
	"strings"

	"se/internal/sedoc"
	"se/std"
)

// number is the number of a work package in a comment: nothing for a reader.
var number = regexp.MustCompile(` \([A-Z][^)]*\d[^)]*\)`)

// DocumentEntries gives one help entry for each document that se doc create makes, kind document, topic "<name> document":
// what its template says of itself, and the command that makes it. The base form is no document, and neither is the template of an item.
func DocumentEntries() []Entry {
	var out []Entry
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
		out = append(out, Entry{Topic: strings.ReplaceAll(path.Base(name), "-", " ") + " document", Kind: "document",
			Text: number.ReplaceAllString(strings.Join(says, " "), "") + " se doc create se-std/" + name + " <file.md> --instance '{}' starts one, and its answer names each field."})
		return nil
	})
	return out
}
