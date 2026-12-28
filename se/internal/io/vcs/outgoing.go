package vcs

import (
	"bytes"
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
)

// This file tells what a push sends (WQ4.4): sio.VersionControl, Outgoing.

// capped keeps what is written to it, and takes no more than most bytes; most 0: all.
type capped struct {
	b    bytes.Buffer // no part of its own: io.Copy would fill it past Write
	most int
	full bool
}

func (c *capped) String() string { return c.b.String() }

func (c *capped) Write(b []byte) (int, error) {
	if c.most > 0 && c.b.Len()+len(b) > c.most {
		c.full = true
		return 0, sio.ErrTooMuch // the reader ends, and git with it
	}
	return c.b.Write(b)
}

// sentFormat is what git log writes of each commit before its lines: a line begins with \x1e.
const sentFormat = "%x1e%H%x1f%aI%x1f%an <%ae>%x1f%B%x1f"

// Outgoing: see sio.VersionControl.
func (r *Real) Outgoing(remote, ref string, most int, wanted func(string) bool) ([]string, []sio.Sent, error) {
	addresses, known, err := r.pushAddresses(remote)
	if err != nil {
		return nil, nil, err
	}
	if wanted != nil && !slices.ContainsFunc(addresses, wanted) {
		return addresses, nil, nil
	}
	var sent []sio.Sent
	name := strings.TrimPrefix(ref, "refs/tags/")
	out, err := r.git("", "for-each-ref", "--format=%(objecttype)%1f%(taggername) %(taggeremail)%1f%(contents)", "refs/tags/"+name)
	if err != nil {
		return addresses, nil, err
	}
	if f := strings.SplitN(out, "\x1f", 3); len(f) == 3 && f[0] == "tag" {
		sent = append(sent, sio.Sent{Commit: sio.Commit{ID: "tag " + name, Author: f[1], Message: strings.TrimSpace(f[2])}})
	}
	// Each option undoes a setting of the person that changes what git writes. --cc shows of a merge what no parent has.
	args := []string{"log", "--text", "--format=" + sentFormat, "-p", "--cc", "-U0", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames",
		"--src-prefix=a/", "--dst-prefix=b/", "--submodule=short"}
	if len(known) > 0 {
		args = append(args, "--not")
		for _, n := range known {
			args = append(args, "--remotes="+n)
		}
		args = append(args, "--not") // back to what counts
	}
	args = append(args, "--end-of-options", cmp.Or(ref, "HEAD"))
	log, err := r.gitMost(most, append(args, "--")...)
	if err != nil {
		return addresses, nil, err
	}
	return addresses, append(sent, sentOf(log)...), nil
}

// pushAddresses gives the addresses that git pushes to for the remote, and the remotes with one of them: what their
// branches hold here is there. A name that is no remote is an address.
func (r *Real) pushAddresses(remote string) (addresses, known []string, err error) {
	out, err := r.git("", "remote", "-v")
	if err != nil {
		return nil, nil, err
	}
	at, from := map[string][]string{}, map[string]string{}
	for _, l := range lines(out) {
		name, address, _ := strings.Cut(l, "\t")
		if address, ok := strings.CutSuffix(address, " (push)"); ok {
			at[name] = append(at[name], address)
		} else if address, ok := strings.CutSuffix(address, " (fetch)"); ok {
			from[name] = address
		}
	}
	if len(at[remote]) > 0 {
		if !slices.Equal(at[remote], []string{from[remote]}) { // what the branches hold here is of another place
			return at[remote], nil, nil
		}
		return at[remote], []string{remote}, nil
	}
	out, err = r.git("", "ls-remote", "--get-url", "--", remote)
	if err != nil {
		return nil, nil, err
	}
	addresses = []string{cmp.Or(strings.TrimSpace(out), remote)}
	for _, n := range slices.Sorted(maps.Keys(at)) {
		if slices.Contains(at[n], addresses[0]) {
			known = append(known, n)
		}
	}
	return addresses, known, nil
}

// gitMost is git for an answer of at most so many bytes: more gives sio.ErrTooMuch, and git ends.
func (r *Real) gitMost(most int, args ...string) (string, error) {
	o := &capped{most: most}
	out, err := r.gitTo(o, nil, []string{"-c", "core.quotePath=false", "-c", "log.showRoot=true"}, "", args...)
	if o.full {
		return "", sio.ErrTooMuch
	}
	return out, err
}

var hunkHead = regexp.MustCompile(`^(@@+) .*\+(\d+)(?:,\d+)? @@`)

// sentOf reads the output of git log in sentFormat with its patches.
func sentOf(log string) []sio.Sent {
	var out []sio.Sent
	for i, rec := range strings.Split("\n"+log, "\n\x1e") {
		f := strings.SplitN(rec, "\x1f", 5)
		if i == 0 || len(f) < 5 {
			continue
		}
		date, _ := time.Parse(time.RFC3339, f[1])
		s := sio.Sent{Commit: sio.Commit{ID: f[0], Date: date, Author: f[2], Message: strings.TrimSpace(f[3])}}
		path, parents, line := "", 0, 0 // parents 0: no hunk began
		next := 0                       // the line after the last one that was added, 0 for none
		for l := range strings.Lines(f[4]) {
			l = strings.TrimSuffix(l, "\n")
			if m := hunkHead.FindStringSubmatch(l); m != nil {
				parents, next = len(m[1])-1, 0
				line, _ = strconv.Atoi(m[2])
				continue
			}
			switch {
			case strings.HasPrefix(l, "diff --"):
				path, parents = "", 0
				if _, b, ok := strings.Cut(l, " b/"); ok { // a new file with no line has no other head
					s.Adds = append(s.Adds, sio.Added{Path: strings.TrimSuffix(b, `"`)})
				}
			case parents == 0 && strings.HasPrefix(l, "+++ "):
				path = pathOf(l[len("+++ "):])
			case parents == 0 || len(l) < parents || strings.HasPrefix(l, `\`):
			case strings.Contains(l[:parents], "-"): // a line that went
			case strings.Trim(l[:parents], "+") != "": // a line that a parent has
				line, next = line+1, 0
			default:
				if text := l[parents:]; next == line && next > 0 {
					s.Adds[len(s.Adds)-1].Text += "\n" + text
				} else {
					s.Adds = append(s.Adds, sio.Added{Path: path, Line: line, Text: text})
				}
				line++
				next = line
			}
		}
		s.Adds = slices.DeleteFunc(s.Adds, func(a sio.Added) bool { // the other lines of the file name it already
			return a.Line == 0 && slices.ContainsFunc(s.Adds, func(b sio.Added) bool { return b.Line > 0 && b.Path == a.Path })
		})
		for i := range s.Adds {
			s.Adds[i].Text = plain(s.Adds[i].Text)
		}
		out = append(out, s)
	}
	return out
}

// plain gives the words of a text of a file: those of UTF-16, as Windows writes it, and none of a file that is no text.
func plain(s string) string {
	switch n := strings.Count(s, "\x00"); {
	case n == 0:
		return s
	case 5*n > 2*len(s):
		return strings.ReplaceAll(s, "\x00", "")
	}
	return ""
}

// pathOf gives the path of a head line of a patch: b/a.md, or "b/a\tb.md" where the name has a sign that git escapes.
func pathOf(s string) string {
	s = strings.TrimSuffix(s, "\t")
	if u, err := strconv.Unquote(s); err == nil {
		s = u
	}
	return strings.TrimPrefix(s, "b/")
}

// Outgoing: see sio.VersionControl. A line that is in no parent is one that the commit adds.
func (f *Fake) Outgoing(remote, ref string, most int, wanted func(string) bool) ([]string, []sio.Sent, error) {
	if !f.repo {
		return nil, nil, ErrNoRepo
	}
	address, isRemote := f.RemoteURL(remote)
	if !isRemote {
		address = remote
	}
	if wanted != nil && !wanted(address) {
		return []string{address}, nil, nil
	}
	id, err := f.resolve(ref)
	if err != nil {
		return []string{address}, nil, err
	}
	there := map[string]bool{}
	rs, _ := f.Remotes()
	for _, r := range rs {
		if r.URL != address {
			continue
		}
		for _, tip := range f.under("refs/remotes/" + r.Name + "/") {
			for c := range f.ancestors(tip) {
				there[c] = true
			}
		}
	}
	ids := f.ancestors(id)
	for c := range there {
		delete(ids, c)
	}
	var out []sio.Sent
	size := 0
	if text, ok := f.tagged[strings.TrimPrefix(ref, "refs/tags/")]; ok {
		out = append(out, sio.Sent{Commit: sio.Commit{ID: "tag " + strings.TrimPrefix(ref, "refs/tags/"), Message: text}})
	}
	old := f.sorted(ids)
	slices.Reverse(old)
	for _, id := range old {
		c, err := f.Head(id)
		if err != nil {
			return nil, nil, err
		}
		s := sio.Sent{Commit: c}
		var before []map[string]bool
		for _, p := range f.parents(id) {
			had := map[string]bool{}
			for path, b := range f.treeOf(p) {
				for l := range strings.Lines(string(b)) {
					had[path+"\x00"+strings.TrimSuffix(l, "\n")] = true
				}
			}
			before = append(before, had)
		}
		tree := f.treeOf(id)
		for _, path := range slices.Sorted(maps.Keys(tree)) {
			n, next := 0, 0
			for l := range strings.Lines(string(tree[path])) {
				n++
				l = strings.TrimSuffix(l, "\n")
				if slices.ContainsFunc(before, func(had map[string]bool) bool { return had[path+"\x00"+l] }) {
					continue
				}
				if size += len(l) + 1; most > 0 && size > most {
					return []string{address}, nil, sio.ErrTooMuch
				}
				if next == n && next > 0 {
					s.Adds[len(s.Adds)-1].Text += "\n" + l
				} else {
					s.Adds = append(s.Adds, sio.Added{Path: path, Line: n, Text: l})
				}
				next = n + 1
			}
		}
		out = append(out, s)
	}
	return []string{address}, out, nil
}
