// Package gate stands between a module and the doors to the outside world. A module names in its manifest (io:) each outside
// thing that it reads or writes, with one sentence that says what for. It gets the doors through this gate, so what the manifest
// says is what the module does: a call for a thing that is not named is refused.
package gate

import (
	"cmp"
	"errors"
	"path"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// Call is one call of a door: the outside thing that it is for, its name, whether it changes the thing, and what it is of, such as a path.
type Call struct {
	Thing, Name string
	Changes     bool
	Of          []string
}

// May says why a call may not be made, or nil.
type May func(Call) error

// Through gives x with each of its doors behind may.
func Through(x sio.IO, may May) sio.IO {
	at := placeOf(x)
	if x.Files != nil {
		x.Files = files{x.Files, may, at}
	}
	if x.CopyFiles != nil {
		x.CopyFiles = files{x.CopyFiles, func(c Call) error { c.Thing = installation; return may(c) }, at}
	}
	if x.VCS != nil {
		x.VCS = git{x.VCS, may}
	}
	if x.OS != nil {
		x.OS = system{x.OS, may}
	}
	if x.Programs != nil {
		x.Programs = programs{x.Programs, may}
	}
	if x.Harness != nil {
		x.Harness = chats{x.Harness, may}
	}
	if x.Forge != nil {
		x.Forge = forge{x.Forge, may}
	}
	if in := x.At; in != nil {
		x.At = func(dir string) sio.IO { return Through(in(dir), may) }
	}
	if in := x.Folder; in != nil {
		x.Folder = func(dir string) sio.Files { return files{in(dir), may, at} }
	}
	if in := x.Origin; in != nil {
		x.Origin = func(dir string) (string, error) {
			return ask(may, reads("Remotes", dir), func() (string, error) { return in(dir) })
		}
	}
	if in := x.Repository; in != nil {
		x.Repository = func(dir string) sio.VersionControl { return git{in(dir), may} }
	}
	return x
}

// Of gives the gate of the module with the names of its io:. A name that ends with " read-only" lets nothing change. told, when
// given, hears each refusal: the code behind may take one for "nothing is there".
func Of(module string, names map[string]string, told ...func(error)) May {
	return func(c Call) error {
		_, all := names[c.Thing]
		if _, reads := names[c.Thing+ReadOnly]; all || reads && !c.Changes {
			return nil
		}
		does := map[bool]string{false: "reads", true: "changes"}[c.Changes]
		no := msg.Refuse(errid.ModuleDoorUnnamed, "the module "+module+" "+does+" "+c.Thing+" ("+c.Name+"), and its manifest does not name it",
			"a module names each outside thing that it reads or changes", "report it: this is a fault of SE")
		for _, f := range told {
			f(no)
		}
		return no
	}
}

// Refused says whether err is the refusal of a gate, and not what the door itself says.
func Refused(err error) bool {
	var r *msg.Refusal
	return errors.As(err, &r) && r.ID == errid.ModuleDoorUnnamed
}

// For gives the module of SE the doors of x that its manifest names. x.Refused hears each refusal.
func For(module string, x sio.IO) sio.IO {
	ms, _ := resolve.Load(resolve.Builtin()) // none: the module gets no door
	var names map[string]string
	for _, m := range ms {
		if m.Element == module {
			names = m.IO
		}
	}
	if x.Refused == nil {
		return Through(x, Of(module, names))
	}
	return Through(x, Of(module, names, x.Refused))
}

// Files gives the module of SE the files f of the user of env, as far as its manifest names them. told hears each refusal.
func Files(module string, env map[string]string, f sio.Files, told func(error)) sio.Files {
	return For(module, sio.IO{Env: env, Files: f, Refused: told}).Files
}

// As gives the ability T that only the door of the real machine has, such as a lock that does not wait: through the gate, where
// the module may make the call c, and of a door with no gate too. ok is false where the door has none.
func As[T any](door any, c Call) (t T, ok bool) {
	if g, gated := door.(interface{ behind() (any, May) }); gated {
		inner, may := g.behind()
		if may(c) != nil {
			return t, false
		}
		return As[T](inner, c)
	}
	t, ok = door.(T)
	return t, ok
}

func (g git) behind() (any, May)    { return g.VersionControl, g.may }
func (g system) behind() (any, May) { return g.OS, g.may }

// ReadOnly ends the name of a thing that a module only reads.
const ReadOnly = " read-only"

// The outside things that a path or a program tells. The others are named where they are called.
const (
	project      = "project-files"
	installation = "installation"
	home         = "home-folder"
)

// place are the folders that tell what an absolute path is of.
type place struct{ install, home, temp string }

// placeOf takes them of x, or else of its environment.
func placeOf(x sio.IO) place {
	at := place{install: x.Install, home: cmp.Or(x.Home, sio.Home(x.Env)), temp: path.Clean(strings.ReplaceAll(cmp.Or(x.Temp, sio.Temp(x.Env)), `\`, "/"))}
	if at.install == "" && at.home != "" {
		at.install = at.home + "/.se"
	}
	return at
}

// thing gives the outside thing of the path p.
func (at place) thing(p string) string {
	switch p = path.Clean(strings.ReplaceAll(p, `\`, "/")); {
	case p == sio.ProjectFile:
		return "se-yaml"
	case at.install != "" && (p == at.install || strings.HasPrefix(p, at.install+"/")):
		return installation
	case strings.HasPrefix(p, at.temp+"/"): // on Windows it is in the home folder
		return project
	case at.home != "" && strings.HasPrefix(p, at.home+"/"):
		return home
	}
	return project
}

// program gives the outside thing of a program: the Go tool and the harness have a name of their own.
func program(name string) string {
	switch name {
	case "go":
		return "go"
	case "claude":
		return "harness"
	}
	return "programs"
}
