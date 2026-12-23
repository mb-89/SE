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

	sio "se/internal/io"
	"se/internal/issues"
	wstate "se/internal/work/state"
)

// The yes of the person at its source. An agent can write each word of a commit, of a file here and of the saved copy of se-flow,
// and it writes on GitHub under the name of the person. So SE takes the issue with its comments from GitHub at the moment that it
// needs the yes, through se-flow, and reads there who wrote the answer and through which app.

// commentsCommand is the command of se-flow that gives an issue with all its comments, open or closed, as GitHub answers now:
// {"repo", "number", "body", "comments": [each as GitHub gives it]}. It takes nothing from its saved copy.
const commentsCommand = "comments"

// Answered is such an issue.
type Answered struct {
	Repo     string
	Number   int
	Body     string
	Comments []comment
}

// GivesComments says whether the se-flow of the project has the command. Without it no issue can give a yes.
func GivesComments(x sio.IO) bool {
	if !wstate.HasFlow(x.Files) {
		return false
	}
	var m struct{ Commands []struct{ Name string } }
	return flow(x, &m, "manifest") == nil && slices.ContainsFunc(m.Commands, func(c struct{ Name string }) bool { return c.Name == commentsCommand })
}

// AskIssue gives the issue that ref names ("owner/name#n") as GitHub has it now. It takes an issue of this project alone: in
// another repository anybody is the owner.
func AskIssue(x sio.IO, ref string) (Answered, error) {
	repo, number, _ := strings.Cut(ref, "#")
	n, err := strconv.Atoi(number)
	if err != nil || n <= 0 {
		return Answered{}, fmt.Errorf("%q names no issue", ref)
	}
	own, err := issues.Origin(x.VCS)
	switch {
	case err != nil:
		return Answered{}, err
	case own == "" || !strings.EqualFold(own, repo):
		return Answered{}, fmt.Errorf("%s is no issue of this project", ref)
	}
	var a Answered
	if err := flow(x, &a, commentsCommand, strconv.Itoa(n)); err != nil {
		return Answered{}, err
	}
	if a.Number != n || !strings.EqualFold(a.Repo, own) {
		return Answered{}, fmt.Errorf("se-flow answered with %s#%d, and not with %s", a.Repo, a.Number, ref)
	}
	return a, nil
}

// flow runs a command of se-flow and reads its JSON into out.
func flow(x sio.IO, out any, args ...string) error {
	if x.Programs == nil {
		return errors.New("no program runs here")
	}
	r, err := x.Programs.Run("node", append(append([]string{wstate.FlowTool}, args...), "--json"), "")
	if err != nil {
		return err
	}
	if r.Exit != 0 {
		said := strings.Split(strings.TrimSpace(r.Stdout+"\n"+r.Stderr), "\n")
		return fmt.Errorf("se-flow ended with exit %d: %s", r.Exit, strings.TrimSpace(said[len(said)-1]))
	}
	if err := json.Unmarshal([]byte(r.Stdout), out); err != nil {
		return fmt.Errorf("the answer of se-flow cannot be read: %w", err)
	}
	return nil
}

// answerRecord is the mark of an answer to an issue, as the page of se-flow writes it at the start of a comment.
var answerRecord = regexp.MustCompile(`^<!-- se:answer (\{.*?\}) -->`)

// Blessed gives nil where the newest answer to the issue is the yes of the owner to its text as it is now: written by themselves,
// through no app, and never edited. Else it says what is wrong.
func (a Answered) Blessed() error {
	var last *comment
	for i, c := range a.Comments {
		known := c.User.Type == "Bot" || slices.Contains([]string{"OWNER", "MEMBER", "COLLABORATOR"}, c.Role) // a stranger answers nothing
		if known && strings.HasPrefix(c.Body, "<!-- se:answer") && (last == nil || !c.At.Before(last.At)) {
			last = &a.Comments[i]
		}
	}
	at := fmt.Sprintf("issue #%d", a.Number)
	if last == nil {
		return fmt.Errorf("%s has no answer yet", at)
	}
	var said struct {
		Tab, Act string
		Sum      string `json:"body_sha256"`
	}
	m := answerRecord.FindStringSubmatch(last.Body)
	if m == nil || json.Unmarshal([]byte(m[1]), &said) != nil {
		return fmt.Errorf("the newest answer to %s cannot be read", at)
	}
	sum := sha256.Sum256([]byte(a.Body))
	switch {
	case said.Tab != "output" || said.Act != "bless":
		return fmt.Errorf("the newest answer to %s is no plain bless of its output, but %s of the %s", at, said.Act, said.Tab)
	case last.Role != "OWNER" || !last.ofPerson():
		return fmt.Errorf("the bless of %s was not written by the owner themselves: an app, a tool or somebody else wrote it", at)
	case !last.Last.Equal(last.At):
		return fmt.Errorf("the bless of %s was edited after it was written", at)
	case said.Sum != hex.EncodeToString(sum[:]):
		return fmt.Errorf("the text of %s changed after its bless", at)
	}
	return nil
}
