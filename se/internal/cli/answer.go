// Package cli is E4's answer form (C43), the one form of every element's answer: a result on stdout with any
// warnings, a refusal, or SE's own failure, each with one line of cause and remedy (Q5).
package cli

import (
	"fmt"
	"io"
	"strings"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
)

// Note is one line of cause and remedy. The ID of an error, <module>.<what>, comes first on the line (ER1.0); se help <id>
// explains it.
type Note struct {
	ID            errid.ID
	Cause, Remedy string
}

// note makes a Note of one line (C43): of a text with several lines, such as a program's output, the first line
// that is not blank.
func note(id errid.ID, cause, remedy string) Note {
	n := hint(cause, remedy)
	n.ID = id
	return n
}

// hint is note for a warning, which has no ID.
func hint(cause, remedy string) Note {
	n := Note{Cause: first(cause), Remedy: first(remedy)}
	if sio.NoIdentity(cause) && !strings.Contains(remedy, IdentityRemedy) {
		n.Remedy = IdentityRemedy + "; then " + n.Remedy
	}
	return n
}

// IdentityRemedy is how the person gives Git an identity by hand. Without it no commit of SE works, so each answer
// whose cause is Git's word about it names this first.
const IdentityRemedy = `git config --global user.name "<your name>"; git config --global user.email "<your email>"`

// first gives the first line of s that is not blank. A parenthesis that the cut leaves open is closed, so the line
// reads whole: "cannot commit in p (Author identity unknown)" (CR-13 #845).
func first(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		l = strings.TrimRight(l, " \t\r")
		if l != strings.TrimSpace(s) {
			l += strings.Repeat(")", max(0, strings.Count(l, "(")-strings.Count(l, ")")))
		}
		return l
	}
	return ""
}

func (n Note) line(kind string) string {
	return "se: " + kind + ": " + named(errid.Text(n.ID), n.Cause) + "; remedy: " + n.Remedy
}

// named puts the ID of an error before its cause; "" is no ID.
func named(id, cause string) string {
	if id == "" {
		return cause
	}
	return id + ": " + cause
}

// Kind is the kind of an answer. Its exit code is in exits.
type Kind int

const (
	Done     Kind = iota // the result, with any warnings: exit 0
	Refusal              // a rule, a missing input, an unknown name: exit 2
	Critical             // SE failed (F10): exit 1
	NotBuilt             // the stand-in of a part not built yet (C43 use 6): exit 3
)

// exit gives the exit code of a kind of answer.
func (k Kind) exit() int { return [...]int{Done: 0, Refusal: 2, Critical: 1, NotBuilt: 3}[k] }

// Answer is what an element gives for one command.
type Answer struct {
	Kind     Kind
	Result   string   // Done: stdout
	Warnings []Note   // Done: stderr
	Note     Note     // Refusal, Critical
	Each     []Note   // Refusal: every cause that stops it, each with its remedy; Note says how many
	Details  []string // what the op log keeps with the command ("rule=tst-002"), C06
	// Logged: the command wrote its op-log line itself, with what only it knows (C06); none is added
	Logged bool
	// Findings are the findings the command met, to keep or to close (C05): E4 reports them after the command
	Findings []api.Finding
	// Exit is, for Done, the exit code of a program that had the terminal (an agent session, C21, C38 use 6); the
	// command's exit code is that program's; 1 when se test ran and a test failed. 0 for every other answer.
	Exit int
	// Input is the tool input a hook answer gives the harness to run in place of the call's (the door's rewrite, C29)
	Input string
}

// Log adds details for the op log line of the command (C06).
func (a Answer) Log(details ...string) Answer {
	a.Details = append(a.Details, details...)
	return a
}

// Report adds findings to keep or to close (C05).
func (a Answer) Report(fs ...api.Finding) Answer {
	a.Findings = append(a.Findings, fs...)
	return a
}

// Result answers a command that works.
func Result(s string) Answer { return Answer{Result: s} }

// Refuse answers a refusal. id is the ID of the error, which a manifest declares.
func Refuse(id errid.ID, cause, remedy string) Answer {
	return Answer{Kind: Refusal, Note: note(id, cause, remedy)}
}

// RefuseAll answers a refusal for all the causes at once, with the ID of the whole: a single one as Refuse does, and more as a line for each one under
// what they stop, so that nobody meets them one after the other.
func RefuseAll(id errid.ID, stop, remedy string, each []Note) Answer {
	if len(each) == 1 {
		return Refuse(each[0].ID, each[0].Cause, each[0].Remedy)
	}
	a := Refuse(id, fmt.Sprintf("%d errors %s", len(each), stop), remedy)
	for _, n := range each {
		a.Each = append(a.Each, note(n.ID, n.Cause, n.Remedy))
	}
	return a
}

// Fail answers SE's own failure, with the ID of the error.
func Fail(id errid.ID, cause, remedy string) Answer {
	return Answer{Kind: Critical, Note: note(id, cause, remedy)}
}

// Stub answers for a part that is not built yet.
func Stub() Answer { return Answer{Kind: NotBuilt} }

// Warn adds a warning to a result, or to the stand-in of a part not built yet.
func (a Answer) Warn(cause, remedy string) Answer {
	a.Warnings = append(a.Warnings, hint(cause, remedy))
	return a
}

// Write prints the answer of the command cmd and gives its exit code.
func (a Answer) Write(cmd string, stdout, stderr io.Writer) int {
	switch a.Kind {
	case Done:
		if a.Result != "" {
			fmt.Fprintln(stdout, a.Result)
		}
		for _, w := range a.Warnings {
			fmt.Fprintln(stderr, w.line("warning"))
		}
		if a.Exit != 0 {
			return a.Exit
		}
	case Refusal:
		fmt.Fprintln(stderr, a.Note.line("refused"))
		for i, n := range a.Each {
			fmt.Fprintf(stderr, "  %d. %s; remedy: %s\n", i+1, named(errid.Text(n.ID), n.Cause), n.Remedy)
		}
	case Critical:
		fmt.Fprintln(stderr, a.Note.line("critical"))
	case NotBuilt:
		for _, w := range a.Warnings {
			fmt.Fprintln(stderr, w.line("warning"))
		}
		fmt.Fprintln(stderr, "se: not implemented:", cmd)
	}
	return a.Kind.exit()
}

// Event gives the answer to a hook event of the kind event, with the lines of the command line: a result with its
// warnings goes to the agent (C43), SE's own failure to the person.
func (a Answer) Event(event string) sio.Answer {
	ans := sio.Answer{Event: event, Input: a.Input}
	switch a.Kind {
	case Done:
		lines := []string{}
		if a.Result != "" {
			lines = append(lines, a.Result)
		}
		for _, w := range a.Warnings {
			lines = append(lines, w.line("warning"))
		}
		ans.Context = strings.Join(lines, "\n")
	case Refusal:
		ans.Refuse, ans.Reason, ans.Remedy = true, "se: refused: "+named(errid.Text(a.Note.ID), a.Note.Cause), a.Note.Remedy
	case Critical:
		ans.Notice = a.Note.line("critical")
	}
	return ans
}

// Hook prints the answer to a hook event of the kind event: a result, with its warnings on stderr too, or a refusal, in
// the harness dialect's form (C39); anything else as Write does.
func (a Answer) Hook(h sio.Harness, event, cmd string, stdout, stderr io.Writer) int {
	if a.Kind != Done && a.Kind != Refusal {
		return a.Write(cmd, stdout, stderr)
	}
	code, o, e := h.Answer(a.Event(event))
	io.WriteString(stdout, o)
	io.WriteString(stderr, e)
	if a.Kind == Done {
		for _, w := range a.Warnings {
			fmt.Fprintln(stderr, w.line("warning")) // for the person too (C43 use 3)
		}
	}
	return code
}
