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
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file writes what the person decides on at a gate (F61.d). They read it on a phone. So the chat and a terminal get the short text
// alone: what it is, what changes for them, what they decide and what stays open, in plain words, and where the rest is. An issue opens with
// the same words, and has the report in short lines, each point with its place, and a question on each thing in the backlog (F53.d).

// page is that text. It is clean of private data (F54.d), for an issue and a chat leave the machine.
type page struct {
	is      string      // what it is
	changes []string    // what changes for the person
	unmet   []string    // what the chapter has to show and does not, with the words of the reviewers
	alone   []string    // the parts that somebody with a fresh context had to do and nobody did, with the reason of the agent
	decide  string      // what they decide
	open    string      // what stays open, in one sentence
	outcome string      // what is true after the yes
	result  string      // what came out, with the place of the report
	report  []string    // the report, one line each
	where   string      // the place of the whole report
	choices [][3]string // what was chosen, instead of what, and why
	asks    [][4]string // what the person answers: the question, what it means, the answers and the proposal
	bottom  string
	points  []wstate.Point
	fixes   []string // the listed fixes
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
	points, _ := wstate.Points(report)
	points = byWeight(points)
	asked, err := passItems(x, s, report)
	if err != nil {
		return page{}, err
	}
	name := chapterName(s)
	p := page{points: points, outcome: name + " is " + said.Word() + ".", report: reportLines(said, asked, report, state.Places(s)), where: state.Places(s),
		is:     "The end of " + name + ".",
		result: "the report of the reviewers is in " + state.Places(s) + "; it lists " + none(len(said.Fixes), "fix") + " and leaves " + none(len(points), "point") + " open",
		bottom: "Bless says: " + said.Word() + ". Send back, with your reason: failed, and the issue is worked again. " + smallFix}
	if said.Short != "" {
		p.is += " " + upper(cut(wholeOf(forPerson(said.Short), saysMost), saysMost))
	}
	if n := len(said.Fails); n > 0 {
		l := "The reviewers say that the gate fails: " + cut(forPerson(said.Fails[0]), namedMost)
		if n > 1 {
			l += " The report has " + count(n-1, "more reason") + "."
		}
		p.changes = append(p.changes, l)
	}
	p.changes = append(p.changes, fixesSay(said))
	left, err := leftOf(x, s)
	if err != nil {
		return page{}, err
	}
	p.changes = append(p.changes, left...)
	if left, err = fixesLeft(x, s); err != nil {
		return page{}, err
	}
	p.changes = append(p.changes, left...)
	if p.alone, err = aloneIn(x, s); err != nil {
		return page{}, err
	}
	if l, err := testsLeftOut(x, s); err != nil {
		return page{}, err
	} else if l != "" {
		p.changes = append(p.changes, l)
	}
	p.fixes = said.Fixes
	p.decide = "Is this right? Your yes passes " + name
	if len(said.Fixes) > 0 {
		p.decide += ", once the listed fixes are made, with no second review"
	}
	p.decide += ". It fails when it very likely misses its goals, or is too incomplete to judge: then send it back, and it is done again. Nothing after it starts before it has passed."
	p.open = openSay(points)
	for _, a := range asked {
		if !a.met() {
			p.unmet = append(p.unmet, cut(forPerson(upper(a.item)+": "+cmp.Or(a.verdict, "the reviewers say nothing of it")), lineMost))
		}
	}
	if n := len(p.unmet); n > 0 {
		p.bottom = "Not met: " + strconv.Itoa(n) + " of the " + strconv.Itoa(len(asked)) + " things that " + name + " has to show. " + p.bottom
	}
	if n := len(p.alone); n > 0 {
		p.bottom = "Nobody with a fresh context looked at " + count(n, "part") + " of " + name + ". " + p.bottom
	}
	for _, q := range points {
		p.choices = append(p.choices, [3]string{"impact " + q.Impact + ", difficulty " + q.Difficulty + ", " + q.ID + ": " + cut(q.Point, lineMost) + " To " + placeName(q), "settle it before this gate",
			cmp.Or(q.Fix, "it does not stop the pass")})
	}
	for _, it := range items { // one question for each: keep it backlogged, or work on it
		p.asks = append(p.asks, [4]string{backlogAsk + it.says(), it.stands(), "`keep it backlogged` or `work on it`", "keep it backlogged"})
	}
	return p.scrubbed(x)
}

// leftOf names where the steps of the chapter ended with no question to the person, though they would have decided something in them: a step that
// was left out by its rule, and a line that says none. Whether that is right is for them to see. With the flow tool the issue of the step waited
// for them, so there is nothing to name.
func leftOf(x sio.IO, gate state.Step) (out []string, err error) {
	remotes, err := x.VCS.Remotes()
	if err != nil || wstate.NoIssue(x.Files, remotes) == "" {
		return nil, err
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	for _, s := range state.ChapterSteps(model, gate) {
		left, err := wstate.Unasked(s.Holds, x.Files)
		if err != nil {
			return nil, err
		}
		for _, l := range left {
			asks := strings.TrimSuffix(strings.Join(l.Asks, "; "), "?") + "?"
			if l.Line != "" {
				out = append(out, s.Label()+" says \""+l.Line+": none\", so nobody asks you there. Else you would decide: "+asks)
				continue
			}
			why, err := learn.Scrubbed(x, l.Why)
			if err != nil {
				return nil, err
			}
			out = append(out, s.Label()+" is left out. In it you would decide: "+asks+" The reason of the agent: "+forPerson(why))
		}
	}
	return out, nil
}

// fixesLeft names the listed fixes of the gates before this one that no preparation since says are made. Without the flow no issue holds them and
// nothing waits for them, so this is where the person hears of it. SE takes the word of the preparation; it does not look at the fixes.
func fixesLeft(x sio.IO, gate state.Step) (out []string, err error) {
	remotes, err := x.VCS.Remotes()
	if err != nil || wstate.NoIssue(x.Files, remotes) == "" {
		return nil, err
	}
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	for _, g := range model {
		if !g.Gate || chapterNumber(g) == 0 || chapterNumber(g) >= chapterNumber(gate) {
			continue
		}
		said, err := wstate.SaidOf(g.Holds, x.Files)
		if err != nil {
			return nil, err
		}
		since := "" // what the preparations after that gate say
		for _, s := range model {
			if e, ok := gateOf(model, s); ok && chapterNumber(e) > chapterNumber(g) && chapterNumber(e) <= chapterNumber(gate) {
				text, err := outputOf(x, s)
				if err != nil {
					return nil, err
				}
				since += text + "\n"
			}
		}
		if w, _ := became(since, g.ID+" fixes"); len(said.Fixes) > 0 && w != "done" {
			fixes, err := learn.Scrubbed(x, strings.Join(said.Fixes, "; "))
			if err != nil {
				return nil, err
			}
			out = append(out, "The listed fixes of "+g.ID+", which passed: no preparation says that they are made: "+cut(fixes, lineMost))
		}
	}
	return out, nil
}

// aloneIn names the parts of the chapter that somebody with a fresh context had to do and nobody did, with the reason of the agent. The end of the
// step took that reason, so the person hears it here.
func aloneIn(x sio.IO, gate state.Step) (out []string, err error) {
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	for _, s := range state.ChapterSteps(model, gate) {
		parts, whys, err := wstate.NotFresh(s.Holds, x.Files)
		if err != nil {
			return nil, err
		}
		for i, part := range parts {
			why, err := learn.Scrubbed(x, whys[i])
			if err != nil {
				return nil, err
			}
			out = append(out, s.Label()+", "+strconv.Quote(part)+". The reason of the agent: "+forPerson(why))
		}
	}
	return out, nil
}

// testsLeftOut says which tests of the plan did not run at the end of the chapter, and with which command the others did: SE cannot judge a command,
// so the person sees it. "" where all ran.
func testsLeftOut(x sio.IO, gate state.Step) (string, error) {
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return "", err
	}
	for _, s := range model {
		if !slices.Contains(gate.Inputs, s.ID) { // the preparation runs them
			continue
		}
		command, left, all, err := wstate.LeftOut(s.Holds, x.Files)
		switch {
		case err != nil:
			return "", err
		case all:
			return "No test of the plan ran, for every package is in the backlog.", nil
		case command != "":
			said, err := learn.Scrubbed(x, "Not all tests of the plan ran. The command was `"+command+"`, and it left out: "+strings.TrimRight(left, ". ")+".")
			return said, err
		}
	}
	return "", nil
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
	return p, err
}

// chapterThings counts what the chapter has to show and does not.
func chapterThings(n int) string {
	if n == 1 {
		return "the chapter has to show this"
	}
	return "the chapter has to show these " + strconv.Itoa(n) + " things"
}

// fixesSay says how many fixes the reviewers list, and names the first.
func fixesSay(said wstate.Said) string {
	out := "Fresh reviewers list "
	switch n := len(said.Fixes); n {
	case 0:
		return out + "nothing to repair."
	case 1:
		return out + "one fix: " + cut(forPerson(said.Fixes[0]), namedMost)
	default:
		return out + strconv.Itoa(n) + " fixes, such as: " + cut(forPerson(said.Fixes[0]), namedMost)
	}
}

// none is count, and gives "no fix" for 0.
func none(n int, what string) string {
	if n == 0 {
		return "no " + what
	}
	return count(n, what)
}

// openSay says what stays open: how much, and the point that matters most with its place. points are in the order of their weight.
func openSay(points []wstate.Point) string {
	if len(points) == 0 {
		return "Nothing."
	}
	first := cut(forPerson(points[0].Point), namedMost) + " It goes to " + placeName(points[0]) + "."
	if n := len(points); n > 1 {
		return count(n, "point") + ". The most important: " + first
	}
	return first
}

var (
	linkForm = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	codeForm = regexp.MustCompile(`^(?:[A-Z][A-Za-z]{0,3}[0-9]+(?:\.[a-z0-9]+)*|\S*[\w-]/\S*|\S+\.[a-z]{1,4}(?::[0-9]+)?)$`)
	oldName  = regexp.MustCompile(`^(?:gate-[0-9]+ OP[0-9]+|n-[0-9]+)\b[\s:,.-]*`) // the name of a point or a note of before, at the head of a point
	inBraces = regexp.MustCompile(`\s*\(([^()]*)\)`)
	aPath    = regexp.MustCompile(`^["'(]*((?:[\w.-]+/)*([\w-]+)(?:/|/[\w-]*\.[a-z]{1,4}(?::[0-9]+)?))[)"',.;:?!]*$`)
)

// forPerson gives a sentence of an agent as the person can read it: a bracket that holds only IDs and paths is out, and a path is the name of its
// file and of its folder. An ID that is a part of the sentence stays, for without it the sentence breaks.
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
			name, _, _ := strings.Cut(path.Base(m[1]), ":")
			if folder := path.Base(path.Dir(m[1])); folder != "." && !strings.HasSuffix(m[1], "/") {
				name += " in " + folder
			}
			words[i] = strings.Replace(w, m[1], cmp.Or(name, m[2]), 1)
		}
	}
	return strings.Join(words, " ")
}

// placeName names where a point goes, for the person.
func placeName(p wstate.Point) string {
	if p.Backlogged() {
		return "the backlog"
	}
	return cmp.Or(p.Where, "no place yet")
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

// reportLines gives the report in the folder at: what fails the gate, then one line for each fix, each thing that the
// chapter has to show and each finding. A long one is cut, and says where the whole is. The open points stand below, as choices.
func reportLines(said wstate.Said, asked []passItem, report, at string) []string {
	var out []string
	for _, f := range said.Fails {
		out = append(out, "The gate fails: "+f)
	}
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

// backlogAsk begins the question on each thing in the backlog.
const backlogAsk = "Keep it backlogged, or work on it: "

// opening gives the short text, which the person reads first, and in a chat alone.
func (p page) opening() string {
	out := ""
	if len(p.unmet) > 0 { // before all else: a yes over a thing that they were not told is what the gate is there to stop
		out = "**Not met.** " + upper(chapterThings(len(p.unmet))) + ", and got no clear yes from the reviewers:\n\n- " + strings.Join(p.unmet, "\n- ") + "\n\n"
	}
	if len(p.alone) > 0 {
		out += "**Not met.** The process wants somebody with a fresh context here, and the agent that wrote the chapter did it alone:\n\n- " + strings.Join(p.alone, "\n- ") + "\n\n"
	}
	out += "**What it is.** " + p.is + "\n\n**What changes for you.**\n\n- " + strings.Join(p.changes, "\n- ") + "\n\n**What you decide.** " + p.decide +
		"\n\n**What stays open.** " + p.open
	if len(p.asks) > 0 {
		out += "\n\n**In the backlog.** Keep each backlogged, or work on it?\n"
		for _, a := range p.asks {
			out += "\n- " + strings.TrimPrefix(a[0], backlogAsk) + ": " + cut(a[1], lineMost)
		}
	}
	return out
}

// issue gives the page as the issue id of the step, in the form "step" of the flow tool.
func (p page) issue(id, after, step, name string, day time.Time) string {
	row := func(cells ...string) string {
		for i, c := range cells {
			cells[i] = strings.ReplaceAll(strings.Join(strings.Fields(c), " "), "|", `\|`)
		}
		return "| " + strings.Join(cells, " | ") + " |\n"
	}
	var b strings.Builder
	b.WriteString("---\ntemplate: step\nid: " + id + "\nstep: " + step + "\nafter: " + after + "\nestimate_min: 15\n---\n# " + id + " " + name + "\n\n## Versions\n\n")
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

// text gives the page for a terminal: the short text, and where the rest is.
func (p page) text() string { return p.opening() + "\n\nThe whole report is in " + p.where + "." }
