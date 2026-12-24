package part

import (
	"bytes"
	"slices"
	"strings"

	"se/internal/keep"
	"se/internal/sedoc/templates"
)

// ignoreFile is the file of the project that says what Git leaves out.
const ignoreFile = ".gitignore"

// exceptions gives the lines that bring the archive into Git, the fewest first. Git does not look into a folder that
// a line leaves out whole, so the second set opens .se/ first and leaves out what is in it.
func exceptions() [][]string {
	open := []string{"!/" + templates.FrozenDir + "/", "!/" + templates.FrozenDir + "/**"}
	return [][]string{open, append([]string{"!/.se/", "/.se/*"}, open...)}
}

// keep keeps the version of the template of f, and sees to it that Git takes the files: on another computer a
// document needs them. It asks Git only when it wrote a version. What it cannot repair, the answer says.
func (s *Documents) keep(f *file) error {
	wrote, err := s.KeepVersion(f.kind)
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
	f.note = "; Git ignores " + templates.FrozenDir + "/, which other computers need: add the line " + exceptions()[0][1] + " where Git ignores it"
	return nil
}
