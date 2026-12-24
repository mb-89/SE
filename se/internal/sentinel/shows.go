package sentinel

import (
	"slices"
	"strings"

	"se/internal/msg"
	"se/internal/sentinel/shell"
)

// What a tool call does to a claim of the agent that something is done, green or live (F32.i).
const (
	Looked  = "looked"  // it shows how things stand: a test, a check, a page, a file
	Changed = "changed" // it changes them, and shows nothing
)

// quiet are the tools of the harness that neither look nor change: its lists, its questions and its messages.
func quiet() []string {
	return []string{"TodoWrite", "TaskCreate", "TaskUpdate", "TaskList", "TaskGet", "AskUserQuestion", "ToolSearch", "Skill",
		"EnterPlanMode", "ExitPlanMode", "SendMessage"}
}

// Shows says what the call a does: Looked, Changed, or "" for neither. Of a shell line the last command that does one of the two
// counts. In doubt it looked, for a wrong doubt in the agent costs more than a claim that nobody doubts. So the start of an agent and
// each tool of a server count as a look. A file in the folder for temporary files is no part of the work.
func Shows(a *msg.Action) string {
	switch {
	case slices.Contains(writeTools(), a.Tool):
		return change(a.Paths)
	case slices.Contains(quiet(), a.Tool):
		return ""
	case !shell.Shell(a.Tool):
		return Looked
	}
	parts, err := shell.Split(strings.Join(a.Args, " "), shell.Program(a.Tool) == "pwsh")
	if err != nil {
		return Looked
	}
	out := ""
	for _, p := range parts {
		if now := does(p, out); now != "" {
			out = now
		}
	}
	return out
}

// change is Changed when one of the files is no temporary one, else "". No file: nobody knows which, so it is Changed.
func change(files []string) string {
	temp := func(f string) bool {
		f = strings.ReplaceAll(strings.Trim(f, `"'`), `\`, "/")
		return strings.HasPrefix(f, "/tmp/") || strings.HasPrefix(f, "/private/tmp/") || strings.HasPrefix(f, "/var/") && strings.Contains(f, "/T/") ||
			strings.HasPrefix(f, "$TMPDIR/") || strings.Contains(f, "/Temp/") || strings.HasPrefix(f, "/dev/")
	}
	if len(files) > 0 && !slices.ContainsFunc(files, func(f string) bool { return !temp(f) }) {
		return ""
	}
	return Changed
}

// does is Shows for one simple command of a line; before is what the commands before it did.
func does(p shell.Simple, before string) string {
	words := p.Words
	for len(words) > 0 && (words[0] == "sudo" || words[0] == "env" || !strings.HasPrefix(words[0], "-") && strings.Contains(words[0], "=")) {
		words = words[1:]
	}
	if len(words) == 0 {
		return ""
	}
	is := func(list, w string) bool { return slices.Contains(strings.Fields(list), w) }
	prog := shell.Program(words[0])
	var plain []string // the words that are no option
	for _, w := range words[1:] {
		if !strings.HasPrefix(w, "-") {
			plain = append(plain, w)
		}
	}
	switch {
	case prog == "tee" && before == Looked: // it keeps what the look showed
		return ""
	case is("cp ln", prog) && len(plain) > 1:
		return change(plain[len(plain)-1:])
	case is("cp mv ln rm rmdir mkdir touch chmod chown tee truncate", prog):
		return change(plain)
	case prog == "sed" && slices.ContainsFunc(words, func(w string) bool { return strings.HasPrefix(w, "-i") || w == "--in-place" }):
		return change(plain[min(1, len(plain)):]) // the first one is the script
	case is("echo printf", prog) || prog == "cat" && len(plain) == 0:
		if len(p.Redirects) == 0 {
			return ""
		}
		return change(p.Redirects)
	case prog == "cat" && change(p.Redirects) == Changed && len(p.Redirects) > 0:
		return Changed
	case is("cd export set unset true sleep wait", prog):
		return ""
	case prog == "git" && len(plain) > 0:
		switch {
		case is("add commit push switch checkout stash tag status fetch", plain[0]):
			return "" // it records the work, or lists it, and looks at none of it
		case is("mv rm restore merge pull rebase cherry-pick revert reset apply am", plain[0]):
			return Changed
		}
	case acts(prog, words[1:], plain):
		return Changed
	}
	return Looked
}

// acts says whether the program installs, deploys or applies something: a package manager, a task runner or a tool for servers with such a
// word, or a script of that name. A dry run only shows.
func acts(prog string, args, plain []string) bool {
	in := func(list, w string) bool { return slices.Contains(strings.Fields(list), w) }
	const verbs = "install i ci uninstall remove update upgrade add get publish deploy release apply delete create patch replace scale " +
		"rollback destroy up down push sync start stop restart enable disable"
	name, _, _ := strings.Cut(prog, ".")
	if !in("npm npx pnpm yarn bun pip pip3 uv poetry cargo go gem bundle composer apt apt-get dnf yum apk brew winget choco make just task "+
		"kubectl oc helm terraform tofu docker podman systemctl fly vercel netlify firebase wrangler gcloud aws az", prog) {
		return in("deploy install publish release", name) || prog == "ansible-playbook"
	}
	if slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "--dry-run") }) {
		return false
	}
	at := slices.IndexFunc(plain, func(w string) bool { return in(verbs, w) })
	shows := slices.IndexFunc(plain, func(w string) bool { return in("get list ls logs describe status plan diff show test help", w) })
	switch {
	case at < 0 || at > 3 || in("run exec", plain[0]) && !in("npm pnpm yarn bun", prog): // the words of another program
		return false
	case plain[at] == "get":
		return prog == "go" && at == 0 // go get; every other get shows
	}
	return shows < 0 || at < shows
}
