package app

import (
	"se/internal/editable"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings/component"
)

// Editable gives the setup of RUNME what it asks of the settings about the editable tags of the clone (ST1.7, install.Tags): the setup
// runs with no hub that it could ask.
func Editable() install.Tags {
	return install.Tags{Read: editable.Tags, Set: component.SetEditable, Drop: component.DropEditable, Run: component.RunOf, On: component.On,
		Folders: func(x sio.IO, root string) ([]install.Folder, []*msg.Refusal) {
			plan := component.Editable(x, root)
			var out []install.Folder
			for _, it := range plan.Items {
				out = append(out, install.Folder{Name: it.Name, Path: it.Path})
			}
			return out, plan.Refused
		},
	}
}
