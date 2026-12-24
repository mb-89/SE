// Package editable reads which components of a project come from a folder of this machine (ST1.7, C11): the settings ask it for the install
// plan, and the documents for the templates.
//
// serves: F11.j
package editable

import (
	"errors"
	"maps"
	"slices"

	"go.yaml.in/yaml/v3"

	"se/internal/api/phrase"
	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// Tags reads the editable tags of se.local.yaml: name to the path as written. It holds nothing else (C11).
func Tags(in sio.InRepo) (map[string]string, []*msg.Refusal) {
	x := in.Repo()
	data, err := x.Files.Read(sio.LocalFile)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	only := sio.LocalFile + " holds only components.<name>.editable: <path> (the per-clone tags)"
	refused := func(id errid.ID, cause, exp, remedy string) (map[string]string, []*msg.Refusal) {
		return nil, []*msg.Refusal{msg.Refuse(id, cause, exp, remedy)}
	}
	if err != nil {
		return refused(errid.SettingsFileUnreadable, sio.LocalFile+" cannot be read: "+err.Error(), sio.LocalFile+" is readable",
			"check the file's rights; until then every component comes from its release")
	}
	if x.VCS != nil { // a caller with no Git: the setup, which has it, refuses a tracked file
		if tracked, err := x.VCS.Tracked(sio.LocalFile); err == nil && tracked {
			return refused(errid.SettingsLocalTracked, "Git tracks "+sio.LocalFile,
				sio.LocalFile+" is per clone and never committed: its paths are true on one machine only",
				"git rm --cached "+sio.LocalFile+", add it to .gitignore, and commit that")
		}
	}
	var top map[string]any
	if err := yaml.Unmarshal(data, &top); err != nil {
		return refused(errid.SettingsFileForm, sio.LocalFile+" is no YAML map: "+phrase.YAMLCause(err), only, "fix the line the cause names in "+sio.LocalFile)
	}
	tags := map[string]string{}
	var probs []*msg.Refusal
	for _, k := range slices.Sorted(maps.Keys(top)) {
		if k != "components" {
			probs = append(probs, msg.Refuse(errid.SettingsLocalKey, sio.LocalFile+" sets "+k, only,
				"move "+k+" to "+sio.ProjectFile+" (or set it for this chat with cfg set), and remove it from "+sio.LocalFile))
		}
	}
	comps, _ := top["components"].(map[string]any)
	for _, name := range slices.Sorted(maps.Keys(comps)) {
		entry, _ := comps[name].(map[string]any)
		for _, f := range slices.Sorted(maps.Keys(entry)) {
			if f != "editable" {
				probs = append(probs, msg.Refuse(errid.SettingsLocalKey, sio.LocalFile+": the entry "+name+" has the field "+f, only,
					"set "+f+" of "+name+" in "+sio.ProjectFile+", and remove it from "+sio.LocalFile))
			}
		}
		written, has := entry["editable"]
		if p, _ := written.(string); p != "" {
			tags[name] = p
		} else if has || len(entry) == 0 {
			probs = append(probs, msg.Refuse(errid.SettingsLocalPath, sio.LocalFile+": the entry "+name+" has no path",
				"editable: <path> of the working copy", "write the path, or remove the entry "+name))
		}
	}
	return tags, probs
}
