package state

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/settings"
	wstate "se/internal/work/state"
)

// RemoteOffer says how the person puts the project on a server: SE needs none, and makes none by itself.
const RemoteOffer = "to keep a copy on GitHub: gh repo create --private --source . --remote origin; or git remote add origin <address>; then se push"

// Starter writes the files of another element that an SE project lacks, in the project's folder, and gives the
// paths it wrote (CR-8 H2; none since Vale went, CR-13 #829).
type Starter func(f sio.Files) ([]string, error)

// New is `se new <name>` (F4): a new SE project with that name: a repository with a se.yaml that names it, a .gitignore that lists the
// machine-local files of C41's table, the files of the starters, and a first commit with the `SE-Version:` trailer. In
// an empty folder the project is made there, so an open session stays in its project; from any other folder it is made in
// the new folder <name>. It needs no server: the answer offers a remote. With no name, in a repository (an SE project or
// a foreign one), it writes only what is missing of an SE project there and commits nothing (CR-8 H2): the default
// branch takes no commit but the first (C02), so the person commits it. The agent may run it too: it passes on the
// person's ask (Q3, CR-9 K3).
func New(x sio.IO, args []string, starters ...Starter) cli.Answer {
	if len(args) == 0 {
		return here(x, starters)
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return cli.Refuse("cli.usage", "se new takes one name", "se new <name>")
	}
	inRepo := InRepo(x.VCS)
	mark, err := x.Files.Read(sio.ProjectFile)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail("state.read", "cannot tell whether this folder is an SE project ("+err.Error()+")", "se new "+args[0]+" again")
	}
	if err == nil && inRepo && sio.MarkOf(mark) != sio.Foreign {
		return cli.Refuse("state.new.already", "this folder is an SE project already", "go on with se next; for another project, se new "+args[0]+" in another folder")
	}
	return Make(x, args[0], !inRepo && empty(x.Files), starters...)
}

// Make is New for the project name: here, in the folder of the call, or in the new folder name.
func Make(x sio.IO, name string, here bool, starters ...Starter) cli.Answer {
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." || strings.TrimSpace(name) == "" {
		return cli.Refuse("state.new.name", name+" is not a folder name", "se new <name>, with a name and no path")
	}
	if x.Identity != nil { // before anything is written: a project with no first commit helps nobody
		who, mail, err := x.Identity.Identity()
		if err != nil {
			return cli.Fail("vc.git", "cannot read who you are from Git ("+err.Error()+")", "se new "+name+" again")
		}
		if who == "" || mail == "" {
			return cli.Refuse("state.new.who", "Git does not know who you are, so it cannot commit",
				`git config --global user.name "<your name>"; git config --global user.email "<your email>"; then se new `+name)
		}
	}
	var (
		g   sio.VersionControl
		fs  sio.Files
		err error
	)
	if here {
		g, fs, err = x.VCS, x.Files, x.VCS.Init("main")
	} else {
		_, file := x.Files.Read(name)
		_, folder := x.Files.List(name)
		switch {
		case file == nil || folder == nil:
			return cli.Refuse("state.new.taken", name+" exists", "se new <name> with a new name")
		case !errors.Is(file, sio.ErrNotFound) || !errors.Is(folder, sio.ErrNotFound):
			why := file
			if errors.Is(file, sio.ErrNotFound) {
				why = folder
			}
			return cli.Fail("state.read", "cannot tell whether "+name+" exists ("+why.Error()+")", "se new "+name+" again")
		}
		if g, err = x.VCS.New(name); err == nil {
			fs, err = x.Files.In(name)
		}
	}
	if err != nil {
		return cli.Fail("vc.git", "cannot make the repository of "+name+" ("+err.Error()+")", "se new "+name+" again")
	}
	paths, err := missing(fs, name, starters, true)
	if err != nil {
		return cli.Fail("state.write", "cannot write the files of "+name+" ("+err.Error()+")", "se new, which writes what is missing")
	}
	id, err := g.Commit("se new "+name, sio.Trailers{{Key: "SE-Version", Value: Version}, {Key: LookLine, Value: Here}}, paths)
	if err != nil {
		return cli.Fail("vc.git", "cannot commit the files of "+name+" ("+err.Error()+")", "commit "+strings.Join(paths, ", "))
	}
	where, next := "in this folder", ""
	if !here {
		where, next = "in the new folder "+name, "; next: cd "+name
	}
	a := cli.Result("new SE project " + name + " " + where + ": " + strings.Join(paths, ", ") + ", first commit " + id[:min(7, len(id))] +
		next + "\n" + Choice(fs) + "\nThe work stays on this machine; " + RemoteOffer)
	if !here && InRepo(x.VCS) {
		a = a.Warn(name+" is a repository inside this one, which does not hold its files", "add "+name+"/ to .gitignore here, or move it out")
	}
	return a
}

// LookLine is the commit trailer that records from where a project looks again at what rests on a changed text (trc-002):
// a commit, or Here for the commit that says it. Git keeps the first one, so a later one moves nothing. HereFor and the ID
// of a rule is the line of that rule alone: the project came first, and the rule asks only for what changed since.
const (
	LookLine = "SE-Looks-From"
	Here     = "this commit"
	HereFor  = Here + " for "
)

// empty says whether the folder of f holds nothing of the person: no file, but for hidden ones such as the harness's own
// folder.
func empty(f sio.Files) bool {
	names, err := f.List(".")
	return errors.Is(err, sio.ErrNotFound) || err == nil && !slices.ContainsFunc(names, func(n string) bool { return !strings.HasPrefix(n, ".") })
}

// Choice says in one sentence which process the project has, and when the larger one comes.
func Choice(f sio.Files) string {
	model, err := Model(f)
	if err != nil || len(model) == 0 {
		return ""
	}
	if process.SizeOf(f) == process.Full {
		return fmt.Sprintf("process: full, %d steps in chapters with gates; it starts with se %s", len(model), model[0].ID)
	}
	return "process: small, " + strings.Join(ids(model), ", ") + "; SE proposes the full process, with chapters and gates, when the project outgrows it; it starts with se " + model[0].ID
}

// here is `se new` with no name: the missing files of an SE project in the repository of the call.
func here(x sio.IO, starters []Starter) cli.Answer {
	if !InRepo(x.VCS) {
		return cli.Refuse("vc.no-repository", "not in a Git repository", "se new <name> makes a new project in a new folder")
	}
	name := projectName(x)
	paths, err := missing(x.Files, name, starters, false)
	switch {
	case errors.Is(err, sio.ErrNoPlace):
		return cli.Refuse("state.new.mark", "se new cannot add the key project: to se.yaml: "+err.Error(), "add the key project: to se.yaml by hand, and in it name: "+name)
	case err != nil:
		return cli.Fail("state.write", "cannot write the files of the project ("+err.Error()+")", "se new again")
	case len(paths) == 0:
		return cli.Result("SE project: nothing is missing")
	}
	them := "them"
	if len(paths) == 1 {
		them = "it"
	}
	return cli.Result("SE project: wrote " + strings.Join(paths, ", ") + "; commit " + them + "\n" + Choice(x.Files))
}

// projectName gives the name of the repository's top folder, from the folder of the call and its path in the repository. A
// linked work tree has a name of its own, such as the one of a branch: there it is the name of the repository's main folder.
func projectName(x sio.IO) string {
	top := path.Clean(filepath.ToSlash(x.Dir))
	if rel, err := x.Files.Rel(x.Dir); err == nil && rel != "." {
		top = strings.TrimSuffix(top, "/"+rel)
	}
	common, linked := vcs.Common(top, x.Files.Read)
	if !linked {
		return path.Base(top)
	}
	name := filepath.Base(common)
	if strings.HasPrefix(name, ".") { // .git; another name is the one of a bare repository
		name = filepath.Base(filepath.Dir(common))
	}
	return strings.TrimSuffix(name, ".git")
}

// marked gives se.yaml with the key project:, which marks an SE project (sio.MarkOf), and the project's name. What the
// file holds stays as it is: it can hold sections of other tools.
func marked(old []byte, name string) ([]byte, error) {
	v, err := yaml.Marshal(name)
	if err != nil {
		return nil, err
	}
	return sio.AddKeys(old, "project:\n  name: "+string(v))
}

// missing writes what the project name in f lacks: the key project: of se.yaml, the .gitignore with the machine-local
// files of C41 (a .gitignore there gets the lines it lacks), and the files of the starters; a fresh project
// ignores what a test run makes too. It gives the paths it wrote.
func missing(f sio.Files, name string, starters []Starter, fresh bool) ([]string, error) {
	var paths []string
	if b, err := f.Read(projectFile); err == nil && sio.MarkOf(b) != sio.Marked || errors.Is(err, sio.ErrNotFound) {
		b, err := marked(b, name)
		if err == nil {
			err = f.Write(projectFile, b, settings.ModuleName)
		}
		if err != nil {
			return nil, err
		}
		paths = append(paths, projectFile)
	} else if err != nil {
		return nil, err
	}
	var junk []string
	old, err := f.Read(".gitignore")
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	have := strings.Split(strings.ReplaceAll(string(old), "\r\n", "\n"), "\n")
	var lack []string
	if fresh { // a new project: no test run of it may stand in the way of a checkpoint
		for _, d := range wstate.Junk() {
			junk = append(junk, d+"/")
		}
	}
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
		if len(junk) > 0 {
			text += "# files that a build or a test run makes\n" + strings.Join(junk, "\n") + "\n"
		}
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
