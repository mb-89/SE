package app

import (
	"encoding/json"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/resolve"
)

// The old commands of iteration 1 (RG1.2 L9). The command line comes from the manifests now (internal/cli, Line);
// the old TOML registry is gone. The old commands stay here, hidden, until the packages that rebuild their elements
// remove them: se -h does not list them, and they run only under a name that no manifest declares. se mcp serves
// the agent tools of the manifests, not these (RG1.3). registry/old-tools.yaml says what becomes of each.

// oldTool is one old command: its name, what it is for with its usage, and whether se runs it.
type oldTool struct {
	Name, Help string
	Built      bool
}

// oldHelp gives the help line of each old command, as its TOML manifest had it: what it is for, then its usage.
func oldHelp() map[string]string {
	return map[string]string{
		"bench":       "time SE's overhead per use against its limits",
		"change":      `record a change of the requirements: se change add "<idea>" --enters <step> | suspects <CR> | gates <CR> | drop <CR> --reason "<why>"`,
		"check":       "check files: se check <path> | --changed | --all",
		"config":      "show or set settings: se config show [<key>] | set <key> <value> [--project --reason <why>] | reset <key>",
		"correct":     "keep the person's correction: se correct <words>",
		"explain":     "explain what guidance was loaded and why",
		"findings":    "list the open findings: se findings --open",
		"house-rules": "add SE's line to AGENTS.md",
		"mcp":         "serve the agent tools to the agent over MCP on stdin and stdout",
		"mode":        "say whether this is an SE project",
		"new":         "start an SE project, or write what an SE project lacks in this repository: se new [<name>]",
		"push":        "push the work to the dev branch (se push dev) or to the release branch (se push release)",
		"raid":        "add or close an entry of the RAID register docs/raid.md: se raid add <risk|assumption|issue|dependency> <entry> [--p 1-5 --i 1-5] [--tripwire <sign>] | close <id> --reason <why>",
		"retro":       "run a retro over the chats since the last retro",
		"showcase":    "show SE at work: a scratch project in the temp folder, and your agent with the SE agent on a small goal",
		"state":       "show the steps done, open and next: se state [--json]",
		"step":        "mark a step done without its tool: se step done <id> --reason <why>",
		"test":        "run the tests: se test (what the change touches) | --all | <test, file or folder>... | --update <golden test>... | --mutate [<file, folder or file::Func>...] (which faults no test sees)",
		"release-run": "merge the default branch into the release branch in the background: se release starts it",
		"trace":       "check the trace from requirements to tests: se trace <id>",
		"version":     "show the version of SE and of its installed files",
	}
}

// oldTools gives the old commands, sorted by name.
func oldTools() []oldTool {
	run := commands()
	var out []oldTool
	for name, help := range oldHelp() {
		out = append(out, oldTool{Name: name, Help: help, Built: run[name] != nil})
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

// replacedCall is the call E4.replaced: each hand step a registered tool replaces, as its words, with the tool's
// name and how to call it instead (C28 use 6). The guard reads it. The manifests declare the steps (RG1.1).
func replacedCall(sio.IO, json.RawMessage) (any, error) {
	type entry struct {
		Words []string `json:"words"`
		ID    string   `json:"id"`
		Tool  string   `json:"tool"`
	}
	reg, err := resolve.Default()
	if err != nil {
		return nil, err
	}
	out := []entry{}
	for _, r := range reg.Replaced() {
		t, _ := reg.Get(r.Tool)
		use := "se " + t.Name
		switch {
		case t.In(resolve.PlaceShell):
		case t.In(resolve.PlaceTool):
			use = "the tool " + t.AgentName()
		default:
			use = "/se:" + t.Name
		}
		out = append(out, entry{r.Words, t.Name, use})
	}
	return out, nil
}
