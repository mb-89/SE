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
	"se/internal/state"
)

// The rules of the guard for what makes the repository large for good (DEC-U60), and the setting of their limit.
const (
	GuardBig  = "git.big-files"
	GuardMany = "git.many-binaries"
	LimitKey  = "process.file-limit-kb"
	LargeKey  = "process.large-files"
)

// Allowed is what the project lets into Git: files up to Size bytes, and the files of the paths in Large, of any size and kind.
type Allowed struct {
	Size  int64
	Large []string
}

// AllowedIn gives what the settings of the chat allow. The tool of se-flow is one large file, and each project may hold it.
func AllowedIn(x sio.IO, chat string) Allowed {
	ls := state.Read(x, state.Schema{LimitKey: 1024, LargeKey: ""}, chat)
	v, _ := ls.Get(LimitKey)
	kb, _ := v.Value.(int)
	v, _ = ls.Get(LargeKey)
	text, _ := v.Value.(string)
	return Allowed{int64(kb) << 10, append(strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' }), sio.FlowTool)}
}

// has says whether the file p is one of Large: its path, a pattern with *, or a folder above it.
func (a Allowed) has(p string) bool {
	return slices.ContainsFunc(a.Large, func(l string) bool {
		ok, _ := path.Match(l, p)
		return ok || strings.HasPrefix(p, strings.TrimSuffix(l, "/")+"/")
	})
}

// Stops says whether the project lets GuardBig stop a push, as it does when nobody lowered it.
func Stops(x sio.IO) bool {
	v, _ := state.Read(x, state.Schema{"guard." + GuardBig: "block"}, "").Get("guard." + GuardBig)
	return v.Value == "block"
}

// Heavy is one finding of Big; no cause: there is none.
type Heavy struct{ Cause, Remedy string }

// The guard waits for Big, and a verdict that comes too late lets the call pass with no rule judged. So Big opens few files, on
// any disk: mostSized is how many it asks the size of, and mostOpened how many it opens, the largest first.
const (
	mostSized  = 1000
	mostOpened = 20
)

// Big looks at the files of a commit, or of a push. big: it adds a compiled program, an archive, or a file over the
// allowed size.// many: it adds more than that in all of smaller generated and binary files. What base holds is no addition. A file that is not
// opened counts as binary when one with its extension is.
func Big(x sio.IO, files []string, base string, allowed Allowed) (big, many Heavy) {
	type file struct {
		path string
		size int64
		what string
	}
	var held map[string]bool
	added := func(f file) bool { // Git is asked only when the answer matters
		if held == nil {
			held = map[string]bool{}
			old, _ := x.VCS.Files(base) // with no commit yet, each file is new
			for _, p := range old {
				held[p] = true
			}
		}
		return !held[f.path]
	}
	var all []file
	for _, p := range files {
		if len(all) == mostSized {
			break
		}
		if allowed.has(p) {
			continue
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
	var large, made []file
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
			large = append(large, f)
		case archive(f.path):
			f.what = ", an archive"
			large = append(large, f)
		case f.size > allowed.Size:
			large = append(large, f)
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
	if len(large) == 0 && total(made) <= allowed.Size { // the usual case
		return
	}
	large = slices.DeleteFunc(large, func(f file) bool { return !added(f) })
	made = slices.DeleteFunc(made, func(f file) bool { return !added(f) })
	heavy := func(says, first string) Heavy {
		return Heavy{"the commit adds " + says + ": Git keeps it for good, also after a later commit takes it out",
			"take it out (git rm --cached " + first + ") and write the line /" + first + " into .gitignore, or keep it in a cache outside Git; does it belong there, the person "}
	}
	if len(large) > 0 {
		var says []string
		for _, f := range large[:min(len(large), 5)] {
			says = append(says, fmt.Sprintf("%s (%s%s)", f.path, Megabytes(f.size), f.what))
		}
		if n := len(large) - 5; n > 0 {
			says = append(says, fmt.Sprintf("%d more", n))
		}
		big = heavy(strings.Join(says, "; "), large[0].path)
		big.Remedy += "adds it to the setting " + LargeKey + ": se cfg set " + LargeKey + " " + large[0].path + ` --project --why "<why>"`
	}
	if all := total(made); all > allowed.Size {
		many = heavy(fmt.Sprintf("%s in %d generated or binary files, the largest %s", Megabytes(all), len(made), made[0].path), made[0].path)
		many.Remedy += "adds its folder to the setting " + LargeKey
	}
	return big, many
}

// archive says whether the name is one of an archive.
func archive(p string) bool {
	p = strings.ToLower(p)
	return slices.ContainsFunc([]string{".zip", ".tar", ".tgz", ".gz", ".xz", ".7z", ".bz2"}, func(e string) bool { return strings.HasSuffix(p, e) })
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
