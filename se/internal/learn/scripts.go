package learn

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/process/guards/shell"
)

const (
	scratchDir    = sio.ScratchDir
	scriptsDir    = sio.ScriptsDir // one folder per branch or day
	scriptsFile   = "scripts.md"   // the list in such a folder
	scriptsFormat = "scripts/1"
	mostBytes     = 1 << 20 // a larger file stays on the machine
	mostFolders   = 8       // the depth of the folders that the record reads
)

// Script is a script that the record committed, with its output, by their names below the folder of the record.
type Script struct {
	Name    string
	Outputs []string
}

// Held is a file that stays in the scratch folder, and why.
type Held struct{ File, Why string }

// Record is what one record of the scratch folder committed.
type Record struct {
	Index   string // the list of the scripts; "" when the scratch folder has no file
	Scripts []Script
	Other   []string // committed files that are no script and no output of one
	Held    []Held
	Commit  string // "" when all of it was committed before
}

// Line is the line that the field report holds.
func (r Record) Line() string {
	if r.Index == "" {
		return "no scripts in " + scratchDir
	}
	files := func(n int, one, many string) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %s", n, many)
	}
	of := []string{files(len(r.Scripts), "script", "scripts")}
	if n := len(r.Other); n > 0 {
		of = append(of, files(n, "other file", "other files"))
	}
	if n := len(r.Held); n > 0 {
		of = append(of, files(n, "file stays", "files stay")+" on this machine")
	}
	return "Scripts: `" + r.Index + "` (" + strings.Join(of, ", ") + ")"
}

// notPlain are the characters of a branch that a folder name does not take on each system.
var notPlain = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// recordOwner names the folder of a record: the branch, or the day on the default branch and with no branch.
func recordOwner(x sio.IO) string {
	branch, err := x.VCS.Branch()
	main, _, _ := x.VCS.DefaultBranch()
	name := strings.Trim(notPlain.ReplaceAllString(branch, "-"), "-.")
	if err != nil || branch == main || name == "" {
		return x.Clock.Now().UTC().Format(time.DateOnly)
	}
	return name
}

// RecordScripts commits each file of the scratch folder below docs/scripts/<branch>/ (F54.e): a script with its output,
// and a list that names them. The private data is removed first. The commit takes only that folder, and the files leave
// the scratch folder only after it. A file that stays on the machine is named in the list.
func RecordScripts(x sio.IO) (Record, error) {
	names := scratchFiles(x.Files, scratchDir)
	if len(names) == 0 {
		return Record{}, nil
	}
	clean, err := cleaner(x)
	if err != nil {
		return Record{}, err
	}
	dir := scriptsDir + recordOwner(x) + "/"
	r := Record{Index: dir + scriptsFile}
	texts := map[string][]byte{}
	for _, n := range names {
		b, err := x.Files.Read(scratchDir + n)
		switch name := clean(n); {
		case err != nil:
			r.Held = append(r.Held, Held{name, "SE cannot read it"})
		case name != n:
			r.Held = append(r.Held, Held{name, "its name is private"})
		case bytes.IndexByte(b, 0) >= 0:
			r.Held = append(r.Held, Held{n, "binary"})
		case len(b) > mostBytes:
			r.Held = append(r.Held, Held{n, fmt.Sprintf("%.1f MB, over 1 MB", float64(len(b))/mostBytes)})
		default:
			texts[n] = []byte(clean(string(b)))
		}
	}
	old, err := x.Files.Read(r.Index)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return Record{}, err
	}
	list := cmp.Or(string(old), "---\nformat: "+scriptsFormat+"\n---\n\n# Scripts\n\nEach one ran once in a session, and its output is beside it.\n\n")
	add := func(line string) {
		if !strings.Contains(list, line+"\n") {
			list += line + "\n"
		}
	}
	for _, g := range grouped(texts) {
		mark, err := free(x.Files, dir, g, texts)
		if err != nil {
			return Record{}, err
		}
		var to []string
		for _, n := range g {
			to = append(to, marked(n, stem(g[0]), mark))
			if err := x.Files.Write(dir+to[len(to)-1], texts[n], owner); err != nil {
				return Record{}, err
			}
		}
		switch line := "- `" + to[0] + "`"; {
		case !shell.IsScript(g[0]):
			r.Other = append(r.Other, to[0])
			add(line + ", no script")
		case len(to) > 1:
			add(line + ", output: `" + strings.Join(to[1:], "`, `") + "`")
			r.Scripts = append(r.Scripts, Script{to[0], to[1:]})
		default:
			add(line)
			r.Scripts = append(r.Scripts, Script{Name: to[0]})
		}
	}
	for _, h := range r.Held {
		add("- `" + h.File + "`, not committed: " + h.Why)
	}
	if err := x.Files.Write(r.Index, []byte(list), owner); err != nil {
		return Record{}, err
	}
	untracked, changed, err := x.VCS.Uncommitted()
	if err != nil {
		return Record{}, err
	}
	if slices.ContainsFunc(slices.Concat(untracked, changed), func(p string) bool { return strings.HasPrefix(p, dir) }) {
		if r.Commit, err = x.VCS.Commit("Keep the one-off scripts of the session with their output", nil, []string{dir}); err != nil {
			return Record{}, err
		}
	}
	for n := range texts {
		if err := x.Files.Remove(scratchDir+n, owner); err != nil {
			return Record{}, err
		}
	}
	return r, nil
}

// scratchFiles gives the files below dir, by their names there, sorted. What a tool put there stays out: a hidden file or
// folder, the packages of Python and Node, and a repository.
func scratchFiles(f sio.Files, dir string) []string {
	var below func(rel string, depth int) []string
	below = func(rel string, depth int) []string {
		names, err := f.List(path.Join(dir, rel))
		if err != nil || depth == 0 || slices.Contains(names, ".git") || slices.Contains(names, "pyvenv.cfg") {
			return nil
		}
		var out []string
		for _, n := range names {
			p := path.Join(rel, n)
			if strings.HasPrefix(n, ".") || n == "__pycache__" || n == "node_modules" {
				continue
			}
			if _, err := f.List(path.Join(dir, p)); err != nil { // no folder
				out = append(out, p)
			} else {
				out = append(out, below(p, depth-1)...)
			}
		}
		return out
	}
	out := below("", mostFolders)
	slices.Sort(out)
	return out
}

// stem is the name of a file without its ending.
func stem(p string) string { return strings.TrimSuffix(p, path.Ext(p)) }

// marked gives the name p, whose start is stem, with mark after the stem.
func marked(p, stem, mark string) string { return stem + mark + strings.TrimPrefix(p, stem) }

// grouped gives the files in groups: a script with its output after it, or any other file alone. The output of a script
// starts with the stem of the script and a dot; the longest stem wins.
func grouped(texts map[string][]byte) [][]string {
	var scripts, rest []string
	for n := range texts {
		if shell.IsScript(n) {
			scripts = append(scripts, n)
		} else {
			rest = append(rest, n)
		}
	}
	slices.Sort(scripts)
	slices.Sort(rest)
	out := make([][]string, len(scripts))
	for i, s := range scripts {
		out[i] = []string{s}
	}
	for _, n := range rest {
		best := -1
		for i, s := range scripts {
			if strings.HasPrefix(n, stem(s)+".") && (best < 0 || len(stem(s)) > len(stem(scripts[best]))) {
				best = i
			}
		}
		if best < 0 {
			out = append(out, []string{n})
		} else {
			out[best] = append(out[best], n)
		}
	}
	return out
}

// free gives the first mark, "", "-2" and so on, with which no file of the group g replaces other bytes in dir.
func free(f sio.Files, dir string, g []string, texts map[string][]byte) (string, error) {
	for i := 1; ; i++ {
		mark, taken := "", false
		if i > 1 {
			mark = fmt.Sprintf("-%d", i)
		}
		for _, n := range g {
			p := marked(n, stem(g[0]), mark)
			b, err := f.Read(dir + p)
			if err != nil && !errors.Is(err, sio.ErrNotFound) {
				return "", err
			}
			taken = taken || p == scriptsFile || err == nil && !bytes.Equal(b, texts[n])
		}
		if !taken {
			return mark, nil
		}
	}
}
