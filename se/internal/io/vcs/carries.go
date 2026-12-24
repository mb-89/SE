package vcs

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files/owns"
	"se/internal/io/vcs/gitwords"
)

// change is one file that a commit has otherwise than each of its parents.
type change struct {
	path string
	was  []string // the blobs of the parents, "" where one has no such file
	now  string   // "" where the commit takes it away
}

// sent is a commit of a push, with what it changes.
type sent struct {
	id      string
	parents int
	changes []change
}

// changesOf reads what git log --raw -z writes of a commit: ":100644 100644 <was> <is> M" and the name, with one more ":", mode and
// blob for each other parent. A file of the mode without has no blob.
func changesOf(raw, without string) (cs []change, err error) {
	words := strings.Split(raw, "\x00")
	for i := 0; i < len(words); i++ {
		w := strings.TrimSpace(words[i])
		n := len(w) - len(strings.TrimLeft(w, ":"))
		if n == 0 {
			continue
		}
		f := strings.Fields(w[n:]) // the modes of the parents and of the commit, the blobs in the same order, and the letters
		if i++; len(f) != 2*n+3 || i == len(words) {
			return nil, fmt.Errorf("git log --raw gave the line %q", w)
		}
		blobs := f[n+1 : 2*n+2]
		for k := range blobs {
			if f[k] == "000000" || f[k] == without { // no file
				blobs[k] = ""
			}
		}
		cs = append(cs, change{words[i], blobs[:n], blobs[n]})
	}
	return cs, nil
}

// Carries: see sio.VersionControl. One git log names the files of all commits; the kept process gives the sizes.
func (r *Real) Carries(remote, id, far string, most int) (c sio.Cargo, err error) {
	_, known, err := r.pushAddresses(remote)
	if err != nil {
		return c, err
	}
	args := []string{"log", "--topo-order", "--boundary", "--format=%x1e%m%H %P", "-n", strconv.Itoa(most + 1), "--raw", "--no-abbrev", "-c", "--no-renames", "-z", "--not"}
	for _, n := range known {
		args = append(args, "--remotes="+n)
	}
	if strings.Trim(far, "0") != "" {
		if at, err := r.Tip(far); err == nil { // else this clone does not know what is there
			args = append(args, at)
		}
	}
	log, err := r.git("", append(args, "--not", "--end-of-options", id, "--")...)
	if err != nil {
		return c, err
	}
	var line []sent
	var there []string // the commits of the remote on which the push stands
	for _, part := range strings.Split(log, "\x1e")[1:] {
		head, raw, _ := strings.Cut(part, "\x00")
		names := strings.Fields(head[1:])
		if head[0] == '-' {
			there = append(there, names[0])
			continue
		}
		changes, err := changesOf(raw, "160000") // a submodule brings no text
		if err != nil {
			return c, err
		}
		s := sent{id: names[0], parents: len(names) - 1}
		s.changes = slices.DeleteFunc(changes, func(ch change) bool { return owns.IsLocal(r.Local, ch.path) })
		line = append(line, s)
	}
	knows := len(line) == 0 || len(there) > 0
	for _, n := range known { // more commits than it reads, or a history of its own
		if !knows {
			ref, err := r.git("", "for-each-ref", "--count=1", "refs/remotes/"+n+"/")
			if err != nil {
				return c, err
			}
			knows = ref != ""
		}
	}
	c, err = cargo(line, there, knows, most, func(name string) (string, int64, error) {
		id, typ, n, err := r.ask("info", name)
		if err != nil || typ != "blob" {
			return "", 0, err
		}
		size, err := strconv.ParseInt(string(n), 10, 64)
		return id, size, err
	}, id)
	if err != nil || knows || len(c.Files) == 0 {
		return c, err
	}
	nowhere, err := r.git("", "rev-list", "--not", "--remotes", "--not", "--end-of-options", id, "--")
	if err != nil {
		return c, err
	}
	c.Files = elsewhere(c.Files, gitwords.Lines(nowhere))
	return c, nil
}

// cargo gives what the commits of line bring, newest first, to a remote that has the commits there; knows: this clone knows what it has. about gives the id and the size of the
// blob that a name names, "" for none.
func cargo(line []sent, there []string, knows bool, most int, about func(name string) (string, int64, error), id string) (c sio.Cargo, err error) {
	c.All, c.Known = len(line) <= most, knows
	line = line[:min(most, len(line))]
	c.Joins = slices.ContainsFunc(line, func(s sent) bool { return s.parents > 1 })
	if len(there) == 1 && c.All && !slices.ContainsFunc(line, func(s sent) bool { return s.parents != 1 }) {
		c.From = there[0]
	}
	held, mine := map[string]bool{"": true}, map[string]bool{} // the blobs that the remote has, and those that come
	for _, s := range slices.Backward(line) {                  // from the oldest on
		for _, ch := range s.changes {
			for _, b := range ch.was {
				held[b] = held[b] || !mine[b]
			}
		}
		for _, ch := range s.changes {
			if held[ch.now] { // it goes, or it is a text of the remote under another name
				continue
			}
			mine[ch.now] = true
			f := sio.Carried{Commit: s.id, Path: ch.path, Blob: ch.now, Was: -1}
			if _, f.Size, err = about(ch.now); err != nil {
				return c, err
			}
			for _, b := range ch.was {
				if b == "" {
					continue
				}
				_, size, err := about(b)
				if err != nil {
					return c, err
				}
				f.Was = max(f.Was, size)
			}
			at, _, err := about(id + ":" + ch.path)
			if err != nil && !errors.Is(err, errMissing) {
				return c, err
			}
			f.Last = at == ch.now
			c.Files = append(c.Files, f)
		}
	}
	return c, nil
}

// Carries: see sio.VersionControl.
func (f *Fake) Carries(remote, id, far string, most int) (c sio.Cargo, err error) {
	_, out, err := f.Outgoing(remote, id, 0, nil)
	if err != nil {
		return c, err
	}
	at, err := f.resolve(id)
	if err != nil {
		return c, err
	}
	held := map[string]bool{}
	if there, err := f.resolve(far); far != "" && err == nil {
		held = f.ancestors(there)
	}
	out = slices.DeleteFunc(out, func(s sio.Sent) bool { return held[s.ID] })
	var line []sent
	var there []string
	sizes := map[string]int64{}
	blob := func(tree map[string][]byte, p string) string {
		id := textID(tree, p)
		sizes[id] = int64(len(tree[p]))
		return id
	}
	for _, s := range out {
		parents, now := f.parents(s.ID), f.treeOf(s.ID)
		one := sent{id: s.ID, parents: len(parents)}
		names := diff(f.treeOf(first(parents)), now)
		for _, p := range parents {
			d := diff(f.treeOf(p), now)
			names = slices.DeleteFunc(names, func(n string) bool { return !slices.Contains(d, n) })
			if !slices.ContainsFunc(out, func(o sio.Sent) bool { return o.ID == p }) && !slices.Contains(there, p) {
				there = append(there, p)
			}
		}
		for _, n := range names {
			ch := change{path: n, now: blob(now, n)}
			for _, p := range parents {
				ch.was = append(ch.was, blob(f.treeOf(p), n))
			}
			if !f.Tree.IsLocal(n) {
				one.changes = append(one.changes, ch)
			}
		}
		line = append(line, one)
	}
	knows := len(line) == 0 || len(there) > 0
	c, err = cargo(line, there, knows, most, func(name string) (string, int64, error) {
		if _, p, ok := strings.Cut(name, ":"); ok {
			name = blob(f.treeOf(at), p)
		}
		return name, sizes[name], nil
	}, id)
	if err == nil && !knows {
		c.Files = elsewhere(c.Files, f.without(f.ancestors(at), f.there("refs/remotes/")))
	}
	return c, err
}

// elsewhere marks those of the files whose commit a remote of this clone has; nowhere are the commits that none has.
func elsewhere(fs []sio.Carried, nowhere []string) []sio.Carried {
	none := map[string]bool{}
	for _, id := range nowhere {
		none[id] = true
	}
	for i, f := range fs {
		fs[i].Elsewhere = !none[f.Commit]
	}
	return fs
}

// first gives the first of ps, "" for none.
func first(ps []string) string {
	if len(ps) == 0 {
		return ""
	}
	return ps[0]
}
