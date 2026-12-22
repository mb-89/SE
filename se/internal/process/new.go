package process

import (
	"fmt"

	sio "se/internal/io"
	"se/internal/msg"
	registry "se/internal/resolve"
	"se/internal/settings"
)

// Module gives the starter of se new --module (state.Starter, PS6.1). A module is an SE project whose se.yaml has the
// section module:, with the template of its manifest; its name is the project's. Git keeps its folder of skills only
// with a file in it. A name that a module cannot have is refused, before anything is written.
func Module(name string) (func(f sio.Files) ([]string, error), error) {
	section := "module:\n  template: " + registry.Template + "\n"
	manifest := fmt.Appendf(nil, "template: %s\nelement: %q\n", registry.Template, name)
	if _, err := registry.Parse(sio.ProjectFile, manifest); err != nil {
		return nil, &msg.Refusal{ID: "process.module.name", Cause: fmt.Sprintf("%q is not a module name", name),
			Expectation: "lower-case letters, digits and -, with a letter first", Remedy: "se new --module <name>, with a name such as my-module"}
	}
	return func(f sio.Files) ([]string, error) {
		b, err := f.Read(sio.ProjectFile)
		if err != nil {
			return nil, err
		}
		if b, err = sio.AddKeys(b, section); err != nil {
			return nil, err
		}
		if err := f.Write(sio.ProjectFile, b, settings.ModuleName); err != nil {
			return nil, err
		}
		const keep = "skills/.gitkeep"
		return []string{keep}, f.Write(keep, nil, ModuleName)
	}, nil
}
