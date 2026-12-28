package harness

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// recordTail is how much of the end of a session's record Lines reads for an offset below 0, in bytes: the turn that
// ended last, also a long one.
const recordTail = 4 << 20

// Lines gives each complete line of a session's record at path from the offset from on, with the offset where it starts,
// and the offset after the last one. An offset below 0 reads the end of the file. A line that is not complete waits for
// the next read.
func Lines(path string, from int64, line func(at int64, text string)) (next int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return from, err
	}
	defer f.Close()
	cut := false
	if from < 0 {
		size, err := f.Seek(0, io.SeekEnd)
		if err != nil {
			return from, err
		}
		from = max(0, size-recordTail)
		cut = from > 0
	}
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return from, err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return from, err
	}
	next = from
	for l := range bytes.Lines(b[:bytes.LastIndexByte(b, '\n')+1]) {
		if t := strings.TrimSpace(string(l)); t != "" && !cut { // after a cut the first line can be a part of one
			line(next, t)
		}
		cut = false
		next += int64(len(l))
	}
	return next, nil
}

// SessionFolder gives the folder where the session of a record stands: Claude Code keeps the record in a folder that has
// its name (ProjectFolder), and the first rows name it. Before there is a row it is cwd, where the hook runs. The agent
// moves its shell, so a cwd that comes later says nothing, and two folders can have one such name. "" for none.
func SessionFolder(record, cwd string) string {
	want := filepath.Base(filepath.Dir(record))
	f, err := os.Open(record)
	if err == nil {
		defer f.Close()
		rows := bufio.NewReader(f)
		for range headRows {
			b, err := rows.ReadBytes('\n')
			if err != nil {
				break
			}
			var r struct{ Cwd string }
			if json.Unmarshal(b, &r) == nil && r.Cwd != "" {
				cwd = r.Cwd
				break
			}
		}
	}
	if cwd = filepath.Clean(cwd); filepath.IsAbs(cwd) && ProjectFolder(cwd) == want {
		return cwd
	}
	return ""
}

// headRows is how many rows of a record SessionFolder reads for the first that names a folder.
const headRows = 50
