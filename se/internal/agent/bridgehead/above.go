package bridgehead

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/agent/typed"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	harnessio "se/internal/io/harness"
	"se/internal/msg"
)

// Above is what the route knows of a session in a folder above several projects (a cloud session with several repositories).
type Above struct {
	// Take hears the top folder of the repository in which a call of the session chat works; Last gives the last one, "" for
	// none.
	Take func(chat, top string)
	Last func(chat string) string
	// Below gives the projects below the folder. It reads the disk: only a typed command asks it.
	Below func(folder string) []sio.Checkout
	// Same says whether two names are of one folder.
	Same func(a, b string) bool
}

// project gives the place of the SE project below the folder cwd in which the session worked last. It reads nothing of the
// folder: a prompt asks it.
func (b Bridge) project(chat, cwd string) (Place, bool) {
	if b.Above == nil {
		return Place{}, false
	}
	top := b.Above.Last(chat)
	up := path.Dir(filepath.ToSlash(top))
	if top == "" || up != path.Clean(filepath.ToSlash(cwd)) && !b.Above.Same(up, cwd) {
		return Place{}, false
	}
	q, ok := b.At(top)
	return q, ok && q.Hub != nil && q.project()
}

// step gives the step context of the project in which the session works, at a prompt and at a start in the folder above it;
// "" for none. The first line names the project.
func (b Bridge) step(ev sio.Event) string {
	if ev.Kind != "prompt" && ev.Kind != "session-start" {
		return ""
	}
	q, ok := b.project(ev.Chat, ev.Cwd)
	if !ok {
		return ""
	}
	lines := guide(ev, q.Hub, q.Guide)
	if len(lines) == 0 {
		return ""
	}
	_, out, _ := harnessio.Real{}.Answer(sio.Answer{Event: ev.Kind,
		Context: join("[SE] the project "+path.Base(q.Top)+", in which this session worked last:", lines)})
	return out
}

// inWord names the project of a typed command: --in <project>. A person who types has no cd.
const inWord = "--in"

// typedAbove gives the place of a typed command of SE in the folder above the projects, and the event without the words that
// name the project; or the refusal that names the choices. A command of no project, and one that the agent does, stay with p.
func (b Bridge) typedAbove(ev sio.Event, p Place) (Place, sio.Event, *sio.Answer) {
	if b.Above == nil || ev.Kind != "typed-command" || !typed.Ours(ev.Name) || p.project() || p.InRepo != nil && p.InRepo() || !typed.Asks(ev.Name, p.Tools) {
		return p, ev, nil
	}
	ps := b.Above.Below(ev.Cwd)
	if !slices.ContainsFunc(ps, func(c sio.Checkout) bool { return c.SE }) {
		return p, ev, nil
	}
	words, name := cli.Fields(ev.Args), ""
	if i := slices.Index(words, inWord); i >= 0 && i+1 < len(words) {
		name = words[i+1]
		words = slices.Delete(words, i, i+2)
		ev.Args = cli.Join(words)
	} else {
		name, _ = sio.Pick(ps, ev.Cwd, b.Above.Last(ev.Chat), b.Above.Same)
	}
	if slices.ContainsFunc(ps, func(c sio.Checkout) bool { return c.Name == name }) {
		if q, ok := b.At(filepath.FromSlash(path.Join(filepath.ToSlash(ev.Cwd), name))); ok {
			return q, ev, nil
		}
	}
	return p, ev, &sio.Answer{Event: ev.Kind, Block: true, Reason: cli.RefusedLine(msg.Refuse(errid.CliProjectWhich,
		"this folder has the projects "+sio.Names(ps)+", and /"+ev.Name+" is for one of them", "",
		strings.TrimSpace("type /"+ev.Name+" "+ev.Args)+" "+inWord+" "+ps[0].Name+", with the name of the one you mean"))}
}
