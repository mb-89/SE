package vcs

// This file keeps a comparison from reading the whole tree. Git trusts the time of a file only when it is older than the
// index: a file of the same second can have changed after git read it, so git opens it at each comparison (racy git). After
// a clone or a big checkout these are most of the files, until a command writes the index again. SE does not write the
// index of the person. It keeps a copy beside it, in which git has looked at these files once.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// racyMost is the most files that a comparison may open again: fewer cost less than one more start of git.
const racyMost = 20

// settledMark is in the name of each settled copy, after the name of the index.
const settledMark = ".se-"

// settledName gives the name of the settled copy of the index with the state st: another state has another copy.
func settledName(index string, st os.FileInfo) string {
	return fmt.Sprintf("%s%s%d-%d", index, settledMark, st.ModTime().UnixNano(), st.Size())
}

// settle lets git look at each file of the copy own of the index and write it again, and keeps the result as settled, in
// the place of the copies of older states. When that fails, git goes on opening the files.
func (r *Real) settle(env []string, own, index, settled string) {
	_, _ = r.gitWith(env, "", "update-index", "-q", "--refresh", "--force-write-index") // an error tells of a changed file
	st, err := os.Stat(own)
	if err != nil {
		return
	}
	b, err := os.ReadFile(own)
	if err != nil || racy(b, st.ModTime()) > racyMost { // the files changed just now
		return
	}
	dir, mine := filepath.Dir(index), filepath.Base(index)+settledMark
	f, err := os.CreateTemp(dir, mine+"*")
	if err != nil {
		return
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close(), os.Chtimes(f.Name(), st.ModTime(), st.ModTime())); err == nil {
		err = os.Rename(f.Name(), settled)
	}
	es, _ := os.ReadDir(dir)
	for _, e := range es { // the temp file too, after an error
		if strings.HasPrefix(e.Name(), mine) && (err != nil || e.Name() != filepath.Base(settled)) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// racy counts the files of the index b, written at the time at, whose time is not older than that. It reads the
// forms 2 and 3, which git writes unless a person sets another one, and counts none in the others. An entry has the time
// of the file in bytes 8 to 11, flags in 60 and 61, its name from 62 or 64, and one to eight zeros to a length that eight
// divides.
func racy(b []byte, at time.Time) int {
	if len(b) < 12 || binary.BigEndian.Uint32(b[4:]) > 3 {
		return 0
	}
	found, i := 0, 12
	for n := binary.BigEndian.Uint32(b[8:]); n > 0 && i+64 < len(b); n-- {
		if int64(binary.BigEndian.Uint32(b[i+8:])) >= at.Unix() {
			found++
		}
		name := 62
		if b[i+60]&0x40 != 0 {
			name = 64
		}
		end := bytes.IndexByte(b[i+name:], 0)
		if end < 0 {
			break
		}
		i += (name + end + 8) &^ 7
	}
	return found
}
