package state

import (
	"errors"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/resolve"
	"se/internal/settings"
)

// BeforeKey is the setting with the last commit before SE came into a project that was there already. Its files keep their
// own form: SE's rules of form find nothing in them. se new sets it.
const BeforeKey = "project.before"

// Starter writes the files of another element that an SE project lacks, in the project's folder, and gives the
// paths it wrote (CR-8 H2; none since Vale went, CR-13 #829).
type Starter func(f sio.Files) ([]string, error)

// New is `se new <name>` (F4): a new SE project in the folder <name>: a repository with a se.yaml that names it, a .gitignore
// that lists the machine-local files of C41's table, the files of the starters, and a first commit with the
// `SE-Version:` trailer. With no name, in a repository (an SE project or a foreign one), it writes only what is
// missing of an SE project there and commits nothing (CR-8 H2): the default branch takes no commit but the first
// (C02), so the person commits it. The agent may run it too: it passes on the person's ask (Q3, CR-9 K3).
func New(x sio.IO, args []string, starters ...Starter) cli.Answer {
	if len(args) == 0 {
		return here(x, starters)
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return cli.Refuse("se new takes one name", "se new <name>")
	}
	name := args[0]
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return cli.Refuse(name+" is not a folder name", "se new <name>, with a name and no path")
	}
	_, ferr := x.Files.Read(name)
	if _, err := x.Files.List(name); !errors.Is(err, sio.ErrNotFound) || !errors.Is(ferr, sio.ErrNotFound) {
		return cli.Refuse(name+" exists", "se new <name> with a new name")
	}
	g, err := x.VCS.New(name)
	if err != nil {
		return cli.Fail("cannot make the repository "+name+" ("+err.Error()+")", "se new "+name+" again")
	}
	fs, err := x.Files.In(name)
	var paths []string
	if err == nil {
		paths, err = missing(fs, name, "", starters)
	}
	if err != nil {
		return cli.Fail("cannot write the files of "+name+" ("+err.Error()+")", "remove "+name+", then se new "+name)
	}
	id, err := g.Commit("se new "+name, sio.Trailers{{Key: "SE-Version", Value: Version}, {Key: LookLine, Value: Here}}, paths)
	if err != nil {
		return cli.Fail("cannot commit in "+name+" ("+err.Error()+")", "commit "+strings.Join(paths, ", ")+" in "+name)
	}
	a := cli.Result("new SE project " + name + ": " + strings.Join(paths, ", ") + ", first commit " + id[:min(7, len(id))] +
		"; next: cd " + name)
	if InRepo(x.VCS) {
		a = a.Warn(name+" is a repository inside this one, which does not hold its files", "add "+name+"/ to .gitignore here, or move it out")
	}
	return a
}

// LookLine is the commit trailer that records from where a project looks again at what rests on a changed text (trc-002):
// a commit, or Here for the commit that says it. Git keeps the first one, so a later one moves nothing.
const (
	LookLine = "SE-Looks-From"
	Here     = "this commit"
)

// here is `se new` with no name: the missing files of an SE project in the repository of the call.
func here(x sio.IO, starters []Starter) cli.Answer {
	if !InRepo(x.VCS) {
		return cli.Refuse("not in a Git repository", "se new <name> makes a new project in a new folder")
	}
	before := ""
	if c, err := x.VCS.Head("HEAD"); err == nil {
		before = c.ID
	}
	paths, err := missing(x.Files, folder(x), before, starters)
	switch {
	case err != nil:
		return cli.Fail("cannot write the files of the project ("+err.Error()+")", "se new again")
	case len(paths) == 0:
		return cli.Result("SE project: nothing is missing")
	}
	them := "them"
	if len(paths) == 1 {
		them = "it"
	}
	old := ""
	if before != "" && slices.Contains(paths, projectFile) {
		old = "; the files of " + before[:min(7, len(before))] + " keep their own form (" + BeforeKey + ")"
	}
	return cli.Result("SE project: wrote " + strings.Join(paths, ", ") + "; commit " + them + old)
}

// folder gives the name of the repository's top folder, from the folder of the call and its path in the repository.
func folder(x sio.IO) string {
	top := path.Clean(filepath.ToSlash(x.Dir))
	if rel, err := x.Files.Rel(x.Dir); err == nil && rel != "." {
		top = strings.TrimSuffix(top, "/"+rel)
	}
	return path.Base(top)
}

// marked gives se.yaml with the key project:, which marks an SE project (sio.MarkOf), the project's name and the commit
// before SE came (BeforeKey), "" for none. What the file holds stays as it is: it can hold sections of other tools.
func marked(old []byte, name, before string) ([]byte, error) {
	text := string(old)
	if strings.TrimSpace(text) == "{}" {
		text = ""
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	v, err := yaml.Marshal(name)
	text += "project:\n  name: " + string(v)
	if before != "" && err == nil {
		v, err = yaml.Marshal(before) // an id of digits alone needs its quotes
		text += "  # SE came after this commit: the files that it holds keep their own form\n  before: " + string(v)
	}
	return []byte(text), err
}

// missing writes what the project name in f lacks: the key project: of se.yaml, the .gitignore with the machine-local
// files of C41 (a .gitignore there gets the lines it lacks), and the files of the starters. before is the commit before SE
// came, "" for a new project. It gives the paths it wrote.
func missing(f sio.Files, name, before string, starters []Starter) ([]string, error) {
	var paths []string
	if b, err := f.Read(projectFile); err == nil && sio.MarkOf(b) != sio.Marked || errors.Is(err, sio.ErrNotFound) {
		b, err := marked(b, name, before)
		if err == nil {
			err = f.Write(projectFile, b, settings.ModuleName)
		}
		if err != nil {
			return nil, err
		}
		paths = append(paths, projectFile)
	}
	old, err := f.Read(".gitignore")
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	have := strings.Split(strings.ReplaceAll(string(old), "\r\n", "\n"), "\n")
	var lack []string
	for _, l := range resolve.BuiltinTable().Local { // the local paths of the modules' owns: (MOD1.5)
		if !slices.Contains(have, l) {
			lack = append(lack, l)
		}
	}
	if len(lack) > 0 {
		text := string(old)
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		text += "# files SE keeps on this machine only; do not commit them\n" + strings.Join(lack, "\n") + "\n"
		if err := f.Write(".gitignore", []byte(text), owner); err != nil {
			return nil, err
		}
		paths = append(paths, ".gitignore")
	}
	for _, s := range starters {
		p, err := s(f)
		if err != nil {
			return nil, err
		}
		paths = append(paths, p...)
	}
	return paths, nil
}
