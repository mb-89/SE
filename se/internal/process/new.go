package process

import (
	"fmt"
	"strings"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/keep"
	"se/internal/msg"
	registry "se/internal/resolve"
	"se/internal/settings/settingsfile"
)

// Module gives the starter of se new --module (state.Starter, PS6.1). A module is an SE project whose se.yaml has the
// section module:, with the template of its manifest and the short name that starts its IDs; its name is the project's. Git keeps its folder of skills only
// with a file in it. A name that a module cannot have is refused, before anything is written.
func Module(name string) (func(f sio.Files) ([]string, error), error) {
	short := strings.Map(func(r rune) rune { // the start of the name: the author changes it where another module has it
		if r < 'a' || r > 'z' {
			return -1
		}
		return r
	}, name)
	short = (short + "mod")[:3]
	section := "module:\n  template: " + registry.Template + "\n  short: " + short + "\n"
	manifest := fmt.Appendf(nil, "template: %s\nelement: %q\nshort: %q\n", registry.Template, name, short)
	if _, err := registry.Parse(sio.ProjectFile, manifest); err != nil {
		return nil, msg.Refuse(errid.ProcessModuleName, fmt.Sprintf("%q is not a module name", name),
			"lower-case letters, digits and -, with a letter first", "se new --module <name>, with a name such as my-module")
	}
	return func(f sio.Files) ([]string, error) {
		b, err := f.Read(sio.ProjectFile)
		if err != nil {
			return nil, err
		}
		now, err := sio.AddKeys(b, section)
		if err != nil {
			return nil, err
		}
		if err := keep.Replace(f, sio.ProjectFile, settingsfile.ModuleName, b, now); err != nil {
			return nil, err
		}
		const skills = "skills/.gitkeep"
		return []string{skills}, f.Write(skills, nil, ModuleName)
	}, nil
}
