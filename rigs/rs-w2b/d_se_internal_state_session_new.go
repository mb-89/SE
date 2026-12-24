diff --git a/se/internal/state/new.go b/se/internal/state/session/new.go
similarity index 69%
rename from se/internal/state/new.go
rename to se/internal/state/session/new.go
index 119b6ebc8..e529b699e 100644
--- a/se/internal/state/new.go
+++ b/se/internal/state/session/new.go

-package state
+package session
 
 import (
 	"errors"

 	"se/internal/cli"
 	"se/internal/errid"
 	sio "se/internal/io"
+	"se/internal/io/port"
 	"se/internal/io/releases"
 	"se/internal/io/vcs/gitwords"
 	"se/internal/keep"
 	"se/internal/process"
 	"se/internal/resolve"
 	"se/internal/settings/settingsfile"
+	"se/internal/state"
+	"se/internal/work/output"
 	wstate "se/internal/work/state"
 )
 
-// RemoteOffer says how the person puts the project on a server: SE needs none, and makes none by itself.
-const RemoteOffer = "to keep a copy on GitHub: gh repo create --private --source . --remote origin; or git remote add origin <address>; then se push"
-
 // Starter writes the files of another element that an SE project lacks, in the project's folder, and gives the
 // paths it wrote (CR-8 H2; none since Vale went, CR-13 #829).
 type Starter func(f sio.Files) ([]string, error)

 // person's ask (Q3, CR-9 K3).
 func New(x sio.IO, args []string, starters ...Starter) cli.Answer {
 	if len(args) == 0 {
-		if !InRepo(x.VCS) && empty(x.Files) { // as with a name: the project is made in the empty folder, and has its name
-			return Make(x, projectName(x), true, starters...)
+		if !state.InRepo(x.VCS) && state.Empty(x.Files) { // as with a name: the project is made in the empty folder, and has its name
+			return Make(x, projectName(x), true, "", starters...)
 		}
 		return here(x, starters)
 	}
 	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
 		return cli.Refuse(errid.CliUsage, "se new takes one name", "se new <name>")
 	}
-	inRepo := InRepo(x.VCS)
+	inRepo := state.InRepo(x.VCS)
 	if sentence(args[0]) {
-		if inRepo || !empty(x.Files) {
+		if inRepo || !state.Empty(x.Files) {
 			return cli.Refuse(errid.StateNewName, "this says what the project is for, and is no name: "+args[0], "se new <a short name>; then say to the agent what you want to build")
 		}
-		return create(x, projectName(x), true, args[0], starters)
+		return Make(x, projectName(x), true, args[0], starters...)
 	}
 	mark, err := x.Files.Read(sio.ProjectFile)
 	if err != nil && !errors.Is(err, sio.ErrNotFound) {

 	if err == nil && inRepo && sio.MarkOf(mark) != sio.Foreign {
 		return cli.Refuse(errid.StateNewAlready, "this folder is an SE project already", "go on with se next; for another project, se new "+args[0]+" in another folder")
 	}
-	return Make(x, args[0], !inRepo && empty(x.Files), starters...)
+	return Make(x, args[0], !inRepo && state.Empty(x.Files), "", starters...)
 }
 
 // sentence says whether the person said what they want where a name goes: more words than a name has.
 func sentence(name string) bool { return len(strings.Fields(name)) > 3 }
 
-// Make is New for the project name: here, in the folder of the call, or in the new folder name.
-func Make(x sio.IO, name string, here bool, starters ...Starter) cli.Answer {
-	return create(x, name, here, "", starters)
-}
-
-// create is Make with the goal of the project in the words of the person, "" for none: the first commit keeps it.
-func create(x sio.IO, name string, here bool, goal string, starters []Starter) cli.Answer {
+// Make is New for the project name: here, in the folder of the call, or in the new folder name. goal is that of the project in the words
+// of the person, "" for none: the first commit keeps it.
+func Make(x sio.IO, name string, here bool, goal string, starters ...Starter) cli.Answer {
 	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." || strings.TrimSpace(name) == "" {
 		return cli.Refuse(errid.StateNewName, name+" is not a folder name", "se new <name>, with a name and no path")
 	}

 	} else {
 		_, file := x.Files.Read(name)
 		_, folder := x.Files.List(name)
-		switch {
-		case file == nil || folder == nil:
+		if file == nil || folder == nil {
 			return cli.Refuse(errid.StateNewTaken, name+" exists", "se new <name> with a new name")
-		case !errors.Is(file, sio.ErrNotFound) || !errors.Is(folder, sio.ErrNotFound):
-			why := file
-			if errors.Is(file, sio.ErrNotFound) {
-				why = folder
 		}
+		for _, why := range []error{file, folder} {
+			if !errors.Is(why, sio.ErrNotFound) {
 				return cli.Fail(errid.StateRead, "cannot tell whether "+name+" exists ("+why.Error()+")", "se new "+name+" again")
 			}
+		}
 		if g, err = x.VCS.New(name); err == nil {
 			fs, err = x.Files.In(name)
 		}

 		message += "\n\nThe goal: " + goal
 		says = "\nThe goal: " + goal + ". It goes into the need."
 	}
-	id, err := g.Commit(message, sio.Trailers{{Key: "SE-Version", Value: releases.This()}, {Key: LookLine, Value: Here}}, paths)
+	id, err := g.Commit(message, sio.Trailers{{Key: "SE-Version", Value: releases.This()}, {Key: state.LookLine, Value: state.Here}}, paths)
 	if err != nil {
 		return cli.Fail(errid.VcGit, "cannot commit the files of "+name+" ("+err.Error()+")", "commit "+strings.Join(paths, ", "))
 	}

 		where, next = "in the new folder "+name, "; next: cd "+name
 	}
 	a := cli.Result("new SE project " + name + " " + where + ": " + strings.Join(paths, ", ") + ", first commit " + id[:min(7, len(id))] +
-		next + says + "\n" + Choice(fs, g) + "\nThe work stays on this machine; " + RemoteOffer)
-	if !here && InRepo(x.VCS) {
+		next + says + "\n" + Choice(fs, g) + "\nThe work stays on this machine; " + state.RemoteOffer)
+	if !here && state.InRepo(x.VCS) {
 		a = a.Warn(name+" is a repository inside this one, which does not hold its files", "add "+name+"/ to .gitignore here, or move it out")
 	}
 	return a
 }
 
-// LookLine is the commit trailer that records from where a project looks again at what rests on a changed text (chk-027):
-// a commit, or Here for the commit that says it. Git keeps the first one, so a later one moves nothing.
-const (
-	LookLine = "SE-Looks-From"
-	Here     = "this commit"
-)
-
-// empty says whether the folder of f holds nothing of the person: no file, but for hidden ones such as the harness's own
-// folder.
-func empty(f sio.Files) bool {
-	names, err := f.List(".")
-	return errors.Is(err, sio.ErrNotFound) || err == nil && !slices.ContainsFunc(names, func(n string) bool { return !strings.HasPrefix(n, ".") })
-}
-
 // Choice says in one sentence which process the project has, and when the larger one comes.
 func Choice(f sio.Files, g wstate.Git) string {
-	model, err := Model(f, g)
+	model, err := state.Model(f, g)
 	if err != nil || len(model) == 0 {
 		return ""
 	}

 
 // here is `se new` with no name: the missing files of an SE project in the repository of the call. A file that is there stays as it is, but for the lines that it lacks.
 func here(x sio.IO, starters []Starter) cli.Answer {
-	if !InRepo(x.VCS) {
+	if !state.InRepo(x.VCS) {
 		return cli.Refuse(errid.VcNoRepository, "not in a Git repository, and this folder is not empty", "se new <name> makes a new project in a new folder")
 	}
 	name := projectName(x)
 	paths, err := missing(x.Files, name, starters, false)
 	switch {
-	case errors.Is(err, sio.ErrNoPlace):
+	case errors.Is(err, port.ErrNoPlace):
 		return cli.Refuse(errid.StateNewMark, "se new cannot add the key project: to se.yaml: "+err.Error(), "add the key project: to se.yaml by hand, and in it name: "+name)
 	case err != nil:
 		return cli.Fail(errid.StateWrite, "cannot write the files of the project ("+err.Error()+")", "se new again")
 	}
-	a := cli.Result("SE project: nothing is missing")
-	if len(paths) > 0 {
+	if len(paths) == 0 {
+		return cli.Result("SE project: nothing is missing")
+	}
 	them := "them"
 	if len(paths) == 1 {
 		them = "it"
 	}
-		a.Result = "SE project: wrote " + strings.Join(paths, ", ") + "; commit " + them + "\n" + Choice(x.Files, x.VCS)
-	}
-	return a
+	return cli.Result("SE project: wrote " + strings.Join(paths, ", ") + "; commit " + them + "\n" + Choice(x.Files, x.VCS))
 }
 
 // projectName gives the name of the repository's top folder, from the folder of the call and its path in the repository. A

 	if err != nil {
 		return nil, err
 	}
-	return sio.AddKeys(old, "project:\n  name: "+string(v)+"  se: "+releases.This()+"\n")
+	return port.AddKeys(old, "project:\n  name: "+string(v)+"  se: "+releases.This()+"\n")
 }
 
 // missing writes what the project name in f lacks: the key project: of se.yaml, the .gitignore with the machine-local

 // ignores what a test run makes too. It gives the paths it wrote.
 func missing(f sio.Files, name string, starters []Starter, fresh bool) ([]string, error) {
 	var paths []string
-	if b, err := f.Read(projectFile); err == nil && sio.MarkOf(b) != sio.Marked || errors.Is(err, sio.ErrNotFound) {
+	if b, err := f.Read(sio.ProjectFile); err == nil && sio.MarkOf(b) != sio.Marked || errors.Is(err, sio.ErrNotFound) {
 		now, err := marked(b, name)
 		if err == nil {
-			err = keep.Replace(f, projectFile, settingsfile.ModuleName, b, now)
+			err = keep.Replace(f, sio.ProjectFile, settingsfile.ModuleName, b, now)
 		}
 		if err != nil {
 			return nil, err
 		}
-		paths = append(paths, projectFile)
+		paths = append(paths, sio.ProjectFile)
 	} else if err != nil {
 		return nil, err
 	}
-	var junk []string
 	old, err := f.Read(".gitignore")
 	if err != nil && !errors.Is(err, sio.ErrNotFound) {
 		return nil, err
 	}
-	have := strings.Split(strings.ReplaceAll(string(old), "\r\n", "\n"), "\n")
-	var lack []string
-	if fresh { // a new project: no test run of it may stand in the way of a checkpoint
-		for _, d := range wstate.Junk() {
-			junk = append(junk, d+"/")
-		}
-	}
-	for _, l := range resolve.BuiltinTable().Local { // the local paths of the modules' owns: (MOD1.5)
-		if !slices.Contains(have, l) {
-			lack = append(lack, l)
-		}
-	}
-	if len(lack) > 0 {
-		text := string(old)
-		if text != "" && !strings.HasSuffix(text, "\n") {
-			text += "\n"
-		}
-		text += "# files SE keeps on this machine only; do not commit them\n" + strings.Join(lack, "\n") + "\n"
-		if len(junk) > 0 {
-			text += "# files that a build or a test run makes\n" + strings.Join(junk, "\n") + "\n"
-		}
+	if text := ignoring(string(old), resolve.BuiltinTable().Local, fresh); text != string(old) { // the local paths of the modules' owns: (MOD1.5)
 		if err := keep.Replace(f, ".gitignore", owner, old, []byte(text)); err != nil {
 			return nil, err
 		}

 	return paths, nil
 }
 
-// ids gives the ids of the steps.
-func ids(model []Step) []string {
-	out := make([]string, len(model))
-	for i, s := range model {
-		out[i] = s.ID
+// ignoring gives the .gitignore old with the lines of local that it lacks, and in a fresh project with what a test run makes too.
+func ignoring(old string, local []string, fresh bool) string {
+	have := strings.Split(keep.LF(old), "\n")
+	lack := slices.DeleteFunc(slices.Clone(local), func(l string) bool { return slices.Contains(have, l) })
+	if len(lack) == 0 {
+		return old
+	}
+	if old != "" && !strings.HasSuffix(old, "\n") {
+		old += "\n"
+	}
+	old += "# files SE keeps on this machine only; do not commit them\n" + strings.Join(lack, "\n") + "\n"
+	if fresh { // no test run of a new project may stand in the way of a checkpoint
+		old += "# files that a build or a test run makes\n" + strings.Join(output.Junk(), "/\n") + "/\n"
 	}
-	return out
+	return old
 }
