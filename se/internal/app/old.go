package app

import (
	"slices"
	"strings"
)

// The old commands of iteration 1 (RG1.2 L9). The command line comes from the manifests now (internal/cli, Line);
// the old TOML registry is gone. The old commands stay here, hidden, until the packages that rebuild their elements
// remove them: se -h does not list them, and they run only under a name that no manifest declares. se mcp serves
// the agent tools of the manifests, not these (RG1.3).

// oldTool is one old command: its name, and what it is for with its usage.
type oldTool struct{ Name, Help string }

// oldHelp gives the help line of each old command, as its TOML manifest had it: what it is for, then its usage.
func oldHelp() map[string]string {
	return map[string]string{
		"bench":       "time SE's overhead per use against its limits: se bench [--agent]",
		"change":      `record a change of the requirements: se change add "<idea>" --enters <step> | suspects <CR> | gates <CR> | drop <CR> --reason "<why>"`,
		"check":       "check files: se check <file or folder> | <rule> [<file or folder>] | --changed | --all | --trace [<requirement>...] (what to look at again, and what each requirement stands at)",
		"config":      "show or set settings: se config show [<key>] | set <key> <value> [--project --reason <why>] | reset <key>",
		"correct":     "keep the person's correction: se correct <words>",
		"explain":     "explain what guidance a step has and why: se explain [<step>], without one the guidance of your chat",
		"findings":    "list the open findings: se findings --open",
		"lsp":         "show SE's findings in an editor, which starts it as a language server (se help lsp): se lsp",
		"mcp":         "serve the agent tools to the agent over MCP on stdin and stdout",
		"mode":        "say whether this is an SE project",
		"raid":        "add, change, accept or close an entry of the RAID register, docs/raid.md or a file for each in raid/: se raid add <risk|assumption|issue|dependency|decision|debt> <entry> [--p 1-5 --i 1-5] [--tripwire <sign>] [--fallback <plan>] [--source <where>] [--check <command>] | change <id> [<entry>] [the same options] | accept <id> --reason <why> | close <id> --reason <why, or: merged into <id>, superseded by <id>>",
		"showcase":    "show SE at work: a scratch project in the temp folder, and your agent with the SE agent on a small goal",
		"state":       "show the steps done, open and next: se state [--json]",
		"step":        "mark a step done without its tool: se step done <id> --reason <why>",
		"test":        "run the tests: se test (what the change touches; --all is the same) | <test or file>... | <folder>... (what the change touches in it) | --update <golden test>... | --mutate [<file, folder or file::Func>...] (which faults no test sees)",
		"release-run": "merge the default branch into the release branch in the background: se release starts it",
		"update":      "take the new version of SE and install it; an open session goes on with it: se update",
		"trace":       "tell what an item, a code file or a test rests on, and what a change of it touches: se trace <id>",
		"fits":        `say that what rests on a changed text still fits it: se fits <id>... --why "<reason>"`,
		"version":     "show the version of SE",
	}
}

// oldTools gives the old commands, sorted by name.
func oldTools() []oldTool {
	var out []oldTool
	for name, help := range oldHelp() {
		out = append(out, oldTool{Name: name, Help: help})
	}
	slices.SortFunc(out, func(a, b oldTool) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// purpose is what the old command is for: its help up to the usage ("check files: se check ..." gives "check
// files").
func (c oldTool) purpose() string {
	p, _, _ := strings.Cut(c.Help, ": se ")
	return p
}
