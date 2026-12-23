package learn

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/learn/retro"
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
type Held struct {
	File, Why string
	Private   bool // it holds private data: no list names it, for the list is committed
}

// Record is what one record of the scratch folder committed.
type Record struct {
	Index   string // the list of the scripts; "" when the scratch folder has no file
	Scripts []Script
	Other   []string // committed files that are no script and no output of one
	Held    []Held
	Commit  string // "" when all of it was committed before
}

// Line is the line for the field report; "" when nothing was committed.
func (r Record) Line() string {
	if r.Commit == "" {
		return ""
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
// and a list that names them. The commit takes only that folder, and the files leave the scratch folder only after it. A
// file in which the private check finds something stays, and so does the output of such a script: a repository may be
// public, and a commit is for good (F54.d). A binary file, a large one and one that Git ignores stay too, and the list names them.
func RecordScripts(x sio.IO) (Record, error) {
	names := scratchFiles(x.Files, scratchDir)
	if len(names) == 0 {
		return Record{}, nil
	}
	private, err := PrivateList(x)
	if err != nil {
		return Record{}, err
	}
	dir := scriptsDir + recordOwner(x) + "/"
	r := Record{Index: dir + scriptsFile}
	texts := map[string][]byte{}
	var groups [][]string
	for _, g := range grouped(names) {
		var kept []string
		closed := false
		for _, n := range g {
			b, err := x.Files.Read(scratchDir + n)
			_, inName := private.Scrub(n)
			_, hits := private.Scrub(string(b))
			switch {
			case closed:
				r.Held = append(r.Held, Held{n, "it goes with " + g[0], true})
			case err != nil:
				r.Held = append(r.Held, Held{n, "SE cannot read it", true})
			case len(inName) > 0:
				r.Held = append(r.Held, Held{n, "its name holds a " + inName[0].Label, true})
			case len(hits) > 0:
				r.Held = append(r.Held, Held{n, fmt.Sprintf("line %d holds a %s", hits[0].Line, hits[0].Label), true})
			case bytes.IndexByte(b, 0) >= 0:
				r.Held = append(r.Held, Held{File: n, Why: "binary"})
			case len(b) > mostBytes:
				r.Held = append(r.Held, Held{File: n, Why: fmt.Sprintf("%.1f MB, over 1 MB", float64(len(b))/mostBytes)})
			default:
				texts[n] = b
				kept = append(kept, n)
			}
			closed = closed || n == g[0] && len(kept) == 0 && r.Held[len(r.Held)-1].Private
		}
		if len(kept) > 0 {
			groups = append(groups, kept)
		}
	}
	old, err := x.Files.Read(r.Index)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return Record{}, err
	}
	first := "---\nformat: " + scriptsFormat + "\n---\n\n# Scripts\n\nEach one ran once in a session, and its output is beside it.\n\n"
	list := cmp.Or(string(old), first)
	add := func(line string) {
		if eol := keep.EOL(list); !slices.Contains(strings.Split(keep.LF(list), "\n"), line) {
			if !strings.HasSuffix(list, "\n") {
				list += eol
			}
			list += line + eol
		}
	}
	to := map[string]string{} // a file of the scratch folder -> its name below dir
	for _, g := range groups {
		mark, err := free(x.Files, dir, g, texts)
		if err != nil {
			return Record{}, err
		}
		for _, n := range g {
			to[n] = marked(n, stem(g[0]), mark)
			if err := x.Files.Write(dir+to[n], texts[n], owner); err != nil {
				return Record{}, err
			}
		}
	}
	ignored, err := notTaken(x.VCS, dir, to)
	if err != nil {
		return Record{}, err
	}
	for _, n := range ignored { // no commit has it, so it stays in the scratch folder, and there alone
		if err := x.Files.Remove(dir+to[n], owner); err != nil {
			return Record{}, err
		}
		r.Held = append(r.Held, Held{File: n, Why: "Git ignores it"})
		delete(texts, n)
	}
	for _, g := range groups {
		var in []string
		for _, n := range g {
			if _, ok := texts[n]; ok {
				in = append(in, to[n])
			}
		}
		if len(in) == 0 {
			continue
		}
		switch line := "- `" + in[0] + "`"; {
		case !shell.IsScript(in[0]):
			r.Other = append(r.Other, in[0])
			add(line + ", no script")
		case len(in) > 1:
			add(line + ", output: `" + strings.Join(in[1:], "`, `") + "`")
			r.Scripts = append(r.Scripts, Script{in[0], in[1:]})
		default:
			add(line)
			r.Scripts = append(r.Scripts, Script{Name: in[0]})
		}
	}
	for _, h := range r.Held {
		if !h.Private {
			add("- `" + h.File + "`, not committed: " + h.Why)
		}
	}
	if list == first {
		return Record{Held: r.Held}, nil // nothing to keep
	}
	if err := keep.Replace(x.Files, r.Index, owner, old, []byte(list)); err != nil {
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

// notTaken gives the files of to, sorted, that Git takes into no commit: they are not in HEAD, and Git does not show them as new.
func notTaken(g sio.VersionControl, dir string, to map[string]string) ([]string, error) {
	untracked, changed, err := g.Uncommitted()
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{}
	for _, p := range slices.Concat(untracked, changed) {
		taken[p] = true
	}
	var out []string
	for _, n := range slices.Sorted(maps.Keys(to)) {
		if !taken[dir+to[n]] {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	head, err := g.Files("HEAD")
	if err != nil {
		return nil, err
	}
	for _, p := range head {
		taken[p] = true
	}
	return slices.DeleteFunc(out, func(n string) bool { return taken[dir+to[n]] }), nil
}

// committedScripts gives the scripts of docs/scripts that the commits of the log brought and that are there still, a name
// once: with each folder that has a script of this name, and whether an output stands beside one of them.
func committedScripts(g sio.VersionControl, log []sio.Commit) ([]retro.Script, error) {
	brought := map[string]bool{}
	for _, c := range log {
		for _, p := range c.Files {
			if strings.HasPrefix(p, scriptsDir) {
				brought[p] = true
			}
		}
	}
	if len(brought) == 0 {
		return nil, nil
	}
	all, err := g.Files("HEAD")
	if err != nil {
		return nil, err
	}
	names := map[string][]string{} // the folder of a record -> its files
	for _, p := range all {
		if folder, name, ok := strings.Cut(strings.TrimPrefix(p, scriptsDir), "/"); ok && strings.HasPrefix(p, scriptsDir) && name != scriptsFile {
			names[folder] = append(names[folder], name)
		}
	}
	by, fresh := map[string]*retro.Script{}, map[string]bool{}
	for _, folder := range slices.Sorted(maps.Keys(names)) {
		for _, group := range grouped(names[folder]) {
			name, p := group[0], scriptsDir+folder+"/"+group[0]
			if !shell.IsScript(name) {
				continue
			}
			if by[name] == nil {
				by[name] = &retro.Script{Path: p}
			}
			s := by[name]
			s.Work, s.Output = append(s.Work, folder), s.Output || len(group) > 1
			fresh[name] = fresh[name] || brought[p]
		}
	}
	var out []retro.Script
	for _, name := range slices.Sorted(maps.Keys(by)) {
		if fresh[name] {
			out = append(out, *by[name])
		}
	}
	return out, nil
}

// scratchFiles gives the files below dir, by their names there, sorted. What a tool put there stays out: a hidden file or
// folder, the packages of Python and Node, and a repository. A link stays out too: what lies behind it is not of the folder,
// and the record removes what it commits.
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
			if strings.HasPrefix(n, ".") || n == "__pycache__" || n == "node_modules" || f.Linked(path.Join(dir, p)) {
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
func grouped(names []string) [][]string {
	var scripts, rest []string
	for _, n := range names {
		if shell.IsScript(n) {
			scripts = append(scripts, n)
		} else {
			rest = append(rest, n)
		}
	}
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
