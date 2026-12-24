package files

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/io/files/filerules"
	"se/internal/io/files/wholefile"
)

// This file keeps Git away from what SE writes in a project for this machine only: the temp file of each write, and the
// local paths. git add lists the files of the tree and opens them then, and it fails for one that went meanwhile. The
// .gitignore of a project is the person's, and one that they made by hand has no line for SE. So the lines go to the list
// of the ignored files of this clone, .git/info/exclude, which no commit takes.

// excludeHead stands above the lines of SE.
const excludeHead = "# what SE writes for this machine only"

// exclude puts the lines that are missing in the list of the clone that holds the file full, before the write of it. A
// list that cannot be written, as in a sandbox, does not stop the write: SE's own commits leave these files out anyway.
func (r Real) exclude(full string) {
	if len(r.Local) == 0 { // not the module of a project
		return
	}
	if rel, err := filepath.Rel(r.Root, full); err != nil || !filepath.IsLocal(rel) {
		return
	}
	list := excludes(r.Root)
	if list == "" || r.lacks(r.read(list)) == "" {
		return
	}
	unlock, err := r.lock(list)
	if err != nil {
		return
	}
	defer unlock()
	old, err := wholefile.ReadWhole(list)
	if err != nil && !errors.Is(err, os.ErrNotExist) || os.MkdirAll(filepath.Dir(list), 0o755) != nil {
		return
	}
	if more := r.lacks(old); more != "" { // another process can have written them
		text := string(old)
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		_ = wholefile.Replace(list, []byte(text+more), 0o644)
	}
}

// read gives the bytes of the file full, from the memory while the file is the same; none for a file that does not read.
func (r Real) read(full string) (b []byte) {
	if m := r.memory(); m == nil {
		b, _ = wholefile.ReadWhole(full)
	} else {
		b, _ = m.read(full, false)
	}
	return b
}

// lacks gives the lines that the list does not have, with their head; "" for none.
func (r Real) lacks(list []byte) string {
	have := strings.Split(strings.ReplaceAll(string(list), "\r\n", "\n"), "\n")
	out := []string{excludeHead}
	if !slices.Contains(have, filerules.TempNames) {
		out = append(out, filerules.TempNames)
	}
	for _, l := range r.Local {
		if l = "/" + l; !slices.Contains(have, l) {
			out = append(out, l)
		}
	}
	if len(out) == 1 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

// excludes gives the list of the ignored files of the clone whose working tree is at top; "" when none is there. The
// linked working trees share the list of their repository: their .git is a file that names a folder of it.
func excludes(top string) string {
	dir := filepath.Join(top, ".git")
	if b, err := os.ReadFile(dir); err == nil {
		at, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: ")
		if !ok {
			return ""
		}
		dir = under(top, at)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "commondir")); err == nil {
		dir = under(dir, strings.TrimSpace(string(b)))
	}
	if _, err := os.Stat(filepath.Join(dir, "HEAD")); err != nil {
		return ""
	}
	return filepath.Join(dir, "info", "exclude")
}

// under gives the path p, which can be relative to the folder dir.
func under(dir, p string) string {
	if p = filepath.FromSlash(p); filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, p)
}
