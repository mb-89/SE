package sedoc

import (
	"io/fs"
	"strings"

	"se/std"
)

// This file reads the templates of se-std that SE ships: those of now, and the earlier versions that it still has (PS2.3).

// Standard gives a template of se-std as SE has it now.
func Standard(name string) (*Template, error) { return Load(std.FS, name) }

// earlier is se-std as it was when the template name had an older version: that one comes from the folder at in std.Was. Where
// its ancestor changed too, the file base in that folder names the version that it stood on, as item@1.0.0.
type earlier struct {
	fs.FS
	name, at string
	base     string
}

func (e earlier) Open(p string) (fs.File, error) {
	if rest, ok := strings.CutPrefix(p, e.name+"/"); ok {
		return std.Was.Open(e.at + "/" + rest)
	}
	if name, _, ok := strings.Cut(e.base, "@"); ok && (p == name+"/content.cue" || p == name+"/layout.cue") {
		return std.Was.Open("was/" + e.base + p[len(name):])
	}
	return e.FS.Open(p)
}

// older gives an older version of a template of se-std that SE still has, or nil. now is the se-std of now.
func older(name, version string, now fs.FS) *Template {
	at := "was/" + name + "@" + version
	if _, err := fs.Stat(std.Was, at); err != nil {
		return nil
	}
	base, _ := fs.ReadFile(std.Was, at+"/base") // none: the ancestor is the one of now
	t, err := Load(earlier{now, name, at, strings.TrimSpace(string(base))}, name)
	if err != nil {
		return nil
	}
	t.std = now
	return t
}
