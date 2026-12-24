package io

import (
	"errors"
	"regexp"
	"time"
)

// ErrNoRewrite: the harness dialect cannot rewrite the agent's shell call (C39 door); the agent gets no shell
// and runs SE's commands through the tools of `se mcp` (C29).
var ErrNoRewrite = errors.New("this harness cannot rewrite a shell call")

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

// ErrNoTranscript: the chat has no transcript (C31).
var ErrNoTranscript = errors.New("no session log; check the harness log setting")

// unsafe are the characters Claude Code replaces with "-" when it names the folder of a project.
var unsafe = regexp.MustCompile(`[^a-zA-Z0-9]`)

// ProjectFolder is the folder name Claude Code gives the transcripts of the project in the folder root.
func ProjectFolder(root string) string { return unsafe.ReplaceAllString(root, "-") }

// ErrNoEnvFile: the harness gives no file for the variables of the agent's shell (Harness.Path).
var ErrNoEnvFile = errors.New("the harness gives no file for the variables of the agent's shell")
