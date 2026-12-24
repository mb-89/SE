// Package port holds the contracts of SE's doors that seldom change: the files, the programs, the harness, the clock, the hub, and the
// values that cross them. The port of Git and IO, which holds each door, stand in se/internal/io: they change often, and who
// needs neither imports only this package, so that such a change does not reach it.
package port

import (
	"encoding/json"
	stdio "io"
	"path"
	"path/filepath"
	"strings"
	"time"

	"se/internal/msg"
)

// Err is an error that is nothing but its text. It is a constant, so nothing can put another one in its place.
type Err string

func (e Err) Error() string { return string(e) }

const (
	ErrNotFound       = Err("not found")
	ErrNotImplemented = Err("not implemented")
	ErrNotInstalled   = Err("is not installed")
	// ErrNoRewrite: the harness dialect cannot rewrite the agent's shell call (C39 door); the agent gets no shell
	// and runs SE's commands through the tools of `se mcp` (C29).
	ErrNoRewrite = Err("this harness cannot rewrite a shell call")
	// ErrNoTranscript: the chat has no transcript (C31).
	ErrNoTranscript = Err("no session log; check the harness log setting")
	// ErrNotMerged: a push with a lease whose expected id is not in the local branch. The push would overwrite
	// that commit on the remote (SP10), so it does not start: fetch, merge, retest (VC1.2).
	ErrNotMerged = Err("the branch does not hold the remote's commit: fetch and merge first")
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

// Remote is a remote of the repository and its URL (DEC-U11: Installation finds components on them).
type Remote struct{ Name, URL string }

// Moved is the error of a push with a lease whose branch moved on the remote (VC1 D3): Now is its id there.
type Moved struct{ Remote, Branch, Now string }

func (m *Moved) Error() string {
	return "the remote moved: " + m.Remote + "/" + m.Branch + " is at " + m.Now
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
const ErrNoEnvFile = Err("the harness gives no file for the variables of the agent's shell")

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

// PathIn gives a path as the call names it: a relative path is taken from the working folder dir (C17, C29). Where dir has a
// drive, /c/a is the name that Git Bash has for C:/a.
func PathIn(dir, p string) string {
	if len(p) > 1 && p[0] == '/' && Drive(p[1:2]+":/") && (len(p) == 2 || p[2] == '/') && Drive(dir) {
		return strings.ToUpper(p[1:2]) + ":" + p[2:] + strings.Repeat("/", 3-min(3, len(p)))
	}
	if dir == "" || p == "" || path.IsAbs(p) || Drive(p) || filepath.IsAbs(p) {
		return p
	}
	return filepath.ToSlash(filepath.Join(dir, p))
}

// Drive says whether p starts with the drive of a Windows path and a slash of either kind, on any system: SE's paths come
// from the person's machine (CI1.1: a Windows install path read as a project path).
func Drive(p string) bool {
	return len(p) > 2 && letter(p[0]) && p[1] == ':' && (p[2] == '/' || p[2] == '\\')
}

func letter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// WingetID gives winget's id of a package SE names (C44 use 8): Git is Git.Git. apt takes SE's name as it is.
func WingetID(pkg string) string {
	if id, ok := map[string]string{"git": "Git.Git"}[pkg]; ok {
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
const ErrNoKey = Err("the bucket holds no such key")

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

// NoIdentity says whether the text of Git says that it knows no author or committer.
func NoIdentity(text string) bool {
	return strings.Contains(text, "identity unknown") || strings.Contains(text, "auto-detect email") || strings.Contains(text, "empty ident")
}

// Missing says that a step could not do its work, for the file or the value input is not there.
func Missing(input string) string { return "not checked: " + input + " is missing" }
