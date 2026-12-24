package shell

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"se/internal/msg"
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

// optionAt gives the name of the option at i of the words w, and its value: what stands after its =, else the next word.
func optionAt(w []string, i int) (name, val string) {
	name, val, eq := strings.Cut(w[i], "=")
	if !eq && i+1 < len(w) {
		val = w[i+1]
	}
	return name, val
}

// cardWrite refuses a gh write of an issue body that holds a work item, outside se-flow's write path (TR1). It
// judges what it can see: an inline body, a body file it can read, and standard input fed by the line itself (a
// here-document). A body it cannot read is not judged: the gate on GitHub is the backstop.
func (r Rules) cardWrite(c command, line string) *msg.Verdict {
	if len(c) < 3 || Program(c[0].text) != "gh" {
		return nil
	}
	texts, files := bodies(wordsOf(c))
	for _, f := range files {
		if f == "-" {
			texts = append(texts, line)
		} else if r.Read != nil {
			b, _ := r.Read(f) // no text where it does not read
			texts = append(texts, string(b))
		}
	}
	if !slices.ContainsFunc(texts, cardMark.MatchString) {
		return nil
	}
	return refuse(CardGuard, "gh writes the body of a card (template: work-item) around its checks")
}

// bodies gives the bodies a gh command writes to an issue, each as a text or as the file that holds it ("-": standard input): gh issue
// create or edit with --body or --body-file, and gh api on an issue path with a body field or --input.
func bodies(w []string) (texts, files []string) {
	issue := w[1] == "issue" && (w[2] == "create" || w[2] == "edit")
	if !issue && w[1] != "api" {
		return nil, nil
	}
	path := ""
	for i := 2; i < len(w); i++ {
		name, val := optionAt(w, i)
		body, isBody := strings.CutPrefix(val, "body=")
		file, isFile := strings.CutPrefix(body, "@")
		switch {
		case issue && (name == "--body" || name == "-b"):
			texts = append(texts, val)
		case issue && (name == "--body-file" || name == "-F"), name == "--input" && !issue:
			files = append(files, val)
		case issue:
		case !strings.HasPrefix(name, "-"):
			path = cmp.Or(path, w[i])
		case isBody && isFile && (name == "-F" || name == "--field"):
			files = append(files, file)
		case isBody && slices.Contains([]string{"-f", "--raw-field", "-F", "--field"}, name):
			texts = append(texts, body)
		}
		if !issue && name == w[i] && apiValue(name) {
			i++ // its value
		}
	}
	if !issue && !issuePath.MatchString(path) {
		return nil, nil
	}
	return texts, files
}
