package shell

import (
	"regexp"
	"slices"
	"strings"
)

// CardGuard is the sentinel id of the rule card.direct-write (TR1): a card's body goes to GitHub only through
// se-flow (node flow.html new or push), which runs the page's checks first. The registered name is card.direct-write.
const CardGuard = "card.direct-write"

// cardMark is the front matter line of a work item, in a body as text or inside a JSON string (`\n` escaped).
var cardMark = regexp.MustCompile(`(?m)(?:^|\\n)template:[ \t]*work-item[ \t]*(?:$|\\r|\\n)`)

// issuePath is the API path of an issue or of the issue list, where a POST or PATCH writes a body.
var issuePath = regexp.MustCompile(`^/?repos/[^/]+/[^/]+/issues(?:/\d+)?/?$`)

// apiValue says whether an option of gh api takes a value in the next word.
func apiValue(name string) bool {
	return slices.Contains(strings.Fields("-X --method -H --header -f --raw-field -F --field --input -q --jq -t "+
		"--template --hostname -p --preview --cache"), name)
}

// body is one body a gh write sends: its text, or the file it comes from ("-" for standard input).
type body struct{ text, file string }

// cardWrite gives the cause against a gh write of an issue body that holds a work item, outside se-flow's write path (TR1), "" for
// none. It judges what it can see: an inline body, a body file it can read, and standard input fed by the line itself (a
// here-document). A body it cannot read is not judged: the gate on GitHub is the backstop.
func (r Rules) cardWrite(w []string, line string) string {
	if len(w) < 3 || Program(w[0]) != "gh" {
		return ""
	}
	for _, b := range bodies(w) {
		if b.file == "-" {
			b.text = line
		} else if b.file != "" && r.Read != nil {
			data, _ := r.Read(b.file)
			b.text = string(data)
		}
		if cardMark.MatchString(b.text) {
			return "gh writes the body of a card (template: work-item) around its checks"
		}
	}
	return ""
}

// bodies gives the bodies a gh command writes to an issue: gh issue create or edit with --body or --body-file,
// and gh api on an issue path with a body field or --input.
func bodies(w []string) (out []body) {
	api, path := w[1] == "api", ""
	if !api && (w[1] != "issue" || w[2] != "create" && w[2] != "edit") {
		return nil
	}
	for i := 2; i < len(w); i++ {
		name, val, eq := strings.Cut(w[i], "=")
		if path == "" && !strings.HasPrefix(name, "-") {
			path = w[i]
		}
		if !eq && i+1 < len(w) {
			if val = w[i+1]; api && apiValue(name) {
				i++ // the value names no option
			}
		}
		text, field := strings.CutPrefix(val, "body=")
		file, isFile := strings.CutPrefix(text, "@")
		switch {
		case !api && (name == "--body" || name == "-b"):
			out = append(out, body{text: val})
		case !api && (name == "--body-file" || name == "-F"), api && name == "--input":
			out = append(out, body{file: val})
		case api && field && isFile && (name == "-F" || name == "--field"):
			out = append(out, body{file: file})
		case api && field && (name == "-f" || name == "--raw-field" || name == "-F" || name == "--field"):
			out = append(out, body{text: text})
		}
	}
	if api && !issuePath.MatchString(path) {
		return nil
	}
	return out
}
