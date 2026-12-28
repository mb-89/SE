package cli

import (
	"io"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// The proofs of a person that the shell gives (DEC-U22).
const (
	ProofTyped  = "typed command"
	ProofPrompt = "shell prompt"
)

// proof gives the proof of a person for a shell command (RG1.6, F64.b). A command that is a reserved act with its
// args needs a person's y at a y/N prompt on a terminal; the proof is then the shell prompt. stdin that is no
// terminal (a pipe, a file, an agent's shell tool), and a command below a session, is refused before any prompt. Every
// other command keeps the typed command.
func (l Line) proof(t resolve.Tool, args map[string]any, stderr io.Writer) (string, error) {
	if !t.ReservedFor(args) {
		return ProofTyped, nil
	}
	if t.Request == "cfg/set" && l.Caller != nil && l.Caller().Chat != "" {
		return "", nil // no proof: the owner of the settings looks for the words of the person itself (settings.Words)
	}
	if l.Stdin == nil || l.Terminal == nil || !l.Terminal(l.Stdin) {
		return "", msg.Refuse(errid.CliTerminal, "se "+t.Name+" is a reserved act of a person, and stdin is no terminal",
			"a person answers y at the y/N prompt of se in a terminal (F64.b)",
			"run it yourself in a terminal and answer y, or act on the SE page; piped input cannot answer")
	}
	c := sio.Caller{By: "person"}
	if l.Caller != nil {
		c = l.Caller()
	}
	if c.Said() == "agent" { // an agent can give a program a terminal too (script)
		return "", msg.Refuse(errid.CliTerminal, "se "+t.Name+" is a reserved act of a person, and a session of an agent started this command",
			"a person answers y at the y/N prompt of se in a terminal of their own (F64.b)",
			"run it yourself in a terminal that no session started, or act on the SE page"+c.Below())
	}
	if !(Term{In: l.Stdin, Out: stderr}).Confirm("se: " + t.Name + " is a reserved act: " + t.Purpose + ". Go on?") {
		fmtNewline(stderr)
		return "", msg.Refuse(errid.CliDeclined, "the person did not confirm se "+t.Name,
			"y at the y/N prompt for a reserved act", "run it again and answer y to go on")
	}
	return ProofPrompt, nil
}

// fmtNewline ends the prompt's line when the answer did not (no answer, or end of input), so the refusal starts a
// line of its own.
func fmtNewline(w io.Writer) { _, _ = io.WriteString(w, "\n") }
