// Package part holds the parts of the Agent module (MOD1.12). Door runs in the program of the guard: the local door, which takes
// the hook events of the harness, and judges a tool call there. Run runs in the module host: all other work of a hook, the feed
// of the status band and the language server. It is a package of its own: the command line uses the agent package.
package part

import (
	"se/internal/agent/door"
	"se/internal/agent/statusbar"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/module"
	"se/internal/module/world"
)

// Commands is what the part needs of the command line, which answers the hook events of a session with the commands of
// the elements. The program that runs the part gives them.
type Commands struct {
	// IO gives the I/O modules of the workspace at top, as a command there has them.
	IO func(mem *files.Memory, env map[string]string, top string) sio.IO
	// Desk gives the desk of a project.
	Desk func() Desk
	// Prompt gives the text that SE adds to a prompt of the person in the chat; false: none. open gives the I/O modules of
	// the project.
	Prompt func(open func() sio.IO, chat, prompt string) (string, bool)
	// Used writes into the op log that the command name came in from source.
	Used func(x sio.IO, source, name string)
	// Passed writes into the op log that n tool calls passed with no verdict of the guard, because of cause.
	Passed func(x sio.IO, n int, cause string)
	// ReleaseDue gives, for one workspace, the question whether a release is due there (F7.e). It keeps what it read.
	ReleaseDue func() func(x sio.IO) (bool, error)
}

// Desk answers the start and the end of a session, a compaction and an edit in one project.
type Desk interface {
	Answer(x sio.IO, ev sio.Event) sio.Answer
}

// Run gives the part of the module host. The door runs in the program of the guard, and hands over what it does not judge.
func Run(c Commands, news func(h module.Host) func()) module.Part {
	return func(h module.Host) (func(), error) {
		x := world.Installation(h.Env)
		port := door.PortOf(h)
		above := &statusbar.Above{Files: x.Files, Path: x.Install + "/" + statusbar.FoldersFile, Door: port, Same: files.Same,
			Date: func() string { return install.Date(x) }, On: func() bool { return install.Installed(x) },
			News: news(h)}
		notes := c.bandNotes(h.Memory, h.Env, clock.Real{}, port)
		b, editors := c.bridge(h, above, notes), languageServer(h)
		if err := h.Take(door.Taker(b, editors.Route)); err != nil {
			return nil, err
		}
		band(h, notes, above)
		return editors.Close, nil
	}
}
