package state

import (
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
)

// EditableTags gives the setup the editable tags of the clone (ST1.7), as the settings keep them.
func EditableTags() install.Tags {
	own := func(x sio.IO) settings.Doors { return settings.Doors{Files: x.Files, VCS: x.VCS} }
	return install.Tags{
		Read: func(x sio.IO) (map[string]string, []*msg.Refusal) { return settings.Tags(own(x)) },
		Set: func(x sio.IO, root, path, written string) (string, *msg.Refusal) {
			return settings.SetEditable(own(x), root, path, written)
		},
		Drop: func(x sio.IO, name string) (bool, *msg.Refusal) { return settings.DropEditable(own(x), name) },
		Run:  func(x sio.IO, dir string) ([]string, bool, *msg.Refusal) { return settings.RunOf(own(x), dir) },
		On:   func(x sio.IO, name string) bool { return settings.On(own(x), name) },
		Folders: func(x sio.IO, root string) ([]install.Folder, []*msg.Refusal) {
			plan := settings.Editable(own(x), root)
			var out []install.Folder
			for _, it := range plan.Items {
				out = append(out, install.Folder{Name: it.Name, Path: it.Path})
			}
			return out, plan.Refused
		},
	}
}
