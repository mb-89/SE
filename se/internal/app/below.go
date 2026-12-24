package app

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	"se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/port"
	"se/internal/state"
	"se/internal/work/known"
)

// part is what one project below the folder of the call does of a command.
type part struct {
	project sio.Checkout
	args    []string
}

// below gives the projects one folder down that answer the command args, in a folder that is no repository: a session with
// several repositories starts there (cli.ActOf). in names the project, as the hook of the agent wrote it after the sentinel of
// that project judged the call. The words of a project are its own: a path counts from its top. alone: the command is for one
// project, and why says why this one. The answer is a refusal when nobody knows which. No parts and no answer: the command
// works where it stands, as in a project.
func below(x sio.IO, in string, args []string) (ps []part, alone bool, why string, asks *cli.Answer) {
	refuse := func(cause string, all []string, remedy string) (ps []part, alone bool, why string, asks *cli.Answer) {
		a := cli.Refuse(errid.CliProjectWhich, cause+strings.Join(all, ", ")+", and se "+args[0]+" is for one of them", remedy)
		return nil, false, "", &a
	}
	if x.At == nil || x.Files == nil || in == "" && !cli.Placed(args[0]) || state.InRepo(x.VCS) {
		if in != "" {
			a := cli.Refuse(errid.CliUsage, cli.InOption+" "+in+" in a folder that is not above projects", "se "+cli.Join(args))
			return nil, false, "", &a
		}
		return nil, false, "", nil
	}
	all := sio.ProjectsBelow(x.Files)
	words := args
	if in != "" {
		words = slices.Concat([]string{cli.InOption, in}, args)
	}
	act := cli.ActOf(words, x.Dir, all, "", files.Same)
	if act.Ask {
		first := act.Projects[0]
		return refuse("this folder has the projects ", act.Projects, "cd "+first+" && se "+args[0]+", with the folder of the one you mean")
	}
	for _, c := range all {
		if slices.Contains(act.Projects, c.Name) {
			ps = append(ps, part{c, cli.Within(args, x.Dir, c.Name, all)})
		}
	}
	alone = in != "" || act.Why != "" || len(ps) == 1 && args[0] != "status"
	return ps, alone, act.Why, nil
}

// each runs the parts ps, with the name of the project on each line of the answer, but for one alone. It gives the highest
// exit code.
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
			fmt.Fprintln(out, flowLine(queueOf(x, x.Path(p.project.Name))))
			end()
			continue
		}
		y := x.At(x.Path(p.project.Name))
		y.Env = x.Env // with the chat of the call
		code = max(code, Run(p.args, stdin, out, errs, y))
		end()
	}
	return code
}

// queueOf gives the queue of the repository at top; not known where the Git door of x reads no other repository.
func queueOf(x sio.IO, top string) known.Waiting {
	g, ok := gate.As[interface{ Of(dir string) port.Origins }](x.VCS, gate.Call{Thing: "vcs", Name: "Of"})
	if !ok {
		return known.Waiting{}
	}
	return known.SavedQueue(g.Of(top), x.Env, top)()
}

// flowLine is the status of a project that only se-flow manages, whose queue is w.
func flowLine(w known.Waiting) string {
	line := "se-flow manages it"
	if w.Read.IsZero() {
		return line + "; how much waits for you is not known here"
	}
	return fmt.Sprintf("%s; Q %d wait for you", line, len(w.Packages))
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
