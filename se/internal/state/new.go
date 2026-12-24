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
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/io/vcs/gitwords"
	"se/internal/keep"
	"se/internal/keep/confirmed"
	"se/internal/process"
	"se/internal/resolve"
	"se/internal/settings/settingsfile"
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
// the new folder <name>. It needs no server: the answer offers a remote. The hooks of Git are SE's from then on, so that a push is checked with no session too. With no name, in a repository (an SE project or
// a foreign one), it writes only what is missing of an SE project there and commits nothing (CR-8 H2): the default
// branch takes no commit but the first (C02), so the person commits it. The agent may run it too: it passes on the
// person's ask (Q3, CR-9 K3).
func New(x sio.IO, args []string, starters ...Starter) cli.Answer {
	if len(args) == 0 {
		if !InRepo(x.VCS) && empty(x.Files) { // as with a name: the project is made in the empty folder, and has its name
			return Make(x, projectName(x), true, starters...)
		}
		return here(x, starters)
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return cli.Refuse(errid.CliUsage, "se new takes one name", "se new <name>")
	}
	inRepo := InRepo(x.VCS)
	if sentence(args[0]) {
		if inRepo || !empty(x.Files) {
			return cli.Refuse(errid.StateNewName, "this says what the project is for, and is no name: "+args[0], "se new <a short name>; then say to the agent what you want to build")
		}
		return create(x, projectName(x), true, args[0], starters)
	}
	mark, err := x.Files.Read(sio.ProjectFile)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return cli.Fail(errid.StateRead, "cannot tell whether this folder is an SE project ("+err.Error()+")", "se new "+args[0]+" again")
	}
	if err == nil && inRepo && sio.MarkOf(mark) != sio.Foreign {
		return cli.Refuse(errid.StateNewAlready, "this folder is an SE project already", "go on with se next; for another project, se new "+args[0]+" in another folder")
	}
	return Make(x, args[0], !inRepo && empty(x.Files), starters...)
}

// sentence says whether the person said what they want where a name goes: more words than a name has.
func sentence(name string) bool { return len(strings.Fields(name)) > 3 }

// Make is New for the project name: here, in the folder of the call, or in the new folder name.
func Make(x sio.IO, name string, here bool, starters ...Starter) cli.Answer {
	return create(x, name, here, "", starters)
}

// create is Make with the goal of the project in the words of the person, "" for none: the first commit keeps it.
func create(x sio.IO, name string, here bool, goal string, starters []Starter) cli.Answer {
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." || strings.TrimSpace(name) == "" {
		return cli.Refuse(errid.StateNewName, name+" is not a folder name", "se new <name>, with a name and no path")
	}
	if x.Identity != nil { // before anything is written: a project with no first commit helps nobody
		who, mail, err := x.Identity.Identity()
		if err != nil {
			return cli.Fail(errid.VcGit, "cannot read who you are from Git ("+err.Error()+")", "se new "+name+" again")
		}
		if who == "" || mail == "" {
			return cli.Refuse(errid.StateNewWho, "Git does not know who you are, so it cannot commit",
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
			return cli.Refuse(errid.StateNewTaken, name+" exists", "se new <name> with a new name")
		case !errors.Is(file, sio.ErrNotFound) || !errors.Is(folder, sio.ErrNotFound):
			why := file
			if errors.Is(file, sio.ErrNotFound) {
				why = folder
			}
			return cli.Fail(errid.StateRead, "cannot tell whether "+name+" exists ("+why.Error()+")", "se new "+name+" again")
		}
		if g, err = x.VCS.New(name); err == nil {
			fs, err = x.Files.In(name)
		}
	}
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot make the repository of "+name+" ("+err.Error()+")", "se new "+name+" again")
	}
	paths, err := missing(fs, name, starters, true)
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write the files of "+name+" ("+err.Error()+")", "se new, which writes what is missing")
	}
	message, says := "se new "+name, ""
	if goal != "" {
		message += "\n\nThe goal: " + goal
		says = "\nThe goal: " + goal + ". It goes into the need."
	}
	id, err := g.Commit(message, sio.Trailers{{Key: "SE-Version", Value: releases.This()}, {Key: LookLine, Value: Here}}, paths)
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot commit the files of "+name+" ("+err.Error()+")", "commit "+strings.Join(paths, ", "))
	}
	where, next := "in this folder", ""
	if !here {
		where, next = "in the new folder "+name, "; next: cd "+name
	}
	inside := !here && InRepo(x.VCS)
	x.VCS, x.Files = g, fs
	a := cli.Result("new SE project " + name + " " + where + ": " + strings.Join(paths, ", ") + ", first commit " + id[:min(7, len(id))] +
		next + says + "\n" + Choice(fs, g) + "\nThe work stays on this machine; " + RemoteOffer)
	if inside {
		a = a.Warn(name+" is a repository inside this one, which does not hold its files", "add "+name+"/ to .gitignore here, or move it out")
	}
	return withHooks(x, a)
}

// withHooks makes the hooks of Git in the project of x, and warns where the repository has its own.
func withHooks(x sio.IO, a cli.Answer) cli.Answer {
	v, _ := Read(x, Schema{releaseKey: "release"}, "").Get(releaseKey)
	branch, _ := v.Value.(string)
	if missing := SetHooks(x, branch); missing != "" {
		cause, remedy, _ := strings.Cut(missing, hooksRemedy)
		a = a.Warn(cause, remedy)
	}
	return a
}

// releaseKey is the setting with the name of the release branch.
const releaseKey = "release.branch"

// LookLine is the commit trailer that records from where a project looks again at what rests on a changed text (chk-027):
// a commit, or Here for the commit that says it. Git keeps the first one, so a later one moves nothing.
const (
	LookLine = "SE-Looks-From"
	Here     = "this commit"
)

// empty says whether the folder of f holds nothing of the person: no file, but for hidden ones such as the harness's own
// folder.
func empty(f sio.Files) bool {
	names, err := f.List(".")
	return errors.Is(err, sio.ErrNotFound) || err == nil && !slices.ContainsFunc(names, func(n string) bool { return !strings.HasPrefix(n, ".") })
}

// Choice says in one sentence which process the project has, and when the larger one comes.
func Choice(f sio.Files, g wstate.Git) string {
	model, err := Model(f, g)
	if err != nil || len(model) == 0 {
		return ""
	}
	if process.SizeOf(f, g) == process.Full {
		return fmt.Sprintf("process: full, %d steps in chapters with gates; it starts with se %s", len(model), model[0].ID)
	}
	return "process: small, " + strings.Join(ids(model), ", ") + "; SE proposes the full process, with chapters and gates, when the project outgrows it; it starts with se " + model[0].ID
}

// here is `se new` with no name: the missing files of an SE project in the repository of the call. A file that is there stays as it is, but for the lines that it lacks.
func here(x sio.IO, starters []Starter) cli.Answer {
	if !InRepo(x.VCS) {
		return cli.Refuse(errid.VcNoRepository, "not in a Git repository, and this folder is not empty", "se new <name> makes a new project in a new folder")
	}
	name := projectName(x)
	paths, err := missing(x.Files, name, starters, false)
	switch {
	case errors.Is(err, sio.ErrNoPlace):
		return cli.Refuse(errid.StateNewMark, "se new cannot add the key project: to se.yaml: "+err.Error(), "add the key project: to se.yaml by hand, and in it name: "+name)
	case err != nil:
		return cli.Fail(errid.StateWrite, "cannot write the files of the project ("+err.Error()+")", "se new again")
	}
	a := cli.Result("SE project: nothing is missing")
	if len(paths) > 0 {
		them := "them"
		if len(paths) == 1 {
			them = "it"
		}
		a.Result = "SE project: wrote " + strings.Join(paths, ", ") + "; commit " + them + "\n" + Choice(x.Files, x.VCS)
	}
	return withHooks(x, a)
}

// projectName gives the name of the repository's top folder, from the folder of the call and its path in the repository. A
// linked work tree has a name of its own, such as the one of a branch: there it is the name of the repository's main folder.
func projectName(x sio.IO) string {
	top := path.Clean(filepath.ToSlash(x.Dir))
	if rel, err := x.Files.Rel(x.Dir); err == nil && rel != "." {
		top = strings.TrimSuffix(top, "/"+rel)
	}
	common, linked := gitwords.Common(top, x.Files.Read)
	if !linked {
		return path.Base(top)
	}
	name := filepath.Base(common)
	if strings.HasPrefix(name, ".") { // .git; another name is the one of a bare repository
		name = filepath.Base(filepath.Dir(common))
	}
	return strings.TrimSuffix(name, ".git")
}

// mark gives the key project:, which marks an SE project (sio.MarkOf), with its name and its SE. What se.yaml holds stays as it is
// beside it: it can hold sections of other tools.
func mark(name string) ([]byte, error) {
	v, err := yaml.Marshal(name)
	if err != nil {
		return nil, err
	}
	return []byte("project:\n  name: " + string(v) + "  se: " + releases.This() + "\n"), nil
}

// missing writes what the project name in f lacks: the key project: of se.yaml, the .gitignore with the machine-local
// files of C41 (a .gitignore there gets the lines it lacks), and the files of the starters; a fresh project
// ignores what a test run makes too. It gives the paths it wrote.
func missing(f sio.Files, name string, starters []Starter, fresh bool) ([]string, error) {
	var paths []string
	if b, err := f.Read(projectFile); err == nil && sio.MarkOf(b) != sio.Marked || errors.Is(err, sio.ErrNotFound) {
		text, err := mark(name)
		if err == nil {
			err = confirmed.Change(f, projectFile, settingsfile.ModuleName, nil, confirmed.Step{Do: confirmed.DoAdd, Text: text})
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
		if err := keep.Replace(f, ".gitignore", owner, old, []byte(text)); err != nil {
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

// ids gives the ids of the steps.
func ids(model []Step) []string {
	out := make([]string, len(model))
	for i, s := range model {
		out[i] = s.ID
	}
	return out
}
