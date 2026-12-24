package settings

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// This file writes the editable tags of se.local.yaml (ST1.7, F11.j): which folder of this machine stands for a component
// in this one clone. The tag is what a person typed, never what a committed file says.

// SetEditable tags the component in the folder path, absolute, as editable in the clone at root, and gives its name. written
// is the path as the tag shows it. A folder with no mark, a component that no list of the project names, and a
// se.local.yaml that Git tracks are refused, and nothing changes then.
func SetEditable(in sio.InRepo, root, path, written string) (string, *msg.Refusal) {
	x := in.Repo()
	remedy := "name the folder of a component, with its " + MarkFile + " (name: <its name>)"
	b, err := x.Files.Read(path + "/" + MarkFile)
	var mark struct {
		Name string `yaml:"name"`
	}
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return "", msg.Refuse(errid.SettingsComponentCopy, written+" holds no "+MarkFile, "the folder of a component on this machine", remedy)
	case err != nil:
		return "", msg.Refuse(errid.SettingsComponentCopy, written+" cannot be read: "+err.Error(), "a folder that SE can read", remedy)
	case yaml.Unmarshal(b, &mark) != nil || mark.Name == "":
		return "", msg.Refuse(errid.SettingsComponentCopy, MarkFile+" of "+written+" gives no name", "a "+MarkFile+" with name: <name>", remedy)
	}
	old, probs := readLocal(x)
	if len(probs) > 0 {
		return "", probs[0]
	}
	before, had := old[mark.Name]
	if err := writeTag(x, mark.Name, written); err != nil {
		return "", unwritten(err)
	}
	for _, p := range Editable(x, root).Refused {
		if had {
			_ = writeTag(x, mark.Name, before)
		} else {
			_ = writeTag(x, mark.Name, "")
		}
		if p.ID == errid.SettingsComponentUnused { // the tag went again, so the refusal does not send anybody to it
			p = msg.Refuse(p.ID, ProjectFile+" does not name "+mark.Name, "the project names each component that it uses",
				"write this line under components: in "+ProjectFile+", yourself in an editor, for no agent may:   "+mark.Name+`: {version: "^1.0"}; then the same command again`)
		}
		return "", p
	}
	return mark.Name, nil
}

// DropEditable takes the tag of the component name out of se.local.yaml. It says whether there was one. A file with no tag
// left goes.
func DropEditable(in sio.InRepo, name string) (bool, *msg.Refusal) {
	x := in.Repo()
	tags, probs := readLocal(x)
	if len(probs) > 0 {
		return false, probs[0]
	}
	if _, ok := tags[name]; !ok {
		return false, nil
	}
	if err := writeTag(x, name, ""); err != nil {
		return false, unwritten(err)
	}
	return true, nil
}

// Tags gives the editable tags of the clone: the name of each component, with its folder as the tag writes it.
func Tags(in sio.InRepo) (map[string]string, []*msg.Refusal) { return readLocal(in.Repo()) }

// On says whether the project has the component name switched on: the setting component.<name>.
func On(in sio.InRepo, name string) bool {
	b, _ := in.Repo().Files.Read(ProjectFile)
	es, _ := ParseProject(b)
	v := es["component."+name].Value
	return v != "off" && v != false
}

func unwritten(err error) *msg.Refusal {
	return msg.Refuse(errid.SettingsFileUnreadable, LocalFile+" cannot be written: "+err.Error(), LocalFile+" at the top of the project can be written",
		"check the rights of the folder, then the same command again")
}

// writeTag writes the tag of the component name; an empty path takes it out.
func writeTag(x sio.Repo, name, written string) error {
	tags, _ := readLocal(x)
	if tags == nil {
		tags = map[string]string{}
	}
	tags[name] = written
	entries := map[string]map[string]string{}
	for n, p := range tags {
		if p != "" {
			entries[n] = map[string]string{"editable": p}
		}
	}
	if len(entries) == 0 {
		err := x.Files.Remove(LocalFile, Owner)
		if errors.Is(err, sio.ErrNotFound) {
			return nil
		}
		return err
	}
	b, err := yaml.Marshal(map[string]any{"components": entries})
	if err != nil {
		return err
	}
	return x.Files.Write(LocalFile, b, Owner)
}

// RunOf gives the program and its first words that start the component in the folder dir, absolute, from the line run: of its
// section runme:, as its RUNME.cmd reads it. ok is false for a folder with no such section: it has only content.
func RunOf(in sio.InRepo, dir string) (words []string, ok bool, refused *msg.Refusal) {
	b, err := in.Repo().Files.Read(dir + "/" + ProjectFile)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, false, nil
	}
	bad := func(cause, remedy string) ([]string, bool, *msg.Refusal) {
		return nil, true, msg.Refuse(errid.SettingsComponentCopy, ProjectFile+" of "+dir+": "+cause, "a section runme: whose line run: is one program with its first words", remedy)
	}
	var top struct {
		Runme *struct {
			Run string `yaml:"run"`
		} `yaml:"runme"`
	}
	if err == nil {
		err = yaml.Unmarshal(b, &top)
	}
	switch {
	case err != nil:
		return bad(firstLine(err), "repair the file")
	case top.Runme == nil:
		return nil, false, nil
	case strings.TrimSpace(top.Runme.Run) == "":
		return bad("the section runme: has no line run:", "add run: with the command of the tool")
	}
	for i, w := range strings.Fields(top.Runme.Run) {
		rest, here := strings.CutPrefix(w, "$here")
		if strings.ContainsAny(rest, "$`\"'\\") || here && rest != "" && rest[0] != '/' {
			return bad("SE cannot read the word "+strconv.Quote(w)+" of run:", "write each word plainly, and a path of the folder with $here")
		}
		if here {
			w = filepath.ToSlash(filepath.Clean(filepath.FromSlash(dir) + filepath.FromSlash(rest)))
		}
		if i == 0 && strings.Contains(w, "=") {
			return bad("run: begins with "+strconv.Quote(w)+", which is no program", "begin run: with the program")
		}
		words = append(words, w)
	}
	return words, true, nil
}
