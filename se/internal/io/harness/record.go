package harness

import (
	"bytes"
	"io"
	"os"
	"strings"
)

// recordTail is how much of the end of a session's record Lines reads for an offset below 0, in bytes: the turn that
// ended last, also a long one.
const recordTail = 4 << 20

// Lines gives the complete lines of a session's record at path from the offset from on, and the offset after them. An
// offset below 0 reads the end of the file. A line that is not complete waits for the next read.
func Lines(path string, from int64) (lines []string, next int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, from, err
	}
	defer f.Close()
	cut := false
	if from < 0 {
		size, err := f.Seek(0, io.SeekEnd)
		if err != nil {
			return nil, from, err
		}
		from = max(0, size-recordTail)
		cut = from > 0
	}
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return nil, from, err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, from, err
	}
	b = b[:bytes.LastIndexByte(b, '\n')+1]
	next = from + int64(len(b))
	text := string(b)
	if cut { // the first line can be a part of one
		_, text, _ = strings.Cut(text, "\n")
	}
	for l := range strings.Lines(text) {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines, next, nil
}
