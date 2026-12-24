package checks

import (
	"errors"
	"math"
	"slices"
	"strings"

	"se/internal/derived"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/vcport"
	"se/internal/learn/retro"
	"se/internal/sentinel/line"
	"se/internal/state"
)

// The rules of the sentinel for the private files that no commit adds.
const (
	HandoverName = "git.handover"
	RetroName    = "git.retro"
	HomeName     = "templates.home"
)

// Handovers are the handover files that a commit would add (HND1, the person's decision of 20 Dec: a handover is
// private, in version control it is a leak): docs/handover.md, HANDOVER.md or handover.md in any folder
// (state.IsHandoverFile). changed are the files that differ from the commit base. One that is gone, or that base
// already holds, is no addition.
func Handovers(x doorset.IO, changed []string, base string) ([]string, error) {
	return added(x, changed, base, state.IsHandoverFile)
}

// Retros are the reports of a retro that a commit would add (F57.h, retro.IsFile), as Handovers.
func Retros(x doorset.IO, changed []string, base string) ([]string, error) {
	return added(x, changed, base, retro.IsFile)
}

func added(x doorset.IO, changed []string, base string, is func(p string) bool) ([]string, error) {
	var out []string
	for _, p := range changed {
		if is(p) && exists(x.Files, p) {
			out = append(out, p)
		}
	}
	if len(out) == 0 { // the usual case: what base holds does not count
		return nil, nil
	}
	if base == "" {
		return out, nil
	}
	old, err := x.VCS.Files(base)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(out, func(p string) bool { return slices.Contains(old, p) }), nil
}

// HandoverRefusal gives the cause and the remedy of a commit or a push that adds the handover files ps.
func HandoverRefusal(ps []string) (cause, remedy string) {
	return "the commit adds a handover (" + strings.Join(ps, ", ") + "): a handover is private and never committed (HND1)",
		"take it out of the commit (git rm --cached <file>); SE keeps its handover in .se/handover.md, which Git ignores"
}

// RetroRefusal gives the cause and the remedy of a commit that adds the retro reports ps.
func RetroRefusal(ps []string) (cause, remedy string) {
	return "the commit adds a retro (" + strings.Join(ps, ", ") + "): a retro and its times are private and never committed (F57.h)", retroOut
}

// retroOut is the remedy for a retro report in the repository.
const retroOut = "take it out of the commit (git rm --cached <file>); SE keeps its retros in .se/retros/, which Git ignores"

// aRetro is the rule retro.tracked: a file that is a retro report is a finding.
func aRetro(doorset.IO, *checkRun, string, []byte) []Finding {
	return []Finding{{Cause: "a retro report is in the repository", Remedy: retroOut}}
}

// Taken is a refusal of one of the looks at the files of a commit or a push.
type Taken = line.Entry

// Staged is a file as a commit takes it from the index: the id of its blob, "" for one that the commit takes away, and that of the blob
// which HEAD has there, "" for a new name.
type Staged struct{ Path, Blob, Was string }

// CommitTakes gives the refusals of the commit that takes files: a handover, a retro, a file that SE derived, a file over the
// size, and many binary files. A merge brings the commits brings: what one of them holds, or HEAD, is not new.
func CommitTakes(x doorset.IO, files []Staged, brings []string, chat string) ([]Taken, error) {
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
	x.Files = staged{x.Files, x.VCS, blobs}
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

// staged gives the files of a commit as the index has them: another program can have changed them on the disk since.
type staged struct {
	sio.Files
	git   vcport.VersionControl
	blobs map[string]string
}

func (s staged) Read(p string) ([]byte, error) {
	if _, ok := s.blobs[p]; !ok {
		return s.Files.Read(p)
	}
	_, b, err := s.Look(p, math.MaxInt)
	return b, err
}

func (s staged) Look(p string, most int) (int64, []byte, error) {
	switch id, ok := s.blobs[p]; {
	case !ok:
		return s.Files.Look(p, most)
	case id == "":
		return 0, nil, sio.ErrNotFound
	default:
		return s.git.Object(id, most)
	}
}

// LineTakes gives the refusals of the commit of the shell line rd, before it runs: what CommitTakes gives, as far as the line
// says what it takes, but for the files that SE derived (Views). It is for a repository where no hook of SE stands. untracked and
// changed are the files that are not committed.
func LineTakes(x doorset.IO, untracked, changed []string, rd line.Reading, chat string) []Taken {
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
	return slices.Concat(out, heavy(x, []string{"HEAD", "MERGE_HEAD"}, slices.Concat(all, named), allowed))
}

// Takes gives the refusals for files that come to what the commit base holds; "": it holds nothing.
func Takes(x doorset.IO, base string, files []string, allowed Allowed) ([]Taken, error) {
	var bases []string
	if base != "" {
		bases = []string{base}
	}
	return look(x, bases, files, files, allowed)
}

// look gives the entries of the private and the derived files among files, and of the heavy ones among all. bases are the commits whose
// files are not new.
func look(x doorset.IO, bases, files, all []string, allowed Allowed) ([]Taken, error) {
	base := ""
	if len(bases) > 0 {
		base = bases[0]
	}
	out, err := private(x, base, files)
	if err != nil {
		return nil, err
	}
	out = append(out, heavy(x, bases, all, allowed)...) // where Git does not say what it holds, each file is new
	if cause, remedy := derived.Home(x.Files, files); cause != "" {
		out = append(out, Taken{Rule: HomeName, Cause: cause, Remedy: remedy})
	}
	return out, nil
}

// private gives the entries of the handovers and the retros among files that base does not hold.
func private(x doorset.IO, base string, files []string) (out []Taken, err error) {
	ps, err := Handovers(x, files, base)
	if err != nil {
		return nil, err
	}
	if len(ps) > 0 {
		cause, remedy := HandoverRefusal(ps)
		out = append(out, Taken{Rule: HandoverName, Cause: cause, Remedy: remedy})
	}
	if ps, err = Retros(x, files, base); err != nil {
		return nil, err
	}
	if len(ps) > 0 {
		cause, remedy := RetroRefusal(ps)
		out = append(out, Taken{Rule: RetroName, Cause: cause, Remedy: remedy})
	}
	return out, nil
}

// heavy gives the entries of the large and the many binary files among files.
func heavy(x doorset.IO, bases, files []string, allowed Allowed) (out []Taken) {
	big, many := Big(x, files, bases, allowed)
	if big.Cause != "" {
		out = append(out, Taken{Rule: BigName, Cause: big.Cause, Remedy: big.Remedy})
	}
	if many.Cause != "" {
		out = append(out, Taken{Rule: ManyName, Cause: many.Cause, Remedy: many.Remedy})
	}
	return out
}

// fewReads is how many changed files Views reads before it asks Git which of them are staged.
const fewReads = 20

// Views gives the cause and the remedy of the git commit of the shell line rd that takes a file which SE derived (PS2.4), or "".
// untracked and changed are the files that are not committed, as VersionControl.Uncommitted gives them. A commit takes
// what is staged and what the line names; any other file, also a derived one that Git holds, does not stop it.
func Views(x doorset.IO, untracked, changed []string, rd line.Reading) (cause, remedy string, err error) {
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
