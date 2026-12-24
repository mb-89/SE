// Package takes looks at the files that a commit or a push takes: a private text, a file that SE derived, and what makes the repository
// large for good stay out of it.
package takes

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"se/internal/checks/testfile"
	"se/internal/derived"
	sio "se/internal/io"
	"se/internal/io/programs/quote"
	"se/internal/learn/retro/tracked"
	"se/internal/sentinel/line"
	"se/internal/state"
)

// The rules of the sentinel for the private files that no commit adds.
const (
	HandoverName = "git.handover"
	RetroName    = "git.retro"
	HomeName     = "templates.home"
)

// Taken is a refusal of one of the looks at the files of a commit or a push.
type Taken = line.Entry

// private gives the entries of the private files among files that a commit would add. A handover is private, in version control it is a leak
// (HND1): docs/handover.md, HANDOVER.md or handover.md in any folder (state.IsHandoverFile). So is the report of a retro (F57.h). A
// file that is gone, or that the commit base ("": none) already holds, is no addition.
func private(x sio.IO, base string, files []string) (out []Taken, err error) {
	for _, k := range []struct {
		rule, what, why, remedy string
		is                      func(p string) bool
	}{
		{HandoverName, "handover", "a handover is private and never committed (HND1)",
			"take it out of the commit (git rm --cached <file>); SE keeps its handover in .se/handover.md, which Git ignores", state.IsHandoverFile},
		{RetroName, "retro", "a retro and its times are private and never committed (F57.h)", testfile.RetroOut, tracked.IsFile},
	} {
		ps := slices.DeleteFunc(slices.Clone(files), func(p string) bool {
			if !k.is(p) {
				return true
			}
			_, err := x.Files.Read(p)
			return errors.Is(err, sio.ErrNotFound)
		})
		if len(ps) > 0 && base != "" {
			old, err := x.VCS.Files(base)
			if err != nil {
				return nil, err
			}
			ps = slices.DeleteFunc(ps, func(p string) bool { return slices.Contains(old, p) })
		}
		if len(ps) > 0 {
			out = append(out, Taken{Rule: k.rule, Cause: "the commit adds a " + k.what + " (" + strings.Join(ps, ", ") + "): " + k.why, Remedy: k.remedy})
		}
	}
	return out, nil
}

// Staged is a file as a commit takes it from the index: the id of its blob, "" for one that the commit takes away, and that of the blob
// which HEAD has there, "" for a new name.
type Staged struct{ Path, Blob, Was string }

// CommitTakes gives the refusals of the commit that takes files: a handover, a retro, a file that SE derived, a file over the
// size, and many binary files. A merge brings the commits brings: what one of them holds, or HEAD, is not new.
func CommitTakes(x sio.IO, files []Staged, brings []string, chat string) ([]Taken, error) {
	var bases []string
	switch _, err := x.VCS.Tip("HEAD"); {
	case err == nil:
		bases = append([]string{"HEAD"}, brings...)
	case !errors.Is(err, sio.ErrNotFound): // else it is the first commit
		return nil, err
	}
	blobs := map[string]string{}
	held := map[string]bool{} // the blobs that go, or that get another text: Git holds them, so one with a new name is not new
	for _, f := range files {
		blobs[f.Path], held[f.Was] = f.Blob, true
	}
	delete(held, "")
	var names, all []string
	for _, f := range files {
		if names = append(names, f.Path); !held[f.Blob] {
			all = append(all, f.Path)
		}
	}
	// another program can have changed the files on the disk since they went into the index
	x.Files = inGit{x.Files, x.VCS, func(p string) (string, bool) { id, ok := blobs[p]; return id, ok }}
	small := names // of a merge, only what no side holds under the name
	if len(brings) > 0 {
		for _, ref := range bases {
			held, err := x.VCS.Files(ref)
			if err != nil {
				return nil, err
			}
			small = slices.DeleteFunc(slices.Clone(small), func(p string) bool { return slices.Contains(held, p) })
		}
	}
	return look(x, bases, small, all, AllowedIn(x, chat))
}

// inGit gives the files as Git holds them, and not as they are on the disk: blob names the object of a path, "" for a file that is gone; ok
// false: the disk has it.
type inGit struct {
	sio.Files
	git  sio.VersionControl
	blob func(p string) (name string, ok bool)
}

func (g inGit) Read(p string) ([]byte, error) {
	if _, ok := g.blob(p); !ok {
		return g.Files.Read(p)
	}
	_, b, err := g.Look(p, math.MaxInt)
	return b, err
}

func (g inGit) Look(p string, most int) (int64, []byte, error) {
	switch name, ok := g.blob(p); {
	case !ok:
		return g.Files.Look(p, most)
	case name == "":
		return 0, nil, sio.ErrNotFound
	default:
		return g.git.Object(name, most)
	}
}

// committed gives the files as the commit id has them. Show gives a text of any size, and Object none that is very large.
type committed struct {
	inGit
	id string
}

func (c committed) Read(p string) ([]byte, error) { return c.git.Show(c.id, p) }

// mostSent is how many commits of a push Sends reads: more than one work has, and fewer than the first push of an old repository.
const mostSent = 1000

// Sends is a look at what a push sends.
type Sends struct {
	Taken []Taken // what is new there
	Maybe []Taken // what the place of the push can have already, for this clone does not know what it has: it is told, and stops nothing
	All   bool    // it read each commit
}

// Doubt gives what SE did not check, and the way to look by hand; "" for nothing.
func (s Sends) Doubt() (cause, remedy string) {
	switch {
	case !s.All:
		return fmt.Sprintf("not checked: the push sends more than %d commits, and SE looked for private and large files in the newest %d of them only", mostSent, mostSent),
			"git log --name-only --diff-filter=A names the files of the others: look there for a handover, a retro and a large file"
	case len(s.Maybe) > 0:
		return "not checked: this clone never fetched from the place of the push, so SE does not know what is there already, and stops only a handover and a retro that no remote has",
			"git fetch from it; then push again"
	}
	return "", ""
}

// PushTakes gives the refusals for what the push of the commit id to the remote brings, where far is the commit that the branch has there
// ("" or zeros: none): the same five things as CommitTakes. It is the second net: a commit can come from a clone where no hook of SE stands. The
// remote keeps each commit for good, so a handover, a retro and a large file count in each of them, also when a later one takes it out. A
// derived file and many small binary files count as the last commit has them: in the history they are no harm.
func PushTakes(x sio.IO, remote, id, far, chat string) (Sends, error) {
	c, err := x.VCS.Carries(remote, id, far, mostSent)
	if err != nil {
		return Sends{}, err
	}
	out := Sends{All: c.All}
	allowed := AllowedIn(x, chat)
	now := x
	now.Files = committed{inGit{x.Files, x.VCS, func(p string) (string, bool) { return id + ":" + p, true }}, id}
	hit := map[string][]sio.Carried{}
	var last, fresh []string // of the last commit: the texts that are new, and the files among them that are
	for _, f := range c.Files {
		isNew := f.Was < 0
		if f.Last {
			if last = append(last, f.Path); isNew {
				fresh = append(fresh, f.Path)
			}
		}
		switch {
		case isNew && state.IsHandoverFile(f.Path):
			hit[HandoverName] = append(hit[HandoverName], f)
			continue
		case isNew && tracked.IsFile(f.Path):
			hit[RetroName] = append(hit[RetroName], f)
			continue
		case allowed.has(f.Path) || filtered(now, f.Path):
			continue
		}
		large := f.Size > allowed.Size && f.Was <= allowed.Size || isNew && archive(f.Path)
		if isNew && !large {
			_, start, err := x.VCS.Object(f.Blob, 1000)
			if err != nil {
				return Sends{}, err
			}
			large = compiled(start)
		}
		if large {
			hit[BigName] = append(hit[BigName], f)
		}
	}
	for _, rule := range []string{HandoverName, RetroName, BigName} {
		by := map[bool][]sio.Carried{} // whether it is new there
		for _, f := range hit[rule] {
			sure := c.Known || rule != BigName && !f.Elsewhere // a private text that no remote has is new wherever it goes
			by[sure] = append(by[sure], f)
		}
		if len(by[true]) > 0 {
			out.Taken = append(out.Taken, inHistory(rule, by[true], c, allowed))
		}
		if len(by[false]) > 0 {
			out.Maybe = append(out.Maybe, inHistory(rule, by[false], c, allowed))
		}
	}
	at := &out.Taken
	if !c.Known {
		at = &out.Maybe
	}
	_, many := Big(now, fresh, nil, allowed)
	*at = withCause(*at, many, home(now.Files, last))
	return out, nil
}

// inHistory gives the refusal of the rule for the files fs of the commits of the push c. It gives a command where they stand in one line on a
// commit of the remote. The way out changes nothing when one of its steps fails.
func inHistory(rule string, fs []sio.Carried, c sio.Cargo, allowed Allowed) Taken {
	what := map[string]string{HandoverName: "a handover", RetroName: "a retro", BigName: "a large file"}[rule]
	var says, paths, names []string
	for _, f := range fs {
		names = append(names, f.Path)
		if p := quote.Word(f.Path); !slices.Contains(paths, p) {
			paths = append(paths, p)
			says = append(says, fmt.Sprintf("%s in the commit %.7s", f.Path, f.Commit))
		}
	}
	out := Taken{Rule: rule, Cause: "the push adds " + what + " (" + strings.Join(firstFive(says), ", ") + "): the remote keeps it for good, also when a later commit takes it out"}
	switch from := c.From; {
	case from != "":
		out.Remedy = "make one commit of these commits without it; what SE wrote into them goes with them: git diff --cached --quiet && git reset -q --soft " + from[:min(12, len(from))] +
			" && git rm -rq --cached --ignore-unmatch " + strings.Join(paths, " ") + ` && git commit -m "<what the work does>"`
	case !c.Joins:
		out.Remedy = "take it out of the commit that brings it, before the push, or ask the person"
	default:
		out.Remedy = "take it out of the commit that brings it, before the push; a join of branches stands in between, so make the joins again after it, or ask the person"
	}
	if rule == BigName {
		out.Remedy += "; does it belong there, the person allows it: " + allowed.with(names...)
	}
	return out
}

// LineTakes gives the refusals of the commit of the shell line rd, before it runs: what CommitTakes gives, as far as the line
// says what it takes, but for the files that SE derived (Views). It is for a repository where no hook of SE stands. untracked and
// changed are the files that are not committed.
func LineTakes(x sio.IO, untracked, changed []string, rd line.Reading, chat string) []Taken {
	// a file that Git does not track only when the line adds it; the others are staged or known
	all := slices.Concat(slices.DeleteFunc(slices.Clone(untracked), func(p string) bool { return !line.Takes(rd.Adds, p) }), changed)
	named := slices.DeleteFunc(slices.Clone(rd.Forced), func(p string) bool { // git add -f takes a file that Git ignores
		return slices.Contains(untracked, p) || slices.Contains(changed, p)
	})
	allowed := AllowedIn(x, chat)
	allowed.Quick = true
	out, err := private(x, "HEAD", all)
	if err != nil { // nobody knows whether HEAD holds them, so each counts as new
		out, _ = private(x, "", all)
	}
	return withCause(out, both(Big(x, slices.Concat(all, named), []string{"HEAD", "MERGE_HEAD"}, allowed))...)
}

// Takes gives the refusals for files that come to what the commit base holds; "": it holds nothing.
func Takes(x sio.IO, base string, files []string, allowed Allowed) ([]Taken, error) {
	var bases []string
	if base != "" {
		bases = []string{base}
	}
	return look(x, bases, files, files, allowed)
}

// look gives the entries of the private and the derived files among files, and of the heavy ones among all. bases are the commits whose
// files are not new.
func look(x sio.IO, bases, files, all []string, allowed Allowed) ([]Taken, error) {
	base := ""
	if len(bases) > 0 {
		base = bases[0]
	}
	out, err := private(x, base, files)
	if err != nil {
		return nil, err
	}
	out = withCause(out, both(Big(x, all, bases, allowed))...) // where Git does not say what it holds, each file is new
	return withCause(out, home(x.Files, files)), nil
}

// both gives the two entries of Big as a list.
func both(big, many Taken) []Taken { return []Taken{big, many} }

// withCause gives out and those of more that found something.
func withCause(out []Taken, more ...Taken) []Taken {
	return append(out, slices.DeleteFunc(more, func(e Taken) bool { return e.Cause == "" })...)
}

// home gives the entry of the files that SE derived; with no cause for none.
func home(f sio.Files, ps []string) Taken {
	cause, remedy := derived.Home(f, ps)
	return Taken{Rule: HomeName, Cause: cause, Remedy: remedy}
}

// fewReads is how many changed files Views reads before it asks Git which of them are staged.
const fewReads = 20

// Views gives the cause and the remedy of the git commit of the shell line rd that takes a file which SE derived (PS2.4), or "".
// untracked and changed are the files that are not committed, as VersionControl.Uncommitted gives them. A commit takes
// what is staged and what the line names; any other file, also a derived one that Git holds, does not stop it.
func Views(x sio.IO, untracked, changed []string, rd line.Reading) (cause, remedy string, err error) {
	var takes, rest []string
	for _, p := range untracked {
		if derived.Viewable(p) && line.Takes(rd.Adds, p) {
			takes = append(takes, p)
		}
	}
	for _, p := range changed {
		switch {
		case !derived.Viewable(p):
		case line.Takes(rd.Adds, p) || line.Takes(rd.Updates, p):
			takes = append(takes, p)
		default:
			rest = append(rest, p)
		}
	}
	among, _ := derived.Home(x.Files, rest)
	if len(rest) > fewReads || among != "" { // else no start of Git: none of them is a view
		staged, err := x.VCS.Staged()
		if err != nil {
			return "", "", err
		}
		takes = append(takes, slices.DeleteFunc(rest, func(p string) bool { return !slices.Contains(staged, p) })...)
	}
	cause, remedy = derived.Home(x.Files, takes)
	return cause, remedy, nil
}
