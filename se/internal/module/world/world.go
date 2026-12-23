// Package world gives the I/O modules of a workspace to the parts of the modules and to the programs, with the owned and
// the local paths of the modules (MOD1.5): one place says how SE reaches a project.
package world

import (
	"io/fs"
	"maps"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// Table gives the table of the modules built into SE. It never changes, and the start of each workspace asks for it many
// times: so a process keeps it in its memory mem. nil: it is read at each ask.
func Table(mem *files.Memory) resolve.Table {
	if mem == nil {
		return resolve.BuiltinTable()
	}
	t := mem.Beside("world.Table", func() any { return resolve.BuiltinTable() }).(resolve.Table)
	t.Owners = maps.Clone(t.Owners) // items adds its own paths to the owners of its files
	return t
}

// Disk gives the files of the repository at top, or of no repository when top is "", with the home folder and the
// installed SE (~/.se). mem is what the process remembers of the files; nil: nothing.
func Disk(mem *files.Memory, env map[string]string, top string) files.Real {
	home := sio.Home(env)
	owned := Table(mem)
	return files.Real{Root: top, Rules: files.Rules{NoRepo: top == "", Owners: files.Owners(owned.Owners), Local: owned.Local,
		Temp: sio.Temp(env), Install: sio.InstallDir(env), Home: home}, Clock: clock.Real{}, Memory: mem}
}

// Git gives the Git of the repository at top.
func Git(mem *files.Memory, top string) *vcs.Real {
	return &vcs.Real{Dir: top, Local: Table(mem).Local, Memory: mem}
}

// IO gives the I/O modules of the workspace at top but for the programs, and whether it is an SE project.
func IO(mem *files.Memory, env map[string]string, top string) (sio.IO, bool) {
	fs := Disk(mem, env, top)
	if !sio.IsProject(fs) {
		return sio.IO{}, false
	}
	return sio.IO{Files: fs, VCS: Git(mem, top), Clock: clock.Real{},
		Harness: harness.NewReal(top, env), Env: env, Dir: top}, true
}

// ModulesDir gives the folder of the installed modules of the user of env.
func ModulesDir(env map[string]string) string {
	return sio.InstallDir(env) + "/" + resolve.ModulesFolder
}

// Modules gives the files of that folder.
func Modules(env map[string]string) fs.FS { return files.Folder(ModulesDir(env)) }

// Installation gives the files of the installation of the user of env.
func Installation(env map[string]string) sio.IO {
	home := sio.Home(env)
	return sio.IO{Home: home, Install: sio.InstallDir(env),
		Files: files.Real{Root: home, Rules: files.Rules{Install: sio.InstallDir(env), Home: home}, Clock: clock.Real{}}}
}
