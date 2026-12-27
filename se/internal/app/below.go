package app

import (
	"bytes"
	"io"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
)

// below gives the SE projects one folder down that answer the command args, by their folder: none when the call stands in
// a repository, when the command names a file or a step, whose project is another question, and for every other command.
func below(x sio.IO, args []string) []string {
	named := slices.ContainsFunc(args[1:], func(a string) bool { return !strings.HasPrefix(a, "-") })
	reads := args[0] == "status" || slices.Contains([]string{"check", "findings"}, args[0]) && !named
	if !reads || x.At == nil || x.Files == nil || slices.ContainsFunc(args, cli.HelpWord) || state.InRepo(x.VCS) {
		return nil
	}
	return projectsBelow(x)
}

// projectsBelow gives the folders of the SE projects one down from the folder of x.
func projectsBelow(x sio.IO) []string {
	return sio.Below(x.Files, func(n string) bool {
		names, err := x.Files.List(n)
		return err == nil && slices.Contains(names, sio.ProjectFile) && state.Mode(x.At(x.Path(n))) == "SE"
	})
}

// each runs the command args in each of the projects ps, with the name of the project on each line of its answer. It
// gives the highest exit code.
func each(args []string, ps []string, stdin io.Reader, stdout, stderr io.Writer, x sio.IO) int {
	code := 0
	for _, p := range ps {
		y := x.At(x.Path(p))
		y.Env = x.Env // with the chat of the call
		out, errs := &lines{to: stdout, name: p + ": "}, &lines{to: stderr, name: p + ": "}
		code = max(code, Run(args, stdin, out, errs, y))
		out.end()
		errs.end()
	}
	return code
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
		if _, err := io.WriteString(l.to, l.name+string(l.rest[:i+1])); err != nil {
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
