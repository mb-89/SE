package log

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"time"

	"se/internal/msg"
)

// ReadName is the request read.go answers.
const ReadName = "log/read"

// Lines is a session's log as read: its entries in file order and the count of cut lines skipped.
type Lines struct {
	Entries []*msg.Log
	Cut     int
}

// unflat undoes the escapes of Line.
var unflat = strings.NewReplacer(`\\`, `\`, `\t`, "\t", `\n`, "\n", `\r`, "\r")

// Read answers log/read: the lines of a session's log that the filter matches, as log messages in file order. Each
// keeps the time (`at`) and source of its line. A gap line is a finding of the Log; when lines were cut, a last
// finding counts them (LOG1.2 R2 to R5).
func (l *Log) Read(ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("log/read got a %s message", msg.NameOf(ask)),
			Expectation: "a request message", Remedy: "send a request on log/read"}
	}
	if want := msg.Version("request"); r.V != 0 && r.V != want {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("request v%d is not the version this se reads (v%d)", r.V, want),
			Expectation: fmt.Sprintf("request with v %d", want),
			Remedy:      "update se on this machine, so that every process on the hub reads the same versions",
			Link:        msg.Contracts}
	}
	s := r.Session
	if v, ok := r.Args["session"].(string); ok && v != "" {
		s = v
	}
	if s == "" {
		return nil, &msg.Refusal{Cause: "log/read names no session", Expectation: "args.session, or the ask's session",
			Remedy: "name the session whose log to read"}
	}
	if err := session(s); err != nil {
		return nil, err
	}
	f, _ := r.Args["filter"].(string)
	match, err := parseFilter(f)
	if err != nil {
		return nil, err
	}
	ls, err := l.Lines(s)
	if err != nil {
		return nil, err
	}
	out := []msg.Message{}
	for _, e := range ls.Entries {
		if match(e) {
			out = append(out, e)
		}
	}
	if ls.Cut > 0 {
		last := ls.Entries
		at := ""
		if len(last) > 0 {
			at = last[len(last)-1].At
		}
		if at == "" {
			at = l.clock.Now().UTC().Format(TimeFormat)
		}
		e := &msg.Log{Stamp: msg.Stamp{At: at, Source: "log"}, Session: s, Kind: "finding",
			Text: fmt.Sprintf("%d cut log lines skipped", ls.Cut)}
		if match(e) {
			out = append(out, e)
		}
	}
	return out, nil
}

// Lines reads the log of session through the store. A missing log is refused with Q5.
func (l *Log) Lines(session string) (Lines, error) {
	l.mu.Lock()
	file, err := l.store.Read(session)
	l.mu.Unlock()
	if errors.Is(err, fs.ErrNotExist) {
		return Lines{}, &msg.Refusal{Cause: "no log of session " + session,
			Expectation: "a session that wrote to the log in this workspace",
			Remedy:      "name a session of this workspace; old logs may have been removed"}
	}
	if err != nil {
		return Lines{}, &msg.Refusal{Cause: fmt.Sprintf("the log of session %s cannot be read: %v", session, err),
			Expectation: "the log files in the state folder are readable",
			Remedy:      "check the state folder (XDG_STATE_HOME, HOME or LOCALAPPDATA) and its rights"}
	}
	return Parse(file), nil
}

// Parse reads the lines of a session's file. A line that starts with "#" is a comment. A line with fewer than five
// fields, or whose first field is no time, is the remnant of a cut write: it is skipped and counted. A gap line
// (source log, kind gap) becomes a finding of the Log. "-" is an empty field; escapes are undone.
func Parse(file string) Lines {
	var out Lines
	for _, line := range strings.Split(file, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 5 {
			out.Cut++
			continue
		}
		if _, err := time.Parse(TimeFormat, f[0]); err != nil {
			out.Cut++
			continue
		}
		for i := range f {
			if i < 4 && f[i] == "-" {
				f[i] = ""
			}
			f[i] = unflat.Replace(f[i])
		}
		e := &msg.Log{Stamp: msg.Stamp{At: f[0], Source: f[2]}, Session: f[1], Kind: f[3], Text: f[4]}
		for _, x := range f[5:] {
			switch k, v, _ := strings.Cut(x, "="); k {
			case "step":
				e.Step = v
			case "tokens":
				if n, err := strconv.Atoi(v); err == nil && n >= 0 {
					e.Tokens = &n
				}
			}
		}
		if e.Source == "log" && e.Kind == "gap" {
			e.Kind, e.Text = "finding", "gap: "+e.Text
		}
		out.Entries = append(out.Entries, e)
	}
	return out
}

// field gives the value of the field name of e for a filter term, and whether a term may use the name.
func field(name string) (func(e *msg.Log) string, bool) {
	switch name {
	case "time":
		return func(e *msg.Log) string { return e.At }, true
	case "source":
		return func(e *msg.Log) string { return e.Source }, true
	case "kind":
		return func(e *msg.Log) string { return e.Kind }, true
	case "text":
		return func(e *msg.Log) string { return e.Text }, true
	case "step":
		return func(e *msg.Log) string { return e.Step }, true
	case "tokens":
		return func(e *msg.Log) string {
			if e.Tokens == nil {
				return ""
			}
			return strconv.Itoa(*e.Tokens)
		}, true
	}
	return nil, false
}

// parseFilter reads the part of the filter language that log/read takes until IT3.1 is built (LOG1.2 R6): terms
// `name: value` and bare words, joined by "and". A value may hold "*"; a bare word is a part of the text; `since`
// keeps the lines at or after a time. Every other form is refused with Q5.
func parseFilter(f string) (func(*msg.Log) bool, error) {
	bad := func(why string) error {
		return &msg.Refusal{Cause: fmt.Sprintf("log/read cannot read the filter %q: %s", f, why),
			Expectation: "terms \"name: value\" or words, joined by \"and\"; names time, since, source, kind, " +
				"text, step, tokens; \"*\" as a wildcard",
			Remedy: "write the filter in that form; or, not, brackets and /regular expressions/ come with the " +
				"filter language (IT3)"}
	}
	var terms []func(*msg.Log) bool
	if strings.TrimSpace(f) == "" {
		return func(*msg.Log) bool { return true }, nil
	}
	if strings.ContainsAny(f, "()") {
		return nil, bad("brackets are not read yet")
	}
	for _, t := range splitAnd(f) {
		t = strings.TrimSpace(t)
		low := strings.ToLower(t)
		if t == "" || low == "or" || low == "not" || strings.HasPrefix(low, "not ") || strings.Contains(low, " or ") {
			return nil, bad("only \"and\" joins terms yet")
		}
		name, value, ok := strings.Cut(t, ":")
		if !ok {
			if strings.Contains(t, " ") {
				return nil, bad("two words need \"and\" between them")
			}
			w := strings.ToLower(t)
			terms = append(terms, func(e *msg.Log) bool { return strings.Contains(strings.ToLower(e.Text), w) })
			continue
		}
		name, value = strings.ToLower(strings.TrimSpace(name)), strings.TrimSpace(value)
		if value == "" {
			return nil, bad("the term " + name + " has no value")
		}
		if name == "since" {
			terms = append(terms, func(e *msg.Log) bool { return e.At >= value })
			continue
		}
		get, ok := field(name)
		if !ok {
			return nil, bad("no field " + name)
		}
		if len(value) > 1 && strings.HasPrefix(value, "/") && strings.HasSuffix(value, "/") {
			return nil, bad("regular expressions are not read yet")
		}
		re := wildcard(value)
		terms = append(terms, func(e *msg.Log) bool { return re.MatchString(get(e)) })
	}
	return func(e *msg.Log) bool {
		for _, t := range terms {
			if !t(e) {
				return false
			}
		}
		return true
	}, nil
}

// wildcard gives the pattern of a value: "*" is any text, every other character is itself, in any case.
func wildcard(v string) *regexp.Regexp {
	parts := strings.Split(v, "*")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	return regexp.MustCompile("(?is)^" + strings.Join(parts, ".*") + "$")
}

// splitAnd splits a filter at the word "and", in any case.
func splitAnd(f string) []string {
	var out []string
	words := strings.Fields(f)
	cur := []string{}
	for _, w := range words {
		if strings.EqualFold(w, "and") {
			out = append(out, strings.Join(cur, " "))
			cur = []string{}
			continue
		}
		cur = append(cur, w)
	}
	return append(out, strings.Join(cur, " "))
}
