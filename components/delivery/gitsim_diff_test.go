// se:template se/go-package 1.0.0

package delivery_test

import (
	"archive/tar"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// The git sim's diff, archive and ls-tree (gitsim_test.go holds its repositories), as the field
// report's guard and its platform warning read a branch: a diff of a range a...b (from their merge
// base) or a..b with --unified=<n>, --name-status and -z, each file whole as git names it, without
// rename detection; a tree's files as a tar; a tree's paths.

func (s *gitSim) diffRange(r *simRepo, spec string) (map[string]string, map[string]string, *refusal) {
	var from, to string
	switch {
	case strings.Contains(spec, "..."):
		a, b, _ := strings.Cut(spec, "...")
		ia, okA := s.resolve(r, a)
		ib, okB := s.resolve(r, b)
		if !okA || !okB {
			return nil, nil, refusedWith(128, "fatal: ambiguous argument '%s': unknown revision or path not in the working tree.", spec)
		}
		from, to = s.base(ia, ib), ib
	case strings.Contains(spec, ".."):
		a, b, _ := strings.Cut(spec, "..")
		ia, okA := s.resolve(r, a)
		ib, okB := s.resolve(r, b)
		if !okA || !okB {
			return nil, nil, refusedWith(128, "fatal: ambiguous argument '%s'", spec)
		}
		from, to = ia, ib
	default:
		return nil, nil, refusedWith(129, "git sim: diff %s", spec)
	}
	return s.files(from), s.files(to), nil
}

func (s *gitSim) diff(r *simRepo, args []string) (string, *refusal) {
	if len(args) == 2 && args[0] == "--name-only" && args[1] == "--diff-filter=U" {
		return lines(r.conflicts), nil // the files a merge stopped in
	}
	unified, nameStatus, nameOnly, nul := 3, false, false, false
	src, dst := "a/", "b/"
	var spec string
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--unified="):
			unified, _ = strconv.Atoi(strings.TrimPrefix(a, "--unified="))
		case strings.HasPrefix(a, "--src-prefix="):
			src = strings.TrimPrefix(a, "--src-prefix=")
		case strings.HasPrefix(a, "--dst-prefix="):
			dst = strings.TrimPrefix(a, "--dst-prefix=")
		case a == "--name-status":
			nameStatus = true
		case a == "--name-only":
			nameOnly = true
		case a == "--no-renames":
		case a == "-z":
			nul = true
		case strings.HasPrefix(a, "-"):
			return "", refusedWith(129, "git sim: diff %s", a)
		default:
			spec = a
		}
	}
	if !strings.Contains(spec, "..") {
		return s.diffWorkingTree(r, spec, nameOnly)
	}
	old, now, refused := s.diffRange(r, spec)
	if refused != nil {
		return "", refused
	}
	paths := map[string]bool{}
	for p := range old {
		paths[p] = true
	}
	for p := range now {
		paths[p] = true
	}
	var b strings.Builder
	for _, path := range sortedKeys(boolKeys(paths)) {
		before, had := old[path]
		after, has := now[path]
		if had && has && before == after {
			continue
		}
		status := "M"
		if !had {
			status = "A"
		} else if !has {
			status = "D"
		}
		if nameStatus {
			if nul {
				b.WriteString(status + "\x00" + path + "\x00")
			} else {
				b.WriteString(status + "\t" + path + "\n")
			}
			continue
		}
		fmt.Fprintf(&b, "diff --git %s%s %s%s\n", src, path, dst, path)
		minus, plus := src+path, dst+path
		if !had {
			minus = "/dev/null"
		}
		if !has {
			plus = "/dev/null"
		}
		fmt.Fprintf(&b, "--- %s\n+++ %s\n", minus, plus)
		b.WriteString(hunks(textLines(before), textLines(after), unified))
	}
	return b.String(), nil
}

func boolKeys(m map[string]bool) map[string]string {
	out := map[string]string{}
	for k := range m {
		out[k] = ""
	}
	return out
}

func textLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// edit is one line of an edit script: ' ' kept, '-' removed, '+' added, with its line numbers.
type edit struct {
	op       byte
	text     string
	old, new int
}

// hunks is a unified diff of a and b with context lines around each change, by their longest
// common subsequence.
func hunks(a, b []string, context int) string {
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var script []edit
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			script = append(script, edit{' ', a[i], i, j})
			i, j = i+1, j+1
		case j < len(b) && (i == len(a) || lcs[i][j+1] >= lcs[i+1][j]):
			script = append(script, edit{'+', b[j], i, j})
			j++
		default:
			script = append(script, edit{'-', a[i], i, j})
			i++
		}
	}
	var out strings.Builder
	for k := 0; k < len(script); {
		if script[k].op == ' ' {
			k++
			continue
		}
		start := max(0, k-context)
		end := k
		for end < len(script) {
			if script[end].op != ' ' {
				end++
				continue
			}
			run := end
			for run < len(script) && script[run].op == ' ' {
				run++
			}
			if run-end > 2*context || run == len(script) {
				end = min(end+context, len(script))
				break
			}
			end = run
		}
		oldStart, newStart, oldCount, newCount := script[start].old, script[start].new, 0, 0
		var body strings.Builder
		for _, e := range script[start:end] {
			body.WriteString(string(e.op) + e.text + "\n")
			if e.op != '+' {
				oldCount++
			}
			if e.op != '-' {
				newCount++
			}
		}
		fmt.Fprintf(&out, "@@ -%s +%s @@\n%s", span(oldStart, oldCount), span(newStart, newCount), body.String())
		k = end
	}
	return out.String()
}

// span is a hunk's line range as git writes it: its first line and, unless one, its count.
func span(start, count int) string {
	if count == 0 {
		return fmt.Sprintf("%d,0", start)
	}
	if count == 1 {
		return strconv.Itoa(start + 1)
	}
	return fmt.Sprintf("%d,%d", start+1, count)
}

func (s *gitSim) archive(r *simRepo, args []string) (string, *refusal) {
	rev := args[len(args)-1]
	id, ok := s.resolve(r, rev)
	if !ok {
		return "", refusedWith(128, "fatal: not a valid object name: %s", rev)
	}
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	files := s.files(id)
	for _, name := range sortedKeys(files) {
		_ = w.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(files[name])), Typeflag: tar.TypeReg})
		_, _ = w.Write([]byte(files[name]))
	}
	_ = w.Close()
	return b.String(), nil
}

// lsTree is `ls-tree [-r] [-l] [-z] [--name-only] <rev> [--] [<path>...]`: the names of the files
// under the paths (every file without one), or without -r the entries right below each, as git
// names them; with -r -l each file's line is `100644 blob <id> <size>\t<name>`, with -z each line
// ends in NUL (the template engine's read of a ref's templates).
func (s *gitSim) lsTree(r *simRepo, args []string) (string, *refusal) {
	recursive, long, nul := false, false, false
	var rev string
	var paths []string
	for _, a := range args {
		switch {
		case a == "-r":
			recursive = true
		case a == "-l":
			long = true
		case a == "-z":
			nul = true
		case a == "--" || strings.HasPrefix(a, "-"):
		case rev == "":
			rev = a
		default:
			paths = append(paths, strings.TrimSuffix(a, "/"))
		}
	}
	id, ok := s.resolve(r, rev)
	if !ok {
		return "", refusedWith(128, "fatal: not a tree object")
	}
	files := s.files(id)
	if len(paths) == 0 && recursive {
		return treeLines(sortedKeys(files), files, long, nul), nil
	}
	if len(paths) == 0 {
		paths = []string{""}
	}
	found := map[string]bool{}
	for _, name := range sortedKeys(files) {
		for _, path := range paths {
			rest, under := name, path == ""
			if !under {
				rest, under = strings.CutPrefix(name, path+"/")
			}
			switch {
			case name == path:
				found[name] = true
			case under && recursive:
				found[name] = true
			case under:
				first, _, _ := strings.Cut(rest, "/")
				found[strings.TrimPrefix(path+"/"+first, "/")] = true
			}
		}
	}
	return treeLines(sortedKeys(boolKeys(found)), files, long, nul), nil
}

// treeLines is ls-tree's answer for names: with long a file's line carries its mode, blob id and
// size (a folder's is the name alone, as the sim keeps no trees), with nul each line ends in NUL.
func treeLines(names []string, files map[string]string, long, nul bool) string {
	var out strings.Builder
	for _, name := range names {
		if text, file := files[name]; long && file {
			fmt.Fprintf(&out, "100644 blob %s %7d\t", blobID(text), len(text))
		}
		out.WriteString(name)
		if nul {
			out.WriteByte(0)
		} else {
			out.WriteByte('\n')
		}
	}
	return out.String()
}

// diffWorkingTree is `diff --name-only <rev>`: the tracked files (of rev or the index) whose
// working tree differs from rev, deleted ones included, sorted.
func (s *gitSim) diffWorkingTree(r *simRepo, spec string, nameOnly bool) (string, *refusal) {
	id, ok := s.resolve(r, spec)
	if !ok || !nameOnly {
		return "", refusedWith(129, "git sim: diff %s (only --name-only <rev> against the working tree)", spec)
	}
	old, disk := s.files(id), s.disk(r)
	tracked := map[string]bool{}
	for p := range old {
		tracked[p] = true
	}
	for p := range r.index {
		tracked[p] = true
	}
	var out []string
	for _, path := range sortedKeys(boolKeys(tracked)) {
		before, had := old[path]
		after, has := disk[path]
		if !had || !has || before != after {
			out = append(out, path)
		}
	}
	return lines(out), nil
}

// lsFiles is `ls-files --others --exclude-standard [--full-name]`: the files on disk neither HEAD
// nor the index tracks, from the top, sorted.
func (s *gitSim) lsFiles(r *simRepo, args []string) (string, *refusal) {
	others := false
	for _, a := range args {
		switch a {
		case "--others":
			others = true
		case "--exclude-standard", "--full-name":
		default:
			return "", refusedWith(129, "git sim: ls-files %s", a)
		}
	}
	if !others {
		return "", refusedWith(129, "git sim: ls-files without --others")
	}
	head := s.files(r.headCommit())
	var out []string
	for _, name := range sortedKeys(s.disk(r)) {
		_, inHead := head[name]
		_, staged := r.index[name]
		if !inHead && !staged {
			out = append(out, name)
		}
	}
	return lines(out), nil
}
