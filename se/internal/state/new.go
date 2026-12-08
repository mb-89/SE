package state

import (
	"errors"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
)

// New is `se new <name>` (F4): a new SE project in the folder <name>: a repository with se.toml, a .gitignore
// that lists the machine-local files of C41's table, and a first commit with the `SE-Version:` trailer.
func New(x sio.IO, args []string) cli.Answer {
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
	g, err := x.Git.New(name)
	if err != nil {
		return cli.Fail("cannot make the repository "+name+" ("+err.Error()+")", "se new "+name+" again")
	}
	fs, err := x.Files.In(name)
	if err == nil {
		err = fs.Write(projectFile, Schema{}.render(nil), owner)
	}
	if err == nil {
		err = fs.Write(".gitignore", []byte("# machine-local files of SE (C41)\n"+strings.Join(files.Local(), "\n")+"\n"), owner)
	}
	if err != nil {
		return cli.Fail("cannot write the files of "+name+" ("+err.Error()+")", "remove "+name+", then se new "+name)
	}
	id, err := g.Commit("se new "+name, sio.Trailers{{Key: "SE-Version", Value: Version}}, []string{projectFile, ".gitignore"})
	if err != nil {
		return cli.Fail("cannot commit in "+name+" ("+err.Error()+")", "commit se.toml and .gitignore in "+name)
	}
	return cli.Result("new SE project " + name + ": se.toml, .gitignore, first commit " + id[:min(7, len(id))] + "; next: cd " + name)
}
