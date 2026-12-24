package checks

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"se/internal/derived"
	sio "se/internal/io"
	"se/internal/learn/retro/tracked"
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
func Handovers(x sio.IO, changed []string, base string) ([]string, error) {
	return added(x, changed, base, state.IsHandoverFile)
}

// Retros are the reports of a retro that a commit would add (F57.h, tracked.IsFile), as Handovers.
func Retros(x sio.IO, changed []string, base string) ([]string, error) {
	return added(x, changed, base, tracked.IsFile)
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

// Taken is a refusal of one of the looks at the files of a commit or a push: the rule, and the cause and the remedy of its verdict.
type Taken struct{ Rule, Cause, Remedy string }

// Named is what a git commit in a shell line takes beside what is staged, as the sentinel read the line: whether git add takes a file, whether
// git add -u, git commit -a or the commit itself does, and the files that git add takes by force, also when Git ignores them.
type Named struct {
	Adds, Updates func(p string) bool
	Forced        []string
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
	now.Files = committed{x.Files, x.VCS, id}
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
		var fresh, maybe []sio.Carried
		for _, f := range hit[rule] {
			if c.Known || rule != BigName && !f.Elsewhere { // a private text that no remote has is new wherever it goes
				fresh = append(fresh, f)
			} else {
				maybe = append(maybe, f)
			}
		}
		if len(fresh) > 0 {
			out.Taken = append(out.Taken, inHistory(rule, fresh, c, allowed))
		}
		if len(maybe) > 0 {
			out.Maybe = append(out.Maybe, inHistory(rule, maybe, c, allowed))
		}
	}
	at := &out.Taken
	if !c.Known {
		at = &out.Maybe
	}
	if _, many := Big(now, fresh, nil, allowed); many.Cause != "" {
		*at = append(*at, Taken{Rule: ManyName, Cause: many.Cause, Remedy: many.Remedy})
	}
	if cause, remedy := derived.Home(now.Files, last); cause != "" {
		*at = append(*at, Taken{Rule: HomeName, Cause: cause, Remedy: remedy})
	}
	return out, nil
}

// inHistory gives the refusal of the rule for the files fs of the commits of the push c. It gives a command where they stand in one line on a
// commit of the remote. The way out changes nothing when one of its steps fails.
func inHistory(rule string, fs []sio.Carried, c sio.Cargo, allowed Allowed) Taken {
	what := map[string]string{HandoverName: "a handover", RetroName: "a retro", BigName: "a large file"}[rule]
	var says, paths []string
	for _, f := range fs {
		if p := sio.Quote(f.Path); !slices.Contains(paths, p) {
			paths = append(paths, p)
			says = append(says, fmt.Sprintf("%s in the commit %.7s", f.Path, f.Commit))
		}
	}
	if n := len(says) - 5; n > 0 {
		says = append(says[:5], fmt.Sprintf("%d more", n))
	}
	out := Taken{Rule: rule, Cause: "the push adds " + what + " (" + strings.Join(says, ", ") + "): the remote keeps it for good, also when a later commit takes it out"}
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
		out.Remedy += "; does it belong there, the person allows it: " + allowed.with(fs)
	}
	return out
}

// with gives the command that allows the files fs too.
func (a Allowed) with(fs []sio.Carried) string {
	names := slices.Clone(a.Large)
	for _, f := range fs {
		if !slices.Contains(names, f.Path) {
			names = append(names, f.Path)
		}
	}
	return "/se:cfg set " + LargeKey + " " + sio.Quote(strings.Join(names, ",")) + ` --project --why "<why>"`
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

// LineTakes gives the refusals of the commit of a shell line that names l, before it runs: what CommitTakes gives, as far as the line
// says what it takes, but for the files that SE derived (Views). It is for a repository where no hook of SE stands. untracked and
// changed are the files that are not committed.
func LineTakes(x sio.IO, untracked, changed []string, l Named, chat string) []Taken {
	// a file that Git does not track only when the line adds it; the others are staged or known
	all := slices.Concat(slices.DeleteFunc(slices.Clone(untracked), func(p string) bool { return !l.Adds(p) }), changed)
	named := slices.DeleteFunc(slices.Clone(l.Forced), func(p string) bool { // git add -f takes a file that Git ignores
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
		out = append(out, Taken{Rule: HomeName, Cause: cause, Remedy: remedy})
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
func heavy(x sio.IO, bases, files []string, allowed Allowed) (out []Taken) {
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

// Views gives the cause and the remedy of the git commit of a shell line that names l and takes a file which SE derived (PS2.4), or "".
// untracked and changed are the files that are not committed, as VersionControl.Uncommitted gives them. A commit takes
// what is staged and what the line names; any other file, also a derived one that Git holds, does not stop it.
func Views(x sio.IO, untracked, changed []string, l Named) (cause, remedy string, err error) {
	var takes, rest []string
	for _, p := range untracked {
		if derived.Viewable(p) && l.Adds(p) {
			takes = append(takes, p)
		}
	}
	for _, p := range changed {
		switch {
		case !derived.Viewable(p):
		case l.Adds(p) || l.Updates(p):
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
