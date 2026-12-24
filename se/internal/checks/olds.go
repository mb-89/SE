package checks

import (
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/items"
	"se/internal/keep"
	"se/internal/vc"
)

// This file tells what stood in the project at the last push. A new rule finds faults in work that nobody touched: an old
// place is a warning, a new or changed one is an error. Git tells it, so nobody keeps a list, and the number of the old places
// can only fall. A rule takes part by its field places.

// old says of each finding of the rule r in the file p whether the project had its place at the last push. nil: the rule asks
// no such thing, or its level in force stops no push. A place that moved to another file is old while the changed files hold no
// more of its kind than they did.
func (t *checkRun) old(r rule, severity, p string, b []byte, found []Finding) []bool {
	if r.places == nil || len(found) == 0 || !stops(severity) {
		return nil
	}
	t.rests.git = true
	was, err := t.past()
	if err != nil {
		t.miss(r.id, err)
	}
	if was == nil {
		return nil
	}
	unread := false // a file of now that does not read can hold a new place
	count := func(run *checkRun, p string, by int, n map[string]int) {
		b, err := run.read(p)
		if err != nil {
			unread = unread || run == t && !errors.Is(err, sio.ErrNotFound)
			return
		}
		for _, k := range r.places(run, p, b, r.find(run.x, run, p, b)) {
			n[k] += by
		}
	}
	here := map[string]int{}
	count(was, p, 1, here)
	var more map[string]int // what the changed files hold now and did not hold then
	out := make([]bool, len(found))
	for i, k := range r.places(t, p, b, found) {
		if here[k] > 0 {
			here[k]--
			out[i] = true
			continue
		}
		if more == nil {
			more = map[string]int{}
			for _, q := range slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(was.before.changed), p)))) {
				if r.reads(q) && !items.Planted(q) {
					count(t, q, 1, more)
					count(was, q, -1, more)
				}
			}
		}
		out[i] = more[k] <= 0 && !unread
	}
	return out
}

var number = regexp.MustCompile(`\d+`)

// byText are the places of a rule whose finding is about one line: the text of the line, and the cause without its numbers, for
// a cause can name another line.
func byText(_ *checkRun, _ string, b []byte, found []Finding) []string {
	lines := strings.Split(string(b), "\n")
	return placesOf(found, func(f Finding) string {
		line := ""
		if f.Line > 0 && f.Line <= len(lines) {
			line = strings.Join(strings.Fields(lines[f.Line-1]), " ")
		}
		return line + "\x00" + number.ReplaceAllString(f.Cause, "#")
	})
}

// placesOf gives the place of each finding.
func placesOf(found []Finding, place func(f Finding) string) []string {
	out := make([]string, len(found))
	for i, f := range found {
		out[i] = place(f)
	}
	return out
}

// byCause are the places of a rule whose cause names the thing itself, such as an entry of a contract.
func byCause(_ *checkRun, _ string, _ []byte, found []Finding) []string {
	return placesOf(found, func(f Finding) string { return f.Cause })
}

// byFile is the place of a rule about a whole file: each change of the file makes a new one.
func byFile(_ *checkRun, _ string, b []byte, found []Finding) []string {
	text := keep.LF(string(b)) // Git gives the line ends of the system to each checkout
	return placesOf(found, func(f Finding) string { return f.Cause + "\x00" + text })
}

// byItem is the place of a rule about the item in the file: its ID. The cause can name another file, which can move.
func byItem(_ *checkRun, _ string, b []byte, found []Finding) []string {
	return placesOf(found, func(Finding) string { return vc.NormalID(vc.ItemID(b)) })
}

// before gives the files of the project as they were at the commit rev.
type before struct {
	sio.Files
	git     sio.VersionControl
	rev     string
	changed []string // the files that differ from rev now
}

func (f before) Read(p string) ([]byte, error) {
	if slices.Contains(f.changed, p) {
		return f.git.Show(f.rev, p)
	}
	return f.Files.Read(p)
}

func (f before) List(dir string) ([]string, error) {
	names, _ := f.Files.List(dir) // a folder that is gone now can have been there
	names = slices.DeleteFunc(names, func(n string) bool { return slices.Contains(f.changed, path.Join(dir, n)) })
	for _, p := range f.changed {
		if path.Dir(p) == path.Clean(dir) {
			if _, err := f.Read(p); err == nil {
				names = append(names, path.Base(p))
			}
		}
	}
	return names, nil
}

// past gives a run on the project as it was at the last push, read once per run; nil with no commit, and where Git does not tell
// the last push.
func (t *checkRun) past() (*checkRun, error) {
	if t.headID == "" {
		head, err := t.x.VCS.Tip("HEAD")
		if errors.Is(err, sio.ErrNotFound) || errors.Is(err, gitwords.ErrNoRepo) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		t.headID = head
	}
	if t.pushedAt != t.headID {
		rev, doubt, err := lastPush(t.x)
		if err != nil {
			return nil, err
		}
		if t.doubt = doubt; doubt != nil {
			rev = ""
		}
		t.pushed, t.pushedAt = rev, t.headID
	}
	rev := t.pushed
	if rev == "" {
		return nil, nil // nobody knows what is old, so nothing is
	}
	if was := t.was[rev]; was != nil {
		return was, nil
	}
	f := before{Files: t.x.Files, git: t.x.VCS, rev: rev}
	var err error
	if f.changed, err = t.x.VCS.Changed(f.rev); err != nil {
		return nil, err
	}
	x := t.x
	x.Files = f
	was := newRun(x)
	was.before = &f
	was.listed = slices.Compact(slices.Sorted(slices.Values(append(t.tree(), f.changed...)))) // a file that came since does not read
	t.was[rev] = was
	return was, nil
}
