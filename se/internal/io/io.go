// Package io holds the contracts of SE's I/O modules (E10, C36 to C40, C44): the only code that reaches the outside
// world (C8). Each contract is a Go interface. Each module is one package below this one (files, vcs, programs,
// harness, clock, osdoor) with the real module and its fake side by side, and one contract suite run against both
// (C9).
package io

import (
	"bytes"
	"encoding/json"
	"errors"
	stdio "io"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"time"

	"se/internal/msg"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrNotImplemented = errors.New("not implemented")
	ErrNotInstalled   = errors.New("is not installed")
	// ErrNoRewrite: the harness dialect cannot rewrite the agent's shell call (C39 door); the agent gets no shell
	// and runs SE's commands through the tools of `se mcp` (C29).
	ErrNoRewrite = errors.New("this harness cannot rewrite a shell call")
	// ErrNotMerged: a push with a lease whose expected id is not in the local branch. The push would overwrite
	// that commit on the remote (SP10), so it does not start: fetch, merge, retest (VC1.2).
	ErrNotMerged = errors.New("the branch does not hold the remote's commit: fetch and merge first")
)

// The folders of the one-off scripts of a session (F54.e). ScratchDir is where a session writes and runs them, with their
// output: each checkout has its own, and Git ignores it. ScriptsDir is where se push commits them. No check
// and no test run reads that folder: a script stays as it ran.
const (
	ScratchDir = ".se/scratch/"
	ScriptsDir = "docs/scripts/"
)

// Refused is the error of a module that will not do what was asked (an owned path, a program not on the list).
// The text is the contract's text.
type Refused struct{ Msg string }

func (r *Refused) Error() string { return r.Msg }

// Files (C36). A write names the element that asks; the module checks the owned paths (C02).
type Files interface {
	Read(path string) ([]byte, error)
	// Write replaces the file whole: a reader at the same time reads the old or the new bytes, never a part.
	Write(path string, data []byte, by string) error
	// Update changes a file under the file's lock: change gets the bytes there (nil for no file) and gives the new
	// bytes (nil: no change). Updates of one file at the same time wait for each other, so none is lost.
	Update(path, by string, change func(old []byte) ([]byte, error)) error
	// Append adds one line (no line break in it) and its line break to the end of the file, in one append; it
	// never rewrites the file. It makes a missing file.
	Append(path, line, by string) error
	// Head gives the first line of the file (no line break). A missing file is made with first as its first line
	// in one step, so callers at the same time make it once and no line comes before it. It reads no more of the
	// file than its first line.
	Head(path, first, by string) (string, error)
	// Look gives the size of the file and its first bytes, at most most of them; it reads no more of the file. With most 0 it does not open the
	// file. A link, a folder, a pipe or a device is refused: only a file has a size, and a pipe would never answer.
	Look(path string, most int) (size int64, start []byte, err error)
	List(dir string) ([]string, error)
	// Stamp tells one state of the file or the folder from another without reading it: a change of a file, also one that was put back, gives
	// another one, and so does a name that comes into a folder or goes. An error where nobody can tell: nothing is there, or it changes just now.
	Stamp(path string) (string, error)
	// Owner gives the module that owns the path p by the owns: of the modules (MOD1.5), or "" for the person's.
	Owner(p string) string
	// Remove removes the file or the empty folder; a missing one is no error, a folder with files in it is. The same
	// owners as Write.
	Remove(path, by string) error
	// RemoveAll removes the absolute folder dir with all that is in it; it follows no link. A missing one is no error.
	// The same owners as Write. A folder of the repository is refused: SE removes no file of the person at once.
	RemoveAll(dir, by string) error
	// In gives the module of the folder dir of the repository (a new project's folder), with the same rules; its
	// paths are relative to dir.
	In(dir string) (Files, error)
	// Rel gives p as a path of the repository: cleaned and relative; an absolute path in the repository is made
	// relative. Any other path is refused: "<p> is outside the repository".
	Rel(p string) (string, error)
	// Within says whether the absolute path p is in the temp folder or in one of the folders dirs ("" is none).
	// Paths are compared as real paths, as Rel does.
	Within(p string, dirs []string) bool
	// Holder gives the Git repository that holds the absolute path p outside this repository: its top folder, p as
	// a path in it, and whether it is an SE project (its se.yaml marks it, C13). ok is false when no repository holds
	// p. Paths are compared as real paths, as Rel does.
	Holder(p string) (r Holder, ok bool)
	// Folder says whether the absolute path p is a folder now, in this repository or not. It tells nothing of what is in it.
	Folder(p string) bool
	// Above says whether a file of the name stands in a folder above this repository: some tools take their settings from there.
	Above(name string) bool
	// Outside tells one state of the files at the absolute paths ps from another, without reading them: by their sizes and times on the disk. It is for
	// a program and what that takes its settings from. A file that is not there counts as such. An error where one changed after since: what
	// the program said then can be of before; the zero time: none.
	Outside(ps []string, since time.Time) (string, error)
}

// Holder is a Git repository that holds a path outside this repository (Files.Holder).
type Holder struct {
	Top  string // the top folder, absolute
	Path string // the path in it, relative, with "/"
	SE   bool   // an SE project: its se.yaml marks it (MarkOf)
}

// Trailer is one "Key: value" line at the end of a commit message (C37).
type Trailer struct{ Key, Value string }

// Trailers are the trailers of a commit in their order; a key may repeat (C37).
type Trailers []Trailer

// Get gives the value of the first trailer with the key, or "".
func (ts Trailers) Get(key string) string {
	for _, t := range ts {
		if t.Key == key {
			return t.Value
		}
	}
	return ""
}

// Commit is one commit as Git (C37) reports it. Message is the whole message, trailers included. Author is
// "name <email>".
type Commit struct {
	ID       string
	Date     time.Time
	Author   string
	Message  string
	Trailers Trailers
	Files    []string
	Texts    map[string]Text // of LogSince: what the commit did to the text of each file
	Cut      bool            // of LogSince: a shallow clone cuts the history here, so what came before is not known
}

// Text names the text that a file had before a commit and has after it, by an ID that two equal texts share; "" is no file.
type Text struct{ Was, Is string }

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

// Sent is a commit of a push with the lines that it adds. Its Files are not read.
type Sent struct {
	Commit
	Adds []Added
}

// Added are lines that stand together in the file at the path, the first at Line.
type Added struct {
	Path string
	Line int
	Text string
}

// Carried is a file as one commit of a push brings it: a text that the remote does not have.
type Carried struct {
	Commit, Path, Blob string
	Size               int64
	Was                int64 // the size that it had before the commit, the largest of the parents; -1: it was not there
	Last               bool  // the last commit of the push has it so
	Elsewhere          bool  // another remote that this clone knows has the commit; looked at only where the Cargo is not Known
}

// Cargo is what the commits of a push bring.
type Cargo struct {
	Files []Carried // from the oldest commit on
	All   bool      // no commit was left out
	Known bool      // this clone knows a commit of the remote below them: else nobody here knows what the remote has
	Joins bool      // a join of branches is among the commits
	From  string    // the commit of the remote on which they stand, where they are one line with no join; else ""
}

// ErrTooMuch says that there is more to read than the caller wants to read.
var ErrTooMuch = errors.New("more text than the limit")

// GitHook is the tool of an action that a hook of Git asks about. Its arguments are the act and what it writes: push and force
// with the ref of the remote, delete as sentinel.deletes has it, commit and merge with the branch here, record with the line of the message.
const GitHook = "git hook"

// VersionControl is the one version control port (C37, VC1, DEC28): no other code runs git. The machine-local
// paths of C41 count as ignored, with or without a .gitignore: no answer names them and no commit takes them. Its
// calls fall in five groups: record, read, branch, combine and exchange (VC1 D1).
type VersionControl interface {
	// Record.

	// Commit commits the changes of the named paths only (a path may be a folder), untracked files included; a
	// local path is never committed. With no change in them it fails with "nothing to commit".
	Commit(message string, trailers Trailers, paths []string) (string, error)
	// CommitEmpty makes a commit with no change: the message and the trailers only. What is staged stays staged.
	CommitEmpty(message string, trailers Trailers) (string, error)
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
	Log(ref string) ([]Commit, error)
	// LogSince is Log for the commits made at since or later: the read stops at the first older one, whatever the
	// length of the history. The zero time gives them all.
	LogSince(ref string, since time.Time) ([]Commit, error)
	// Newest gives the newest n commits of ref, newest first, with no files: git reads n commits, whatever the length
	// of the history. A ref with no commit gives ErrNotFound.
	Newest(ref string, n int) ([]Commit, error)
	// Head gives the newest commit of ref, with no files: one commit, whatever the length of the history (VC1.5). A
	// ref with no commit gives ErrNotFound.
	Head(ref string) (Commit, error)
	// Tip gives the ID alone of the commit that Head gives: for a branch or HEAD, Git's own files tell it. A ref with no
	// commit gives ErrNotFound.
	Tip(ref string) (id string, err error)
	// Trailed gives the commits of ref and its ancestors that have a trailer with the key, newest first, each with its ID,
	// its date and its trailers only: no file list is read. ref may be a range "a..b", the commits of b that a lacks. from says
	// where the commits begin: for a range the commits outside it that it builds on, and each commit of the range with
	// no parent, so from is a alone when b goes on from a and no commit of the range is older; else the oldest commit.
	Trailed(ref, key string) (cs []Commit, from []string, err error)
	// Search gives the commits of ref and its ancestors with a line of the message that matches the extended regular expression,
	// newest first, with no files: Git searches, and only what it finds comes back. ref may be a range. most is how many are
	// wanted, 0 for all.
	Search(ref, line string, most int) ([]Commit, error)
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
	Outgoing(remote, ref string, most int, wanted func(address string) bool) (addresses []string, sent []Sent, err error)

	// Lost gives the commits of id that no branch of the remote has here, but for the branches gone, newest first and with no files: what
	// goes when a push deletes those branches. A commit that is not in this clone gives ErrNotFound.
	Lost(remote, id string, gone []string) ([]Commit, error)

	// Carries gives what a push of the commit id to the remote brings, where far is the commit that the branch has there, "" or zeros for
	// none: the files that the commits change which no branch of the remote has here, and not far. A text that the remote has under another
	// name is not among them. Of a join these are the files that no parent has so. It reads the newest most commits. Where this clone does
	// not know what the remote has, each file says whether another remote has its commit.
	Carries(remote, id, far string, most int) (Cargo, error)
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
	Merge(ref, message string, trailers Trailers) (id string, conflicts []string, err error)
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
	Remotes() ([]Remote, error)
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
	Tags() ([]Tag, error)
	// Tag makes an annotated tag with the message on HEAD's commit. A tag of that name already there: an error.
	Tag(name, message string) error

	// Pulls gives the pull requests of the remote by the commit of their branch, as GitHub keeps them: refs/pull/<n>/head for each one, also when
	// it is closed. One that has a refs/pull/<n>/merge is Open; an open one with a conflict has none. It asks the remote once, and fails when the
	// answer does not come in some seconds. A remote that is not GitHub has none.
	Pulls(remote string) (map[string][]Pull, error)
	// RemoteTags gives the tags of the repository at url, each with the commit it names (peeled), sorted by name.
	// It fetches nothing (git ls-remote --tags). A url that cannot be read: git's error.
	RemoteTags(url string) ([]Tag, error)
	// ShowRemote gives the bytes of a file of the commit that tag names in the repository at url: one commit, no
	// history, and nothing left in this repository. A file the commit lacks: ErrNotFound.
	ShowRemote(url, tag, path string) ([]byte, error)
	// Setting gives a setting of Git as it is in force here, "" for none; all working trees of the repository share those of this clone.
	Setting(key string) (string, error)

	// SetConfig writes a setting of Git for this clone; "" takes it away.
	SetConfig(key, value string) error
	// Tracked says whether Git tracks the file (it is in the index), whatever .gitignore says.
	Tracked(path string) (bool, error)
}

// Remote is a remote of the repository and its URL (DEC-U11: Installation finds components on them).
type Remote struct{ Name, URL string }

// Moved is the error of a push with a lease whose branch moved on the remote (VC1 D3): Now is its id there.
type Moved struct{ Remote, Branch, Now string }

func (m *Moved) Error() string {
	return "the remote moved: " + m.Remote + "/" + m.Branch + " is at " + m.Now
}

// NoIdentity says whether the text of Git says that it knows no author or committer.
func NoIdentity(text string) bool {
	return strings.Contains(text, "identity unknown") || strings.Contains(text, "auto-detect email") || strings.Contains(text, "empty ident")
}

// Identity is the identity Git commits with (CR-13 #846). Only Installation uses it (VC1 D4).
type Identity interface {
	// Identity gives the name and email Git commits with (its settings, or its variables); "" for both when Git has
	// none and a commit would fail.
	Identity() (name, email string, err error)
	// SetIdentity saves name and email in Git's global settings (git config --global user.name, user.email).
	SetIdentity(name, email string) error
}

// Pull is a pull request of a remote (VersionControl.Pulls). Open false: it is closed, or it has a conflict.
type Pull struct {
	Number int
	Open   bool
}

// Tag is a tag and the commit it names (C37).
type Tag struct{ Name, ID string }

// Result of a program run (C38).
type Result struct {
	Exit           int
	Stdout, Stderr string
}

// Proc is a started module program of the hub (HUB1.4 S17).
type Proc interface {
	Kill()
}

// Procs is the port that starts the module programs of the hub (S17): os/exec in the door, goroutines in the fake.
type Procs interface {
	// Start runs program with the variables env. exited is called once, when the process ends, with its exit
	// code and the last lines it wrote to its error stream.
	Start(program string, args []string, env map[string]string, exited func(code int, text string)) (Proc, error)
}

// Process is this program as a process (C38, DEC-U63): its path and id, and the start of a program that outlives
// it. The hub starts its daemon through it.
type Process interface {
	// Exe gives the path of this program.
	Exe() (string, error)
	// Pid gives the id of this process.
	Pid() int
	// Detached starts the program exe with args and env as its whole environment, with no standard streams, in a
	// session of its own (on Windows through a starter that ends at once), so the end of its caller leaves it
	// standing. It does not wait. A missing exe is an error.
	Detached(exe string, args, env []string) error
}

// Lines is a program that stays and answers one line for each line that it gets (TF2). It starts at the first ask, and
// again at the next one after it ended.
type Lines interface {
	// Ask gives the line that the program answers. A program that ended gives an error with its exit code and its last words,
	// one that takes longer than limit is ended and gives a *Late.
	Ask(line []byte, limit time.Duration) ([]byte, error)
	// End ends the program after the answer that it works on, Kill at once.
	End()
	Kill()
}

// Late is the error of a program that did not answer in time.
type Late struct{ Limit time.Duration }

func (l *Late) Error() string { return "no answer within " + l.Limit.String() }

// Programs (C38): one adapter per program behind it.
type Programs interface {
	Run(name string, args []string, stdin string) (Result, error)
	// Sealed runs a program as Run does, cut off from git and the network: no git on its PATH, every proxy
	// variable leads nowhere, no cgo (C9: the tests outside the I/O modules' suites run so).
	Sealed(name string, args []string, stdin string) (Result, error)
	// Interactive runs a program with the terminal handed over: stdin, stdout and stderr go straight through, and
	// it answers the program's exit code (an agent session, C21; CR-13 #845). A failing program is an exit code, not
	// an error; a missing program and a program not on the list are errors, as for Run.
	Interactive(name string, args []string, stdin stdio.Reader, stdout, stderr stdio.Writer) (exit int, err error)
	// Tool runs a side tool that se tool built (TL1.1 L7) with the terminal handed over, as Interactive does. path
	// is the built program's absolute path; it must be inside the door's tool cache, else the call is refused.
	Tool(path string, args []string, stdin stdio.Reader, stdout, stderr stdio.Writer) (exit int, err error)
	// Script runs a tool file of the project (TF2), a script at a path of the project, with Node in the caller's folder and
	// terminal, as Interactive does.
	Script(file string, args []string, stdin stdio.Reader, stdout, stderr stdio.Writer) (exit int, err error)
	// Detach starts SE itself (this program) with the arguments in the background and does not wait for it (F30).
	Detach(args []string) error
	// Terminal says whether stdin is a terminal: false headless (a pipe, a file, a benchmark), where no person can
	// answer and no interactive program can run.
	Terminal(stdin stdio.Reader) bool
	// Above gives each program above this one, the nearest first: the shell, and what started it. A system that does not tell
	// them gives none.
	Above() []Running
	// OnPath says whether the program name is found on the PATH that env gives (its PATH variable), as a shell
	// finds it. Any program: this runs nothing.
	OnPath(name string, env map[string]string) bool
	// Where gives the absolute path of the program name on the PATH of this process, as a start finds it; false when it is
	// not there. This runs nothing.
	Where(name string) (path string, ok bool)
	// File gives the file name of the program name on this system: name.exe on Windows, else name (CI1.2). Each
	// place that names an installed program gets its file name here.
	File(name string) string
}

// Event is a hook event in SE's own terms (C39).
type Event struct {
	Dialect string // "claude" or "copilot"
	// Kind is "typed-command", "prompt", "pre-tool", "post-tool", "session-start", "pre-compact", "session-end",
	// "agent-end" or "unknown"
	Kind string
	Chat string
	Cwd  string // the working folder of the call
	// Transcript is the file of the chat's transcript, when the harness names it (Claude Code transcript_path)
	Transcript string
	Name       string // command name for a typed command; tool name for a tool event
	Args       string // command arguments, the tool input as JSON, or why a session ended ("clear")
	Raw        []byte
}

// Answer to a hook event.
type Answer struct {
	Event          string // the kind of the event answered ("post-tool")
	Refuse         bool
	Reason, Remedy string
	Context        string // findings and warnings passed to the agent
	// Notice is a line for the person, shown by the harness with no model turn (AB1.3 I6; Claude Code: systemMessage).
	// A harness with no such channel drops it.
	Notice string
	// Input is the tool input the harness runs in place of the call's (JSON): the door's rewrite of an agent's shell
	// call (C29, C39 door). "" keeps the call as it is.
	Input string
	// Block answers a typed command (AB6 T4): the harness shows Reason to the person and runs no model turn.
	Block bool
}

// Caller is who made a CLI call (C39): an agent's shell call names its chat; the person's call has no chat.
type Caller struct {
	Chat string // "" for none
	By   string // "agent" or "person"
	// Within says that a session of the harness started the call and no chat is named: a script of the agent, or the
	// person's own shell in the session. SE cannot tell which. By stays "person" there, for the rules.
	Within bool
	// Above is the program that brought the session's marks here, "bash (PID 12)"; "" where they are on the call alone.
	Above string
}

// Below says how the person gets on in a terminal that counts as one of a session: a tmux server or an editor that a session once started
// passes its marks on. "" for any other caller. It goes behind a remedy.
func (c Caller) Below() string {
	if c.By != "person" || !c.Within {
		return ""
	}
	what := "this terminal has the marks of an agent's session"
	if c.Above != "" {
		what = "this terminal hangs below " + c.Above + " of an agent's session"
	}
	return "; " + what + ": a login by ssh, a new console, or a tmux server started there is free of it"
}

// Running is a program that runs, with the variables that it was started with; nil where the system does not tell them.
type Running struct {
	PID  int
	Name string
	Env  map[string]string
}

// Marks are the variables that Claude Code sets in what a tool call or a hook starts, and nowhere else. CLAUDECODE is none of them: an
// extension of an editor sets it in the terminal of the person too (code.claude.com/docs/en/env-vars).
func Marks() []string { return []string{"CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION"} }

// SameText says whether a and b are one text. Git gives a file other ends of lines than its commit has, where core.autocrlf says so.
func SameText(a, b []byte) bool {
	lf := func(t []byte) []byte { return bytes.ReplaceAll(t, []byte("\r\n"), []byte("\n")) }
	return bytes.Equal(lf(a), lf(b))
}

// Said gives who a record names, "agent" or "person". It names the person only for a call that no session started.
func (c Caller) Said() string {
	if c.By == "agent" || c.Within {
		return "agent"
	}
	return "person"
}

// Harness (C39): one adapter per dialect. Only this module reads the harness's environment variables; the
// caller hands it the process environment.
type Harness interface {
	Event(stdin []byte) (Event, error)
	Answer(a Answer) (exit int, stdout, stderr string)
	// Transcript gives the entries of the chat's transcript, or the error "no session log; ..." (C31).
	Transcript(chat string) ([]string, error)
	// Transcripts gives the entries of every chat of the project since the time, by chat: the entries with a time
	// before it are left out, and a chat with none after it. at is the transcript a hook event named, or "": the
	// chats next to it are the project's too. A subagent's chat is "<session>/<agent>". None: the error of Transcript.
	Transcripts(since time.Time, at string) (map[string][]string, error)
	// Export gives the file of Copilot CLI's OpenTelemetry file export under env, or ErrNoExport, which names the
	// setting, when the setting is unset or names no file (C31, C39).
	Export(env map[string]string) (string, error)
	// Caller gives the chat and who made the CLI call that has the environment env.
	Caller(env map[string]string) Caller
	// Starter gives the session that started the program with the environment env, such as the agent's MCP server; ""
	// when none did, or the harness does not say.
	Starter(env map[string]string) string
	// Door gives the tool input of an agent's shell call (a pre-tool Bash event of a chat) with the command cmd in
	// place of its own (the door puts `--chat <id>` after each se, CR-13 #815), for Answer.Input; "" when cmd is the
	// call's own command. ErrNoRewrite: the dialect cannot rewrite a call.
	Door(ev Event, cmd string) (input string, err error)
	// SpawnDepth gives the subagent spawn depth in force under env, with the harness setting that sets it.
	SpawnDepth(env map[string]string) (depth int, setting string)
	// Folders gives the folders where the harness keeps its own files under env (Claude Code: its config folder
	// and ~/.claude); the sentinel lets the agent write there (C29, CR-7 G3).
	Folders(env map[string]string) []string
	// WorkFolders gives the folders the person added to the session as working folders under env (Claude Code:
	// permissions.additionalDirectories of its settings files); the sentinel lets the agent write there (#2943).
	WorkFolders(env map[string]string) []string
	// Version gives the version of the harness that runs the chat, from the chat's transcript (at: the transcript a
	// hook event named, or ""), else from env, or "" when the harness does not say (C25, CR-7 G6). It starts no program.
	Version(env map[string]string, chat, at string) string
	// Path puts the folder dir first on the PATH of the agent's shell for the rest of the chat (Claude Code: an
	// export line in the file its variable CLAUDE_ENV_FILE names, which a session-start hook gets). ErrNoEnvFile:
	// the harness gives no such file under env.
	Path(env map[string]string, dir string) error
}

// ErrNoEnvFile: the harness gives no file for the variables of the agent's shell (Harness.Path).
var ErrNoEnvFile = errors.New("the harness gives no file for the variables of the agent's shell")

// Clock (C40). Every wait and every timing of SE goes through it, so a test with the fake never waits.
type Clock interface {
	Now() time.Time
	// Sleep waits d (the fake: moves its time by d at once).
	Sleep(d time.Duration)
	// After gives a channel that receives the time once d has passed (the fake: once its time has moved by d).
	After(d time.Duration) <-chan time.Time
	// Reference runs the reference task of the bench (C31 use 3, CR-4: fixed work for the processor, about 2 s on a
	// normal machine) and gives the time it took (the fake: does no work, moves its time by a set time).
	Reference() time.Duration
}

// Watcher (IT1.2) is the file watcher door: it reports the paths that change under a root while SE runs.
type Watcher interface {
	// Changes gives each change: a path relative to the root (with /), or Lost when events were lost. The channel
	// closes at Close.
	Changes() <-chan Change
	// Mark sends a Change with Mark n, 1 or more, after each change that was made before the call: a reader that got it
	// knows them all.
	Mark(n uint64) error
	// Here says whether the path of the root still leads to the folder that the watcher follows. A folder that was deleted
	// and made again, or moved, is another one: its changes do not come, and the channel closes, now or never.
	Here() bool
	// Close stops the watcher.
	Close() error
}

// Change is one event of a Watcher. Lost: the watcher lost events (an overflow or an error); the reader rescans.
type Change struct {
	Path string
	Lost bool
	Err  error  // why events were lost, with Lost
	Mark uint64 // not a change: the mark of a call of Mark
}

// Unwatched is the Err of a Lost that stays: the watcher follows a part of the tree only, and says so again before each
// mark until that is over. Remedy says what the person can do.
type Unwatched struct {
	Err    error
	Remedy string
}

func (u *Unwatched) Error() string { return u.Err.Error() }
func (u *Unwatched) Unwrap() error { return u.Err }

// OS (C44): the OS door. Everything that depends on the operating system: paths and separators, starting a process
// and its shell, environment variables, file locks and modes, line endings, the system package manager. Every other
// module and every element is OS-neutral and calls the OS door for these (CR-12 M1).
type OS interface {
	// Name gives the operating system and its version: ("linux", "Ubuntu 24.04") or ("windows", "11 24H2").
	Name() (name, version string, err error)
	// Join joins path parts with the separator of the system; Abs gives the absolute path.
	Join(parts ...string) (string, error)
	Abs(p string) (string, error)
	// Start runs a program with its arguments, variables and folder, through the shell of the system.
	Start(program string, args []string, env map[string]string, dir string) (Result, error)
	// Env gives the value of a variable; ok is false when it is not set.
	Env(key string) (value string, ok bool, err error)
	// Lock takes a file lock on the path until unlock is called; Mode sets the file mode of the path.
	Lock(path string) (unlock func(), err error)
	Mode(path string, mode uint32) error
	// Lines splits text into lines, without the line ending of the system.
	Lines(b []byte) ([]string, error)
	// Install installs a package through the system package manager (winget on Windows, apt on Linux); "git=2.43"
	// names the version. No package manager: the Refused error of NoManager.
	Install(pkg string) error
	// Remove removes a package through the system package manager.
	Remove(pkg string) error
	// Users gives the other programs that a removal of the package would take along, because they need it. A package
	// manager that keeps no such list (winget) gives none.
	Users(pkg string) ([]string, error)
	// Packages gives the packages on the machine with their versions.
	Packages() (map[string]string, error)
}

// NoManager is the cause of a package operation on a machine with no system package manager (C44 error 1).
const NoManager = "no system package manager found (winget or apt)"

// Releases is the source of SE's releases and of the package versions they require (C22).
type Releases interface {
	// SE gives the SE releases on offer, oldest first.
	SE() ([]string, error)
	// Package gives the newest version of the package on offer: the version an SE release requires.
	Package(name string) (string, error)
	// Program gives a program of the release on offer: se (CR-13 #812), se-hub (MOD2) or se-hook (AB1.2).
	Program(name string) ([]byte, error)
}

// IO is what `se` main hands each element: the real modules in use, the fakes in a test.
type IO struct {
	Files    Files
	VCS      VersionControl
	Identity Identity // the identity Git commits with; nil where the caller hands none
	Programs Programs
	Harness  Harness
	Clock    Clock
	OS       OS       // the OS door (C44); nil where the caller hands none
	Releases Releases // the source of SE's releases (C22); nil where the caller hands none
	// Home is the person's home folder (the harness files, C23); Install is the installed SE in it (C01).
	Home, Install string
	// Own are the absolute folders of SE beside Install: its state, its settings and the runtime folder of its hub.
	Own []string
	// Modules is the folder of the installed modules beside SE's own (resolve.ReadInstalled); nil where the caller hands none.
	Modules fs.FS
	Env     map[string]string // the process environment: the harness module reads it, the sentinel expands it
	// Dir is the working folder of the call (absolute): the process's for a CLI call, the event's cwd for a hook.
	// "" takes a relative path from the repository root.
	Dir string
	// Temp is the system temp folder (absolute); "" where the caller hands none (the showcase then makes its
	// project in the working folder, C21 use 14).
	Temp string
	// At gives the modules of the repository that holds the folder dir (the working folder of a hook event, C39),
	// rooted at its top folder; nil keeps these.
	At func(dir string) IO
	// Folder gives the files port of any folder of the machine, and Repository its Git port: the places that a release goes to
	// (CK5.6). The folder is the root; it need not be there yet. nil where the caller hands none.
	Folder     func(dir string) Files
	Repository func(dir string) VersionControl
	// Refused hears each door that a manifest does not name (se/internal/gate); nil: nobody does.
	Refused func(error)
	// Calls are the calls the elements offer each other (package api), built once by `se` main's app.
	Calls Calls
	// Copy is the folder of the copy of SE that runs (absolute): the folder above the folder of the se program. Its
	// tools/ holds the side tools' source (TL1.1 L3). CopyFiles is the files module of that folder; it writes only
	// the tool cache .build/tools/. "" and nil where the caller hands none.
	Copy      string
	CopyFiles Files
	// Forge reads the issue that holds a yes of the person (a release); nil where the caller hands none.
	Forge Asker
	// Hub is the machine's hub (HUB1.2): each element instance opens its port on it. nil where the caller hands none.
	Hub Hub
	// Answers says whether something listens on a loopback port (the local door's port choice, AB1.5). nil: no
	// port answers, as on a test machine.
	Answers func(port int) bool
}

// Asker reads an issue as GitHub has it now, with no sign-in, no saved answer and no other program in between: what it gives is
// what anybody sees there. A repository that is not public answers nothing.
type Asker interface {
	// Open gives nil where GitHub answers for the repository "owner/name".
	Open(repo string) error
	// Issue gives the issue with all its comments, oldest first.
	Issue(repo string, number int) (AskedIssue, error)
}

// AskedIssue is such an issue: its text, and each comment as GitHub gives it (JSON).
type AskedIssue struct {
	Body     string
	Comments []json.RawMessage
}

// Path gives a path as the call names it: a relative path is taken from the working folder Dir (C17, C29). Where Dir has a
// drive, /c/a is the name that Git Bash has for C:/a.
func (x IO) Path(p string) string {
	if len(p) > 1 && p[0] == '/' && letter(p[1]) && (len(p) == 2 || p[2] == '/') && Drive(x.Dir) {
		return strings.ToUpper(p[1:2]) + ":" + p[2:] + strings.Repeat("/", 3-min(3, len(p)))
	}
	if x.Dir == "" || p == "" || path.IsAbs(p) || Drive(p) || filepath.IsAbs(p) {
		return p
	}
	return filepath.ToSlash(filepath.Join(x.Dir, p))
}

// Drive says whether p starts with the drive of a Windows path and a slash of either kind, on any system: SE's paths come
// from the person's machine (CI1.1: a Windows install path read as a project path).
func Drive(p string) bool {
	return len(p) > 2 && letter(p[0]) && p[1] == ':' && (p[2] == '/' || p[2] == '\\')
}

func letter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// Calls maps a call name ("E2.setting") to its function.
type Calls map[string]func(x IO, args json.RawMessage) (any, error)

// WingetID gives winget's id of a package SE names (C44 use 8): Git is Git.Git, uv is astral-sh.uv, npm comes with Node.js. apt takes SE's name as it is.
func WingetID(pkg string) string {
	if id, ok := map[string]string{"git": "Git.Git", "uv": "astral-sh.uv", "npm": "OpenJS.NodeJS.LTS"}[pkg]; ok {
		return id
	}
	return pkg
}

// The variables that tie a program to a person's hub.
const (
	HubTokenEnv     = "SE_WORKSPACE_TOKEN" // the token of the workspace
	HubWorkspaceEnv = "SE_WORKSPACE"       // its name
	HubDirEnv       = "SE_HUB_DIR"         // the runtime folder of the hub
)

// Hub is the machine's hub door (HUB1 D4). It opens the port of an element instance, by the instance's name in
// the wiring.
type Hub interface {
	Port(instance string) (HubPort, error)
	// Close ends the connection to the hub. The values this process writes are then no longer read.
	Close()
}

// RecordNames name what a module keeps on the disk of the hub in one workspace, past a stopped hub (LOG1.4): a bucket of
// entries by key, and a stream of lines on Subjects, whose oldest lines go past MaxBytes.
type RecordNames struct {
	Bucket   string   `json:"bucket,omitempty"`
	Stream   string   `json:"stream,omitempty"`
	Subjects []string `json:"subjects,omitempty"`
	MaxBytes int64    `json:"maxBytes,omitempty"`
}

// Recorder is a Hub that keeps records for a module. The hub of a workspace that the daemon opened is one, in the daemon
// and in the programs that run parts.
type Recorder interface {
	// Bucket opens the bucket of n, or makes it. instance is the module that asks.
	Bucket(instance string, n RecordNames) (Bucket, error)
	// Stream opens the stream of n, or makes it.
	Stream(instance string, n RecordNames) (Stream, error)
}

// Bucket holds entries by key. A write gives the number of the entry.
type Bucket interface {
	Get(key string) (data []byte, revision uint64, err error) // ErrNoKey: there is none
	Put(key string, data []byte) (revision uint64, err error)
	Delete(key string) error
	Keys() ([]string, error)
}

// Stream is an ordered record of lines, each on a subject.
type Stream interface {
	// Append adds data on subject, waits until the hub keeps it, and gives its number.
	Append(subject, data string) (seq uint64, err error)
	// Read calls fn with each line on subject that the stream holds now, in order. An error of fn ends the read with it.
	Read(subject string, fn func(data string) error) error
}

// ErrNoKey is the error of Bucket.Get for a key that the bucket does not hold.
var ErrNoKey = errors.New("the bucket holds no such key")

// HubPort is one element instance's port on the hub. It works by standard name (contracts.cue); the wiring decides
// what the instance may do with each name. Every refusal is a *msg.Refusal.
type HubPort interface {
	// Write makes ms the value of name. Only the one writer of name writes; ms have the name's type. A write equal to
	// the value now is not published.
	Write(name string, ms ...msg.Message) error
	// Change gives fn the members of the groups of the set name and makes the members that fn gives theirs. It reads,
	// checks and writes these groups only, and nothing when nothing changed. No groups stand for the whole set, as in
	// Read: only that change, or a Write, makes a set known whose default is unknown. The counts hold for any number of
	// writers, and fn may run again for them; two that change the same group hold a lock around it.
	Change(name string, groups []string, fn func(now []msg.Message) ([]msg.Message, error)) error
	// Read gives the value of name: the last write, or the default, not provided, while no writer answers. With
	// groups, it gives only the members of these groups of a set.
	Read(name string, groups ...string) (Value, error)
	// Count gives the counts of a set in groups, and no member.
	Count(name string) (Value, error)
	// Watch calls fn with the writes of name after the call, in order, until stop. Writes close together may reach
	// fn as one, the last; the last write always reaches it (HUB1.13). A set in groups gives its counts, no
	// member: a watcher that needs members reads the groups it needs.
	Watch(name string, fn func(Value)) (stop func(), err error)
	// Call asks the one responder of name and gives its answer, or its refusal. An answer is one message or a list
	// (log/read gives log lines); one message comes as a list of one.
	Call(name string, ask msg.Message) ([]msg.Message, error)
	// Answer makes fn the responder of name. One message goes as one; none or more go as a list. A *msg.Refusal of
	// fn reaches the caller as it is.
	Answer(name string, fn func(ask msg.Message) ([]msg.Message, error)) (stop func(), err error)
}

// Value is the value of a standard name as a reader sees it.
type Value struct {
	Name string
	// Messages hold the value: one message, or the members of a set or list. None for an empty value.
	Messages []msg.Message
	// Counts are the numbers of members of a set in groups (Count, Watch), by the field its contract counts.
	Counts map[string]int
	// Provided is false while no writer answers: Messages then hold the default of contracts.cue. It is false too for
	// a set that a writer gave some groups of and never the whole: Messages and Counts then hold these groups.
	Provided bool
	// Unknown marks the default that no writer can know yet: a reader shows "?", never "none". It is true too for
	// a set of which a writer gave some groups only: the rest is unknown.
	Unknown bool
	// Missing names the members of a family that have a writer and no whole value yet.
	Missing []string
	// Fixture names the recorded fixture of a default (contracts.cue `default.fixture`). Messages hold it when the
	// hub could load it.
	Fixture string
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
