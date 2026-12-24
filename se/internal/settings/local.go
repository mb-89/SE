package settings

import (
	"errors"
	"maps"
	"slices"

	"go.yaml.in/yaml/v3"

	"se/internal/api/phrase"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// LocalFile is the clone's own file: the editable tags. Git never takes it (files.Local).
const LocalFile = sio.LocalFile

// Tags reads the editable tags of se.local.yaml: name to the path as written. It holds nothing else (C11).
func Tags(x sio.IO) (map[string]string, []*msg.Refusal) {
	data, err := x.Files.Read(LocalFile)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, nil
	}
	only := "only components.<name>.editable: <path> (the per-clone tags)"
	if err != nil {
		return nil, []*msg.Refusal{msg.Refuse(errid.SettingsFileUnreadable, LocalFile+" cannot be read: "+err.Error(), LocalFile+
			" is readable", "check the file's rights; until then every component comes from its release")}
	}
	if x.VCS == nil { // the caller has no Git: the setup, which has it, refuses a tracked file
	} else if tracked, err := x.VCS.Tracked(LocalFile); err == nil && tracked {
		return nil, []*msg.Refusal{msg.Refuse(errid.SettingsLocalTracked, "Git tracks "+LocalFile,
			LocalFile+" is per clone and never committed: its paths are true on one machine only",
			"git rm --cached "+LocalFile+", add it to .gitignore, and commit that")}
	}
	var top map[string]any
	if err := yaml.Unmarshal(data, &top); err != nil {
		return nil, []*msg.Refusal{msg.Refuse(errid.SettingsFileForm, LocalFile+" is no YAML map: "+phrase.YAMLCause(err), LocalFile+
			" holds "+only, "fix the line the cause names in "+LocalFile)}
	}
	tags := map[string]string{}
	var probs []*msg.Refusal
	for _, k := range slices.Sorted(maps.Keys(top)) {
		if k != "components" {
			probs = append(probs, msg.Refuse(errid.SettingsLocalKey, LocalFile+" sets "+k, LocalFile+" holds "+only,
				"move "+k+" to "+ProjectFile+" (or set it for this chat with cfg set), and remove it from "+LocalFile))
			continue
		}
		comps, _ := top[k].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(comps)) {
			entry, _ := comps[name].(map[string]any)
			for _, f := range slices.Sorted(maps.Keys(entry)) {
				if f != "editable" {
					probs = append(probs, msg.Refuse(errid.SettingsLocalKey, LocalFile+": the entry "+name+" has the field "+f,
						LocalFile+" holds "+only,
						"set "+f+" of "+name+" in "+ProjectFile+", and remove it from "+LocalFile))
				}
			}
			p, ok := entry["editable"].(string)
			if !ok || p == "" {
				if _, has := entry["editable"]; has || len(entry) == 0 {
					probs = append(probs, msg.Refuse(errid.SettingsLocalPath, LocalFile+": the entry "+name+" has no path",
						"editable: <path> of the working copy", "write the path, or remove the entry "+name))
				}
				continue
			}
			tags[name] = p
		}
	}
	return tags, probs
}
