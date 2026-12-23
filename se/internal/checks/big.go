package checks

import (
	"bytes"
	"cmp"
	"fmt"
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

// mostLooked is how many files of a commit Big looks at: a verdict that comes after the time of a hook lets the call pass.
const mostLooked = 1000

// Big gives the cause and the remedy of the git commit of the shell line rd that adds a compiled program, a file over limit
// bytes, or more than that in all of generated and binary files; "" for none. untracked and changed are the files that are not
// committed, as VersionControl.Uncommitted gives them. It opens each once, for its size and its start. What HEAD holds is no
// addition.
func Big(x sio.IO, untracked, changed []string, rd line.Reading, limit int64) (cause, remedy string) {
	type file struct {
		path string
		size int64
		what string
	}
	var big, made []file
	takes := slices.DeleteFunc(slices.Clone(untracked), func(p string) bool { return !line.Takes(rd.Adds, p) })
	all := slices.Concat(takes, changed)
	for _, p := range all[:min(len(all), mostLooked)] {
		size, start, err := x.Files.Look(p, 1000)
		switch {
		case err != nil: // it is gone
		case compiled(start):
			big = append(big, file{p, size, ", a compiled program"})
		case size > limit:
			big = append(big, file{p, size, ""})
		case Made(start), bytes.IndexByte(start, 0) >= 0: // a text has no zero byte
			made = append(made, file{p, size, ""})
		}
	}
	total := func(fs []file) (n int64) {
		for _, f := range fs {
			n += f.size
		}
		return n
	}
	if len(big) == 0 && total(made) <= limit { // the usual case: what HEAD holds does not count
		return "", ""
	}
	old, _ := x.VCS.Files("HEAD") // with no commit yet, each file is new
	held := func(f file) bool { return slices.Contains(old, f.path) }
	big, made = slices.DeleteFunc(big, held), slices.DeleteFunc(made, held)
	largest := func(a, b file) int { return cmp.Compare(b.size, a.size) }
	slices.SortStableFunc(big, largest)
	slices.SortStableFunc(made, largest)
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
