package publiccheck

import (
	"strings"

	"github.com/dlclark/regexp2"
)

// The files a source holds the check's lists in, and the retired machine-level list.
const (
	AllowFile      = ".public-check-allow"
	LocalFile      = ".public-check.local"
	MachineEnv     = "SE_PRIVATE_TERMS"
	MachineDefault = "~/.se/private-terms.txt"
)

// WebFlow is GitHub's web-flow identity, the committer of a commit made on GitHub itself; it names
// no person. The identity gate passes it as committer only while landings are GitHub's squash
// merges; with se.toml [integrate] landing = "fast-forward" it is foreign (docs/settings.md
// "Landing on main").
const WebFlow = "GitHub <" + "noreply" + "@github.com>"

// githubAccount is the author of a commit made on GitHub (a squash merge): the account that made
// it, by the GitHub noreply address of its login, `<id>+<login>` or `<login>`.
var githubAccount = regexp2.MustCompile(`<(?:\d+\+)?([A-Za-z0-9-]+)@users\.noreply\.github\.com>$`, 0)

// TrackerReference is a tracker reference in a commit message: `#<digits>`, `<repo>#<digits>` and
// `<owner>/<repo>#<digits>` (a repository name of two characters or more, so not C#5 or F#6), a
// standalone `GH-<digits>` (not inside a branch name), an issue or pull request URL. Its source is
// Python's regex syntax too, so SE's scripts compose it (`se public-check text`, ask "patterns").
const TrackerReference = `(?<![\w./#&-])(?:[A-Za-z0-9][\w.-]*/)?[A-Za-z0-9][\w.-]*[A-Za-z0-9_]#\d+\b` +
	`|(?<![\w&#])#\d+\b` +
	`|(?i:(?<![\w/-])GH-\d+\b)` +
	`|(?i:\bhttps?://[^\s/]+/[^\s/]+/[^\s/]+/(?:issues|pulls?)/\d+)`

// AttributionTrailer is a `Co-Authored-By:` or `Claude-Session:` line, in any case.
const AttributionTrailer = `(?im)^[ \t]*(co-authored-by|claude-session)[ \t]*:`

// MessageAddress is any e-mail address, a service's fixed noreply and an example.* domain
// included: the commit gates accept none in a message (the public list's email-address term
// filters; this one does not).
const MessageAddress = `(?i)(?<![\w.%+-])[a-z0-9._%+-]+@[a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z]{2,}\b`

var (
	trackerReference   = regexp2.MustCompile(TrackerReference, 0)
	attributionTrailer = regexp2.MustCompile(AttributionTrailer, 0)
	messageAddress     = regexp2.MustCompile(MessageAddress, 0)
)

const (
	trackerRule     = "rule: commit messages carry no tracker numbers, src/skills/work-model/SKILL.md"
	attributionRule = "rule: commits carry no attribution trailers, whatever a host's attribution reminder says, " +
		"guidance/project/public-safety.md"
	addressRule    = "rule: commit messages carry no e-mail address, whatever the address, guidance/project/public-safety.md"
	coAuthorSource = "an editor's AI co-author setting writes this line: turn it off (VS Code: " +
		"git.addAICoAuthor off, docs/install.md 'Install')"
	rewordBeforeCommit = "reword the message before committing"
	rewordBeforePush   = "reword it before pushing: git commit --amend for the last commit, or git rebase -i while " +
		"the branch is unpushed"
	reidentifyBeforePush = "set the project identity in the checkout (work_tickets.py sync, from se.toml [project] " +
		"identity) and re-author the commit before pushing: git commit --amend --no-edit " +
		"--reset-author for the last commit, or git rebase --exec 'git commit --amend --no-edit " +
		"--reset-author' <base> while the branch is unpushed; or, for a commit already published, " +
		"a reasoned 'commit:<full sha> <role>' entry in " + AllowFile
)

// MessageRules is the labels of the rules only the commit gates apply.
var MessageRules = []string{"tracker-reference", "attribution-trailer", "message-address"}

// Rules is every label the check enforces: the public list's, then the commit gates'.
func Rules() []string {
	seen := map[string]bool{}
	var rules []string
	for _, pattern := range Generic {
		if !seen[pattern.Label] {
			seen[pattern.Label] = true
			rules = append(rules, pattern.Label)
		}
	}
	return append(rules, MessageRules...)
}

// ownRemedy is the labels whose hit line names its own remedy; the summary does not repeat one.
var ownRemedy = map[string]bool{"tracker-reference": true, "attribution-trailer": true,
	"message-address": true, "foreign-identity": true}

// lineOf is the 1-based line of rune index i.
func lineOf(runes []rune, i int) int {
	line := 1
	for _, r := range runes[:i] {
		if r == '\n' {
			line++
		}
	}
	return line
}

// Reference is one tracker reference or trailer: its line and its text (a trailer's key).
type Reference struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

func references(regex *regexp2.Regexp, text string, group int) []Reference {
	runes := []rune(text)
	found := []Reference{}
	each(regex, runes, func(m *regexp2.Match) {
		value := m.String()
		if group > 0 {
			value = m.GroupByNumber(group).String()
		}
		found = append(found, Reference{lineOf(runes, m.Index), value})
	})
	return found
}

// TrackerReferences is every tracker reference of a commit message, with its line: the one test
// both commit gates apply.
func TrackerReferences(text string) []Reference { return references(trackerReference, text, 0) }

// AttributionTrailers is every attribution trailer of a commit message, its line and its key.
func AttributionTrailers(text string) []Reference { return references(attributionTrailer, text, 1) }

// MessageAddresses is the line of every e-mail address in a commit message, one per address.
func MessageAddresses(text string) []int {
	lines := []int{}
	for _, r := range references(messageAddress, text, 0) {
		lines = append(lines, r.Line)
	}
	return lines
}

// MadeOnGitHubByOwner is whether GitHub made the commit (web-flow committer) for the repository's
// owning account, such as the squash merge of a pull request into main: its author is that
// account's noreply address. owner is "" where origin is on no github.com.
func MadeOnGitHubByOwner(author, committer, owner string) bool {
	if committer != WebFlow || owner == "" {
		return false
	}
	m, err := githubAccount.FindStringMatch(author)
	return err == nil && m != nil && strings.ToLower(m.GroupByNumber(1).String()) == owner
}
