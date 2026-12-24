package vcs

// This file keeps a comparison from reading the whole tree. Git trusts the time of a file only when it is older than the
// index: a file of the same second can have changed after git read it, so git opens it at each comparison (racy git). After
// a clone or a big checkout these are most of the files, until a command writes the index again. SE does not write the
// index of the person. It keeps a copy beside it, in which git has looked at these files once.
//
// The copy must not hide an edit that the index of the person shows. In the copy git no longer opens the file of an edit
// that keeps the size and sets the old time back: only the time of the change tells of it. So git reads the copy with
// trusting, whatever the person set, and SE keeps no copy with a file that changed in the second of the copy.
//
// Git for Windows has the time of the creation in the place of the time of the change. So the second of the last write
// counts too. An edit that sets the old time back shows there to nobody once git wrote its index, with the copy or not.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// racyMost is the most files that a comparison may open again: fewer cost less than one more start of git.
const racyMost = 20

// settledMark is in the name of each settled copy, after the name of the index.
const settledMark = ".se-"

// clockStep is more than the clock that stamps files is behind the one that SE reads.
const clockStep = 50 * time.Millisecond

// gitFunc runs git and gives what it wrote.
type gitFunc func(stdin string, args ...string) (string, error)

// trusting are the flags with which git looks at the time of the change, to the second at least.
func trusting() []string {
	return []string{"-c", "core.trustctime=true", "-c", "core.checkStat=default"}
}

// settledName gives the name of the settled copy of the index with the state st: another state has another copy. An empty
// one says that settling did not help, so that not every comparison tries it.
func settledName(index string, st os.FileInfo) string {
	return fmt.Sprintf("%s%s%d-%d", index, settledMark, st.ModTime().UnixNano(), st.Size())
}

// laterSecond says whether the clock that stamps files is now in a later second than at.
func laterSecond(at, now time.Time) bool { return now.Add(-clockStep).Unix() > at.Unix() }

// settling gives the git of a look at the tree that settles the index on its way: git status writes the copy own again, as each
// git status does with the index of a person. So the first look is no start more than the next one. Where SE can keep no
// copy, the look answers all the same.
func (r *Real) settling(env []string, own, index, settled string) gitFunc {
	return func(stdin string, args ...string) (out string, err error) {
		asked := false
		settle(func() {
			asked = true
			out, err = r.gitAt(append(slices.Clone(env), "GIT_OPTIONAL_LOCKS=1"), trusting(), stdin, args...)
		}, own, index, settled)
		if !asked {
			return r.gitAt(env, nil, stdin, args...)
		}
		return out, err
	}
}

// settle lets look, a start of git that looks at each file of the copy own of the index, write that copy again, and keeps the
// result as settled, in the place of the copies of older states. ok is false when git goes on opening the files.
func settle(look func(), own, index, settled string) (ok bool) {
	dir, mine := filepath.Dir(index), filepath.Base(index)+settledMark
	f, err := os.CreateTemp(dir, mine+"*") // first: where SE can keep no copy, git does not look at each file for one
	if err != nil {
		return false
	}
	start := time.Now().Add(-clockStep)
	before, _ := os.Stat(own)
	look()
	b, at := []byte(nil), start
	if st, err := os.Stat(own); err == nil && (before == nil || !st.ModTime().Equal(before.ModTime())) { // else git did not write it
		if b, err = os.ReadFile(own); err != nil || young(b, start, time.Now()) {
			b = nil
		} else {
			at = st.ModTime()
		}
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close(), os.Chtimes(f.Name(), at, at)); err == nil {
		err = os.Rename(f.Name(), settled)
	}
	es, _ := os.ReadDir(dir)
	for _, e := range es { // the temp file too, after an error
		if strings.HasPrefix(e.Name(), mine) && (err != nil || e.Name() != filepath.Base(settled)) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	return err == nil && len(b) > 0
}

// racy counts the files of the index b, written at the time at, that git opens at each comparison and that a copy of the
// time now settles: those whose time is not older than at, and older than now. A file of the future is none of them.
func racy(b []byte, at, now time.Time) int {
	es, _ := entries(b)
	n := 0
	for _, e := range es {
		if e.written >= at.Unix() && e.written < now.Unix() {
			n++
		}
	}
	return n
}

// young says whether a file of the index b changed in the second of start or later, up to now, so that its next change can
// have the same time; also when SE cannot read b. Git opens a file of the future each time.
func young(b []byte, start, now time.Time) bool {
	es, ok := entries(b)
	for _, e := range es {
		ok = ok && e.changed < start.Unix() && (e.written < start.Unix() || e.written > now.Unix())
	}
	return !ok
}

// submodules says whether the index b has one, or SE cannot read b. git status starts one more git status in each, which would write
// the index of the submodule where it may write that of SE.
func submodules(b []byte) bool {
	es, ok := entries(b)
	return !ok || slices.ContainsFunc(es, func(e entry) bool { return e.mode == 0o160000 })
}

// entry has the times of a file in the index, in seconds, and its mode.
type entry struct {
	changed, written int64
	mode             uint32
}

// entries reads the forms 2 and 3 of an index, which git writes unless a person sets another one; ok is false for
// another. An entry has the time of the change in bytes 0 to 3, that of the last write in 8 to 11, the mode in 24 to 27, flags with the length
// of the name in 60 and 61, the name from 62 or 64, and one to eight zeros to a length that eight divides.
func entries(b []byte) (es []entry, ok bool) {
	if len(b) < 12 || binary.BigEndian.Uint32(b[4:]) > 3 {
		return nil, false
	}
	i := 12
	for n := binary.BigEndian.Uint32(b[8:]); n > 0; n-- {
		if i+64 > len(b) {
			return nil, false
		}
		name := 62
		if b[i+60]&0x40 != 0 {
			name = 64
		}
		end := bytes.IndexByte(b[i+name:], 0)
		if long := int(binary.BigEndian.Uint16(b[i+60:]) & 0xfff); end != long && (end < long || long < 0xfff) {
			return nil, false // the entries of a repository with SHA-256 are longer
		}
		es = append(es, entry{changed: int64(binary.BigEndian.Uint32(b[i:])), written: int64(binary.BigEndian.Uint32(b[i+8:])), mode: binary.BigEndian.Uint32(b[i+24:])})
		i += (name + end + 8) &^ 7
	}
	return es, true
}
