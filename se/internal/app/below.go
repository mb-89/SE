package app

import (
	"bytes"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/state"
)

// part is what one project below the folder of the call does of a command.
type part struct {
	project checkout
	args    []string
	named   bool // a file of the call decided it: the paths of the call count from the folder of the call
}

// acts are the commands that are for one project and are no reading: from a folder above the projects they do nothing, for the
// guard of a project does not see a call from there. They name the way in.
func acts(args []string) bool {
	return slices.Contains([]string{"bench", "change", "config", "fits", "next", "note", "push", "raid", "release", "retro", "snapshot", "state",
		"step", "trace", "trust"}, args[0]) || args[0] == "cfg" && (len(args) < 2 || args[1] != "get")
}

// below gives the projects one folder down that answer the command args, in a folder that is no repository: a session with
// several repositories starts there. se status, and a check of all, are for each project; se check of files is for the
// projects that hold them. The answer is a refusal for an act, which is for one project. No parts and no answer: the command
// works where it stands, as in a project.
func below(x sio.IO, args []string) ([]part, *cli.Answer) {
	reads := slices.Contains([]string{"status", "check", "findings"}, args[0])
	if !reads && !acts(args) || x.At == nil || x.Files == nil || slices.ContainsFunc(args, cli.HelpWord) || state.InRepo(x.VCS) {
		return nil, nil
	}
	all := projectsBelow(x.Files)
	if !slices.ContainsFunc(all, func(c checkout) bool { return c.SE }) {
		return nil, nil // the flow's own word names its checkouts (state.FlowBelow)
	}
	if args[0] == "next" && slices.ContainsFunc(all, func(c checkout) bool { return hasFlow(x.Files, c.Name) }) {
		return nil, nil // se next names the flow of the checkouts and the command to go on with it (state.FlowBelow)
	}
	words := slices.ContainsFunc(args[1:], func(a string) bool { return !strings.HasPrefix(a, "-") })
	if args[0] == "check" && words {
		if ps := ofFiles(x, args, all); len(ps) > 0 {
			return ps, nil
		}
	} else if reads && (args[0] == "status" || !words) {
		var ps []part
		for _, c := range all {
			if c.SE || args[0] == "status" {
				ps = append(ps, part{project: c, args: args})
			}
		}
		return ps, nil
	}
	a := cli.Refuse(errid.CliProjectWhich, "this folder has the projects "+names(all)+", and se "+args[0]+" is for one of them",
		"cd "+all[0].Name+" && se "+args[0]+", with the folder of the one you mean")
	return nil, &a
}

// ofFiles gives the projects of ps that hold what args name, each with its own of them and with every other word.
func ofFiles(x sio.IO, args []string, ps []checkout) []part {
	of := func(a string) int {
		if a == "" || strings.HasPrefix(a, "-") || strings.ContainsAny(a, " \t\n") {
			return -1
		}
		p := path.Clean(filepath.ToSlash(x.Path(a)))
		return slices.IndexFunc(ps, func(c checkout) bool {
			top := path.Join(filepath.ToSlash(x.Dir), c.Name)
			return p == top || strings.HasPrefix(p, top+"/")
		})
	}
	var out []part
	for i, c := range ps {
		if !slices.ContainsFunc(args[1:], func(a string) bool { return of(a) == i }) {
			continue
		}
		mine := []string{args[0]}
		for _, a := range args[1:] {
			if at := of(a); at == i || at < 0 {
				mine = append(mine, a)
			}
		}
		out = append(out, part{project: c, args: mine, named: true})
	}
	return out
}

// each runs the parts ps, with the name of the project on each line of the answer, but for the files of one. It gives the
// highest exit code.
func each(ps []part, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	alone := len(ps) == 1 && ps[0].named
	code := 0
	for _, p := range ps {
		out, errs := stdout, stderr
		end := func() {}
		if !alone {
			o, e := &lines{to: stdout, name: p.project.Name + ": "}, &lines{to: stderr, name: p.project.Name + ": "}
			out, errs, end = o, e, func() { o.end(); e.end() }
		}
		if !p.project.SE && p.args[0] == "status" {
			fmt.Fprintln(out, "se-flow manages it")
			end()
			continue
		}
		y := x.At(x.Path(p.project.Name))
		y.Env = x.Env // with the chat of the call
		if p.named {
			y.Dir = x.Dir
		}
		code = max(code, Run(p.args, stdin, out, errs, y))
		end()
	}
	return code
}

// checkout is a project one folder down from a folder that is no repository: a cloud session with several repositories starts
// in such a folder.
type checkout struct {
	Name string
	SE   bool // an SE project; else one that se-flow manages alone
}

// hasFlow says whether the folder n of f has the tool of se-flow.
func hasFlow(f interface {
	List(dir string) ([]string, error)
}, n string) bool {
	names, err := f.List(path.Join(n, path.Dir(state.FlowTool)))
	return err == nil && slices.Contains(names, path.Base(state.FlowTool))
}

// projectsBelow gives the projects below the folder of f, by their names. It reads files and starts no program.
func projectsBelow(f interface {
	List(dir string) ([]string, error)
	Read(path string) ([]byte, error)
}) []checkout {
	var out []checkout
	for _, n := range sio.Below(f, func(string) bool { return true }) {
		in, err := f.List(n)
		if err != nil || !slices.Contains(in, ".git") { // a file, or a folder that is no checkout
			continue
		}
		b, err := f.Read(path.Join(n, sio.ProjectFile))
		if slices.Contains(in, sio.ProjectFile) && (err != nil || sio.MarkOf(b) != sio.Foreign) {
			out = append(out, checkout{n, true})
			continue
		}
		if hasFlow(f, n) {
			out = append(out, checkout{n, false})
		}
	}
	return out
}

// names gives the names of ps for a person.
func names(ps []checkout) string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return strings.Join(out, ", ")
}

// lines writes each line to the writer to, with the name before it.
type lines struct {
	to   io.Writer
	name string
	rest []byte // a line that has no end yet
}

func (l *lines) Write(b []byte) (int, error) {
	l.rest = append(l.rest, b...)
	for {
		i := bytes.IndexByte(l.rest, '\n')
		if i < 0 {
			return len(b), nil
		}
		line := string(l.rest[:i+1])
		if !strings.HasPrefix(line, l.name) { // se status names the project itself, mostly as its folder
			line = l.name + line
		}
		if _, err := io.WriteString(l.to, line); err != nil {
			return 0, err
		}
		l.rest = l.rest[i+1:]
	}
}

func (l *lines) end() {
	if len(l.rest) > 0 {
		_, _ = l.Write([]byte("\n"))
	}
}
