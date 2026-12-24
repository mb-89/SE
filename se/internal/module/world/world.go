// Package world gives the I/O modules of a workspace to the parts of the modules and to the programs, with the owned and
// the local paths of the modules (MOD1.5): one place says how SE reaches a project.
package world

import (
	"io/fs"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// Disk gives the files of the repository at top, or of no repository when top is "", with the home folder and the
// installed SE (~/.se). mem is what the process remembers of the files; nil: nothing.
func Disk(mem filerules.Memory, env map[string]string, top string) files.Real {
	home := sio.Home(env)
	owned := resolve.BuiltinTable()
	return files.Real{Root: top, Rules: filerules.Rules{NoRepo: top == "", Owners: filerules.Owners(owned.Owners), Local: owned.Local,
		Temp: sio.Temp(env), Install: home + "/.se", Home: home}, Clock: clock.Real{}, Memory: mem}
}

// Git gives the Git of the repository at top.
func Git(mem filerules.Memory, top string) *vcs.Real {
	return &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local, Memory: mem}
}

// IO gives the I/O modules of the workspace at top but for the programs, and whether it is an SE project.
func IO(mem filerules.Memory, env map[string]string, top string) (doorset.IO, bool) {
	fs := Disk(mem, env, top)
	if !sio.IsProject(fs) {
		return doorset.IO{}, false
	}
	return doorset.IO{Files: fs, VCS: Git(mem, top), Clock: clock.Real{},
		Harness: harness.NewReal(top, env), Env: env, Dir: top}, true
}

// ModulesDir gives the folder of the installed modules of the user of env.
func ModulesDir(env map[string]string) string { return sio.Home(env) + "/.se/" + resolve.ModulesFolder }

// Modules gives the files of that folder.
func Modules(env map[string]string) fs.FS { return filerules.Folder(ModulesDir(env)) }

// Installation gives the files of the installation of the user of env.
func Installation(env map[string]string) doorset.IO {
	home := sio.Home(env)
	return doorset.IO{Home: home, Install: home + "/.se",
		Files: files.Real{Root: home, Rules: filerules.Rules{Install: home + "/.se", Home: home}, Clock: clock.Real{}}}
}
