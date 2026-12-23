package sedoc

import (
	"io/fs"
	"strings"

	"se/std"
)

// This file reads the templates of se-std that SE ships: those of now, and the earlier versions that it still has (PS2.3).

// Standard gives a template of se-std as SE has it now.
func Standard(name string) (*Template, error) { return Load(std.FS, name) }

// earlier is se-std as it was when the template name had an older version: that one comes from the folder at in std.Was.
type earlier struct {
	fs.FS
	name, at string
}

func (e earlier) Open(p string) (fs.File, error) {
	if rest, ok := strings.CutPrefix(p, e.name+"/"); ok {
		return std.Was.Open(e.at + "/" + rest)
	}
	return e.FS.Open(p)
}

// older gives an older version of a template of se-std that SE still has, or nil. now is the se-std of now.
func older(name, version string, now fs.FS) *Template {
	at := "was/" + name + "@" + version
	if _, err := fs.Stat(std.Was, at); err != nil {
		return nil
	}
	t, err := Load(earlier{now, name, at}, name)
	if err != nil {
		return nil
	}
	t.std = now
	return t
}
