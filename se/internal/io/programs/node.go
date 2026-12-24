package programs

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

// The door to Node for the tool files of a project (TF2): Script runs one as a person does, Lines keeps one running and
// asks it.

// node is the program that runs a tool file.
const node = "node"

// Script: see sio.Programs.
func (r Real) Script(file string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	c, err := r.script(file, args)
	return handOver(c, err, stdin, stdout, stderr)
}

// script gives the command node <file> args for the file of the project.
func (r Real) script(file string, args []string) (*exec.Cmd, error) {
	if !filepath.IsLocal(filepath.FromSlash(file)) {
		return nil, &sio.Refused{Msg: file + " is no path inside the project"}
	}
	p, err := r.look(node)
	if err != nil {
		return nil, missing(node)
	}
	return r.command(node, p, append([]string{filepath.Join(r.Dir, filepath.FromSlash(file))}, args...), nil, false)
}

// saidLines is how many of the last lines on its error stream the error of a process that ended names.
const saidLines = 5

// Lines is a kept process of a tool file (sio.Lines): it starts at the first ask, answers one line for each line, and ends
// after Idle with no ask. On Windows a process holds its folder, and a person could not rename the project.
type Lines struct {
	Real Real
	File string
	Args []string
	Idle time.Duration

	turn sync.Mutex // held while the process works on a line
	mu   sync.Mutex // held for a moment only
	run  *running
	rest *time.Timer
	asks int // counts the asks, for the rest
}

// running is a process of Lines.
type running struct {
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	said *tail
}

// Ask gives the process one line and gives the line that it answers. A process that takes longer than limit is ended
// (*sio.Late). The next ask starts a new one.
func (l *Lines) Ask(line []byte, limit time.Duration) ([]byte, error) {
	begin := time.Now()
	l.turn.Lock()
	defer l.turn.Unlock()
	p, err := l.start()
	if err != nil {
		return nil, err
	}
	defer l.rests()
	t := time.AfterFunc(max(limit-time.Since(begin), 0), func() { _ = p.cmd.Process.Kill() })
	_, werr := p.in.Write(append(bytes.TrimRight(line, "\n"), '\n'))
	out, err := p.out.ReadBytes('\n')
	late := !t.Stop()
	if err == nil && werr == nil {
		return bytes.TrimSpace(out), nil
	}
	l.drop(p)
	end := p.end()
	if late {
		return nil, &sio.Late{Limit: limit}
	}
	why := "it ended with the exit code 0"
	if end != nil {
		why = "it ended: " + end.Error()
	}
	if s := p.said.String(); s != "" {
		why += "; it said: " + s
	}
	return nil, errors.New(why)
}

// start gives the process that runs, or starts one.
func (l *Lines) start() (*running, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.asks++
	if l.run != nil {
		return l.run, nil
	}
	c, err := l.Real.script(l.File, l.Args)
	if err != nil {
		return nil, err
	}
	in, err := c.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := c.StdoutPipe()
	if err != nil {
		return nil, err
	}
	p := &running{cmd: c, in: in, out: bufio.NewReaderSize(out, 1<<16), said: &tail{}}
	c.Stderr, c.WaitDelay = p.said, time.Second
	if err := c.Start(); err != nil {
		return nil, fmt.Errorf("%s does not start: %w", l.File, err)
	}
	l.run = p
	return p, nil
}

// rests lets the process end once no other ask came for Idle.
func (l *Lines) rests() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.run != nil && l.Idle > 0 {
		n := l.asks
		if l.rest != nil {
			l.rest.Stop()
		}
		l.rest = time.AfterFunc(l.Idle, func() {
			l.turn.Lock() // no ask works now
			defer l.turn.Unlock()
			l.mu.Lock()
			idle := l.asks == n
			l.mu.Unlock()
			if idle {
				l.quit()
			}
		})
	}
}

func (l *Lines) drop(p *running) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.run == p {
		l.run = nil
	}
}

// End ends the process after the answer that it works on.
func (l *Lines) End() {
	l.turn.Lock()
	defer l.turn.Unlock()
	l.quit()
}

// Kill ends the process at once: an ask that it works on gets the error of its end.
func (l *Lines) Kill() {
	l.mu.Lock()
	p := l.run
	l.mu.Unlock()
	if p != nil {
		_ = p.cmd.Process.Kill()
	}
	l.End()
}

// quitWait is how long the process may take to end once its input is closed.
const quitWait = 5 * time.Second

// quit closes the input of the process and waits for its end (l.turn held).
func (l *Lines) quit() {
	l.mu.Lock()
	p := l.run
	l.run = nil
	if l.rest != nil {
		l.rest.Stop()
	}
	l.mu.Unlock()
	if p == nil {
		return
	}
	_ = p.end()
}

// end closes the input of the process and waits for its end, or ends it.
func (p *running) end() error {
	_ = p.in.Close()
	t := time.AfterFunc(quitWait, func() { _ = p.cmd.Process.Kill() })
	defer t.Stop()
	_, _ = io.Copy(io.Discard, p.out)
	return p.cmd.Wait() // it waits for the error stream too
}

// tail keeps the end of an error stream, 8 KB at the least.
type tail struct {
	mu  sync.Mutex
	buf []byte
}

func (t *tail) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, b...)
	if len(t.buf) > 1<<14 {
		t.buf = append([]byte(nil), t.buf[len(t.buf)-1<<13:]...)
	}
	return len(b), nil
}

func (t *tail) lines() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.Split(strings.TrimSpace(string(t.buf)), "\n")
}

func (t *tail) String() string {
	ls := t.lines()
	return strings.TrimSpace(strings.Join(ls[max(len(ls)-saidLines, 0):], "\n"))
}

// last gives what the program said at its end: the line of a panic or a fatal error, else the last line that is not
// empty.
func (t *tail) last() string {
	ls := t.lines()
	for _, l := range ls {
		if strings.HasPrefix(l, "panic: ") || strings.HasPrefix(l, "fatal error: ") {
			return strings.TrimSpace(l)
		}
	}
	return strings.TrimSpace(ls[len(ls)-1])
}
