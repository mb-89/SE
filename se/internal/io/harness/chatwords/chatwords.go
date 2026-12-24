// Package chatwords has the words that the harness and SE share for a chat: how a program is told its chat, the name of SE's agent, and the folder of the transcripts of a project.
package chatwords

import "regexp"

// ChatVar names the chat of a call of se: se sets it from its option --chat, which the door puts after each se in
// a shell call of the agent (C39 caller, CR-13 #815); a call without it is the person's.
const ChatVar = "SE_CHAT"

// WithChat gives env with the chat named: a call of se in it is the agent's.
func WithChat(env map[string]string, chat string) map[string]string {
	out := map[string]string{ChatVar: chat}
	for k, v := range env {
		if k != ChatVar {
			out[k] = v
		}
	}
	return out
}

// SessionVar names the session to a program that Claude Code starts, such as the MCP server.
const SessionVar = "CLAUDE_CODE_SESSION_ID"

// unsafe are the characters Claude Code replaces with "-" when it names the folder of a project.
var unsafe = regexp.MustCompile(`[^a-zA-Z0-9]`)

// ProjectFolder is the folder name Claude Code gives the transcripts of the project in the folder root.
func ProjectFolder(root string) string { return unsafe.ReplaceAllString(root, "-") }
