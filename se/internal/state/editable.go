package state

import (
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
	"se/internal/settings/components"
)

// EditableTags gives the setup the editable tags of the clone (ST1.7), as the settings keep them.
func EditableTags() install.Tags {
	return install.Tags{Read: settings.Tags, Set: components.SetEditable, Drop: components.DropEditable, Run: components.RunOf,
		On: components.On,
		Folders: func(x sio.IO, root string) ([]install.Folder, []*msg.Refusal) {
			plan := components.Editable(x, root)
			var out []install.Folder
			for _, it := range plan.Items {
				out = append(out, install.Folder{Name: it.Name, Path: it.Path})
			}
			return out, plan.Refused
		},
	}
}
