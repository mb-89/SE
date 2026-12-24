package shell

import (
	"regexp"
	"slices"
	"strings"

	"se/internal/api/phrase"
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

// body is one body a gh write sends: its text, or the file it comes from ("-" for standard input).
type body struct {
	text string
	file string
}

// cardWrite refuses a gh write of an issue body that holds a work item, outside se-flow's write path (TR1). It
// judges what it can see: an inline body, a body file it can read, and standard input fed by the line itself (a
// here-document). A body it cannot read is not judged: the gate on GitHub is the backstop.
func (r Rules) cardWrite(c command, line string) *msg.Verdict {
	if len(c) < 3 || Program(c[0].text) != "gh" {
		return nil
	}
	for _, b := range bodies(c) {
		text := b.text
		switch {
		case b.file == "-":
			text = line
		case b.file != "" && r.Read != nil:
			data, err := r.Read(b.file)
			if err != nil {
				continue
			}
			text = string(data)
		case b.file != "":
			continue
		}
		if cardMark.MatchString(text) {
			expectation, remedy, reason := cardTexts()
			return &msg.Verdict{Allow: false, Cause: "gh writes the body of a card (template: work-item) around its checks",
				Expectation: expectation, Remedy: remedy, Reason: reason, Rule: CardGuard}
		}
	}
	return nil
}

// cardTexts are the expectation, remedy and reason of card.direct-write; module.yaml registers the same texts.
func cardTexts() (expectation, remedy, reason string) {
	return "a card's body goes to GitHub only through se-flow (node flow.html new or push), which writes nothing " +
			"while a check fails (TR1)",
		"write the card to a file and run node flow.html push CARD FILE (a new card: node flow.html new KIND FILE); " +
			"get flow.html from " + phrase.Cockpit,
		"a card that fails a check must not leave the box"
}

// bodies gives the bodies a gh command writes to an issue: gh issue create or edit with --body or --body-file,
// and gh api on an issue path with a body field or --input.
func bodies(c command) []body {
	w := make([]string, len(c))
	for i, x := range c {
		w[i] = x.text
	}
	var out []body
	switch {
	case w[1] == "issue" && (w[2] == "create" || w[2] == "edit"):
		for i := 3; i < len(w); i++ {
			name, val, eq := strings.Cut(w[i], "=")
			if !eq && i+1 < len(w) {
				val = w[i+1]
			}
			switch name {
			case "--body", "-b":
				out = append(out, body{text: val})
			case "--body-file", "-F":
				out = append(out, body{file: val})
			}
		}
	case w[1] == "api":
		path := ""
		var found []body
		for i := 2; i < len(w); i++ {
			name, val, eq := strings.Cut(w[i], "=")
			if !strings.HasPrefix(w[i], "-") {
				if path == "" {
					path = w[i]
				}
				continue
			}
			if !eq && apiValue(name) && i+1 < len(w) {
				i++
				val = w[i]
			}
			switch name {
			case "-f", "--raw-field":
				if t, ok := strings.CutPrefix(val, "body="); ok {
					found = append(found, body{text: t})
				}
			case "-F", "--field":
				if t, ok := strings.CutPrefix(val, "body="); ok {
					if f, isFile := strings.CutPrefix(t, "@"); isFile {
						found = append(found, body{file: f})
					} else {
						found = append(found, body{text: t})
					}
				}
			case "--input":
				found = append(found, body{file: val})
			}
		}
		if issuePath.MatchString(path) {
			out = found
		}
	}
	return out
}
