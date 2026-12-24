// Package part is the part of the Agent module (MOD1.12): the local door, which takes the hook events of the harness, and
// the feed of the status band. It is a package of its own: the command line uses the agent package.
package part

import (
	"se/internal/agent"
	"se/internal/agent/doors"
	"se/internal/agent/statusbar"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/msg"
)

// Commands is what the part needs of the command line, which answers the hook events of a session with the commands of
// the elements. The program that runs the part gives them.
type Commands struct {
	// IO gives the I/O modules of the workspace at top, as a command there has them.
	IO func(mem *files.Memory, env map[string]string, top string) sio.IO
	// Git opens the Git of the repository at top. Top gives the top folder of the repository that holds dir, or dir where none does;
	// known is false where git did not say it in time.
	Git func(mem *files.Memory, top string) sio.VersionControl
	Top func(mem *files.Memory, dir string) (top string, known bool)
	// Desk gives the desk of a project.
	Desk func() Desk
	// Prompt gives the text that SE adds to a prompt of the person in the chat; false: none. open gives the I/O modules of
	// the project.
	Prompt func(open func() sio.IO, chat, prompt string) (string, bool)
	// Used writes into the op log that the command name came in from source.
	Used func(x sio.IO, source, name string)
	// Passed writes into the op log that n tool calls passed with no verdict of the sentinel, because of cause.
	Passed func(x sio.IO, n int, cause string)
	// Foreign gives the judge of a call from a folder of no SE project.
	Foreign func(x sio.IO) func(a *msg.Action) *msg.Verdict
	// ReleaseDue gives, for one workspace, the question whether a release is due there (F7.e). It keeps what it read.
	ReleaseDue func() func(x sio.IO) (bool, error)
	// Mark reads the mark of the backlog on a page (F53.a).
	Mark doors.Reader
}

// Desk answers the start and the end of a session, a compaction and an edit in one project.
type Desk interface {
	Answer(x sio.IO, ev sio.Event) sio.Answer
	// Late gives what was found for the agent of the chat after the answers to its edits, once, with all that of each agent of it; "" for nothing.
	Late(chat, agent string, all bool) string
}

// Run gives the part. installed says whether this machine has an installed SE, and date gives the day of its commit (install). socket is that
// of the door, with the handle that the hub gave. The door opens last, for its first
// hook asks the sentinel, and closes first.
func Run(c Commands, installed func(x sio.IO) bool, date func(x sio.IO) string, socket *localdoor.Socket) host.Part {
	return func(h host.Host) (func(), error) {
		x := world.Installation(h.Env)
		x.Refused = h.Refused
		x = gate.For(agent.ModuleName, x)
		above := &statusbar.Above{Files: x.Files, Path: x.Install + "/" + statusbar.FoldersFile, Door: socket.Port, Same: files.Same,
			Date: func() string { return date(x) }, On: func() bool { return installed(x) },
			News: socket.News}
		forms := &formDoor{Address: socket.PageAddr}
		h.Each(func(_ string, hb sio.Hub) func() {
			p, err := hb.Port(agent.ModuleName)
			if err != nil {
				return nil
			}
			stop, err := forms.Serve(p)
			if err != nil {
				return nil
			}
			return stop
		})
		h.Last(func() (func(), error) {
			notes := c.bandNotes(files.Of(files.Of(h.Memory)), h.Env, clock.Real{}, socket.Port, date, h.Refused)
			stop, err := c.openDoor(h, socket, above, notes, forms.Page)
			band(h, notes, above) // after the door: the feed names the one that opened
			return stop, err      // the socket stays open: after a crash of the hub the next one gets it (core.Revive)
		})
		return func() {}, nil
	}
}
