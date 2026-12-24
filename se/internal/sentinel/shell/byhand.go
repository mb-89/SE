package shell

import (
	"regexp"
	"slices"
	"strings"

	"se/internal/private/toolwords"
)

var (
	// answerRecord is the hidden record of an answer of the person: a comment of HTML that the flow tool writes and reads.
	answerRecord = regexp.MustCompile(`(?:<|\\u003[cC])!--\s*se:answer\b`)
	// blessedLabel is a label that only a bless of the person gives a card.
	blessedLabel = regexp.MustCompile(`\bse:(?:input|output)-blessed\b`)
	// labelList is such a label in the labels of a JSON body.
	labelList = regexp.MustCompile(`"labels"\s*:\s*\[[^\]]*"se:(?:input|output)-blessed"`)
	// issueLabels is the API path or the address of the labels of one issue.
	issueLabels = regexp.MustCompile(`(?:^|/)repos/.+/issues/[^/?]+/labels/?$`)
	// toGitHub is the path or the address of the API of GitHub: of a repository, or GraphQL.
	toGitHub = regexp.MustCompile(`(?:^|/)repos/|(?:^|/)graphql$`)
	// reads is a tool of an MCP server that only reads.
	reads = regexp.MustCompile(`^mcp__.+__(?:list|search|get)_|_read$`)
)

// Answers says whether a text for GitHub holds the hidden record of an answer of the person.
func Answers(text string) bool { return answerRecord.MatchString(text) }

// Blessing gives the mark of an answer of the person that the simple command w of the line writes on GitHub by hand, or "":
// the hidden record se:answer, or a label that only a bless gives. The flow tool writes both itself, after the act of the
// person. It judges what it can see, as Closes does: the words, the line, and a body file that it can read.
func (r Rules) Blessing(w []string, line string) string {
	const record = "the record se:answer"
	if len(w) > 0 && strings.HasPrefix(w[0], "mcp__") { // its action holds its texts: "text labels.0=bug"
		if reads.MatchString(w[0]) || strings.HasPrefix(w[0], "mcp__flow__") {
			return ""
		}
		for _, a := range w[1:] {
			name, v, _ := strings.Cut(strings.TrimPrefix(a, toolwords.TextMark), "=")
			if strings.HasPrefix(name, "labels.") && v != "" && blessedLabel.FindString(v) == v {
				return "the label " + v
			}
			if strings.HasSuffix(name, "body") && Answers(v) {
				return record
			}
		}
		return ""
	}
	if len(w) < 3 {
		return ""
	}
	api := false
	switch prog := Program(w[0]); {
	case prog == "gh" && (w[1] == "issue" || w[1] == "pr"):
		if !slices.Contains([]string{"create", "edit", "comment", "review", "close"}, issueCommand(w[2:])) {
			return ""
		}
	case prog == "gh" && w[1] == "api", prog == "curl":
		if api = true; !slices.ContainsFunc(w, toGitHub.MatchString) || asks(w) {
			return ""
		}
	default:
		return ""
	}
	texts := append(r.sent(w, line), line)
	for i, x := range w {
		name, val, eq := strings.Cut(x, "=")
		if !eq && i+1 < len(w) {
			val = w[i+1]
		}
		if l := blessedLabel.FindString(val); !api && l != "" && slices.Contains([]string{"-l", "--label", "--add-label"}, name) {
			return "the label " + l
		}
		if !api && r.Read != nil && (name == "-F" || name == "--body-file") {
			if b, err := r.Read(val); err == nil {
				texts = append(texts, string(b))
			}
		}
	}
	if slices.ContainsFunc(texts, Answers) {
		return record
	}
	if !api {
		return ""
	}
	toLabels := slices.ContainsFunc(w, issueLabels.MatchString)
	for _, t := range texts {
		if l := blessedLabel.FindString(t); l != "" && !toGitHub.MatchString(t) && (toLabels || strings.HasPrefix(t, "labels") || labelList.MatchString(t)) {
			return "the label " + l
		}
	}
	return ""
}

// asks says whether the call of the API only reads, or takes something away: its method is GET or DELETE.
func asks(w []string) bool {
	for i, x := range w {
		m := ""
		switch {
		case x == "-G" || x == "--get":
			return true
		case (x == "-X" || x == "--method" || x == "--request") && i+1 < len(w):
			m = w[i+1]
		default:
			for _, p := range []string{"-X", "--method=", "--request="} {
				if v, ok := strings.CutPrefix(x, p); ok {
					m = v
				}
			}
		}
		if m = strings.ToUpper(m); m == "GET" || m == "DELETE" {
			return true
		}
	}
	return false
}
