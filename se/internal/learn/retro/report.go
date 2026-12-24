package retro

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/learn/live"
	"se/internal/learn/principles"
)

// Report is all that one retro read and measured. Vault writes it; nothing in it is a model's judgement.
type Report struct {
	Number int
	Since  time.Time // the last retro; zero: none
	// NoIssues says that the project has no issues that SE knows of: no finding waits for one.
	NoIssues bool
	Chats    []Chat
	Ops      []OpLine
	Steps    []StepMeasure
	Commits  int
	Repo     Repo
	Notes    int     // the open notes; -1: not known
	Noted    []Noted // the open notes that this report takes

	Missing     []Missing
	NotChecked  []Missing
	CameTrue    []string
	MissedTests []string
	SwitchedOff []string
	Corrections []string    // the person's corrections that no check holds
	Redone      []Redone    // what was corrected twice, or changed back and forth
	Leftover    []string    // the branches whose every commit the default branch holds
	Squashed    []string    // the branches whose content it holds without their commits, as after a merge by squash
	Scripts     []Script    // the ad hoc scripts that came since the last retro
	Unused      []Unused    // of an overhaul: the commands that nobody ran for a long time
	Overhaul    *Overhaul   // nil: this retro is no overhaul
	Live        []live.Test // the live tests of an overhaul
}

// Repo is the size of the repository: what Git holds packed (0: not known), the bytes of the files that came since the last
// retro, and the largest of them.
type Repo struct {
	Packed, Grown int64
	Largest       string
	Size          int64 // of Largest
}

// Missing is something the retro could not read or check: what, why, and what makes it work next time.
type Missing struct{ What, Why, Remedy string }

// Miss adds something that the retro could not read.
func (r *Report) Miss(what, why, remedy string) {
	r.Missing = append(r.Missing, Missing{what, why, remedy})
}

// Skip adds something that the retro did not check.
func (r *Report) Skip(what, why, remedy string) {
	r.NotChecked = append(r.NotChecked, Missing{what, why, remedy})
}

// Noted is a note that the retro took: where it came from and its words, without private data. Became is empty until somebody says
// what became of it.
type Noted struct {
	ID      string `yaml:"id"`
	Session string `yaml:"session"`
	Text    string `yaml:"text"`
	Became  string `yaml:"became,omitempty"`
}

// Open says whether nothing says yet what became of the note.
func (n Noted) Open() bool { return n.Became == "" }

// Overhaul is what the overhaul adds.
type Overhaul struct {
	Why        string // why this retro is an overhaul
	Hotspots   []Hotspot
	Principles []principles.Table
	NeverFired []string
	OverBudget []string // the tests that pass over their budget of cost, each with what it counted
	Limits     Limits
	Prose      Prose // the facts that stand in two places
}

// of gives the hotspots of the kind.
func (o Overhaul) of(kind string) []Hotspot {
	return Those(o.Hotspots, func(h Hotspot) bool { return h.Kind == kind })
}

// The most rows of a table on the page. The file of the table holds them all.
const mostRows = 12

// Kind gives the report's kind for its cover.
func (r Report) Kind() string {
	if r.Overhaul != nil {
		return "Overhaul"
	}
	return "Retro"
}

// note is one chapter of the vault.
type note struct {
	slug, title, body string
	under             bool // a part of the chapter before it
}

// line is the line of the chapter in the manifest, and file its text.
func (n note) line() string {
	indent := ""
	if n.under {
		indent = "  "
	}
	return fmt.Sprintf("%s- [[%s|%s]]\n", indent, n.slug, n.title)
}

func (n note) file() string {
	return "---\ntitle: " + n.title + "\n---\n# " + n.title + "\n\n" + strings.TrimSpace(n.body) + "\n"
}

// Vault gives the files of the report as an obs vault, by path: the cover with its two title lines, the chapters
// with the actions first and the record last, and the whole of each cut table as a file in rows/.
func Vault(r Report) map[string]string {
	files := map[string]string{}
	b := &book{files: files, issues: !r.NoIssues}
	notes := []note{b.actions(Facts(r), Classes(r))}
	if r.Overhaul != nil {
		notes = append(notes, b.overhaul(*r.Overhaul)...)
	}
	if len(r.Live) > 0 {
		notes = append(notes, b.live(r.Live))
	}
	if len(r.Noted) > 0 {
		notes = append(notes, b.noted(r.Noted))
	}
	notes = append(notes, b.time(r), b.repeats(r), b.rules(r), b.sessions(r), b.unchecked(r))
	notes = append(notes, decide(r.Number, Decisions(r))...)
	var list strings.Builder
	for _, n := range notes {
		list.WriteString(n.line())
		files[n.slug+".md"] = n.file()
	}
	files["manifest.md"] = fmt.Sprintf("---\ntitle: \"SE: %s #%d\"\ndocument type: %s report\n---\n\n%s", r.Kind(), r.Number, r.Kind(), list.String())
	return files
}

// Settled gives the file of the chapter of the notes, with what became of each.
func Settled(ns []Noted) map[string]string {
	b := &book{files: map[string]string{}}
	n := b.noted(ns)
	b.files[n.slug+".md"] = n.file()
	return b.files
}

// Renewed gives the files of a vault that change with judged findings: the first chapter, the last ones, and the manifest.
func Renewed(manifest, facts string, retro int, cs []Class, ds []Decision, issues bool) map[string]string {
	files := Answered(retro, ds)
	first := (&book{files: files, issues: issues}).actions(facts, cs)
	files[first.slug+".md"] = first.file()
	head, _, _ := strings.Cut(manifest, "- [["+decideSlug+"|")
	for _, n := range decide(retro, ds) {
		head += n.line()
	}
	files["manifest.md"] = head
	return files
}

// book writes the chapters; files takes the whole of each cut table.
type book struct {
	files  map[string]string
	issues bool // the project has issues, so a finding without one says so
}

// bluf is the bottom line of a chapter.
func bluf(says string) string { return "> [!bluf]\n> " + says + "\n\n" }

// BottomLine gives the sentences that open the report: what went badly, and what changes.
func BottomLine(r Report) string { return withCount(Facts(r), Classes(r), !r.NoIssues) }

// withCount gives the facts and how many findings the classes hold.
func withCount(facts string, cs []Class, issues bool) string {
	return strings.TrimSpace(facts + " " + Count(cs, issues))
}

// Count says how many findings the classes hold, and with issues how many of them wait for one; "" for none.
func Count(cs []Class, issues bool) string {
	n, open := 0, 0
	for _, c := range cs {
		n, open = n+len(c.Findings), open+len(Those(c.Findings, Finding.decision))
		if asks(c) {
			open++ // one decision for all of them
		}
	}
	of := count(n, "finding", "findings") + " in " + count(len(cs), "class", "classes")
	switch {
	case n == 0:
		return ""
	case open == 0:
		of += ", each with one action."
	default:
		of += ". " + sentenceStart(count(open, "is a decision", "are decisions")) + " of yours."
	}
	if left := Unfiled(cs); left > 0 && issues {
		of += " " + count(left, "has", "have") + " no issue yet."
	}
	return of
}

// Facts gives the sentences of the bottom line that the findings do not change.
func Facts(r Report) string {
	var out []string
	for _, t := range r.Live {
		if t.Result == live.Fail {
			out = append(out, "The live test "+t.Name+" failed.")
		}
	}
	if o := r.Overhaul; o != nil {
		if central := o.of(Central); len(central) > 0 {
			out = append(out, fmt.Sprintf("A change reaches too far from %s, first of all %s.", count(len(central), "file", "files"), code(central[0].File)))
		}
		n := 0
		for _, t := range o.Principles {
			if !strings.EqualFold(t.Name, "locality") {
				n += t.Open()
			}
		}
		if n > 0 {
			out = append(out, fmt.Sprintf("The code leaves the design principles in %s without a written reason.", count(n, "place", "places")))
		}
	}
	shares, _ := Shares(r.Chats)
	if i := slices.IndexFunc(shares, func(s Share) bool { return s.What != Thinking && s.Part >= CostlyAt }); i >= 0 {
		out = append(out, fmt.Sprintf("The costliest step is %s, with %s of the working time.", code(shares[i].What), percent(shares[i].Part)))
	}
	if refusals, _, _ := Rules(r.Chats, r.Ops); len(refusals) > 0 {
		calls := count(total(refusals), "call", "calls")
		if len(refusals) == 1 {
			out = append(out, fmt.Sprintf("The rule %s refused %s.", code(refusals[0].Name), calls))
		} else {
			out = append(out, fmt.Sprintf("%d rules refused %s, first of all %s.", len(refusals), calls, code(refusals[0].Name)))
		}
	}
	if times, calls := Passed(r.Ops); calls > 0 {
		out = append(out, fmt.Sprintf("%s passed with no check of the sentinel, at %s.", sentenceStart(count(calls, "tool call", "tool calls")), count(len(times), "time", "times")))
	}
	switch {
	case len(r.Chats) == 0:
		where := "on this machine"
		if !r.Since.IsZero() {
			where = "newer than the last retro"
		}
		out = append([]string{"No session log is " + where + ", so no working time is measured."}, out...)
	case len(r.Missing) > 0:
		out = append(out, "Logs are missing: the shares hold only for the sessions listed.")
	}
	if len(out) == 0 {
		out = append(out, "Nothing went badly in what this report read.")
	}
	if len(r.NotChecked) > 0 {
		out = append(out, count(len(r.NotChecked), "part was", "parts were")+" not checked.")
	}
	return strings.Join(out, " ")
}

// live is the chapter of the live tests: each with its result, what it measured and its limit.
func (b *book) live(ts []live.Test) note {
	n := map[string]int{}
	rows := Each(ts, func(t live.Test) []string {
		n[t.Result]++
		record := "-" // a test that did not start has none
		if t.Record != "" {
			record = code(t.Record)
		}
		return []string{t.Name, t.Result, cmp.Or(cell(t.Measured), "-"), t.Limit, cmp.Or(cell(t.Cause), "-"), record}
	})
	var says []string
	for _, k := range [][2]string{{live.Pass, "passed"}, {live.Fail, "failed"}, {live.NotRun, "did not run"}} {
		if n[k[0]] > 0 {
			says = append(says, fmt.Sprintf("%d %s", n[k[0]], k[1]))
		}
	}
	return note{slug: "live-tests", title: "Live tests", body: bluf(fmt.Sprintf("Of %d live tests %s.", len(ts), strings.Join(says, " and "))) +
		"Each one starts your own agent in a new scratch project. `se bench --live` runs them again.\n\n" +
		b.table("", []string{"Test", "Result", "Measured", "Limit", "Cause", "Record"}, rows)}
}

// WordsFile has the notes whose private words the report leaves out, as they were. It is no chapter: nobody hands it on with the report.
const WordsFile = "your-words.txt"

// noted is the chapter of the notes. The retro deletes each note once it stands here (F54.c), so the chapter holds each one whole.
func (b *book) noted(ns []Noted) note {
	var rows [][]string
	flat := strings.NewReplacer("|", "\\|", "\n", "<br>")
	for i, n := range ns {
		rows = append(rows, []string{fmt.Sprint(i + 1), flat.Replace(strings.TrimSpace(n.Text)), cmp.Or(flat.Replace(n.Became), "nothing says it yet"), code(n.Session), n.ID})
	}
	says := " here, and each has its answer."
	if open := len(Those(ns, Noted.Open)); open > 0 {
		says = fmt.Sprintf(" here, and this report is the one place that keeps them. Nothing says yet what became of %d.", open)
	}
	return note{slug: "notes", title: "Your notes", body: bluf(sentenceStart(count(len(rows), "note is", "notes are"))+says) +
		b.table("", []string{"No.", "Note", "What became of it", "Session", "ID"}, rows) +
		"\nPrivate words are left out here. A note that held some stands whole in `" + WordsFile + "`, in the folder of this report.\n"}
}

func (b *book) actions(facts string, cs []Class) note {
	var s strings.Builder
	s.WriteString(bluf(withCount(facts, cs, b.issues)))
	if len(cs) == 0 {
		s.WriteString("There is nothing to change.\n")
		return note{slug: "what-we-change", title: "What we change", body: s.String()}
	}
	s.WriteString("Each class has one cause. One work item per class finds and fixes every instance of it. " +
		"This report changed nothing. What waits for you is in [[" + decideSlug + "|The person decides]].\n")
	for _, c := range cs {
		rows := Each(c.Findings, func(f Finding) []string {
			return []string{cell(f.What), cell(f.Evidence), cell(f.Action) + where(f.Issue)}
		})
		s.WriteString("\n## " + c.Name + "\n\n" + b.table("", []string{"Finding", "Evidence", "Action"}, rows))
	}
	return note{slug: "what-we-change", title: "What we change", body: s.String()}
}

// where names the issue that a finding went to.
func where(issue int) string {
	if issue == 0 {
		return ""
	}
	return fmt.Sprintf(" (#%d)", issue)
}

// cell keeps a bar in s from ending its table cell.
func cell(s string) string {
	return strings.NewReplacer("\\|", "\\|", "|", "\\|", "\n", " ").Replace(s)
}

func (b *book) overhaul(o Overhaul) []note {
	var s strings.Builder
	reach := "No file is central."
	if n := len(o.of(Central)); n > 0 {
		reach = "A change reaches too far from " + count(n, "central file", "central files") + "."
	}
	s.WriteString(bluf(fmt.Sprintf("%s There are %s, and %s.", reach, count(len(o.of(Copy)), "group of copies", "groups of copies"),
		count(len(o.of(Old)), "file with an old name", "files with old names"))))
	s.WriteString("This is an overhaul because " + o.Why + ".\n\n")
	fmt.Fprintf(&s, "A file is central when %d %% of the packages rebuild after a change and %d cards changed it in %d days. "+
		"Two files are copies when %d %% of their lines or names are the same. A commit of %d files or more counts for no file.\n",
		o.Limits.ReachPct, o.Limits.Cards, o.Limits.Days, o.Limits.CopyPct, Bulk)
	central := Each(o.of(Central), func(h Hotspot) []string { // its reach and its cards make it central; a copy or an old name is one at any reach
		return []string{code(h.File), fmt.Sprintf("%.0f %%", h.Reach*100), fmt.Sprint(h.Commits), fmt.Sprint(h.Cards), h.Finding}
	})
	s.WriteString("\n## Central files\n\n" + b.list("No file is central.", "central-files", []string{"File", "Reach", "Commits", "Cards", "Finding"}, central))
	row := func(h Hotspot) []string { return []string{code(h.File), h.Finding} }
	s.WriteString("\n## Copies\n\n" + b.list("No file is a copy.", "copies", []string{"File", "Finding"}, Each(o.of(Copy), row)))
	s.WriteString("\n## Old names\n\n" + b.list("No name is old.", "old-names", []string{"File", "Finding"}, Each(o.of(Old), row)))
	out := []note{{slug: "central-files", title: "Central files, copies and old names", body: s.String()}, b.prose(o.Prose)}
	if len(o.NeverFired) > 0 {
		rows := Each(o.NeverFired, func(id string) []string { return []string{cell(ruleWords(id)), code(id)} })
		out = append(out, note{slug: slug(neverClass), title: neverClass, body: bluf(sentenceStart(count(len(rows), "rule", "rules"))+" refused nothing and found nothing.") +
			"Most of them guard against what did not happen yet, and stay on. One that has nothing to guard in this project goes off with the setting " +
			code("rule.<ID>.level") + ".\n\n" + b.table(slug(neverClass), []string{"What it expects", "ID"}, rows)})
	}
	if len(o.Principles) == 0 {
		return out
	}
	var sum [][]string
	most := o.Principles[0]
	var under []note
	for _, t := range o.Principles {
		if t.Open() > most.Open() {
			most = t
		}
		sum = append(sum, []string{"[[" + slug(t.Name) + "\\|" + t.Name + "]]", fmt.Sprint(len(t.Rows)), fmt.Sprint(len(t.Rows) - t.Open())})
		under = append(under, b.principle(t))
	}
	line := "The code keeps every principle that this report can measure."
	if most.Open() > 0 {
		line = fmt.Sprintf("%s is broken most: %s without a written reason.", most.Name, count(most.Open(), "place", "places"))
	}
	out = append(out, note{slug: "principles", title: "Design principles", body: bluf(line) +
		"The principles are those of `PRINCIPLES.md`, in its order; a project that has none is measured by those of SE. Each one has its own table. A place may be right as it is: then " +
		"the code states the reason, and the table shows it.\n\n" +
		b.table("", []string{"Principle", "Places", "With a written reason"}, sum)})
	return append(out, under...)
}

// marker gives the comment that states the reason for a principle.
func marker(principle string) string {
	return map[string]string{"many by default": "one", "batch by default": "unbatched", "read once, share the answer": "uncached",
		"pure functions": "impure"}[strings.ToLower(principle)]
}

// broken says in words how n places do not keep the principle.
func broken(principle string, n int) string {
	switch strings.ToLower(principle) {
	case "many by default":
		return count(n, "place fixes a count of one", "places fix a count of one")
	case "batch by default":
		return count(n, "loop calls an outside service once per item", "loops call an outside service once per item")
	case "read once, share the answer":
		return count(n, "read is made again or apart", "reads are made again or apart")
	case "pure functions":
		return count(n, "function outside a door computes and does I/O", "functions outside a door compute and do I/O")
	case "locality":
		return count(n, "file reaches too far or is a copy", "files reach too far or are copies")
	}
	return count(n, "place does not keep it", "places do not keep it")
}

func (b *book) principle(t principles.Table) note {
	var s strings.Builder
	line := "No place was found."
	if n := len(t.Rows); n > 0 {
		line = broken(t.Name, n) + "."
		if with := n - t.Open(); with > 0 {
			line += " " + sentenceStart(count(with, "of them states its reason", "of them state their reason")) + "."
		}
	}
	s.WriteString(bluf(line))
	if t.Share != "" {
		s.WriteString(t.Share + "\n\n")
	}
	if len(t.Rows) > 0 {
		head := []string{"Place", "Finding", "Reason"}
		if t.Open() == len(t.Rows) { // no place has a reason: no column for it
			head = head[:2]
		}
		var rows [][]string
		for _, r := range t.Rows {
			rows = append(rows, []string{code(r.Place), strings.ReplaceAll(r.Finding, "|", "\\|"), strings.ReplaceAll(r.Reason, "|", "\\|")}[:len(head)])
		}
		s.WriteString(b.table(slug(t.Name), head, rows))
	}
	if m := marker(t.Name); m != "" && t.Open() > 0 {
		s.WriteString("\nTo keep a place as it is, write the reason there: " + code("// "+m+": <reason>") + ".\n")
	}
	if t.Unchecked != "" {
		s.WriteString("\nNot checked: " + t.Unchecked + ".\n")
	}
	return note{slug: slug(t.Name), title: t.Name, body: s.String(), under: true}
}

func (b *book) time(r Report) note {
	n := note{slug: "time", title: "Where the time went"}
	if len(r.Chats) == 0 {
		n.body = bluf("Not measured: no session log was found.")
		return n
	}
	shares, wait := Shares(r.Chats)
	var s strings.Builder
	line := "No time was measured."
	if len(shares) > 0 && shares[0].Part > 0 {
		line = "Most of the working time: " + mark(shares[0].What) + ", " + percent(shares[0].Part) + "."
	}
	s.WriteString(bluf(line))
	subs := subagents(r.Chats)
	of := count(len(r.Chats)-subs, "session", "sessions")
	if subs > 0 {
		of += " and " + count(subs, "subagent", "subagents")
	}
	fmt.Fprintf(&s, "These shares are of the working time of %s. ", of)
	fmt.Fprintf(&s, "The sessions also waited for a message in %s of their whole time. When calls run side by side, the one that started first gets the time.\n\n", percent(wait))
	rows := Each(shares, func(x Share) []string {
		if x.Runs == 0 {
			return []string{mark(x.What), percent(x.Part), "", ""}
		}
		return []string{mark(x.What), percent(x.Part), fmt.Sprint(x.Runs), fmt.Sprint(x.Failed)}
	})
	s.WriteString(b.table("time", []string{"Work", "Share", "Runs", "Failed or refused"}, rows))
	s.WriteString("\n## The slowest steps\n\nA shell line with several commands is named by the one that takes its time.\n\n")
	rows = Each(Slowest(r.Chats, 10), func(x Slow) []string {
		return []string{code(short(x.Text, 110)), took(x.Took), percent(x.Part), x.Chat[:min(8, len(x.Chat))]}
	})
	s.WriteString(b.list("No step has a start and an end.", "", []string{"Step", "Time", "Share", "Session"}, rows))
	if len(r.Steps) > 0 {
		s.WriteString("\n## The steps of the process\n\n")
		all := sum(r.Steps, func(m StepMeasure) time.Duration { return m.Duration })
		rows = Each(r.Steps, func(m StepMeasure) []string {
			tokens := "?"
			if m.Tokens >= 0 {
				tokens = fmt.Sprint(m.Tokens)
			}
			return []string{m.Step, percent(share(m.Duration, all)), fmt.Sprint(m.Runs), tokens}
		})
		s.WriteString(b.table("steps", []string{"Step", "Share", "Runs", "Tokens"}, rows))
	}
	n.body = s.String()
	return n
}

// mark shows a kind of work: a command or a tool as code, the agent's thinking as words.
func mark(what string) string {
	if what == Thinking {
		return what
	}
	return code(what)
}

func (b *book) repeats(r Report) note {
	n := note{slug: "repeats", title: "What repeated"}
	same, seqs := Repeats(r.Chats, RepeatMin)
	often := Each(Those(seqs, func(q Sequence) bool { return q.Count >= RepeatMin }), func(q Sequence) []string { return []string{sequence(q), fmt.Sprint(q.Count)} })
	if len(same) == 0 && len(often) == 0 {
		n.body = bluf("Nothing repeated three times or more.")
		return n
	}
	var s strings.Builder
	s.WriteString(bluf(fmt.Sprintf("%s ran three times or more in the same words, and %s of steps came back as often.",
		count(len(same), "command", "commands"), count(len(often), "sequence", "sequences"))))
	if len(same) > 0 {
		rows := Each(same, func(a Again) []string {
			return []string{code(short(a.Text, 110)), fmt.Sprint(a.Runs), fmt.Sprint(a.Failed), percent(a.Part)}
		})
		s.WriteString("## The same words again\n\n" + b.table("same-command", []string{"Command", "Runs", "Failed", "Share"}, rows) + "\n")
	}
	if len(often) > 0 {
		s.WriteString("## The same sequence again\n\n" + b.table("sequences", []string{"Sequence", "Times"}, often))
	}
	n.body = s.String()
	return n
}

func (b *book) rules(r Report) note {
	n := note{slug: "rules", title: "Rules"}
	refusals, overrides, unseen := Rules(r.Chats, r.Ops)
	var s strings.Builder
	s.WriteString(bluf(fmt.Sprintf("rules refused %s. The person overrode a rule %s.", count(total(refusals), "call", "calls"), count(total(overrides), "time", "times"))))
	list := func(title, file, what, none string, gs []Rule) {
		head := []string{what, "Calls", "What it said of one"}
		if what == "Program" { // its name says it all
			head = head[:2]
		}
		rows := Each(gs, func(g Rule) []string {
			return []string{code(g.Name), fmt.Sprint(g.Count), code(short(g.Sample, 120))}[:len(head)]
		})
		s.WriteString("## " + title + "\n\n" + b.list(none, file, head, rows) + "\n")
	}
	list("Refusals", "refusals", "Rule", "No rule refused a call.", refusals)
	if len(refusals) > 0 {
		s.WriteString("A refusal that is wrong becomes a test.\n\n")
	}
	if ws := Worths(r.Chats); len(ws) > 0 {
		s.WriteString("## What the refusals cost\n\nThe time lost goes from the refused call to the start of the next one. A refused call that ran later in the same words was not kept away.\n\n")
		rows := Each(ws, func(w Worth) []string {
			return []string{code(w.Name), fmt.Sprint(w.Refusals), took(w.Lost), fmt.Sprint(w.Same), fmt.Sprint(w.Again)}
		})
		s.WriteString(b.table("refusal-cost", []string{"Rule", "Refused", "Time lost", "Ran later unchanged", "Refused again at once"}, rows) + "\n")
	}
	list("Overrides", "overrides", "Rule", "The operation log holds no override.", overrides)
	if times, calls := Passed(r.Ops); calls > 0 {
		s.WriteString("## Calls that passed with no check\n\nThe sentinel was down, or gave no verdict in time. Read what these calls did.\n\n")
		rows := Each(times, func(l OpLine) []string { return []string{l.At.Format(time.DateTime), l.Details[0], l.Details[1]} })
		s.WriteString(b.table("unchecked", []string{"Seen at", "Calls", "Why"}, rows) + "\n")
	}
	list("Calls that the sentinel could not read", "unread", "Program", "The sentinel read every call.", unseen)
	n.body = s.String()
	return n
}

func (b *book) sessions(r Report) note {
	n := note{slug: "sessions", title: "What this report read"}
	from := "the last retro"
	if r.Since.IsZero() {
		from = "the start, as there is no earlier retro on this machine"
	}
	var s strings.Builder
	s.WriteString(bluf(fmt.Sprintf("This report read %s. %s missing.", sources(r), sentenceStart(count(len(r.Missing), "source is", "sources are")))))
	s.WriteString("It read from " + from + ".\n\n")
	if len(r.Chats) > 0 {
		work := sum(r.Chats, Chat.Work)
		rows := Each(r.Chats, func(c Chat) []string {
			return []string{c.ID, percent(share(c.Work(), work)), fmt.Sprint(len(c.Calls)), fmt.Sprint(c.Entries), cmp.Or(c.Version, "?")}
		})
		s.WriteString("## Sessions\n\n" + b.table("sessions", []string{"Session", "Share of the working time", "Calls", "Lines", "Harness"}, rows) + "\n")
	}
	s.WriteString(repository(r.Repo))
	s.WriteString("## Missing\n\n" + b.missing(r.Missing, "No log is missing."))
	n.body = s.String()
	return n
}

// repository says how large the repository is, and what made it grow most.
func repository(r Repo) string {
	mb := func(n int64) string { return fmt.Sprintf("%.1f MB", float64(n)/(1<<20)) }
	var says []string
	if r.Packed > 0 {
		says = append(says, "Git holds "+mb(r.Packed)+" packed.")
	}
	if r.Grown > 0 {
		says = append(says, "The files that came since then have "+mb(r.Grown)+", the largest "+code(r.Largest)+" with "+mb(r.Size)+".")
	}
	if len(says) == 0 {
		return ""
	}
	return "## The size of the repository\n\n" + strings.Join(says, " ") + "\n\n"
}

func (b *book) missing(ms []Missing, none string) string {
	return b.list(none, "", []string{"What", "Why", "What helps"}, Each(ms, func(m Missing) []string { return []string{m.What, m.Why, m.Remedy} }))
}

func (b *book) unchecked(r Report) note {
	line := "Everything this report covers was checked."
	if len(r.NotChecked) > 0 {
		line = sentenceStart(count(len(r.NotChecked), "part was", "parts were")) + " not checked."
	}
	return note{slug: "not-checked", title: "Not checked", body: bluf(line) + b.missing(r.NotChecked, "")}
}

// anything is the last question of every retro and overhaul (PG12.1). Its sentence names only what the run counted.
func anything(r Report) string {
	s := "This report read " + sources(r) + "."
	for _, m := range r.Missing {
		s += " Missing: " + m.What + "."
	}
	return s + "\n\nThe answer is **Nothing else**, unless you write more."
}

// sources names what the run read, with its counts. A source with count 0 is left out.
func sources(r Report) string {
	var out []string
	add := func(n int, one, more string) {
		if n > 0 {
			out = append(out, count(n, one, more))
		}
	}
	subs := subagents(r.Chats)
	add(len(r.Chats)-subs, "session log", "session logs")
	add(subs, "log of a subagent", "logs of subagents")
	add(len(r.Ops), "line of the operation log", "lines of the operation log")
	add(r.Commits, "commit", "commits")
	add(r.Notes, "open note", "open notes")
	switch len(out) {
	case 0:
		return "no source"
	case 1:
		return out[0]
	}
	return strings.Join(out[:len(out)-1], ", ") + " and " + out[len(out)-1]
}

// subagents counts the chats of subagents.
func subagents(chats []Chat) int { return len(Those(chats, Chat.Sub)) }

// list is a table, or the sentence none when it has no row.
func (b *book) list(none, file string, head []string, rows [][]string) string {
	if len(rows) == 0 {
		return none + "\n"
	}
	return b.table(file, head, rows)
}

// table gives a Markdown table of at most mostRows rows. A longer one is cut, says so, and goes whole into
// rows/<file>.csv; with no file name it is never cut.
func (b *book) table(file string, head []string, rows [][]string) string {
	var s strings.Builder
	shown := rows
	if file != "" && len(rows) > mostRows {
		shown = rows[:mostRows]
	}
	s.WriteString("| " + strings.Join(head, " | ") + " |\n|" + strings.Repeat("---|", len(head)) + "\n")
	for _, r := range shown {
		s.WriteString("| " + strings.Join(r, " | ") + " |\n")
	}
	if len(shown) < len(rows) {
		var all strings.Builder
		w := csv.NewWriter(&all)
		_ = w.Write(head)
		for _, r := range rows {
			plain := make([]string, len(r))
			for i, c := range r {
				plain[i] = strings.ReplaceAll(strings.ReplaceAll(c, "\\|", "|"), "`", "")
			}
			_ = w.Write(plain)
		}
		w.Flush()
		name := "rows/" + file + ".csv"
		b.files[name] = all.String()
		fmt.Fprintf(&s, "\nThe first %d of %d rows. All of them: %s in the folder of this report.\n", len(shown), len(rows), code(name))
	}
	return s.String()
}

// code shows s as code in a table cell: no back-tick and no bar can end it. A bar that is escaped already stays as it is.
func code(s string) string {
	if s == "" {
		return ""
	}
	return "`" + strings.NewReplacer("`", "'", "\\|", "\\|", "|", "\\|", "\n", " ").Replace(s) + "`"
}

// slug gives the file name of a title: lower-case letters, digits and hyphens.
func slug(title string) string {
	return strings.Join(splitName(strings.ToLower(title)), "-")
}

func sentenceStart(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// count gives "1 tool" or "3 tools".
func count(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprint(n) + " " + more
}
