// Package oplog writes and reads the operation log of a project (C06). It stands apart from the retro, because the state of the steps
// writes the log at each start of a session and needs nothing else of Learn.
package oplog

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
)

const (
	Path       = ".se/op.log"
	logFormat  = "op-log/1"
	formatLine = "# format: "
)

// flat keeps one entry on one line: a tab or a line break in a field is written as its escape.
var flat = strings.NewReplacer("\t", `\t`, "\n", `\n`, "\r", `\r`)

// Log appends one line to the operation log (C06): the time (ISO 8601 UTC), the source, the operation, the result
// and any details ("findings=1"), separated by tabs. It appends through files.append (C36) and never rewrites the
// log; a new log starts with its format line. E2, E4 and E6 log through Log; nothing else writes the log. The
// caller goes on when Log fails, and reports the finding Log gives: the warning chk-039 (C05) with the time
// of the first line not written, which the next `se state` shows (C06 error 1). The next line written gives the
// finding that closes it, after a gap line that names it.
func Log(x sio.IO, source, operation, result string, details ...string) ([]api.Finding, error) {
	now := x.Clock.Now().UTC().Format(time.RFC3339)
	gaps := unwritten(x)
	var lines [][]string
	for _, cause := range gaps {
		lines = append(lines, []string{now, gapSource, gapOperation, "lines not written", cause})
	}
	err := write(x, append(lines, append([]string{now, source, operation, result}, details...))...)
	switch {
	case err != nil:
		remedy := "make " + Path + " a file SE can append to"
		var nw api.Newer
		if errors.As(err, &nw) {
			_, _, remedy = nw.Refusal()
		}
		return []api.Finding{{Rule: unwrittenRule, Path: Path, Severity: "warning",
			Cause: "op-log not written since " + now + " (" + err.Error() + ")", Remedy: remedy}}, err
	case len(gaps) > 0:
		return []api.Finding{api.Closed(unwrittenRule, Path)}, nil
	}
	return nil, nil
}

// unwrittenRule is the rule of the finding of a log that cannot be written (C06 error 1).
const unwrittenRule = string(errid.LogGap)

// gapSource and gapOperation name a gap line: the log was not written before it (C06 error 1).
const (
	gapSource    = ModuleName
	gapOperation = "op-log gap"
)

// unwritten gives the cause of each open chk-039 finding (E6, C05): the log has lines that were not written.
func unwritten(x sio.IO) []string {
	var fs []struct{ Cause string }
	if Into(x, "E6.open_findings", `{"rule": "`+unwrittenRule+`"}`, &fs) != nil {
		return nil
	}
	var out []string
	for _, f := range fs {
		out = append(out, f.Cause)
	}
	return out
}

// Into makes the call name with args and reads its result into out, through JSON.
func Into(x sio.IO, name, args string, out any) error {
	r, err := api.Call(x, name, json.RawMessage(args))
	if err != nil {
		return err
	}
	b, _ := json.Marshal(r)
	return json.Unmarshal(b, out)
}

// Setting gives the value of a setting in the project, and the scope that set it.
func Setting(x sio.IO, key string) (value any, scope string) {
	var v struct {
		Value any
		Scope string
	}
	_ = Into(x, "E2.setting", `{"key": "`+key+`", "release": true}`, &v) // a value always comes
	return v.Value, v.Scope
}

// Lines gives the lines of the log; none when there is no log. A log in a newer major format is refused
// (api.Newer, C41 use 2); an older one, or one with no format line, is read as it is.
func Lines(x sio.IO) ([]string, error) {
	b, err := x.Files.Read(Path)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	}
	ls := strings.Split(keep.LF(string(b)), "\n")
	if err := checkFormat(ls[0]); err != nil {
		return nil, err
	}
	return ls, nil
}

// checkFormat checks the first line of the log: a format line of a newer major format is refused (C41 use 2).
func checkFormat(first string) error {
	if f, ok := strings.CutPrefix(first, formatLine); ok {
		if err := api.CheckFormat(strings.TrimSpace(f), logFormat); err != nil {
			return fmt.Errorf("%s: %w", Path, err)
		}
	}
	return nil
}

// write appends lines of fields to the log; a new log gets the format line first, made in one step with the file
// (C41). It reads only the log's first line. A log in a newer major format is not written (C41 use 2).
func write(x sio.IO, add ...[]string) error {
	first, err := x.Files.Head(Path, formatLine+logFormat, ModuleName)
	if err == nil {
		err = checkFormat(first)
	}
	if err != nil {
		return err
	}
	for _, fields := range add {
		for i, f := range fields {
			fields[i] = flat.Replace(sio.NoLogin(f)) // git gives a hook the whole address of a push
		}
		if err := x.Files.Append(Path, strings.Join(fields, "\t"), ModuleName); err != nil {
			return err
		}
	}
	return nil
}

// LogCall is the call E9.log: {"source", "operation", "result"} and any other fields as details. It gives the
// findings of Log for the caller to report.
func LogCall(x sio.IO, args json.RawMessage) ([]api.Finding, error) {
	var a map[string]any
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	take := func(k string) string {
		s, _ := a[k].(string)
		delete(a, k)
		return s
	}
	source, op, result := take("source"), take("operation"), take("result")
	if source == "" || op == "" || result == "" {
		return nil, errors.New("log needs a source, an operation and a result")
	}
	var details []string
	for k, v := range a {
		details = append(details, fmt.Sprintf("%s=%v", k, v))
	}
	slices.Sort(details)
	return Log(x, source, op, result, details...)
}

// transcriptDetail names the transcript of a chat in the line of its session start (C39: the chats of the project
// lie next to it).
const transcriptDetail = "transcript="

// TranscriptDetail is the detail of a session start line that names the chat's transcript p.
func TranscriptDetail(p string) string { return transcriptDetail + p }

// Transcripts gives the transcripts that the session starts in the lines name, in their order.
func Transcripts(lines []string) []string {
	var out []string
	for _, l := range lines {
		for _, f := range strings.Split(l, "\t") {
			if p, ok := strings.CutPrefix(f, transcriptDetail); ok {
				out = append(out, p)
			}
		}
	}
	return out
}
