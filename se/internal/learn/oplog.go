// Package learn is E9 Learning.
package learn

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"se/internal/api"
	sio "se/internal/io"
)

const (
	opLogPath  = ".se/op.log"
	opLogFirst = "# format: op-log/1"
	owner      = "E9 Learning"
)

func init() {
	api.Registry["E9.log"] = logCall
	api.Registry["E9.logged"] = loggedCall
}

// flat keeps one entry on one line: a tab or a line break in a field is written as its escape.
var flat = strings.NewReplacer("\t", `\t`, "\n", `\n`, "\r", `\r`)

// Log appends one line to the operation log (C06): the time (ISO 8601 UTC), the source, the operation, the result
// and any details ("findings=1"), separated by tabs. It appends through files.append (C36) and never rewrites the
// log; a new log starts with its format line. E2, E4 and E6 log through Log; nothing else writes the log. The
// caller goes on when Log fails: the failure is kept as a critical finding (C05) with its time, which the next
// `se state` shows (C06 error 1); the next line written closes it.
func Log(x sio.IO, source, operation, result string, details ...string) error {
	now := x.Clock.Now().UTC().Format(time.RFC3339)
	f := map[string]any{"rule": unwrittenRule, "path": opLogPath}
	err := write(x, append([]string{now, source, operation, result}, details...))
	if err != nil {
		f["severity"], f["remedy"] = "critical", "make "+opLogPath+" a file SE can append to"
		f["cause"] = "op-log not written since " + now + " (" + err.Error() + ")"
		_ = call(x, "E6.report_finding", f)
		return err
	}
	_ = call(x, "E6.resolve_finding", f)
	return nil
}

// unwrittenRule is the rule of the finding of a log that cannot be written (C06 error 1).
const unwrittenRule = "se-003"

// call makes a call of another element (api.Registry) with args.
func call(x sio.IO, name string, args any) error {
	b, err := json.Marshal(args)
	if err == nil {
		_, err = api.Call(x, name, b)
	}
	return err
}

// write appends one line of fields to the log, after the format line when the log is new.
func write(x sio.IO, fields []string) error {
	dir, name := path.Split(opLogPath)
	if names, err := x.Files.List(dir); !slices.Contains(names, name) {
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return err
		}
		if err := x.Files.Append(opLogPath, opLogFirst, owner); err != nil {
			return err
		}
	}
	for i, f := range fields {
		fields[i] = flat.Replace(f)
	}
	return x.Files.Append(opLogPath, strings.Join(fields, "\t"), owner)
}

// logCall is the call E9.log: {"source", "operation", "result"} and any other fields as details.
func logCall(x sio.IO, args json.RawMessage) (any, error) {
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
	return nil, Log(x, source, op, result, details...)
}

// Settings are the settings E9 reads, with their defaults (C04).
func Settings() map[string]any { return map[string]any{"learn.retro_every": 20} }

// Hash is the detail that logs a file SE wrote with the file's hash (C04): "<path> sha256=<hex>".
func Hash(p string, data []byte) string { return p + " sha256=" + SHA256(data) }

// Logged gives the sha256 (hex) of the last write of the file p that the log names, or "" (C06 logged). E2
// compares it with the file's hash: the file is as `se config` wrote it (C04).
func Logged(x sio.IO, p string) string {
	b, err := x.Files.Read(opLogPath)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(b), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		for _, f := range strings.Split(lines[i], "\t") {
			if h, ok := strings.CutPrefix(f, p+" sha256="); ok {
				return h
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

// loggedCall is the call E9.logged: {"path"} -> {"sha256": hex}, or {"sha256": null} when the log names none.
func loggedCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct{ Path string }
	if err := json.Unmarshal(args, &a); err != nil || a.Path == "" {
		return nil, errors.New("logged needs a path")
	}
	var h *string
	if s := Logged(x, a.Path); s != "" {
		h = &s
	}
	return map[string]*string{"sha256": h}, nil
}
