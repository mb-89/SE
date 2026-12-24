// Package io holds the contracts of SE's I/O modules (E10, C36 to C40, C44): the only code that reaches the outside
// world (C8). Each contract is a Go interface. Each module is one package below this one (files, vcs, programs,
// harness, clock, osdoor) with the real module and its fake side by side, and one contract suite run against both
// (C9).
//
// The contracts stand in two packages, by who reads them. Package port has those that nearly each module names: files, the
// clock, the hub, programs, and the values that cross them. This one has what few need and what changes often: version
// control, the harness, and IO, which holds every door. A module that takes no IO and no Git imports port alone, so a new
// question to Git does not reach it.
package io

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"se/internal/io/port"
	"se/internal/msg"
)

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
	// Origin gives owner/name of the GitHub origin of the repository in the folder dir, "" for none; nil where the caller hands none.
	Origin func(dir string) (string, error)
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
	Forge port.Asker
	// Hub is the machine's hub (HUB1.2): each element instance opens its port on it. nil where the caller hands none.
	Hub Hub
	// Answers says whether something listens on a loopback port (the local door's port choice, AB1.5). nil: no
	// port answers, as on a test machine.
	Answers func(port int) bool
}

// Path is From the working folder of the call.
func (x IO) Path(p string) string { return port.From(x.Dir, p) }

// Calls maps a call name ("E2.setting") to its function.
type Calls map[string]func(x IO, args json.RawMessage) (any, error)

// ErrNoCall is the stand-in answer of every call that no element has registered yet. It is no ErrNotImplemented: that one says that a fake
// has no answer.
var ErrNoCall = errors.New("not implemented")

// Call runs the call name of x.Calls, or answers ErrNoCall. A call gets the I/O modules of the caller: the real ones in `se`, the
// fakes in a test.
func (x IO) Call(name string, args json.RawMessage) (any, error) {
	f, ok := x.Calls[name]
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNoCall)
	}
	return f(x, args)
}

// Repo gives the files and the Git of x, for who reads a repository and its remotes alone.
func (x IO) Repo() port.Repo { return port.Repo{Files: x.Files, VCS: x.VCS} }

// Person gives the home folder of the person, by the environment where nobody named it, and the files of x.
func (x IO) Person() (home string, f Files) { return cmp.Or(x.Home, Home(x.Env)), x.Files }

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
