package takes

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/keep"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
)

// The rules of the sentinel for what makes the repository large for good (DEC-U60), and the setting of their limit.
const (
	BigName  = "git.big-files"
	LimitKey = "process.file-limit-kb"
	LargeKey = "process.large-files"
)

// Allowed is what the project lets into Git: files up to Size bytes, and the files that Large names, of any size and kind.
type Allowed struct {
	Size  int64
	Large []string // paths, folders and patterns with *
	Quick bool     // the sentinel waits
}

// AllowedIn gives what the settings of the chat allow.
func AllowedIn(x sio.IO, chat string) Allowed {
	const size = 1024
	ls := state.Read(x, state.Schema{LimitKey: size, LargeKey: ""}, chat)
	v, _ := ls.Get(LimitKey)
	kb, _ := v.Value.(int)
	if kb < 1 || kb > 1<<40 { // no size that a file has
		kb = size
	}
	v, _ = ls.Get(LargeKey)
	text, _ := v.Value.(string)
	a := Allowed{Size: int64(kb) << 10}
	for _, l := range strings.Split(text, ",") {
		if l = strings.TrimSpace(l); l != "" {
			a.Large = append(a.Large, l)
		}
	}
	return a
}

// has says whether the file p may be large: Large names it, a folder above it, or a pattern of it. **/ at the start and /** at
// the end stand for each folder. The tool of se-flow is one large file, and each project may hold it.
func (a Allowed) has(p string) bool {
	return p == sio.FlowTool || slices.ContainsFunc(a.Large, func(l string) bool {
		l = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(l, "./"), "/"), "/**")
		name, any := strings.CutPrefix(l, "**/")
		ok, _ := path.Match(l, p)
		if any && !ok {
			ok, _ = path.Match(name, path.Base(p))
		}
		return ok || p == l || strings.HasPrefix(p, strings.TrimSuffix(l, "/")+"/")
	})
}

// with gives the command that allows the files or folders names too.
func (a Allowed) with(names ...string) string {
	all := slices.Clone(a.Large)
	for _, n := range names {
		if !slices.Contains(all, n) {
			all = append(all, n)
		}
	}
	return "/se:cfg set " + LargeKey + " " + cli.Join([]string{strings.Join(all, ",")}) + ` --project --why "<why>"`
}

// firstFive gives the first five of says, and how many more there are.
func firstFive(says []string) []string {
	if n := len(says) - 5; n > 0 {
		return append(says[:5], fmt.Sprintf("%d more", n))
	}
	return says
}

// unread stands in for the size of a file that is there and does not read: nobody knows that it is small.
func unread(err error) string {
	return ", which does not read (" + err.Error() + "), so nobody knows its size"
}

// AtPush gives what an entry of a look does to a push: a level, the one that the project gave the rule.
func AtPush(x sio.IO, rule, chat string) string {
	given := "block"
	if rule == sentinelname.ManyName {
		given = "warning"
	}
	key := api.LevelKey(register.RuleID(rule))
	return state.Text(x, state.Schema{key: given}, chat, key)
}

// The sentinel waits for Big, and a verdict that comes too late lets the call pass with no rule judged. There Big opens few files, on
// any disk: mostSized is how many new files it asks the size of, and mostOpened how many it opens, the largest first. A push has
// the time for all of them.
const (
	mostSized  = 1000
	mostOpened = 20
)

// Big looks at the files of a commit, or of a push, and gives two entries; one with no cause found nothing. big: it adds a compiled program, an archive, or a file over the allowed size.
// many: it adds more than that in all of smaller generated and binary files. What one of the commits bases holds is no addition, also under another
// name; but a file that grows over the size is. A file that is not opened counts as binary when one with its extension is.
func Big(x sio.IO, files, bases []string, allowed Allowed) (big, many Taken) {
	type file struct {
		path string
		size int64
		what string
		shut bool // it is there, and does not read
	}
	h := &holding{x: x, bases: bases, files: files}
	files = slices.DeleteFunc(slices.Clone(files), allowed.has)
	left := 0
	if allowed.Quick && len(files) > mostOpened {
		if len(files) > mostSized { // the looks are for the new files
			files = slices.DeleteFunc(files, h.path)
		}
		names := func(is bool) []string {
			return slices.DeleteFunc(slices.Clone(files), func(p string) bool { return archive(p) != is })
		}
		files = slices.Concat(names(true), names(false)) // the archives first: their name is enough
		if left = len(files) - mostSized; left > 0 {
			files = files[:mostSized]
		}
	}
	var all []file
	for _, p := range files {
		size, _, err := x.Files.Look(p, 0)
		if none := (*sio.Refused)(nil); errors.Is(err, sio.ErrNotFound) || errors.As(err, &none) { // it is gone, or no file: Git keeps the text of a link
			continue
		}
		f := file{path: p, size: size}
		if err != nil {
			f.what, f.shut = unread(err), true
		}
		all = append(all, f)
	}
	if allowed.Quick && len(all) > mostOpened { // the opens are for the new files; a held one counts only when it grew
		all = slices.DeleteFunc(all, func(f file) bool { return f.size <= allowed.Size && h.path(f.path) })
	}
	largest := func(a, b file) int { return cmp.Compare(b.size, a.size) }
	slices.SortStableFunc(all, largest)
	var large, made []file
	binary := map[string]bool{} // by the extension
	for i, f := range all {
		var start []byte
		opened := !allowed.Quick || i < mostOpened
		if opened {
			var err error
			if _, start, err = x.Files.Look(f.path, 1000); err != nil && !errors.Is(err, sio.ErrNotFound) {
				f.what, f.shut = unread(err), true
			}
		}
		ext := path.Ext(f.path)
		zero := bytes.IndexByte(start, 0) >= 0 // a text has none
		if zero && ext != "" {
			binary[ext] = true
		}
		switch {
		case f.shut:
			large = append(large, f)
		case compiled(start):
			f.what = ", a compiled program"
			large = append(large, f)
		case archive(f.path):
			f.what = ", an archive"
			large = append(large, f)
		case f.size > allowed.Size:
			large = append(large, f)
		case keep.Made(start), zero, !opened && binary[ext]:
			made = append(made, f)
		}
	}
	total := func(fs []file) (n int64) {
		for _, f := range fs {
			n += f.size
		}
		return n
	}
	if len(large) > 0 {
		large = slices.DeleteFunc(large, func(f file) bool {
			return !f.shut && h.holds(f.path, f.size, allowed.Size) || filtered(x, f.path)
		})
	}
	if total(made) > allowed.Size {
		made = slices.DeleteFunc(made, func(f file) bool { return h.holds(f.path, f.size, f.size) })
	}
	heavy := func(rule, says, first string) Taken {
		return Taken{Rule: rule, Cause: "the commit adds " + says + ": Git keeps it for good, also after a later commit takes it out",
			Remedy: "take it out in a call of its own (git rm --cached " + quote.PathWord(first) + ") and write the line /" + first + " into .gitignore, or keep it in a cache outside Git; does it belong there, the person "}
	}
	if len(large) > 0 {
		var says, names []string
		for _, f := range large {
			says, names = append(says, fmt.Sprintf("%s (%s%s)", f.path, Megabytes(f.size), f.what)), append(names, f.path)
		}
		big = heavy(BigName, strings.Join(firstFive(says), "; "), large[0].path)
		big.Remedy += "allows it: " + allowed.with(names...)
	}
	switch all := total(made); {
	case all > allowed.Size:
		many = heavy(sentinelname.ManyName, fmt.Sprintf("%s in %d generated or binary files, the largest %s", Megabytes(all), len(made), made[0].path), made[0].path)
		many.Remedy += "allows its folder: " + allowed.with(path.Dir(made[0].path))
	case left > 0:
		many = Taken{Rule: sentinelname.ManyName, Cause: fmt.Sprintf("the commit adds %d files more than the sentinel looks at in the time that it has", left),
			Remedy: "the push looks at all of them"}
	}
	return big, many
}

// holding says what Git holds before a commit. It asks Git only when the answer matters.
type holding struct {
	x     sio.IO
	bases []string // the commit before, and those that a merge brings
	files []string // of the commit
	held  map[string]bool
	gone  [][]byte // the texts of the files that the commit takes away: one can have another name now
	read  bool
}

// path says whether Git holds a file of this name.
func (h *holding) path(p string) bool {
	if h.held == nil {
		h.held = map[string]bool{}
		for _, ref := range h.bases {
			ps, _ := h.x.VCS.Files(ref) // with no commit, or no merge, there is none
			for _, p := range ps {
				h.held[p] = true
			}
		}
	}
	return h.held[p]
}

// holds says whether Git holds the file p of the size, and held it already with more than over bytes; or holds its text under a
// name that goes.
func (h *holding) holds(p string, size, over int64) bool {
	if h.path(p) {
		if size <= over {
			return true
		}
		return slices.ContainsFunc(h.bases, func(b string) bool {
			was, _, err := h.x.VCS.Object(b+":"+p, 0)
			return err == nil && was > over
		})
	}
	if !h.read {
		h.read = true
		for _, q := range h.files {
			if _, _, err := h.x.Files.Look(q, 0); errors.Is(err, sio.ErrNotFound) && len(h.gone) < mostOpened {
				for _, base := range h.bases {
					if b, err := h.x.VCS.Show(base, q); err == nil {
						h.gone = append(h.gone, b)
						break
					}
				}
			}
		}
	}
	return slices.ContainsFunc(h.gone, func(b []byte) bool {
		if int64(len(b)) != size {
			return false
		}
		now, err := h.x.Files.Read(p)
		return err == nil && bytes.Equal(now, b)
	})
}

// filtered says whether a filter of Git, such as Git LFS, keeps the content of the file p elsewhere: Git holds a few words of it.
func filtered(x sio.IO, p string) bool {
	b, _ := x.Files.Read(".gitattributes")
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 || !slices.ContainsFunc(f[1:], func(a string) bool { return strings.HasPrefix(a, "filter=") }) {
			continue
		}
		whole, _ := path.Match(strings.TrimPrefix(f[0], "/"), p)
		base, _ := path.Match(f[0], path.Base(p))
		if whole || base || strings.HasSuffix(f[0], "/**") && strings.HasPrefix(p, strings.TrimSuffix(f[0], "**")) {
			return true
		}
	}
	return false
}

// archive says whether the name is one of an archive.
func archive(p string) bool {
	p = strings.ToLower(p)
	return slices.ContainsFunc([]string{".zip", ".7z", ".rar", ".tar", ".gz", ".tgz", ".xz", ".txz", ".bz2", ".tbz", ".tbz2", ".zst", ".tzst", ".lz4", ".lzma", ".z"}, func(e string) bool { return strings.HasSuffix(p, e) })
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

// Megabytes gives a size for a person.
func Megabytes(n int64) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d KB", (n+1023)>>10)
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/(1<<20)), ".0") + " MB"
}
