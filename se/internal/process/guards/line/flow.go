package line

import (
	"slices"
	"strings"

	"se/internal/process/guards/shell"
)

// PersonActs are the acts on a card that only the person does. The one source is the manifest in the flow tool, which says
// who runs each command: TestThePersonActsAreThoseOfTheFlow holds this list, and the deny list of the project, to it.
func PersonActs() []string { return []string{"bless", "send-back", "park", "urgent"} }

// PersonAct gives the act of the person that the simple command does with a flow tool, "" for none: the tool's file run by a
// program for scripts, from any folder and under any name, the package of the tool, and a tool of an MCP server with the name
// of the act. The project that the act is for, such as --repo, does not matter.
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
	if !oneOf("node nodejs bun deno npx bunx npm pnpm yarn tsx", shell.Program(words[0])) && !flowFile(words[0]) {
		return ""
	}
	from := slices.IndexFunc(words, func(w string) bool { return flowFile(w) || w == "-" }) // "-": the file comes on standard input
	if from < 0 {
		return ""
	}
	i := slices.IndexFunc(words[from+1:], func(w string) bool { return slices.Contains(PersonActs(), strings.ToLower(w)) })
	if i < 0 {
		return ""
	}
	return strings.ToLower(words[from+1+i])
}

// flowFile says whether the word can be the flow tool: a tool in one HTML file, also under another name, or its package.
func flowFile(w string) bool {
	w = strings.ToLower(w)
	return strings.HasSuffix(w, ".html") || strings.Contains(w, "se-flow")
}
