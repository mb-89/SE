// Package doorset holds all doors of SE together: what `se` main hands each element. A package that needs one door or two takes these, and
// not the whole set: then a change of another door does not reach it.
package doorset

import (
	"encoding/json"
	"fmt"
	"io/fs"

	sio "se/internal/io"
	"se/internal/io/vcport"
)

// IO is what `se` main hands each element: the real modules in use, the fakes in a test.
type IO struct {
	Files    sio.Files
	VCS      vcport.VersionControl
	Identity sio.Identity // the identity Git commits with; nil where the caller hands none
	Programs sio.Programs
	Harness  sio.Harness
	Clock    sio.Clock
	OS       sio.OS       // the OS door (C44); nil where the caller hands none
	Releases sio.Releases // the source of SE's releases (C22); nil where the caller hands none
	// Home is the person's home folder (the harness files, C23); Install is the installed SE in it (C01).
	Home, Install string
	// Own are the absolute folders of SE beside Install: its state, its settings and the runtime folder of its hub.
	Own []string
	// Modules is the folder of the installed modules beside SE's own (resolve.ReadInstalled); nil where the caller hands none.
	Modules fs.FS
	Env     map[string]string // the process environment: the harness module reads it, the sentinel expands it
	// Dir is the working folder of the call (absolute): the process's for a CLI call, the event's cwd for a hook.
	// "" takes a relative path from the repository root.
	Dir string
	// Temp is the system temp folder (absolute); "" where the caller hands none (the showcase then makes its
	// project in the working folder, C21 use 14).
	Temp string
	// At gives the modules of the repository that holds the folder dir (the working folder of a hook event, C39),
	// rooted at its top folder; nil keeps these.
	At func(dir string) IO
	// Folder gives the files port of any folder of the machine, and Repository its Git port: the places that a release goes to
	// (CK5.6). The folder is the root; it need not be there yet. nil where the caller hands none.
	Folder     func(dir string) sio.Files
	Repository func(dir string) vcport.VersionControl
	// Refused hears each door that a manifest does not name (se/internal/gate); nil: nobody does.
	Refused func(error)
	// Calls are the calls the elements offer each other (package api), built once by `se` main's app.
	Calls Calls
	// Copy is the folder of the copy of SE that runs (absolute): the folder above the folder of the se program. Its
	// tools/ holds the side tools' source (TL1.1 L3). CopyFiles is the files module of that folder; it writes only
	// the tool cache .build/tools/. "" and nil where the caller hands none.
	Copy      string
	CopyFiles sio.Files
	// Forge reads the issue that holds a yes of the person (a release); nil where the caller hands none.
	Forge sio.Asker
	// Hub is the machine's hub (HUB1.2): each element instance opens its port on it. nil where the caller hands none.
	Hub sio.Hub
	// Answers says whether something listens on a loopback port (the local door's port choice, AB1.5). nil: no
	// port answers, as on a test machine.
	Answers func(port int) bool
}

// Path gives a path as the call names it: see sio.At.
func (x IO) Path(p string) string { return sio.At(x.Dir, p) }

// Calls maps a call name ("E2.setting") to its function.
type Calls map[string]func(x IO, args json.RawMessage) (any, error)

// Call runs the call name of Calls, or answers sio.ErrNotImplemented where no element has registered it. A call gets the doors of the
// caller: the real ones in `se`, the fakes in a test.
func (x IO) Call(name string, args json.RawMessage) (any, error) {
	f, ok := x.Calls[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, sio.ErrNotImplemented)
	}
	return f(x, args)
}
