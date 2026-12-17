package tools

// The errors of side tools (DEC-U81, TL1.2). Every error has an ID, a description and, where possible, a remedy. The
// ID is a fixed text that a search of the code finds once.
//
// A side tool checks what it needs first, as the first thing its main does, before any work. On a miss it fails at
// once: one line on stderr and exit 2, in this form:
//
//	<tool>: error <id>: <description>. Remedy: <remedy>.
//
// The ID is lower-case words with hyphens and starts with the tool's name, for example
// call-listener-unsupported-system. An unsupported operating system is one such check. So that the check can run,
// the tool's main package builds on every system SE supports (Windows, Linux); code for one system sits below it
// behind build tags. A tool is its own Go module and cannot import SE's code, so it writes the line itself. The
// launcher passes the line and the exit code through unchanged.

// The IDs of the launcher's own errors. Each is a *msg.Refusal with this ID.
const (
	NotBuilt    = "tool-not-built"    // no source with a go.mod in tools/<name>/ of SE's copy (exit 3)
	NoGo        = "tool-no-go"        // Go cannot run, so the tool cannot be built
	BuildFailed = "tool-build-failed" // go build of the tool's source failed
)
