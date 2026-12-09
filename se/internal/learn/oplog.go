// Package learn is E9 Learning.
package learn

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/api"
	sio "se/internal/io"
)

const (
	opLogPath   = ".se/op.log"
	opLogFormat = "op-log/1"
	formatLine  = "# format: "
	owner       = "E9 Learning"
)

// flat keeps one entry on one line: a tab or a line break in a field is written as its escape.
var flat = strings.NewReplacer("\t", `\t`, "\n", `\n`, "\r", `\r`)

// Log appends one line to the operation log (C06): the time (ISO 8601 UTC), the source, the operation, the result
// and any details ("findings=1"), separated by tabs. It appends through files.append (C36) and never rewrites the
// log; a new log starts with its format line. E2, E4 and E6 log through Log; nothing else writes the log. The
// caller goes on when Log fails, and reports the finding Log gives: the critical finding se-003 (C05) with the time
// of the first line not written, which the next `se state` shows (C06 error 1). The next line written gives the
// finding that closes it, after a gap line that names it: the log cannot confirm a write made in the gap (Confirms).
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
		remedy := "make " + opLogPath + " a file SE can append to"
		var nw api.Newer
		if errors.As(err, &nw) {
			_, remedy = nw.Refusal()
		}
		return []api.Finding{{Rule: unwrittenRule, Path: opLogPath, Severity: "critical",
			Cause: "op-log not written since " + now + " (" + err.Error() + ")", Remedy: remedy}}, err
	case len(gaps) > 0:
		return []api.Finding{api.Closed(unwrittenRule, opLogPath)}, nil
	}
	return nil, nil
}

// unwrittenRule is the rule of the finding of a log that cannot be written (C06 error 1).
const unwrittenRule = "se-003"

// gapSource and gapOperation name a gap line: the log was not written before it (C06 error 1).
const (
	gapSource    = "learn"
	gapOperation = "op-log gap"
)

// unwritten gives the cause of each open se-003 finding (E6, C05): the log has lines that were not written.
func unwritten(x sio.IO) []string {
	r, err := api.Call(x, "E6.open_findings", json.RawMessage(`{"rule": "`+unwrittenRule+`"}`))
	if err != nil {
		return nil
	}
	b, _ := json.Marshal(r)
	var fs []struct{ Cause string }
	_ = json.Unmarshal(b, &fs)
	var out []string
	for _, f := range fs {
		out = append(out, f.Cause)
	}
	return out
}

// Confirms says whether the log confirms that data is the file p as `se config` last wrote it (C04). gap says that
// it cannot tell: lines were not written since that write (C06 error 1), so the se-003 finding is open or a gap
// line follows it.
func Confirms(x sio.IO, p string, data []byte) (ok, gap bool) {
	h, gap, err := last(x, p)
	if h == SHA256(data) {
		return true, false
	}
	return false, gap || err != nil || len(unwritten(x)) > 0
}

// logLines gives the lines of the log; none when there is no log. A log in a newer major format is refused
// (api.Newer, C41 use 2); an older one, or one with no format line, is read as it is.
func logLines(x sio.IO) ([]string, error) {
	b, err := x.Files.Read(opLogPath)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	}
	ls := strings.Split(string(b), "\n")
	if f, ok := strings.CutPrefix(ls[0], formatLine); ok {
		if err := api.CheckFormat(strings.TrimSpace(f), opLogFormat); err != nil {
			return nil, fmt.Errorf("%s: %w", opLogPath, err)
		}
	}
	return ls, nil
}

// last gives the sha256 of the last write of p that the log names, or "", and whether a gap line follows it.
func last(x sio.IO, p string) (hash string, gap bool, err error) {
	lines, err := logLines(x)
	for i := len(lines) - 1; i >= 0; i-- {
		fields := strings.Split(lines[i], "\t")
		for _, f := range fields {
			if h, ok := strings.CutPrefix(f, p+" sha256="); ok {
				return h, gap, nil
			}
		}
		gap = gap || len(fields) > 2 && fields[1] == gapSource && fields[2] == gapOperation
	}
	return "", gap, err
}

// write appends lines of fields to the log; a new log gets the format line first, made in one step with the file
// (C41). It reads only the log's first line. A log in a newer major format is not written (C41 use 2).
func write(x sio.IO, add ...[]string) error {
	first, err := x.Files.Head(opLogPath, formatLine+opLogFormat, owner)
	if err != nil {
		return err
	}
	if f, ok := strings.CutPrefix(first, formatLine); ok {
		if err := api.CheckFormat(strings.TrimSpace(f), opLogFormat); err != nil {
			return fmt.Errorf("%s: %w", opLogPath, err)
		}
	}
	for _, fields := range add {
		for i, f := range fields {
			fields[i] = flat.Replace(f)
		}
		if err := x.Files.Append(opLogPath, strings.Join(fields, "\t"), owner); err != nil {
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

// Settings are the settings E9 reads, with their defaults (C04).
func Settings() map[string]any { return map[string]any{"learn.retro_every": 20} }

// Hash is the detail that logs a file SE wrote with the file's hash (C04): "<path> sha256=<hex>".
func Hash(p string, data []byte) string { return p + " sha256=" + SHA256(data) }

// Logged gives the sha256 (hex) of the last write of the file p that the log names, or "" (C06 logged).
func Logged(x sio.IO, p string) (string, error) {
	h, _, err := last(x, p)
	return h, err
}

// Last gives the value of the detail that starts with key ("inputs=") in the newest line of the operation op
// that worked, or "".
func Last(x sio.IO, op, key string) (string, error) {
	lines, err := logLines(x)
	for i := len(lines) - 1; i >= 0; i-- {
		fields := strings.Split(lines[i], "\t")
		if len(fields) < 4 || fields[2] != flat.Replace(op) || fields[3] != "ok" {
			continue
		}
		for _, f := range fields[4:] {
			if v, ok := strings.CutPrefix(f, key); ok {
				return v, nil
			}
		}
	}
	return "", err
}

// transcriptDetail names the transcript of a chat in the line of its session start (C39: the chats of the project
// lie next to it).
const transcriptDetail = "transcript="

// TranscriptDetail is the detail of a session start line that names the chat's transcript p.
func TranscriptDetail(p string) string { return transcriptDetail + p }

// Transcript gives the transcript the last session start logged, or "".
func Transcript(x sio.IO) string {
	lines, _ := logLines(x)
	for i := len(lines) - 1; i >= 0; i-- {
		for _, f := range strings.Split(lines[i], "\t") {
			if p, ok := strings.CutPrefix(f, transcriptDetail); ok {
				return p
			}
		}
	}
	return ""
}

// SHA256 is the hex sha256 of data, as Hash and Logged name it.
func SHA256(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// LoggedCall is the call E9.logged: {"path"} -> {"sha256": hex}, or {"sha256": null} when the log names none.
func LoggedCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Path string }
	if err := json.Unmarshal(args, &a); err != nil || a.Path == "" {
		return nil, errors.New("logged needs a path")
	}
	var h *string
	s, err := Logged(x, a.Path)
	if err != nil {
		return nil, err
	}
	if s != "" {
		h = &s
	}
	return map[string]*string{"sha256": h}, nil
}
