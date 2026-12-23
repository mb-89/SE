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

// below gives the projects one folder down that answer the command args, in a folder that is no repository: a session with
// several repositories starts there. A file that the command names decides; se status, and a check of all, are for each
// project; any other act is for one, and why says why this one. The answer is a refusal when nobody knows which.
// No parts and no answer: the command works where it stands, as in a project.
func below(x sio.IO, args []string) (ps []part, why string, asks *cli.Answer) {
	if x.At == nil || x.Files == nil || cli.Anywhere(args[0]) || slices.Contains([]string{"hook", "hub", "mcp", "release-run"}, args[0]) ||
		slices.ContainsFunc(args, cli.HelpWord) || state.InRepo(x.VCS) {
		return nil, "", nil
	}
	all := projectsBelow(x.Files)
	if !slices.ContainsFunc(all, func(c checkout) bool { return c.SE }) {
		return nil, "", nil // the flow's own word names its checkouts (state.FlowBelow)
	}
	if ps = ofFiles(x, args, all); len(ps) == 1 || len(ps) > 1 && args[0] == "check" {
		return ps, "", nil
	} else if len(ps) > 1 {
		all = nil
		for _, p := range ps {
			all = append(all, p.project)
		}
		return nil, "", which(args[0], "the command names files of the projects ", all)
	}
	words := slices.ContainsFunc(args[1:], func(a string) bool { return !strings.HasPrefix(a, "-") })
	if args[0] == "status" || slices.Contains([]string{"check", "findings"}, args[0]) && !words {
		ps = nil
		for _, c := range all {
			if c.SE || args[0] == "status" {
				ps = append(ps, part{project: c, args: args})
			}
		}
		return ps, "", nil
	}
	if len(all) > 1 {
		return nil, "", which(args[0], "this folder has the projects ", all)
	}
	return []part{{project: all[0], args: args}}, "it is the only project here", nil
}

// which is the refusal of an act that is for one project, when nobody knows which of ps.
func which(command, cause string, ps []checkout) *cli.Answer {
	a := cli.Refuse(errid.CliProjectWhich, cause+names(ps)+", and se "+command+" is for one of them", "cd "+ps[0].Name+" && se "+command+", with the folder of the one you mean")
	return &a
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

// each runs the parts ps, with the name of the project on each line of the answer when there are several, or when the call
// is for all. It gives the highest exit code.
func each(ps []part, stdin io.Reader, stdout, stderr io.Writer, x sio.IO, alone bool) int {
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
		if tools, err := f.List(path.Join(n, path.Dir(state.FlowTool))); err == nil && slices.Contains(tools, path.Base(state.FlowTool)) {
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
