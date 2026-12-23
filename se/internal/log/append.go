// Package log is the Log element (LOG1): one log for every element. Each element's log lines reach it as
// log/append on the hub; it keeps them in one JetStream stream per workspace, one subject per session, on disk in
// the hub's store folder (LOG1.4). The local notes are one key-value bucket of the same hub (notes.go).
package log

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/msg"
)

// Name is the request this file answers.
const Name = "log/append"

// TimeFormat is the time of a line: the clock port's time in UTC with milliseconds (Q14, LOG1 open point 1).
const TimeFormat = "2006-01-02T15:04:05.000Z"

// StreamLimit is the size of a workspace's log stream: the oldest lines go past it, never by age (LOG1.4 L1).
const StreamLimit = hub.StreamMax

// StreamName is the stream of the log of workspace (LOG1.4 L1).
func StreamName(workspace string) string { return "LOG_" + workspace }

// NotesBucket is the key-value bucket of the local notes of workspace (LOG1.4 L4).
func NotesBucket(workspace string) string { return "notes_" + workspace }

// Subject is the subject of the log of session in the stream.
func Subject(session string) string { return "log." + session }

// Records names what the module keeps in workspace: the notes and the log.
func Records(workspace string) sio.RecordNames {
	return sio.RecordNames{Bucket: NotesBucket(workspace), Stream: StreamName(workspace), Subjects: []string{"log.>"}, MaxBytes: StreamLimit}
}

// OpenStream opens the log stream of workspace on the connection conn, or makes it (LOG1.4 L1).
func OpenStream(conn hub.Conn, workspace string) (hub.Stream, error) {
	return conn.Stream(StreamName(workspace), []string{"log.>"}, hub.StreamLimits{MaxBytes: StreamLimit})
}

// OpenNotes opens the notes bucket of workspace on the connection conn, or makes it: on disk (LOG1.4 L4).
func OpenNotes(conn hub.Conn, workspace string) (hub.Bucket, error) {
	return conn.Bucket(NotesBucket(workspace), hub.File)
}

// flat keeps one entry on one line: a tab or a line break in a field is written as its escape (ported from
// learn/oplog.go, op-log/1). A backslash is escaped too, so a read gives back the text it was given (LOG1.2).
var flat = strings.NewReplacer(`\`, `\\`, "\t", `\t`, "\n", `\n`, "\r", `\r`)

// Log is the Log element's append: it turns each log message into one line, one entry of its session's subject.
type Log struct {
	stream sio.Stream
	clock  sio.Clock

	mu   sync.Mutex       // one line at a time, so the file order is the time order
	lost map[string]*loss // per session: the lines not written since the last line written
}

// loss is the lines of a session that the stream did not take: the time of the first and their count.
type loss struct {
	since string
	n     int
}

// New gives the element on the log stream of its workspace and the clock port.
func New(stream sio.Stream, clock sio.Clock) *Log {
	return &Log{stream: stream, clock: clock, lost: map[string]*loss{}}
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

// Append writes the log message ask as one entry of its session's subject, and answers an empty answer. When lines of
// the session were lost before, a gap line comes first and the answer's text warns of them. A line the stream does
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
		if _, err := l.stream.Append(Subject(e.Session), gap); err != nil {
			return nil, l.refuse(e.Session, now, err)
		}
		delete(l.lost, e.Session)
		warn = "warning: " + text
	}
	if _, err := l.stream.Append(Subject(e.Session), Line(now, e)); err != nil {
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
	return msg.Refuse(errid.LogWrite,
		fmt.Sprintf("the log line of session %s was not written: %v", s, err),
		"each log line is kept by the hub's log stream",
		"start the hub again and check the room in its state folder (XDG_STATE_HOME, HOME or "+
			"LOCALAPPDATA); the next line written names the gap since "+g.since)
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

// session refuses a session name that is no subject token of the stream: only letters, digits, ".", "_" and "-", and
// no empty part between dots.
func session(s string) error {
	ok := s != "" && !strings.HasPrefix(s, ".") && !strings.HasSuffix(s, ".") && !strings.Contains(s, "..")
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-') {
			ok = false
		}
	}
	if ok {
		return nil
	}
	return msg.Refuse(errid.LogBadSession, fmt.Sprintf("the session %q is no subject of the log", s),
		"a session of letters, digits, \".\", \"_\" and \"-\"",
		"send the session id of the harness")
}

// checkAsk refuses an ask of the request name that is no message of the type want, or of another version than this
// se reads (Q5). what names the message the remedy asks for.
func checkAsk(name, want, what string, ask msg.Message) error {
	if got := msg.NameOf(ask); got != want {
		return msg.Refuse(errid.MsgType, fmt.Sprintf("%s got a %s message", name, got),
			"a "+want+" message", "send "+what+" on "+name)
	}
	if v, w := msg.StampOf(ask).V, msg.Version(want); v != 0 && v != w {
		return msg.Refuse(errid.MsgVersion, fmt.Sprintf("%s v%d is not the version this se reads (v%d)", want, v, w),
			fmt.Sprintf("%s with v %d", want, w),
			"update se on this machine, so that every process on the hub reads the same versions").See(msg.Contracts)
	}
	return nil
}

// stateRemedy is the remedy of a hub fault: the hub keeps the log and the notes in its store folder, in the state folder.
const stateRemedy = "check that the hub runs, and the room and rights of the state folder " +
	"(XDG_STATE_HOME, HOME or LOCALAPPDATA)"
