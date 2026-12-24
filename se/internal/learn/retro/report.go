package retro

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/learn"
	"se/internal/learn/live"
)

// Report is all that one retro read and measured. Vault writes it; nothing in it is a model's judgement.
type Report struct {
	Number int
	Since  time.Time // the last retro; zero: none
	// NoIssues says that the project has no issues that SE knows of: no finding waits for one.
	NoIssues bool
	Window   int // the days of history read when there is no last retro
	Chats    []Chat
	Ops      []OpLine
	OpLog    bool // the operation log was there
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

// Lack adds something that the retro could not read.
func (r *Report) Lack(what, why, remedy string) {
	r.Missing = append(r.Missing, Missing{what, why, remedy})
}

// Skip adds something that the retro did not check.
func (r *Report) Skip(what, why, remedy string) {
	r.NotChecked = append(r.NotChecked, Missing{what, why, remedy})
}

// Noted is an open note: where it came from and its words, without private data. It is open until Became says what became of it.
type Noted struct {
	ID      string `yaml:"id"`
	Session string `yaml:"session"`
	Text    string `yaml:"text"`
	Became  string `yaml:"became,omitempty"`
}

func (n Noted) open() bool { return n.Became == "" }

// Overhaul is what the overhaul adds.
type Overhaul struct {
	Why        string // why this retro is an overhaul
	Hotspots   []Hotspot
	NeverFired []string
	OverBudget []string // the tests that pass over their budget of cost, each with what it counted
	Limits     Limits
}

// of gives the hotspots of the kind.
func (o Overhaul) of(kind string) []Hotspot {
	return where(o.Hotspots, func(h Hotspot) bool { return h.Kind == kind })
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
	return map[bool]string{true: "  "}[n.under] + "- [[" + n.slug + "|" + n.title + "]]\n"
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

func bluf(first string, more ...string) string {
	out := "> [!bluf]\n> " + first + "\n"
	for _, m := range more {
		out += ">\n> " + m + "\n"
	}
	return out + "\n"
}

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
		n += len(c.Findings)
		open += len(where(c.Findings, Finding.decision))
		if asks(c) {
			open++ // one decision for all of them
		}
	}
	of := learn.Count(n, "finding", "findings") + " in " + learn.Count(len(cs), "class", "classes")
	switch {
	case n == 0:
		return ""
	case open == 0:
		of += ", each with one action."
	default:
		of += ". " + sentenceStart(learn.Count(open, "is a decision", "are decisions")) + " of yours."
	}
	if left := Unfiled(cs); left > 0 && issues {
		of += " " + learn.Count(left, "has", "have") + " no issue yet."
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
	if r.Overhaul != nil {
		if central := r.Overhaul.of(Central); len(central) > 0 {
			out = append(out, fmt.Sprintf("A change reaches too far from %s, first of all %s.", learn.Count(len(central), "file", "files"), code(central[0].File)))
		}
	}
	shares, _ := Shares(r.Chats)
	if i := slices.IndexFunc(shares, func(s Share) bool { return s.What != Thinking && s.Part >= CostlyAt }); i >= 0 {
		out = append(out, fmt.Sprintf("The costliest step is %s, with %s of the working time.", code(shares[i].What), percent(shares[i].Part)))
	}
	if refusals, _, _ := Rules(r.Chats, r.Ops); len(refusals) > 0 {
		calls := learn.Count(total(refusals), "call", "calls")
		if len(refusals) == 1 {
			out = append(out, fmt.Sprintf("The rule %s refused %s.", code(refusals[0].Name), calls))
		} else {
			out = append(out, fmt.Sprintf("%d rules refused %s, first of all %s.", len(refusals), calls, code(refusals[0].Name)))
		}
	}
	if times, calls := Passed(r.Ops); calls > 0 {
		out = append(out, fmt.Sprintf("%s passed with no check of the sentinel, at %s.", sentenceStart(learn.Count(calls, "tool call", "tool calls")), learn.Count(len(times), "time", "times")))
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
		out = append(out, learn.Count(len(r.NotChecked), "part was", "parts were")+" not checked.")
	}
	return strings.Join(out, " ")
}

// live is the chapter of the live tests: each with its result, what it measured and its limit.
func (b *book) live(ts []live.Test) note {
	var says []string
	for _, k := range [][2]string{{live.Pass, "passed"}, {live.Fail, "failed"}, {live.NotRun, "did not run"}} {
		if n := len(where(ts, func(t live.Test) bool { return t.Result == k[0] })); n > 0 {
			says = append(says, fmt.Sprintf("%d %s", n, k[1]))
		}
	}
	return note{slug: "live-tests", title: "Live tests", body: bluf(fmt.Sprintf("Of %d live tests %s.", len(ts), strings.Join(says, " and "))) +
		"Each one starts your own agent in a new scratch project. `se bench --live` runs them again.\n\n" +
		b.table("", []string{"Test", "Result", "Measured", "Limit", "Cause", "Record"}, each(ts, func(t live.Test) []string { // a test that did not start has no record
			return []string{t.Name, t.Result, cmp.Or(cell(t.Measured), "-"), t.Limit, cmp.Or(cell(t.Cause), "-"), cmp.Or(code(t.Record), "-")}
		}))}
}

// noted is the chapter of the notes. A note closes when a finding or a line says what became of it (F54.c), so the chapter holds
// each one whole.
func (b *book) noted(ns []Noted) note {
	says := " here, and each has its answer."
	if open := len(where(ns, Noted.open)); open > 0 {
		says = fmt.Sprintf(" here. %d stay open until a finding says what became of them.", open)
	}
	flat, i := strings.NewReplacer("|", "\\|", "\n", "<br>"), 0
	return note{slug: "notes", title: "Your notes", body: bluf(sentenceStart(learn.Count(len(ns), "note is", "notes are"))+says) +
		b.table("", []string{"No.", "Note", "What became of it", "Session", "ID"}, each(ns, func(n Noted) []string {
			i++
			return []string{fmt.Sprint(i), flat.Replace(strings.TrimSpace(n.Text)), cmp.Or(flat.Replace(n.Became), "open: nothing says it yet"), code(n.Session), n.ID}
		}))}
}

func (b *book) actions(facts string, cs []Class) note {
	n := note{slug: "what-we-change", title: "What we change", body: bluf(withCount(facts, cs, b.issues))}
	if len(cs) == 0 {
		n.body += "There is nothing to change.\n"
		return n
	}
	n.body += "Each class has one cause. One work item per class finds and fixes every instance of it. " +
		"This report changed nothing. What waits for you is in [[" + decideSlug + "|The person decides]].\n"
	for _, c := range cs {
		n.body += "\n## " + c.Name + "\n\n" + b.table("", []string{"Finding", "Evidence", "Action"}, each(c.Findings, func(f Finding) []string {
			return []string{cell(f.What), cell(f.Evidence), cell(f.Action) + filed(f.Issue)}
		}))
	}
	return n
}

// filed names the issue that a finding went to.
func filed(issue int) string {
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
	reach := "No file is central."
	if n := len(o.of(Central)); n > 0 {
		reach = "A change reaches too far from " + learn.Count(n, "central file", "central files") + "."
	}
	s := bluf(fmt.Sprintf("%s There are %s, and %s.", reach, learn.Count(len(o.of(Copy)), "group of copies", "groups of copies"),
		learn.Count(len(o.of(Old)), "file with an old name", "files with old names"))) +
		"This is an overhaul because " + o.Why + ".\n\n" +
		fmt.Sprintf("A file is central when %d %% of the packages rebuild after a change and %d cards changed it in %d days. "+
			"Two files are copies when %d %% of their lines or names are the same. A commit of %d files or more counts for no file.\n",
			o.Limits.ReachPct, o.Limits.Cards, o.Limits.Days, o.Limits.CopyPct, Bulk)
	list := func(kind, title, none string, head []string, row func(Hotspot) []string) {
		s += "\n## " + title + "\n\n"
		if hs := o.of(kind); len(hs) > 0 {
			s += b.table(slug(title), head, each(hs, row))
		} else {
			s += none + "\n"
		}
	}
	list(Central, "Central files", "No file is central.", []string{"File", "Reach", "Commits", "Cards", "Finding"}, func(h Hotspot) []string {
		return []string{code(h.File), fmt.Sprintf("%.0f %%", h.Reach*100), fmt.Sprint(h.Commits), fmt.Sprint(h.Cards), h.Finding}
	})
	plain := func(h Hotspot) []string { return []string{code(h.File), h.Finding} } // a copy or an old name is one at any reach
	list(Copy, "Copies", "No file is a copy.", []string{"File", "Finding"}, plain)
	list(Old, "Old names", "No name is old.", []string{"File", "Finding"}, plain)
	out := []note{{slug: "central-files", title: "Central files, copies and old names", body: s}}
	if len(o.NeverFired) > 0 {
		out = append(out, note{slug: slug(neverClass), title: neverClass, body: bluf(sentenceStart(learn.Count(len(o.NeverFired), "rule", "rules"))+" refused nothing and found nothing.") +
			"Most of them guard against what did not happen yet, and stay on. One that has nothing to guard in this project goes off with the setting " +
			code("rule.<ID>.level") + ".\n\n" +
			b.table(slug(neverClass), []string{"What it expects", "ID"}, each(o.NeverFired, func(id string) []string { return []string{cell(ruleWords(id)), code(id)} }))})
	}
	return out
}

func (b *book) time(r Report) note {
	n := note{slug: "time", title: "Where the time went"}
	if len(r.Chats) == 0 {
		n.body = bluf("Not measured: no session log was found.")
		return n
	}
	shares, wait := Shares(r.Chats)
	line := "No time was measured."
	if len(shares) > 0 && shares[0].Part > 0 {
		line = "Most of the working time: " + mark(shares[0].What) + ", " + percent(shares[0].Part) + "."
	}
	subs := subagents(r.Chats)
	of := learn.Count(len(r.Chats)-subs, "session", "sessions")
	if subs > 0 {
		of += " and " + learn.Count(subs, "subagent", "subagents")
	}
	n.body = bluf(line) + "These shares are of the working time of " + of + ". The sessions also waited for a message in " + percent(wait) +
		" of their whole time. When calls run side by side, the one that started first gets the time.\n\n" +
		b.table("time", []string{"Work", "Share", "Runs", "Failed or refused"}, each(shares, func(x Share) []string {
			if x.Runs == 0 {
				return []string{mark(x.What), percent(x.Part), "", ""}
			}
			return []string{mark(x.What), percent(x.Part), fmt.Sprint(x.Runs), fmt.Sprint(x.Failed)}
		})) +
		"\n## The slowest steps\n\nA shell line with several commands is named by the one that takes its time.\n\n"
	if slow := Slowest(r.Chats, 10); len(slow) > 0 {
		n.body += b.table("", []string{"Step", "Time", "Share", "Session"}, each(slow, func(x Slow) []string {
			return []string{code(short(x.Text, 110)), took(x.Took), percent(x.Part), x.Chat[:min(8, len(x.Chat))]}
		}))
	} else {
		n.body += "No step has a start and an end.\n"
	}
	if len(r.Steps) > 0 {
		var all time.Duration
		for _, m := range r.Steps {
			all += m.Duration
		}
		n.body += "\n## The steps of the process\n\n" + b.table("steps", []string{"Step", "Share", "Runs", "Tokens"}, each(r.Steps, func(m StepMeasure) []string {
			tokens := "?"
			if m.Tokens >= 0 {
				tokens = fmt.Sprint(m.Tokens)
			}
			return []string{m.Step, percent(float64(m.Duration) / float64(max(all, 1))), fmt.Sprint(m.Runs), tokens}
		}))
	}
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
	often := where(seqs, func(q Sequence) bool { return q.Count >= RepeatMin })
	if len(same) == 0 && len(often) == 0 {
		n.body = bluf("Nothing repeated three times or more.")
		return n
	}
	n.body = bluf(fmt.Sprintf("%s ran three times or more in the same words, and %s of steps came back as often.",
		learn.Count(len(same), "command", "commands"), learn.Count(len(often), "sequence", "sequences")))
	if len(same) > 0 {
		n.body += "## The same words again\n\n" + b.table("same-command", []string{"Command", "Runs", "Failed", "Share"}, each(same, func(a Again) []string {
			return []string{code(short(a.Text, 110)), fmt.Sprint(a.Runs), fmt.Sprint(a.Failed), percent(a.Part)}
		})) + "\n"
	}
	if len(often) > 0 {
		n.body += "## The same sequence again\n\n" + b.table("sequences", []string{"Sequence", "Times"}, each(often, func(q Sequence) []string {
			return []string{sequence(q), fmt.Sprint(q.Count)}
		}))
	}
	return n
}

func (b *book) rules(r Report) note {
	refusals, overrides, unseen := Rules(r.Chats, r.Ops)
	s := bluf(fmt.Sprintf("rules refused %s. The person overrode a rule %s.", learn.Count(total(refusals), "call", "calls"), learn.Count(total(overrides), "time", "times")))
	list := func(title, file, none string, head []string, gs []Rule) {
		s += "## " + title + "\n\n"
		if len(gs) == 0 {
			s += none + "\n\n"
			return
		}
		s += b.table(file, head, each(gs, func(g Rule) []string {
			return []string{code(g.Name), fmt.Sprint(g.Count), code(short(g.Sample, 120))}[:len(head)]
		})) + "\n"
	}
	ofRule := []string{"Rule", "Calls", "What it said of one"}
	list("Refusals", "refusals", "No rule refused a call.", ofRule, refusals)
	if len(refusals) > 0 {
		s += "A refusal that is wrong becomes a test.\n\n"
	}
	if ws := Worths(r.Chats); len(ws) > 0 {
		s += "## What the refusals cost\n\nThe time lost goes from the refused call to the start of the next one. A refused call that ran later in the same words was not kept away.\n\n" +
			b.table("refusal-cost", []string{"Rule", "Refused", "Time lost", "Ran later unchanged", "Refused again at once"}, each(ws, func(w Worth) []string {
				return []string{code(w.Name), fmt.Sprint(w.Refusals), took(w.Lost), fmt.Sprint(w.Same), fmt.Sprint(w.Again)}
			})) + "\n"
	}
	list("Overrides", "overrides", "The operation log holds no override.", ofRule, overrides)
	if times, calls := Passed(r.Ops); calls > 0 {
		s += "## Calls that passed with no check\n\nThe sentinel was down, or gave no verdict in time. Read what these calls did.\n\n" +
			b.table("unchecked", []string{"Seen at", "Calls", "Why"}, each(times, func(l OpLine) []string {
				return []string{l.At.Format(time.DateTime), l.Details[0], l.Details[1]}
			})) + "\n"
	}
	list("Calls that the sentinel could not read", "unread", "The sentinel read every call.", []string{"Program", "Calls"}, unseen) // its name says it all
	return note{slug: "rules", title: "Rules", body: s}
}

func (b *book) sessions(r Report) note {
	from := "the last retro"
	if r.Since.IsZero() {
		from = "the start, as there is no earlier retro on this machine"
	}
	s := bluf(fmt.Sprintf("This report read %s. %s missing.", sources(r), sentenceStart(learn.Count(len(r.Missing), "source is", "sources are")))) +
		"It read from " + from + ".\n\n"
	if len(r.Chats) > 0 {
		var work time.Duration
		for _, c := range r.Chats {
			work += c.Work()
		}
		s += "## Sessions\n\n" + b.table("sessions", []string{"Session", "Share of the working time", "Calls", "Lines", "Harness"}, each(r.Chats, func(c Chat) []string {
			return []string{c.ID, percent(float64(c.Work()) / float64(max(work, 1))), fmt.Sprint(len(c.Calls)), fmt.Sprint(c.Entries), cmp.Or(c.Version, "?")}
		})) + "\n"
	}
	return note{slug: "sessions", title: "What this report read", body: s + repository(r.Repo) + "## Missing\n\n" + b.missing(r.Missing, "No log is missing.")}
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
	if len(ms) == 0 {
		return none + "\n"
	}
	return b.table("", []string{"What", "Why", "What helps"}, each(ms, func(m Missing) []string { return []string{m.What, m.Why, m.Remedy} }))
}

func (b *book) unchecked(r Report) note {
	line := "Everything this report covers was checked."
	if len(r.NotChecked) > 0 {
		line = sentenceStart(learn.Count(len(r.NotChecked), "part was", "parts were")) + " not checked."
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
			out = append(out, learn.Count(n, one, more))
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
func subagents(chats []Chat) int { return len(where(chats, Chat.Sub)) }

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
