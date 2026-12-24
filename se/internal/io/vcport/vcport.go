// Package vcport is the port of version control (C37, VC1): what SE asks of Git. The door is se/internal/io/vcs. It stands apart from
// the other ports, for it changes most: only who asks Git needs a look then.
package vcport

import (
	"errors"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// ErrNotMerged: a push with a lease whose expected id is not in the local branch. The push would overwrite
// that commit on the remote (SP10), so it does not start: fetch, merge, retest (VC1.2).
var ErrNotMerged = errors.New("the branch does not hold the remote's commit: fetch and merge first")

// Join is a commit that joins its parents. Cut are the commits at which this clone cuts the history between them and where they went
// apart (a shallow clone): with any, nobody compared the join. Lost are the definitions that it lost.
type Join struct {
	ID, Message string
	Cut         []string
	Lost        []Loss
}

// Loss is a definition that a join lost: its name, and the file and the parent that have it.
type Loss struct{ Name, Path, Parent string }

// Names gives the name of what the line of the file at the path defines, such as a test, and words that stand on each such line; "" for a
// line that defines nothing.
type Names func(path, line string) (name, words string)

// ErrTooMuch says that there is more to read than the caller wants to read.
var ErrTooMuch = errors.New("more text than the limit")

// GitHook is the tool of an action that a hook of Git asks about. Its arguments are the act and what it writes: push and force
// with the ref of the remote, commit and merge with the branch here, record with the line of the message.
const GitHook = "git hook"

// VersionControl is the one version control port (C37, VC1, DEC28): no other code runs git. The machine-local
// paths of C41 count as ignored, with or without a .gitignore: no answer names them and no commit takes them. Its
// calls fall in five groups: record, read, branch, combine and exchange (VC1 D1).
type VersionControl interface {
	// Record.

	// Commit commits the changes of the named paths only (a path may be a folder), untracked files included; a
	// local path is never committed. With no change in them it fails with "nothing to commit".
	Commit(message string, trailers sio.Trailers, paths []string) (string, error)
	// CommitEmpty makes a commit with no change: the message and the trailers only. What is staged stays staged.
	CommitEmpty(message string, trailers sio.Trailers) (string, error)
	// Stash puts the tracked changes of the working tree aside, staged or not; untracked files and the local paths
	// stay. With no change it puts nothing aside. Unstash gives back what the last Stash put
	// aside (C18 use 4: a push to dev checks the committed state). Both stay until VC2 removes their one caller.
	Stash() error
	Unstash() error
	// New makes the folder dir of the working folder a new repository with no commit, on the branch that
	// init.defaultBranch names, else main, and gives its port.
	New(dir string) (VersionControl, error)

	// Init makes the working folder a repository with no commit, on branch. A repository there already is left as
	// it is (VC1.4).
	Init(branch string) error

	// Read.

	// Log gives the commits of ref and its ancestors, newest first. ref may be a range "a..b", the commits of b that a lacks.
	Log(ref string) ([]sio.Commit, error)
	// LogSince is Log for the commits made at since or later: the read stops at the first older one, whatever the
	// length of the history. The zero time gives them all.
	LogSince(ref string, since time.Time) ([]sio.Commit, error)
	// Newest gives the newest n commits of ref, newest first, with no files: git reads n commits, whatever the length
	// of the history. A ref with no commit gives ErrNotFound.
	Newest(ref string, n int) ([]sio.Commit, error)
	// Head gives the newest commit of ref, with no files: one commit, whatever the length of the history (VC1.5). A
	// ref with no commit gives ErrNotFound.
	Head(ref string) (sio.Commit, error)
	// Tip gives the ID alone of the commit that Head gives: for a branch or HEAD, Git's own files tell it. A ref with no
	// commit gives ErrNotFound.
	Tip(ref string) (id string, err error)
	// Trailed gives the commits of ref and its ancestors that have a trailer with the key, newest first, each with its ID,
	// its date and its trailers only: no file list is read. ref may be a range "a..b", the commits of b that a lacks. from says
	// where the commits begin: for a range the commits outside it that it builds on, and each commit of the range with
	// no parent, so from is a alone when b goes on from a and no commit of the range is older; else the oldest commit.
	Trailed(ref, key string) (cs []sio.Commit, from []string, err error)
	// Search gives the commits of ref and its ancestors with a line of the message that matches the extended regular expression,
	// newest first, with no files: Git searches, and only what it finds comes back. ref may be a range. most is how many are
	// wanted, 0 for all.
	Search(ref, line string, most int) ([]sio.Commit, error)
	// Meet gives the newest commit that both a and b go on from, or ErrNotFound: they share none, also where a shallow clone
	// is cut before it. An answer for commits that are named by their IDs may be kept, and then it outlives commits that Git
	// has removed since (git gc). So it does not tell that a commit is there: Tip does.
	Meet(a, b string) (id string, err error)
	// Show gives the bytes of a file as committed at ref, or ErrNotFound (also for a ref that does not exist). The answer for a
	// commit that is named by its ID may be kept, as in Meet.
	Show(ref, path string) ([]byte, error)
	// Files gives the paths of the files committed at ref (the release tree), sorted. A ref "<commit>:<path>" gives
	// the path itself when it is a file, those below it when it is a folder, and ErrNotFound when it is not there.
	Files(ref string) ([]string, error)
	// Changed gives the paths where the working tree differs from base, untracked files included. For a base "a..b" it
	// gives the paths where the commit b differs from the commit a, and does not look at the working tree.
	Changed(base string) ([]string, error)
	// Untracked gives the files of the working tree that Git does not track; with no commit on HEAD, every file that Git
	// would track, the added ones too.
	Untracked() ([]string, error)
	// Staged gives the paths whose staged state differs from HEAD: what a git commit with no path takes.
	Staged() ([]string, error)
	// Unstage takes the paths out of what the next commit takes; the files stay as they are.
	Unstage(paths []string) error
	// Unmerged gives the files of a merge that Git could not join and that nobody has added since.
	Unmerged() ([]string, error)
	// Uncommitted gives what is not committed: the files that Git does not track, and the others that differ from HEAD.
	Uncommitted() (untracked, changed []string, err error)
	// Unpushed gives the ids of the commits of branch that base does not hold, oldest first: a commit base holds,
	// or whose change a commit of base repeats (a cherry-pick, a rebase), is not counted (git cherry).
	Unpushed(base, branch string) ([]string, error)

	// Joins gives the joins among the commits of to that from lacks, newest first, each with what it lost: a definition (names) that no file
	// has in the join or in to, and that one parent added or every parent had. With a remote, the joins that one of its branches has here are
	// left out.
	Joins(from, to, remote string, names Names) ([]Join, error)
	// Deepen brings up to by more commits of the history before each of the commits cut, at which this clone cuts it (Join.Cut).
	Deepen(remote string, by int, cut []string) error

	// Outgoing gives what a push of ref to the remote sends (WQ4.4): the addresses that git pushes to, and each commit of ref
	// that no branch of the remote has here, newest first, with the lines that it adds. Of a merge these are the lines that
	// no parent has. A name that is no remote is an address: what the remotes with that address have counts as there. A tag
	// with a message comes first, as a commit of its own. More than most bytes of text give ErrTooMuch; most 0: no limit.
	// Where wanted holds for none of the addresses, no commit is read; nil: they are read for each address.
	Outgoing(remote, ref string, most int, wanted func(address string) bool) (addresses []string, sent []sio.Sent, err error)

	// Object gives the size of the file that name names, and its first most bytes at most, 0: none: name is the id of its blob, or
	// "<commit>:<path>". A name that is not there gives ErrNotFound. It reads a file over 16 MB for its size alone.
	Object(name string, most int) (size int64, start []byte, err error)

	// Branch.

	Branch() (string, error)
	// Branches gives the local branches, sorted.
	Branches() ([]string, error)
	// Tips gives the local branches, each with the id of its newest commit: one read, whatever their number.
	Tips() (map[string]string, error)
	// DefaultBranch gives the default branch and its remote: the branch of origin/HEAD when set, else the branch
	// init.defaultBranch names, else main or master, whichever exists (a named branch must exist). The remote
	// is the branch's upstream remote, else the only remote, else "".
	DefaultBranch() (branch, remote string, err error)
	// PushRemote gives the remote that a push with no words sends the local branch b to; "" when no setting names one, and Git takes
	// origin.
	PushRemote(b string) (string, error)
	// Shallow says whether the repository holds only the newest commits (a shallow clone), also asked in a linked worktree.
	Shallow() (bool, error)
	// Cut gives a mark of where a shallow clone is cut, "" for a whole repository. A fetch that brings older commits
	// changes it: what was read of the history before is then not all of it.
	Cut() (string, error)
	// Checkout moves to a branch, or to a commit id with no branch (detached HEAD). Untracked files stay.
	Checkout(ref string) error
	// CheckoutNew makes a branch at HEAD and moves to it.
	CheckoutNew(branch string) error
	// BranchDelete removes the branch (the retro's cleanup, C31).
	BranchDelete(name string) error

	// Combine.

	// Merge merges ref into HEAD with a merge commit (never a fast-forward) and answers its id. On a conflict
	// nothing changes, and it answers the conflicting paths.
	Merge(ref, message string, trailers sio.Trailers) (id string, conflicts []string, err error)
	// MergeInto merges branch onto into with no checkout: the working tree, the index and HEAD stay (CK5.1). into
	// must not be checked out in any working tree. A missing into starts at the tip of branch; an into that holds
	// branch already gives its tip. On a conflict nothing changes, and it answers the conflicting paths. It needs Git
	// 2.38 or later (git merge-tree --write-tree).
	MergeInto(branch, into, message string, trailers sio.Trailers) (id string, conflicts []string, err error)
	// SameContent says whether a merge of branch into base would change no file: base has the content of branch, whatever
	// its commits, as after a merge by squash. A conflict gives false. It changes no branch, and needs Git 2.38 or later.
	SameContent(base, branch string) (bool, error)
	// FastForward moves a branch that is not checked out to id, when id descends from it; a missing branch starts at id.
	FastForward(branch, id string) error

	// Exchange.

	// SetHooks makes script each of the named hooks of Git (githooks(5)) in the repository, for all its working trees. It replaces only
	// a hook that SE wrote, which its second line tells. others gives what the repository has in place of a name, and that
	// stays: a hook of its own, or a folder of hooks that its settings name. An error stops at that hook.
	SetHooks(script string, names ...string) (others map[string]string, err error)

	// Remotes gives the remotes with their URLs, sorted by name.
	Remotes() ([]sio.Remote, error)
	// AddRemote names a remote and its URL. A remote of that name there already is an error (VC1.4).
	AddRemote(name, url string) error
	// Fetch brings one branch of the remote into refs/remotes/<remote>/<branch>: no other branch and no tag
	// (DEC-U60). A branch the remote does not have answers ErrNotFound.
	Fetch(remote, branch string) error
	// Push pushes ref; a refused push answers the remote's reason, unchanged (C26).
	Push(remote, ref string) error
	// PushWithLease pushes branch only when the remote's branch is at expect, the id the caller last saw there.
	// When it is not, it answers *Moved with the remote's id now, and the remote is unchanged (VC1 D3, VC1.2).
	// When expect is not in the local branch, it answers ErrNotMerged and does not push. An empty expect: the
	// remote has no such branch yet.
	PushWithLease(remote, branch, expect string) error
	// Tags gives the tags of the repository, each with the commit it names.
	Tags() ([]sio.Tag, error)
	// Tag makes an annotated tag with the message on HEAD's commit. A tag of that name already there: an error.
	Tag(name, message string) error

	// RemoteTags gives the tags of the repository at url, each with the commit it names (peeled), sorted by name.
	// It fetches nothing (git ls-remote --tags). A url that cannot be read: git's error.
	RemoteTags(url string) ([]sio.Tag, error)
	// ShowRemote gives the bytes of a file of the commit that tag names in the repository at url: one commit, no
	// history, and nothing left in this repository. A file the commit lacks: ErrNotFound.
	ShowRemote(url, tag, path string) ([]byte, error)
	// SetConfig writes a setting of Git for this clone; "" takes it away.
	SetConfig(key, value string) error
	// Tracked says whether Git tracks the file (it is in the index), whatever .gitignore says.
	Tracked(path string) (bool, error)
}

// Moved is the error of a push with a lease whose branch moved on the remote (VC1 D3): Now is its id there.
type Moved struct{ Remote, Branch, Now string }

func (m *Moved) Error() string {
	return "the remote moved: " + m.Remote + "/" + m.Branch + " is at " + m.Now
}

// Deepened brings the history that a shallow clone lacks (VersionControl.Deepen), few commits first, as what is missing is mostly of
// today. cut names the commits at which it is still cut for the caller; it is asked again after each fetch. It ends when cut names
// none, or when the remote ("" for none) does not give them: the caller then says what it could not read.
func Deepened(g VersionControl, remote string, cut func() ([]string, error)) error {
	for _, by := range []int{100, 400, 1600} {
		ids, err := cut()
		if err != nil || len(ids) == 0 || remote == "" {
			return err
		}
		if err := g.Deepen(remote, by, ids); err != nil {
			if r := (*msg.Refusal)(nil); errors.As(err, &r) { // SE itself did not let it ask: that is no answer of the remote
				return err
			}
			return nil
		}
	}
	_, err := cut()
	return err
}
