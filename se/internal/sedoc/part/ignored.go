package part

import (
	"bytes"
	"slices"
	"strings"

	"se/internal/keep"
	"se/internal/sedoc"
)

// ignoreFile is the file of the project that says what Git leaves out.
const ignoreFile = ".gitignore"

// exceptions gives the lines that bring the archive into Git, the fewest first. Git does not look into a folder that
// a line leaves out whole, so the second set opens .se/ first and leaves out what is in it.
func exceptions() [][]string {
	open := []string{"!/" + sedoc.FrozenDir + "/", "!/" + sedoc.FrozenDir + "/**"}
	return [][]string{open, append([]string{"!/.se/", "/.se/*"}, open...)}
}

// keep keeps the version of t for the document d, and sees to it that Git takes the files: on another computer a
// document needs them. It asks Git only when it wrote a version. What it cannot repair, the answer of d says.
func (s *Documents) keep(t *sedoc.Template, d *sedoc.Doc) error {
	wrote, err := sedoc.Freeze(s.Files, t)
	if err != nil || len(wrote) == 0 || s.Changed == nil {
		return err
	}
	ignored := func() bool {
		seen, err := s.Changed()
		return err == nil && slices.ContainsFunc(wrote, func(p string) bool { return !slices.Contains(seen, p) })
	}
	if !ignored() {
		return nil
	}
	by := s.Files.Owner(ignoreFile)
	var was, now []byte
	for _, ls := range exceptions() {
		err := s.Files.Update(ignoreFile, by, func(old []byte) ([]byte, error) {
			if was == nil {
				was = append([]byte{}, old...)
			}
			text := string(was)
			if text != "" && !strings.HasSuffix(text, "\n") {
				text += "\n"
			}
			if len(now) > 0 && !bytes.Equal(old, now) {
				return nil, keep.ErrChanged
			}
			now = []byte(text + "# the template versions of the documents belong into Git\n" + strings.Join(ls, "\n") + "\n")
			return now, nil
		})
		if err != nil {
			break
		}
		if !ignored() {
			return nil
		}
	}
	if len(was) > 0 { // the lines did not help
		_ = keep.Replace(s.Files, ignoreFile, by, now, was)
	} else if is, err := s.Files.Read(ignoreFile); err == nil && bytes.Equal(is, now) {
		_ = s.Files.Remove(ignoreFile, by)
	}
	d.Note = "; Git ignores " + sedoc.FrozenDir + "/, which other computers need: add the line " + exceptions()[0][1] + " where Git ignores it"
	return nil
}
