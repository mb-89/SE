package work

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/io/doorset"
)

// The yes of the person at its source. An agent can write each word of a commit, of a file here and of the saved copy of se-flow,
// and it can change se-flow itself. On GitHub it writes under the name of the person. So SE reads the issue with its comments from
// GitHub at the moment that it needs the yes, over its own door, and sees there who wrote the answer and through which app.

// Answered is an issue with its comments as GitHub has it now.
type Answered struct {
	Number   int
	Body     string
	Comments []comment
}

// CanAsk says whether SE can read the issues of the repository "owner/name" by itself. Else no issue can give a yes: the project
// has no GitHub, GitHub does not answer, or the repository is not public.
func CanAsk(x doorset.IO, repo string) bool {
	return x.Forge != nil && repo != "" && x.Forge.Open(repo) == nil
}

// AskIssue gives the issue that ref names ("owner/name#n") as GitHub has it now. It takes an issue of the repository own alone:
// in another one anybody is the owner.
func AskIssue(x doorset.IO, own, ref string) (Answered, error) {
	repo, number, _ := strings.Cut(ref, "#")
	n, err := strconv.Atoi(number)
	switch {
	case err != nil || n <= 0:
		return Answered{}, fmt.Errorf("%q names no issue", ref)
	case own == "" || !strings.EqualFold(own, repo):
		return Answered{}, fmt.Errorf("%s is no issue of this project", ref)
	case x.Forge == nil:
		return Answered{}, errors.New("nothing here can read it")
	}
	i, err := x.Forge.Issue(own, n)
	if err != nil {
		return Answered{}, err
	}
	a := Answered{Number: n, Body: i.Body}
	for _, raw := range i.Comments {
		var c comment
		if err := json.Unmarshal(raw, &c); err != nil {
			return Answered{}, fmt.Errorf("a comment of issue #%d cannot be read: %w", n, err)
		}
		a.Comments = append(a.Comments, c)
	}
	return a, nil
}

// answerRecord is the mark of an answer to an issue, as the page of se-flow writes it at the start of a comment.
var answerRecord = regexp.MustCompile(`^<!-- se:answer (\{.*?\}) -->`)

// Blessed gives the yes of the owner to the text of the issue as it is now: the newest answer, written by themselves, through no
// app, and never edited, with no word of theirs after it. Else it says what is wrong.
func (a Answered) Blessed() (yes SavedComment, err error) {
	var last *comment
	for i, c := range a.Comments {
		known := c.User.Type == "Bot" || slices.Contains([]string{"OWNER", "MEMBER", "COLLABORATOR"}, c.Role) // a stranger answers nothing
		if known && strings.HasPrefix(c.Body, "<!-- se:answer") && (last == nil || !c.At.Before(last.At)) {
			last = &a.Comments[i]
		}
	}
	at := fmt.Sprintf("issue #%d", a.Number)
	if last == nil {
		return yes, fmt.Errorf("%s has no answer yet", at)
	}
	var said struct {
		Tab, Act string
		Sum      string `json:"body_sha256"`
	}
	m := answerRecord.FindStringSubmatch(last.Body)
	if m == nil || json.Unmarshal([]byte(m[1]), &said) != nil {
		return yes, fmt.Errorf("the newest answer to %s cannot be read", at)
	}
	sum := sha256.Sum256([]byte(a.Body))
	switch {
	case said.Tab != "output" || said.Act != "bless":
		return yes, fmt.Errorf("the newest answer to %s is no plain bless of its output, but %s of the %s", at, said.Act, said.Tab)
	case last.Role != "OWNER" || !last.ofPerson():
		return yes, fmt.Errorf("the bless of %s was not written by the owner themselves: an app, a tool or somebody else wrote it", at)
	case !last.Last.Equal(last.At):
		return yes, fmt.Errorf("the bless of %s was edited after it was written", at)
	case said.Sum != hex.EncodeToString(sum[:]):
		return yes, fmt.Errorf("the text of %s changed after its bless", at)
	}
	for _, c := range a.Comments {
		if c.URL != last.URL && c.ofPerson() && !c.Last.Before(last.At) { // "stop, not yet" has no mark of an answer
			return yes, fmt.Errorf("somebody of the project wrote on %s after its bless: %s", at, c.URL)
		}
	}
	return SavedComment{URL: last.URL, Body: last.Body, At: last.At}, nil
}
