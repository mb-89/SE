package checks

import (
	"bytes"
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/process/guards/line"
)

// The rule of the guard for what makes the repository large for good, and the setting of its limit.
const (
	GuardBig = "git.big-files"
	LimitKey = "process.file-limit-kb"
)

// The guard waits for Big, and a verdict that comes too late lets the call pass with no rule judged. So Big opens few files, on
// any disk: mostSized is how many it asks the size of, and mostOpened how many it opens, the largest first.
const (
	mostSized  = 1000
	mostOpened = 20
)

// Big gives the cause and the remedy of the git commit of the shell line rd that adds a compiled program, a file over limit
// bytes, or more than that in all of generated and binary files; "" for none. untracked and changed are the files that are not
// committed, as VersionControl.Uncommitted gives them. What HEAD holds is no addition. A file that is not opened counts as
// binary when one with its extension is.
func Big(x sio.IO, untracked, changed []string, rd line.Reading, limit int64) (cause, remedy string) {
	type file struct {
		path string
		size int64
		what string
	}
	var held map[string]bool
	added := func(f file) bool { // Git is asked only when the answer matters
		if held == nil {
			held = map[string]bool{}
			old, _ := x.VCS.Files("HEAD") // with no commit yet, each file is new
			for _, p := range old {
				held[p] = true
			}
		}
		return !held[f.path]
	}
	takes := slices.DeleteFunc(slices.Clone(untracked), func(p string) bool { return !line.Takes(rd.Adds, p) })
	var all []file
	for _, p := range slices.Concat(takes, changed) {
		if len(all) == mostSized {
			break
		}
		if size, _, err := x.Files.Look(p, 0); err == nil { // else it is gone
			all = append(all, file{path: p, size: size})
		}
	}
	if len(all) > mostOpened { // the opens are for the new ones
		all = slices.DeleteFunc(all, func(f file) bool { return !added(f) })
	}
	largest := func(a, b file) int { return cmp.Compare(b.size, a.size) }
	slices.SortStableFunc(all, largest)
	var big, made []file
	binary := map[string]bool{} // by the extension
	for i, f := range all {
		var start []byte
		if i < mostOpened {
			_, start, _ = x.Files.Look(f.path, 1000)
		}
		ext := path.Ext(f.path)
		zero := bytes.IndexByte(start, 0) >= 0 // a text has none
		if zero && ext != "" {
			binary[ext] = true
		}
		switch {
		case compiled(start):
			f.what = ", a compiled program"
			big = append(big, f)
		case f.size > limit:
			big = append(big, f)
		case Made(start), zero, i >= mostOpened && binary[ext]:
			made = append(made, f)
		}
	}
	total := func(fs []file) (n int64) {
		for _, f := range fs {
			n += f.size
		}
		return n
	}
	if len(big) == 0 && total(made) <= limit { // the usual case
		return "", ""
	}
	big = slices.DeleteFunc(big, func(f file) bool { return !added(f) })
	made = slices.DeleteFunc(made, func(f file) bool { return !added(f) })
	var says []string
	for _, f := range big[:min(len(big), 5)] {
		says = append(says, fmt.Sprintf("%s (%s%s)", f.path, Megabytes(f.size), f.what))
	}
	if n := len(big) - 5; n > 0 {
		says = append(says, fmt.Sprintf("%d more", n))
	}
	first := slices.Concat(big, made)
	if all := total(made); all > limit {
		says = append(says, fmt.Sprintf("%s in %d generated or binary files, the largest %s", Megabytes(all), len(made), made[0].path))
	}
	if len(says) == 0 {
		return "", ""
	}
	return "the commit adds " + strings.Join(says, "; ") + ": Git keeps it for good, also after a later commit takes it out",
		"take it out (git rm --cached " + first[0].path + ") and write the line /" + first[0].path + " into .gitignore, or keep it in a cache outside Git; does it belong there, " +
			"the person raises " + LimitKey
}

// compiled says whether the file that starts so is a program or a library that a compiler wrote.
func compiled(start []byte) bool {
	for _, m := range []string{"\x7fELF", "!<arch>\n", "\x00asm", "\xca\xfe\xba\xbe", "\xcf\xfa\xed\xfe", "\xce\xfa\xed\xfe", "\xfe\xed\xfa\xcf", "\xfe\xed\xfa\xce"} {
		if bytes.HasPrefix(start, []byte(m)) {
			return true
		}
	}
	return bytes.HasPrefix(start, []byte("MZ")) && bytes.IndexByte(start, 0) > 0 // Windows; a text has no zero byte
}

// madeBy is the line of a file that a program wrote.
var madeBy = regexp.MustCompile(`Code generated .* DO NOT EDIT|@generated`)

// Made says whether the file that starts so says that a program wrote it.
func Made(start []byte) bool { return madeBy.Match(start) }

// Megabytes gives a size for a person.
func Megabytes(n int64) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d KB", (n+1023)>>10)
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/(1<<20)), ".0") + " MB"
}
