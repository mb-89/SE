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

func init() { api.Registry["E9.log"] = logCall }

// flat keeps one entry on one line: a tab or a line break in a field is written as its escape.
var flat = strings.NewReplacer("\t", `\t`, "\n", `\n`, "\r", `\r`)

// Log appends one line to the operation log (C06): the time (ISO 8601 UTC), the source, the operation, the result
// and any details ("findings=1"), separated by tabs. It appends through files.append (C36) and never rewrites the
// log; a new log starts with its format line. E2, E4 and E6 log through Log; nothing else writes the log. The
// caller goes on when Log fails.
func Log(x sio.IO, source, operation, result string, details ...string) error {
	dir, name := path.Split(opLogPath)
	if names, err := x.Files.List(dir); !slices.Contains(names, name) {
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return err
		}
		if err := x.Files.Append(opLogPath, opLogFirst, owner); err != nil {
			return err
		}
	}
	fields := append([]string{x.Clock.Now().UTC().Format(time.RFC3339), source, operation, result}, details...)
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
var Settings = map[string]any{"learn.retro_every": 20}

// Hash is the detail that logs a file SE wrote with the file's hash (C04): "<path> sha256=<hex>".
func Hash(p string, data []byte) string {
	h := sha256.Sum256(data)
	return p + " sha256=" + hex.EncodeToString(h[:])
}

// Logged says whether the last line of the log that names a hash of the file p names the hash of data: the file
// is as SE wrote it (C04).
func Logged(x sio.IO, p string, data []byte) bool {
	b, err := x.Files.Read(opLogPath)
	if err != nil {
		return false
	}
	lines := strings.Split(string(b), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		for _, f := range strings.Split(lines[i], "\t") {
			if strings.HasPrefix(f, p+" sha256=") {
				return f == Hash(p, data)
			}
		}
	}
	return false
}
