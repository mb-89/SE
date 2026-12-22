// Package log is the Log element (LOG1): one log for every element. Each element's log lines reach it as
// log/append on the hub; it writes one plain-text file per session in the user's state folder, outside the
// repository (LOG1 D1). The files are behind the door Store (se/internal/io/logfile).
package log

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/msg"
)

// Name is the request this file answers.
const Name = "log/append"

// Head is the first line of every session's file (the format of the lines, as op-log/1 had).
const Head = "# format: se-log/1"

// TimeFormat is the time of a line: the clock port's time in UTC with milliseconds (Q14, LOG1 open point 1).
const TimeFormat = "2006-01-02T15:04:05.000Z"

// Store is the door of the log files: Append adds one line and its line break to the file of a session in one
// write; a file that ends in a part line gets a line break first; a new file starts with Head.
type Store interface {
	Append(session, line string) error
	// Read gives the whole file of session; a missing file is fs.ErrNotExist.
	Read(session string) (string, error)
}

// flat keeps one entry on one line: a tab or a line break in a field is written as its escape (ported from
// learn/oplog.go, op-log/1). A backslash is escaped too, so a read gives back the text it was given (LOG1.2).
var flat = strings.NewReplacer(`\`, `\\`, "\t", `\t`, "\n", `\n`, "\r", `\r`)

// Log is the Log element's append: it turns each log message into one line of its session's file.
type Log struct {
	store Store
	clock sio.Clock

	mu   sync.Mutex       // one line at a time, so the file order is the time order
	lost map[string]*loss // per session: the lines not written since the last line written
}

// loss is the lines of a session that the store did not take: the time of the first and their count.
type loss struct {
	since string
	n     int
}

// New gives the element on the door store and the clock port.
func New(store Store, clock sio.Clock) *Log {
	return &Log{store: store, clock: clock, lost: map[string]*loss{}}
}

// Serve answers log/append and log/read on the port of the instance log until stop.
func (l *Log) Serve(p sio.HubPort) (stop func(), err error) {
	stopAppend, err := p.Answer(Name, l.Append)
	if err != nil {
		return nil, err
	}
	stopRead, err := p.Answer(ReadName, l.Read)
	if err != nil {
		stopAppend()
		return nil, err
	}
	return func() { stopAppend(); stopRead() }, nil
}

// AppendRaw reads a log message strictly from JSON, as the hub does, and appends it. A newer version, an unknown
// field or another type is refused with Q5 before anything is written.
func (l *Log) AppendRaw(data []byte) ([]msg.Message, error) {
	var e msg.Log
	if err := msg.DecodeInto(data, &e); err != nil {
		return nil, err
	}
	return l.Append(&e)
}

// Append writes the log message ask as one line of its session's file and answers an empty answer. When lines of
// the session were lost before, a gap line comes first and the answer's text warns of them. A line the store does
// not take is refused with Q5 and kept as a loss for the next line.
func (l *Log) Append(ask msg.Message) ([]msg.Message, error) {
	if err := checkAsk(Name, "log", "a log message", ask); err != nil {
		return nil, err
	}
	e := ask.(*msg.Log)
	if err := session(e.Session); err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.clock.Now().UTC().Format(TimeFormat)
	warn := ""
	if g := l.lost[e.Session]; g != nil {
		text := fmt.Sprintf("%d log lines not written since %s", g.n, g.since)
		gap := strings.Join([]string{now, e.Session, "log", "gap", text}, "\t")
		if err := l.store.Append(e.Session, gap); err != nil {
			return nil, l.refuse(e.Session, now, err)
		}
		delete(l.lost, e.Session)
		warn = "warning: " + text
	}
	if err := l.store.Append(e.Session, Line(now, e)); err != nil {
		return nil, l.refuse(e.Session, now, err)
	}
	return []msg.Message{&msg.Answer{Text: warn}}, nil
}

// refuse keeps a lost line of session and gives the refusal.
func (l *Log) refuse(s, now string, err error) error {
	g := l.lost[s]
	if g == nil {
		g = &loss{since: now}
		l.lost[s] = g
	}
	g.n++
	return &msg.Refusal{
		Cause:       fmt.Sprintf("the log line of session %s was not written: %v", s, err),
		Expectation: "each log line is written to its session's file in the state folder",
		Remedy: "make the state folder writable (XDG_STATE_HOME, HOME or LOCALAPPDATA); the next line written " +
			"names the gap since " + g.since,
	}
}

// Line gives the line of the entry e at the time now: time, session, source, kind, text, then step= and tokens=
// when set, separated by tabs (LOG1 D2). A field with no value is "-".
func Line(now string, e *msg.Log) string {
	fields := []string{now, e.Session, e.Source, e.Kind, e.Text}
	if e.Step != "" {
		fields = append(fields, "step="+e.Step)
	}
	if e.Tokens != nil {
		fields = append(fields, "tokens="+strconv.Itoa(*e.Tokens))
	}
	for i, f := range fields {
		if f == "" && i < 4 {
			f = "-"
		}
		fields[i] = flat.Replace(f)
	}
	return strings.Join(fields, "\t")
}

// session refuses a session name that is no file name: only letters, digits, ".", "_" and "-", and not "." or "..".
func session(s string) error {
	ok := s != "" && s != "." && s != ".."
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-') {
			ok = false
		}
	}
	if ok {
		return nil
	}
	return &msg.Refusal{Cause: fmt.Sprintf("the session %q is no file name", s),
		Expectation: "a session of letters, digits, \".\", \"_\" and \"-\"",
		Remedy:      "send the session id of the harness"}
}

// checkAsk refuses an ask of the request name that is no message of the type want, or of another version than this
// se reads (Q5). what names the message the remedy asks for.
func checkAsk(name, want, what string, ask msg.Message) error {
	if got := msg.NameOf(ask); got != want {
		return &msg.Refusal{Cause: fmt.Sprintf("%s got a %s message", name, got),
			Expectation: "a " + want + " message", Remedy: "send " + what + " on " + name}
	}
	if v, w := msg.StampOf(ask).V, msg.Version(want); v != 0 && v != w {
		return &msg.Refusal{Cause: fmt.Sprintf("%s v%d is not the version this se reads (v%d)", want, v, w),
			Expectation: fmt.Sprintf("%s with v %d", want, w),
			Remedy:      "update se on this machine, so that every process on the hub reads the same versions",
			Link:        msg.Contracts}
	}
	return nil
}

// stateRemedy is the remedy of a store fault: the files are in the state folder.
const stateRemedy = "check the state folder (XDG_STATE_HOME, HOME or LOCALAPPDATA) and its rights"
