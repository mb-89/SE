package line

import (
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/sentinel/shell"
)

// PersonActs are the acts on a card that only the person does. The one source is the manifest in the flow tool, which says
// who runs each command: TestThePersonActsAreThoseOfTheFlow holds this list, and the deny list of the project, to it.
func PersonActs() []string { return []string{"bless", "send-back", "park", "urgent"} }

// PersonAct gives the act of the person that the simple command does with a flow tool, "" for none: the tool's file run by a
// program for scripts, from any folder and under any name, the package of the tool, and a tool of an MCP server with the name
// of the act. The act is the first word after the file that is no flag and no value of one: help bless does nothing. The
// project that the act is for, such as --repo, does not matter.
func PersonAct(words []string) string {
	if len(words) == 0 {
		return ""
	}
	if i := strings.LastIndex(words[0], "__"); strings.HasPrefix(words[0], "mcp__") && i > len("mcp__") {
		name := strings.ReplaceAll(words[0][i+2:], "_", "-")
		if slices.Contains(PersonActs(), name) {
			return name
		}
		return ""
	}
	if !shell.OneOf("node nodejs bun deno npx bunx npm pnpm yarn tsx", shell.Program(words[0])) && !flowFile(words[0]) {
		return ""
	}
	from := slices.IndexFunc(words, func(w string) bool { return flowFile(w) || w == "-" }) // "-": the file comes on standard input
	if from < 0 {
		return ""
	}
	for i, w := range words[from+1:] {
		if strings.HasPrefix(w, "-") {
			continue
		}
		if w = strings.ToLower(w); slices.Contains(PersonActs(), w) {
			return w
		}
		if before := words[from+i]; i == 0 || !strings.HasPrefix(before, "-") || strings.Contains(before, "=") {
			return "" // the command of the tool: a later word is its argument
		} // else the word can be the value of the flag before it
	}
	return ""
}

// flowFile says whether the word can be the flow tool: a tool in one HTML file, also under another name, or its package.
func flowFile(w string) bool {
	w = strings.ToLower(w)
	return strings.HasSuffix(w, ".html") || strings.Contains(w, "se-flow")
}

// SkipsHooks says how the simple command gets past what the hooks of Git judge, "" for no way: a git commit with -n, the short form of
// --no-verify, which can stand in a cluster (-anm); and a git update-ref of what the hooks take for the state of the remote, or of the
// commit before.
func SkipsHooks(words []string) string {
	if len(words) == 0 || shell.Program(words[0]) != "git" {
		return ""
	}
	sub, rest, _ := gitSub(words[1:])
	switch c := (shell.Grammar{Short: "mFCct", Optional: "uS", Long: "message file author date template reuse-message " +
		"reedit-message fixup squash cleanup trailer pathspec-from-file"}).Read(rest); {
	case sub == "commit" && c.Has("n"):
		return "git commit -n skips the hooks of Git that judge a commit"
	case sub == "update-ref" && slices.ContainsFunc(rest, func(w string) bool { return strings.HasPrefix(w, "refs/remotes/") || w == "ORIG_HEAD" }):
		return "git update-ref writes by hand what the hooks of Git take for the state of the remote, or for the commit before"
	}
	return ""
}

// Records gives the records of SE (SE-Step: ...) that the simple command, in the line that holds it, writes by its words where no hook of
// Git reads them: in the message of a tag, in a note, and in a commit of commit-tree; with commits, for no hook is there, also of a commit.
func Records(words []string, line string, commits bool) []string {
	if len(words) == 0 || shell.Program(words[0]) != "git" {
		return nil
	}
	sub, _, _ := gitSub(words[1:])
	if !shell.OneOf("tag notes commit-tree", sub) && (!commits || sub != "commit") {
		return nil
	}
	var out []string
	for _, w := range append(slices.Clone(words), line) {
		for _, m := range recordForm.FindAllStringSubmatch(w, -1) {
			out = append(out, m[1])
		}
	}
	return out
}

// recordForm is a record at the start of a line, or of a text in quotes. \n is the line break of printf.
var recordForm = regexp.MustCompile(`(?m)(?:^|["']|\\n)(SE-[A-Z][A-Za-z-]*[ \t]*:[^\n"']*)`)

// Unmasks says whether the line takes the mark of the session away from a program that asks who acts: se, one that gives se a terminal, and
// a shell with a script, which can hold either. What a shell runs with -c is a command of its own here.
func Unmasks(words []string, vars map[string]string) bool {
	gone := func(n string) bool { v, set := vars[n]; return set && v == "" }
	if len(words) == 0 {
		return false
	}
	marks := slices.ContainsFunc(sio.Marks(), gone)
	switch p := shell.Program(words[0]); {
	case shell.OneOf("script expect unbuffer tmux screen dtach abduco winpty se", p):
		return marks
	case p == "node": // the flow tool takes CLAUDECODE for the mark
		return gone("CLAUDECODE")
	case shell.OneOf("sh bash zsh dash ksh pwsh", p):
		_, inline := shell.Wrapped(words)
		return (marks || gone("CLAUDECODE")) && !inline && slices.ContainsFunc(words[1:], func(w string) bool { return !strings.HasPrefix(w, "-") })
	}
	return false
}

// Sets says whether the simple command names a setting of Git whose name begins with section, in lower case.
func Sets(words []string, section string) bool {
	if len(words) == 0 || shell.Program(words[0]) != "git" {
		return false
	}
	sub, rest, _ := gitSub(words[1:])
	return sub == "config" && slices.ContainsFunc(rest, func(w string) bool { return strings.HasPrefix(strings.ToLower(w), section) })
}
