package bridgehead

import (
	"encoding/json"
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
	"se/internal/sentinel"
	"se/internal/sentinel/line"
)

// Above is what the route knows of a session in a folder above several projects (a cloud session with several repositories).
type Above struct {
	// Take hears the top folder of the repository in which a call of the session chat works; Last gives the last one, "" for
	// none.
	Take func(chat, top string)
	Last func(chat string) string
	// Below gives the projects below the folder. It reads the disk: only a call of se and a typed
	// command ask it.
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

// acts gives the projects for which the call ev runs se from a folder above them, by their top folders, and the call with that
// answer in it: the rules of these projects judge the call, and se does what the call says. A call of se that stands in a
// project is of that project already.
func (b Bridge) acts(ev sio.Event, env map[string]string) (tops []string, out sio.Event) {
	if b.Above == nil || ev.Kind != "pre-tool" {
		return nil, ev
	}
	if words, project, ok := toolOf(ev); ok {
		return b.toolActs(ev, words, project)
	}
	a, ok := Action(ev)
	if !ok {
		return nil, ev
	}
	last := b.Above.Last(ev.Chat)
	cs := sentinel.Calls(a, env)
	of := map[int]string{} // the project to put into the line, by the call
	for i, c := range cs {
		dir, ps := b.above(c.Dir)
		if c.Astray { // the sentinel cannot follow the cd: each project judges it
			dir, ps = b.above(ev.Cwd)
			tops = append(tops, below(dir, ps, func(string) bool { return true })...)
			continue
		}
		known := last
		if !c.Placed() || a.Tool != "bash" || ev.Chat == "" { // the answer cannot be put into this call, so se decides without the last one
			known = ""
		}
		act := cli.ActOf(c.Words, dir, ps, known, b.Above.Same)
		if act.Ask {
			continue
		}
		tops = append(tops, below(dir, ps, func(n string) bool { return slices.Contains(act.Projects, n) })...)
		if in, _ := cli.Options(c.Words); in == "" && len(act.Projects) == 1 && len(ps) > 1 {
			of[i] = act.Projects[0]
			b.Above.Take(ev.Chat, path.Join(dir, act.Projects[0]))
		}
	}
	if len(of) == 0 || a.Tool != "bash" {
		return tops, ev
	}
	i := -1
	l, _ := line.Of(a)
	text := line.WithProject(l, cs, func(line.Call) string { i++; return of[i] })
	return tops, withInput(ev, "command", text)
}

// above gives the folder of a call and the projects below it: none for a folder in a repository.
func (b Bridge) above(dir string) (string, []sio.Checkout) {
	dir = path.Clean(filepath.ToSlash(dir))
	if _, in := b.Holder(dir); in {
		return dir, nil
	}
	return dir, b.Above.Below(dir)
}

// below gives the top folders of the projects of SE in ps, below dir, that is says yes to by the name.
func below(dir string, ps []sio.Checkout, is func(name string) bool) (out []string) {
	for _, c := range ps {
		if c.SE && is(c.Name) {
			out = append(out, path.Join(dir, c.Name))
		}
	}
	return out
}

// toolOf gives the words of the command that a tool of SE's own server stands for, and the project that the call names.
func toolOf(ev sio.Event) (words []string, project string, ok bool) {
	i := strings.LastIndex(ev.Name, "__se_")
	if i < 0 || !strings.HasPrefix(ev.Name, "mcp__") || !strings.HasSuffix("_"+ev.Name[:i], "_se") { // another server
		return nil, "", false
	}
	var in struct {
		Project string `json:"project"`
	}
	_ = json.Unmarshal([]byte(ev.Args), &in)
	return strings.Split(ev.Name[i+len("__se_"):], "_"), in.Project, true
}

// toolActs is acts for a tool of SE's server. The server stands where the session started: above the projects, also when the
// shell went into one. With a project named the call is for that one; else, in the folder above, for the last one.
func (b Bridge) toolActs(ev sio.Event, words []string, project string) ([]string, sio.Event) {
	dir, ps := b.above(ev.Cwd)
	if h, in := b.Holder(dir); in && project != "" {
		dir = path.Dir(filepath.ToSlash(h.Top))
		ps = b.Above.Below(dir)
	}
	if project != "" {
		words = append([]string{cli.InOption, project}, words...)
	}
	act := cli.ActOf(words, dir, ps, b.Above.Last(ev.Chat), b.Above.Same)
	if act.Ask || len(act.Projects) != 1 {
		return nil, ev
	}
	b.Above.Take(ev.Chat, path.Join(dir, act.Projects[0]))
	return below(dir, ps, func(n string) bool { return slices.Contains(act.Projects, n) }), withInput(ev, "project", act.Projects[0])
}

// withInput gives the event with the value for the key of its tool's input.
func withInput(ev sio.Event, key, value string) sio.Event {
	in := map[string]any{}
	if json.Unmarshal([]byte(ev.Args), &in) != nil || in == nil || in[key] == value { // null: the tool refuses it
		return ev
	}
	in[key] = value
	b, _ := json.Marshal(in)
	ev.Args = string(b)
	return ev
}

// typedAbove gives the place of a typed command of SE in the folder above the projects, and the event without the words that
// name the project (cli.InOption; a person who types has no cd); or the refusal that names the choices. A command of no
// project, and one that the agent does, stay with p.
func (b Bridge) typedAbove(ev sio.Event, p Place) (Place, sio.Event, *sio.Answer) {
	if b.Above == nil || ev.Kind != "typed-command" || !typed.Asks(ev.Name, p.Tools) {
		return p, ev, nil
	}
	dir, ps := b.above(ev.Cwd)
	_, name, _ := strings.Cut(ev.Name, ":")
	args, in := cli.Fields(ev.Args), []string(nil)
	if i := slices.Index(args, cli.InOption); i >= 0 && i+1 < len(args) {
		in = slices.Clone(args[i : i+2])
		args = slices.Delete(args, i, i+2)
	}
	act := cli.ActOf(slices.Concat(in, strings.Fields(name), args), dir, ps, b.Above.Last(ev.Chat), b.Above.Same)
	if act.Ask {
		return p, ev, &sio.Answer{Event: ev.Kind, Block: true, Reason: cli.RefusedLine(msg.Refuse(errid.CliProjectWhich,
			"this folder has the projects "+strings.Join(act.Projects, ", ")+", and /"+ev.Name+" is for one of them", "",
			"type /"+strings.TrimSpace(ev.Name+" "+cli.Join(args))+" "+cli.InOption+" "+act.Projects[0]+", with the name of the one you mean"))}
	}
	if len(act.Projects) == 1 {
		if q, ok := b.At(filepath.FromSlash(path.Join(dir, act.Projects[0]))); ok {
			ev.Args = cli.Join(args)
			return q, ev, nil
		}
	}
	return p, ev, nil
}
