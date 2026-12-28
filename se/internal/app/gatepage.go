package app

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/msg"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file writes what the person decides on at a gate (F61.d). They read it on a phone. So the chat and a terminal get the short text
// alone: what it is, what changes for them, what they decide and what stays open, in plain words, and where the rest is. An issue opens with
// the same words, and has the report in short lines, each point with its place, and one question on the backlog (F53.d).

// page is that text. It is clean of private data (F54.d), for an issue and a chat leave the machine.
type page struct {
	is      string      // what it is
	changes []string    // what changes for the person
	decide  string      // what they decide
	open    string      // what stays open, in one sentence
	behind  []string    // what the short text only counts, for the agent: the person may ask
	outcome string      // what is true after the yes
	result  string      // what came out, with the place of the report
	report  []string    // the report, one line each
	where   string      // the place of the whole report
	choices [][3]string // what was chosen, instead of what, and why
	asks    [][4]string // what the person answers: the question, what it means, the answers and the proposal
	bottom  string
	points  []msg.OpenPoint
	needs   []string // what the person has to have read before a yes in the chat counts
}

// The length of a report in the text: so many lines, each of so many signs. The rest stands in its file.
const (
	reportMost = 39
	lineMost   = 300
	namedMost  = 120 // the signs of a point in the opening
	saysMost   = 280 // the signs of what the chapter says, in the opening: whole sentences
)

// chapterName names what the gate closes, for the person.
func chapterName(s state.Step) string {
	if c := chapterOf(s); c != "" {
		return "chapter " + c
	}
	return s.Label()
}

// called is what a person calls the step: its chapter for a gate, else its name.
func called(s state.Step) string {
	if c := chapterOf(s); c == "" {
		return cmp.Or(s.Name, "step "+s.ID)
	}
	return chapterName(s)
}

// pageOf gives the text of the gate s.
func pageOf(x sio.IO, s state.Step) (page, error) {
	report, err := outputOf(x, s)
	if err != nil {
		return page{}, err
	}
	if report, err = learn.Scrubbed(x, report); err != nil { // before a line is cut: no list knows half a token
		return page{}, err
	}
	said := wstate.SaidIn(report)
	items, err := backlogged(x, s)
	if err != nil {
		return page{}, err
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return page{}, err
	}
	more, err := state.NotInFixes(x, model, s)
	if err != nil {
		return page{}, err
	}
	points, _ := wstate.Points(report)
	points = byWeight(points)
	failed := said.Word == wstate.Failed // the person wants to see it as it is: with their yes nothing is lost
	for i := range points {
		if failed && !points[i].Settled() {
			points[i].Disposition = "backlog"
		}
	}
	seen := func(it parked) bool { return it.Proof != "" } // SE sees in Git that it is done: nothing is asked
	left := slices.DeleteFunc(slices.Clone(items), func(it parked) bool { return !seen(it) })
	items = slices.DeleteFunc(items, seen)

	asked, err := passItems(x, s, report)
	if err != nil {
		return page{}, err
	}
	nothing := 0 // the items of the list that the review does not answer
	for _, a := range asked {
		if a.verdict == "" {
			nothing++
		}
	}

	name := chapterName(s)
	p := page{points: points, outcome: name + " is passed.", report: reportLines(said, asked, report, state.Places(s)), where: state.Places(s),
		is:     "The end of " + name + ".",
		result: "the reviewer says " + said.Words() + "; the report is in " + state.Places(s),
		decide: "Is this right? Your yes passes " + name + ".", bottom: "the reviewer says " + said.Word + ". " + smallFix}
	if said.Short != "" {
		p.is += " " + upper(cut(wholeOf(forPerson(said.Short), saysMost), saysMost))
	}
	switch said.Word {
	case wstate.Passed:
		p.changes = append(p.changes, "A second agent read it and found nothing that has to change first.")
	case wstate.WithFixes:
		p.changes = append(p.changes, fixesSay(said))
	case wstate.Failed:
		p.is = "The review failed: " + failure(points, report) + " This is the end of " + name + " as it is."
		p.changes = append(p.changes, "An agent hands this in although the review failed. SE does not know whether you asked for it.")
	}
	p.open = openSay(points)
	if n := len(more); n > 0 {
		p.changes = append(p.changes, count(n, "text")+" changed after the review, and no fix names "+itOr(n)+".")
		p.behind = append(p.behind, "changed after the review, and named by no fix: "+strings.Join(more, ", "))
	}
	if older, err := state.ReadOlder(x, s, report); err != nil {
		return page{}, err
	} else if older {
		p.changes = append([]string{"The chapter changed after the second agent read it. Nobody reviewed that."}, p.changes...)
	}
	if nothing > 0 {
		p.changes = append(p.changes, "The review leaves out "+strconv.Itoa(nothing)+" of the "+count(len(asked), "thing")+" that the chapter has to show.")
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return page{}, err
	}
	unseen, open, choices := stepsFor(x, st, s)
	p.report = append(p.report, choices...)
	p.needs = []string{p.is, p.decide}
	if len(open) > 0 {
		var names []string
		for _, c := range open {
			short, err := shortOf(x, c)
			if err != nil {
				return page{}, err
			}
			names = append(names, called(c))
			p.choices = append(p.choices, [3]string{c.Label() + ": " + cut(strings.Join(short, " "), lineMost), "another one: say which", "an agent chose it, and you did not say yes to it yet"})
			p.behind = append(p.behind, "the open choice "+c.Label()+": "+cut(strings.Join(short, " "), lineMost))
		}
		p.decide += " It also takes what an agent chose for you: " + strings.Join(names, ", ") + "."
		p.needs = append(p.needs, names...)
	}
	if len(unseen) > 0 {
		p.needs = append(p.needs, "You have not seen ")
		p.decide += " You have not seen " + count(len(unseen), "step") + " of it yet: " + firstOf(unseen) + "."
		p.behind = append(p.behind, "not seen yet: "+strings.Join(unseen, ", "))
	}
	if n := len(items); n > 0 {
		p.decide += " " + upper(count(n, "thing")) + " of the backlog " + staysOut(n)
	}

	for _, q := range points {
		p.choices = append(p.choices, [3]string{q.Criticality + ", " + q.ID + ": " + cut(q.Point, lineMost) + " To " + placeName(q), "settle it before this gate", cmp.Or(q.Problem, q.Proposal)})
	}
	for _, id := range more {
		p.choices = append(p.choices, [3]string{textName(id) + " changed after the review, and no fix names it", "send back: it stays as it was", "nobody reviewed it"})
	}
	if len(more) > 0 {
		p.report = append(p.report, "Changed after the review, and named by no fix: "+strings.Join(more, ", "))
	}
	again, err := changedAgain(x)
	if err != nil {
		return page{}, err
	}
	p.report, p.behind = append(p.report, again...), append(p.behind, again...)
	for _, it := range left {
		p.choices = append(p.choices, [3]string{it.says() + " is out of the backlog", "it stays there", it.Became + " with " + it.Proof})
	}
	if len(items) > 0 {
		var in []string
		for _, it := range items {
			in = append(in, it.says()+" ("+it.stands()+")")
		}
		p.asks = append(p.asks, [4]string{backlogAsk + strconv.Itoa(len(items)) + ": " + strings.Join(in, "; "),
			"What stays there is out of the work. To bring one back, name it", "`it stays` or `into the work`", "it stays"})
		p.behind = append(p.behind, "in the backlog: "+strings.Join(in, "; "))
	}
	return p.scrubbed(x)
}

// scrubbed gives the page with each text that the report does not hold clean too: the backlog has texts of the project.
func (p page) scrubbed(x sio.IO) (page, error) {
	var err error
	clean := func(s *string) {
		if err == nil {
			*s, err = learn.Scrubbed(x, *s)
		}
	}
	for i := range p.choices {
		for n := range p.choices[i] {
			clean(&p.choices[i][n])
		}
	}
	for i := range p.asks {
		for n := range p.asks[i] {
			clean(&p.asks[i][n])
		}
	}
	for i := range p.behind {
		clean(&p.behind[i])
	}
	return p, err
}

// fixesSay says what became of the fixes that the reviewer asked for, and names the first that nobody made.
func fixesSay(said wstate.Said) string {
	not := said.Refused()
	out := "A second agent read it and asked for " + count(len(said.Fixes), "fix") + ". "
	switch n := len(said.Fixes); {
	case len(not) == 0 && n == 1:
		return out + "It is done, says the author."
	case len(not) == 0:
		return out + "All are done, says the author."
	case n == 1:
		return out + "It is not done: " + cut(forPerson(not[0]), namedMost)
	case len(not) == 1:
		return out + "One of them is not done: " + cut(forPerson(not[0]), namedMost)
	default:
		return out + strconv.Itoa(len(not)) + " of them are not done, such as: " + cut(forPerson(not[0]), namedMost)
	}
}

// openSay says what stays open: how much, and the point that matters most with its place. points are in the order of their weight.
func openSay(points []msg.OpenPoint) string {
	if len(points) == 0 {
		return "Nothing."
	}
	first := cut(forPerson(points[0].Point), namedMost) + " It goes to " + placeName(points[0]) + "."
	if n := len(points); n > 1 {
		return count(n, "point") + ". The most important: " + first
	}
	return first
}

func staysOut(n int) string {
	if n == 1 {
		return "stays out; name it to bring it back."
	}
	return "stay out; name one to bring it back."
}

func itOr(n int) string {
	if n == 1 {
		return "it"
	}
	return "them"
}

var (
	linkForm = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	codeForm = regexp.MustCompile(`^(?:[A-Z][A-Za-z]{0,3}[0-9]+(?:\.[a-z0-9]+)*|\S*[\w-]/\S*|\S+\.[a-z]{1,4}(?::[0-9]+)?)$`)
	itemName = regexp.MustCompile(`^\(?[A-Z]{1,4}[0-9]+(?:\.[a-z0-9]+)?\)?[:.,]\s+`) // the ID at the head of an item
	oldName  = regexp.MustCompile(`^(?:gate-[0-9]+ OP[0-9]+|n-[0-9]+)\b[\s:,.-]*`)   // the name of a point or a note of before, at the head of a point
	inBraces = regexp.MustCompile(`\s*\(([^()]*)\)`)
	aPath    = regexp.MustCompile(`^["'(]*((?:[\w.-]+/)*([\w-]+)(?:/|/[\w-]*\.[a-z]{1,4}(?::[0-9]+)?))[)"',.;:?!]*$`)
)

// forPerson gives a sentence of an agent as the person can read it: a bracket that holds only IDs and paths is out, and a path is the name of its
// page. An ID that is a part of the sentence stays, for without it the sentence breaks.
func forPerson(text string) string {
	text = linkForm.ReplaceAllString(strings.ReplaceAll(text, "`", ""), "$1")
	text = inBraces.ReplaceAllStringFunc(text, func(b string) string {
		for _, w := range strings.FieldsFunc(strings.Trim(b, " ()"), func(r rune) bool { return strings.ContainsRune(" ,;", r) }) {
			if w != "and" && w != "see" && !codeForm.MatchString(w) {
				return b
			}
		}
		return ""
	})
	words := strings.Fields(oldName.ReplaceAllString(strings.TrimSpace(text), ""))
	for i, w := range words {
		if m := aPath.FindStringSubmatch(w); m != nil {
			name, _, _ := strings.Cut(path.Base(m[1]), ".")
			words[i] = strings.Replace(w, m[1], cmp.Or(name, m[2]), 1)
		}
	}
	return strings.Join(words, " ")
}

// failure gives what blocks a gate whose review failed, in one sentence: the point that matters most, else the first finding.
func failure(points []msg.OpenPoint, report string) string {
	if len(points) > 0 {
		return cut(forPerson(points[0].Point), namedMost)
	}
	if fs := wstate.RatedFindings(report); len(fs) > 0 {
		return cut(forPerson(fs[0]), namedMost)
	}
	return "the report says why."
}

// firstOf names the first three and counts the others.
func firstOf(names []string) string {
	if len(names) > 3 {
		return strings.Join(names[:3], ", ") + " and " + strconv.Itoa(len(names)-3) + " more"
	}
	return strings.Join(names, ", ")
}

// textName names a text that changed, for the person: an item by its ID, and a file by its name with no path.
func textName(id string) string {
	if !strings.Contains(id, "/") {
		return id
	}
	return "the page " + strings.TrimSuffix(path.Base(id), path.Ext(id))
}

// placeName names where a point goes, for the person.
func placeName(p msg.OpenPoint) string {
	switch p.Disposition {
	case "backlog":
		return "the backlog"
	case "", "person", "now":
		return "no place yet"
	}
	return p.Disposition
}

// wholeOf gives the first sentences of a text that fit into n signs; the text itself when not even one fits.
func wholeOf(text string, n int) string {
	r := []rune(text)
	if len(r) <= n {
		return text
	}
	if i := strings.LastIndex(string(r[:n]), ". "); i > 0 {
		return string(r[:n])[:i+1]
	}
	return text
}

// cut gives a text as a sentence on one line, of at most n signs.
func cut(text string, n int) string {
	r := []rune(strings.Join(strings.Fields(text), " "))
	if len(r) > n {
		return strings.TrimSpace(string(r[:n])) + "…"
	}
	if len(r) > 0 && strings.ContainsRune(".?!…", r[len(r)-1]) {
		return string(r)
	}
	return string(r) + "."
}

// reportLines gives the report in the folder at: the verdict, then one line for each fix, each thing that the
// chapter has to show and each finding. A long one is cut, and says where the whole is. The open points stand below, as choices.
func reportLines(said wstate.Said, asked []passItem, report, at string) []string {
	out := []string{"Verdict: " + said.Word + ", by " + said.By}
	for _, f := range said.Fixes {
		out = append(out, "Fix: "+f)
	}
	for _, a := range asked {
		out = append(out, a.says())
	}
	out = append(out, wstate.RatedFindings(report)...)
	if left := len(out) - reportMost; left > 0 {
		out = append(out[:reportMost], strconv.Itoa(left)+" more lines: the whole report is in "+at)
	}
	for i, l := range out {
		if r := []rune(l); len(r) > lineMost {
			l = string(r[:lineMost]) + "…"
		}
		out[i] = strings.ReplaceAll(l, "<", "&lt;") // a tag would fold or hide what comes after it
	}
	return out
}

// smallFix tells the person that a bless with changes is a bless, and a fix that the flow tool brings to another issue. It
// stands in the bottom line, which the page shows at the top; a chapter is folded there.
const smallFix = `A small fix can wait: bless with the line "forward to #12: the fix", and it becomes an open point of issue 12.`

// backlogAsk begins the one question on the backlog. After it comes how much it holds.
const backlogAsk = "Is the backlog as you want it? It holds "

// opening gives the short text, which the person reads first, and in a chat alone.
func (p page) opening() string {
	return "**What it is.** " + p.is + "\n\n**What changes for you.**\n\n- " + strings.Join(p.changes, "\n- ") + "\n\n**What you decide.** " + p.decide +
		"\n\n**What stays open.** " + p.open
}

// issue gives the page as the issue id of the step, in the form "step" of the flow tool.
func (p page) issue(id, step, name string, day time.Time) string {
	row := func(cells ...string) string {
		for i, c := range cells {
			cells[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		return "| " + strings.Join(cells, " | ") + " |\n"
	}
	var b strings.Builder
	b.WriteString("---\ntemplate: step\nid: " + id + "\nstep: " + step + "\nestimate_min: 15\n---\n# " + id + " " + name + "\n\n## Versions\n\n")
	b.WriteString("| Version | Date | Event | By | What changed |\n| --- | --- | --- | --- | --- |\n" + row("v1", day.Format("2006-01-02"), "Card", "", "the report of the reviewer"))
	b.WriteString("\n## Result\n\n" + p.opening() + "\n\nOutcome: " + p.outcome + "\n\n| ID | Question | Met | ! | Evidence |\n| --- | --- | --- | --- | --- |\n")
	b.WriteString(row("S1", "What is the result?", "yes", "", p.result))
	b.WriteString(row("S2", "Does the step pass its checks?", "yes", "", "`se "+step+"` ended the gate: the preparation is done, and each open point has its place"))
	b.WriteString("\n### Report\n\n- " + strings.Join(p.report, "\n- ") + "\n")
	if len(p.choices) > 0 {
		b.WriteString("\n### Choices\n\n| ID | Choice | Instead of | Why |\n| --- | --- | --- | --- |\n")
		for i, c := range p.choices {
			b.WriteString(row("CH"+strconv.Itoa(i+1), c[0], c[1], c[2]))
		}
	}
	if len(p.asks) > 0 {
		b.WriteString("\n### Open points\n\n| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |\n| --- | --- | --- | --- | --- | --- | --- |\n")
		for i, a := range p.asks {
			b.WriteString(row("OP"+strconv.Itoa(i+1), a[0], a[1], "decision", a[2], a[3], ""))
		}
	}
	b.WriteString("\nBottom line: " + p.bottom + "\n")
	return b.String()
}

// text gives the page for a chat or a terminal: the short text alone.
func (p page) text() string { return p.opening() }

// forAgent gives what the short text only counts, on lines for the agent; "" for nothing.
func (p page) forAgent() string {
	if len(p.behind) == 0 {
		return ""
	}
	return "Do not send this; it is for when they ask: " + strings.Join(p.behind, "; ") + "\n"
}
