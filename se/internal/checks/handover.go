package checks

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"se/internal/derived"
	sio "se/internal/io"
	"se/internal/learn/retro"
	"se/internal/process/guards/line"
	"se/internal/state"
)

// The rules of the guard for the private files that no commit adds.
const (
	GuardHandover = "git.handover"
	GuardRetro    = "git.retro"
	GuardHome     = "templates.home"
)

// Handovers are the handover files that a commit would add (HND1, the person's decision of 20 Dec: a handover is
// private, in version control it is a leak): docs/handover.md, HANDOVER.md or handover.md in any folder
// (state.IsHandoverFile). changed are the files that differ from the commit base. One that is gone, or that base
// already holds, is no addition.
func Handovers(x sio.IO, changed []string, base string) ([]string, error) {
	return added(x, changed, base, state.IsHandoverFile)
}

// Retros are the reports of a retro that a commit would add (F57.h, retro.IsFile), as Handovers.
func Retros(x sio.IO, changed []string, base string) ([]string, error) {
	return added(x, changed, base, retro.IsFile)
}

func added(x sio.IO, changed []string, base string, is func(p string) bool) ([]string, error) {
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
func aRetro(sio.IO, *checkRun, string, []byte) []Finding {
	return []Finding{{Cause: "a retro report is in the repository", Remedy: retroOut}}
}

// Taken is a refusal of one of the looks at the files of a commit or a push.
type Taken = line.Entry

// Staged is a file as a commit takes it from the index: the id of its blob, "" for one that the commit takes away.
type Staged struct{ Path, Blob string }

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
	var all []string
	for _, f := range files {
		blobs[f.Path] = f.Blob
		all = append(all, f.Path)
	}
	x.Files = staged{x.Files, x.VCS, blobs}
	small := all // of a merge, only what no side holds under the name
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
	git   sio.VersionControl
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

// PushTakes gives what CommitTakes gives for the files that the push of the commit id brings to the remote, and what Passed gives. It is
// the second net: a commit can come from a clone where no hook of SE stands. has are commits that the remote holds (RemoteHas): a file
// that one of them holds as it is does not count. It reads the files of the commit, for another one can be checked out. all is false when
// there are more commits than it read (Unread).
func PushTakes(x sio.IO, remote, id string, has []string, chat string) (taken []Taken, all bool, err error) {
	var files []string
	base := ""
	for _, old := range has {
		ps, err := x.VCS.Changed(old + ".." + id)
		if err != nil {
			return nil, false, err
		}
		if base == "" {
			base, files = old, ps
			continue
		}
		files = slices.DeleteFunc(files, func(p string) bool { return !slices.Contains(ps, p) })
	}
	if base == "" {
		if files, err = x.VCS.Files(id); err != nil {
			return nil, false, err
		}
	}
	allowed := AllowedIn(x, chat)
	now := x
	now.Files = committed{x.Files, x.VCS, id}
	if taken, err = Takes(now, base, files, allowed); err != nil {
		return nil, false, err
	}
	passed, all, err := Passed(x, remote, id, has, allowed)
	return append(taken, passed...), all, err
}

// mostSent is how many commits of a push Passed reads: more than one work has, and fewer than the first push of an old repository.
const mostSent = 1000

// Unread gives the cause and the remedy of a push with more commits than Passed read.
func Unread() (cause, remedy string) {
	return fmt.Sprintf("not checked: the push sends more than %d commits, and SE looked for private and large files in the newest %d of them only", mostSent, mostSent),
		"git log --name-only --diff-filter=A names the files of the others: look there for a handover, a retro and a large file"
}

// Passed gives the refusals for a file that a commit of the push adds and a later one takes out, or makes small: the push sends it all the
// same, and the history of the remote keeps it for good. It counts for a handover, a retro and a file over the size; a derived file or many
// small ones in the history are no harm. What stands in the commit id itself is for Takes, and what the remote holds is too late.
func Passed(x sio.IO, remote, id string, has []string, allowed Allowed) (out []Taken, all bool, err error) {
	sent, all, err := x.VCS.Carries(remote, id, has, mostSent)
	if err != nil {
		return nil, false, err
	}
	large := func(p string, size int64) bool { return !allowed.has(p) && (size > allowed.Size || archive(p)) }
	hit := map[string][]sio.Carried{}
	for _, f := range sent {
		private := state.IsHandoverFile(f.Path) || retro.IsFile(f.Path)
		if !private && !large(f.Path, f.Size) {
			continue
		}
		known := false
		for _, at := range append([]string{id}, has...) { // few files come here
			b, err := x.VCS.Show(at, f.Path)
			if err != nil && !errors.Is(err, sio.ErrNotFound) {
				return nil, false, err
			}
			known = known || err == nil && (private || large(f.Path, int64(len(b))))
		}
		if known {
			continue
		}
		rule := GuardBig
		switch {
		case state.IsHandoverFile(f.Path):
			rule = GuardHandover
		case private:
			rule = GuardRetro
		}
		hit[rule] = append(hit[rule], f)
	}
	for _, rule := range []string{GuardHandover, GuardRetro, GuardBig} {
		fs := hit[rule]
		if len(fs) == 0 {
			continue
		}
		var names []string
		for _, f := range fs[:min(3, len(fs))] {
			names = append(names, fmt.Sprintf("%s in the commit %.7s", f.Path, f.Commit))
		}
		if n := len(fs) - 3; n > 0 {
			names = append(names, fmt.Sprintf("%d more", n))
		}
		first := fs[len(fs)-1] // the oldest: the way out goes from there on
		what := map[string]string{GuardHandover: "a handover", GuardRetro: "a retro", GuardBig: "a large file"}[rule]
		out = append(out, Taken{Rule: rule,
			Cause: "the push sends " + what + " in its history, which a later commit took out (" + strings.Join(names, ", ") + "): the remote keeps it for good",
			Remedy: fmt.Sprintf("take it out of the commit itself: GIT_SEQUENCE_EDITOR=\"sed -i.bak 's/^pick %.7[1]s/edit %.7[1]s/'\" git rebase -i --empty=drop %.7[1]s^, then git rm --cached %[2]s, git commit --amend --no-edit --allow-empty, git rebase --continue",
				first.Commit, sio.Quote(first.Path))})
	}
	return out, all, nil
}

// RemoteHas gives commits that the remote holds, as this clone knows it: far, where the branch of a push stands there, and its default
// branch.
func RemoteHas(x sio.IO, remote, far string) (out []string) {
	if strings.Trim(far, "0") != "" {
		if id, err := x.VCS.Tip(far); err == nil {
			out = append(out, id)
		}
	}
	if main, _, err := x.VCS.DefaultBranch(); err == nil {
		if id, err := x.VCS.Tip("refs/remotes/" + remote + "/" + main); err == nil && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// committed gives the files as the commit id has them.
type committed struct {
	sio.Files
	git sio.VersionControl
	id  string
}

func (c committed) Read(p string) ([]byte, error) { return c.git.Show(c.id, p) }

func (c committed) Look(p string, most int) (int64, []byte, error) {
	return c.git.Object(c.id+":"+p, most)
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
	return slices.Concat(out, heavy(x, []string{"HEAD", "MERGE_HEAD"}, slices.Concat(all, named), allowed))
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
	out = append(out, heavy(x, bases, all, allowed)...) // where Git does not say what it holds, each file is new
	if cause, remedy := derived.Home(x.Files, files); cause != "" {
		out = append(out, Taken{Rule: GuardHome, Cause: cause, Remedy: remedy})
	}
	return out, nil
}

// private gives the entries of the handovers and the retros among files that base does not hold.
func private(x sio.IO, base string, files []string) (out []Taken, err error) {
	ps, err := Handovers(x, files, base)
	if err != nil {
		return nil, err
	}
	if len(ps) > 0 {
		cause, remedy := HandoverRefusal(ps)
		out = append(out, Taken{Rule: GuardHandover, Cause: cause, Remedy: remedy})
	}
	if ps, err = Retros(x, files, base); err != nil {
		return nil, err
	}
	if len(ps) > 0 {
		cause, remedy := RetroRefusal(ps)
		out = append(out, Taken{Rule: GuardRetro, Cause: cause, Remedy: remedy})
	}
	return out, nil
}

// heavy gives the entries of the large and the many binary files among files.
func heavy(x sio.IO, bases, files []string, allowed Allowed) (out []Taken) {
	big, many := Big(x, files, bases, allowed)
	if big.Cause != "" {
		out = append(out, Taken{Rule: GuardBig, Cause: big.Cause, Remedy: big.Remedy})
	}
	if many.Cause != "" {
		out = append(out, Taken{Rule: GuardMany, Cause: many.Cause, Remedy: many.Remedy})
	}
	return out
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
