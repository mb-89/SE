package vc

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
)

// A question to the person is an issue like every other work: SE writes its text, an agent hands it in with the flow tool, and
// the merge of its branch records the bless of the person (Marks). A gate is one, and so is a release and a benchmark run.

// Ask is the text of such an issue, in the form "step" of the flow tool.
type Ask struct {
	ID, Step, Name string
	Outcome        string      // what is true after the bless
	Event          string      // what this version of the text rests on
	Result, Check  string      // what came out, and which checks it passed
	Lines          []string    // the report, one line each; none: no chapter for it
	Choices        [][3]string // what was chosen, instead of what, and why
	Points         [][4]string // what the person answers: the point, its problem, the answers and the proposal
	Bottom         string
}

// Text gives the issue as it is handed in on the day.
func (a Ask) Text(day time.Time) string {
	row := func(cells ...string) string {
		for i, c := range cells {
			cells[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		return "| " + strings.Join(cells, " | ") + " |\n"
	}
	var b strings.Builder
	b.WriteString("---\ntemplate: step\nid: " + yamlText(a.ID) + "\nstep: " + yamlText(a.Step) + "\nestimate_min: 15\n---\n# " + a.ID + " " + a.Name + "\n\n## Versions\n\n")
	b.WriteString("| Version | Date | Event | By | What changed |\n| --- | --- | --- | --- | --- |\n" + row("v1", day.Format("2006-01-02"), "Card", "", a.Event))
	b.WriteString("\n## Result\n\nOutcome: " + a.Outcome + "\n\n| ID | Question | Met | ! | Evidence |\n| --- | --- | --- | --- | --- |\n")
	b.WriteString(row("S1", "What is the result?", "yes", "", a.Result))
	b.WriteString(row("S2", "Does the step pass its checks?", "yes", "", a.Check))
	if len(a.Lines) > 0 {
		b.WriteString("\n### Report\n\n")
		for _, l := range a.Lines {
			b.WriteString("- " + strings.Join(strings.Fields(l), " ") + "\n")
		}
	}
	if len(a.Choices) > 0 {
		b.WriteString("\n### Choices\n\n| ID | Choice | Instead of | Why |\n| --- | --- | --- | --- |\n")
		for i, c := range a.Choices {
			b.WriteString(row("CH"+strconv.Itoa(i+1), c[0], c[1], c[2]))
		}
	}
	if len(a.Points) > 0 {
		b.WriteString("\n### Open points\n\n| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |\n| --- | --- | --- | --- | --- | --- | --- |\n")
		for i, p := range a.Points {
			b.WriteString(row("OP"+strconv.Itoa(i+1), p[0], p[1], "decision", p[2], p[3], ""))
		}
	}
	b.WriteString("\nBottom line: " + a.Bottom + "\n")
	return b.String()
}

// yamlText gives an ID as YAML reads it as a text: 5.1 is a number without the quotes.
func yamlText(id string) string {
	if id != "" && id[0] >= '0' && id[0] <= '9' {
		return strconv.Quote(id)
	}
	return id
}

// AskPath is the file with the text of the issue id. It stays on this machine.
func AskPath(id string) string { return ".se/issues/" + id + ".md" }

// The steps of the questions that no process has: a version stands behind each.
const (
	AskRelease   = "release-"
	AskBenchmark = "benchmark-"
)

var askStep = regexp.MustCompile(`^(?:` + AskRelease + `|` + AskBenchmark + `)\d+\.\d+\.\d+$`)

// IsAsk says whether the step of a trailer is such a question, and so no step of a process.
func IsAsk(step string) bool { return askStep.MatchString(step) }

// Blessed gives the newest bless of the step among the commits, with its evidence in the trailers.
func Blessed(commits []sio.Commit, step string) (sio.Commit, bool) {
	marks := Marks(commits)
	i := slices.IndexFunc(marks, func(c sio.Commit) bool {
		return c.Trailers.Get(TrailerStep) == step && strings.TrimSpace(c.Trailers.Get(TrailerBlessed)) != ""
	})
	if i < 0 {
		return sio.Commit{}, false
	}
	return marks[i], true
}
