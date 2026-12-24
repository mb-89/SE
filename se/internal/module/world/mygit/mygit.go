// Package mygit opens Git for a workspace, with the local paths of the modules (MOD1.5). It stands apart from world, so that who
// needs the files of a project alone does not hang on the door of Git.
package mygit

import (
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// Real gives the Git of the repository at top.
func Real(mem *files.Memory, top string) *vcs.Real {
	return &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local, Memory: mem}
}

// Of is Real, for who asks for the port.
func Of(mem *files.Memory, top string) sio.VersionControl { return Real(mem, top) }
