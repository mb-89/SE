package retro

import (
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"se/internal/learn/principles"
	"se/internal/learn/spoken"
	"se/internal/settings"
)

// Report is all that one retro read and measured. Vault writes it; nothing in it is a model's judgement.
type Report struct {
	Number  int
	Since   time.Time // the last retro; zero: none
	Window  int       // the days of history read when there is no last retro
	Chats   []Chat
	Ops     []OpLine
	OpLog   bool // the operation log was there
	Steps   []StepMeasure
	Commits int
	Notes   int     // the open notes; -1: not known
	Noted   []Noted // the open notes that this report takes

	Missing     []Missing
	NotChecked  []Missing
	CameTrue    []string
	MissedTests []string
	SwitchedOff []string
	Spoken      []spoken.Row    // what SE said to the agents, by rule
	Before      []spoken.Row    // the same before the last retro
	Changes     []settings.Fate // the settings that an agent changed, and the guards that somebody switched off
	Leftover    []string
	Overhaul    *Overhaul // nil: this retro is no overhaul
}

// Missing is something the retro could not read or check: what, why, and what makes it work next time.
type Missing struct{ What, Why, Remedy string }

// Noted is an open note: where it came from and its words, without private data.
type Noted struct{ ID, Session, Text string }

// Overhaul is what the overhaul adds.
type Overhaul struct {
	Why        string // why this retro is an overhaul
	Hotspots   []Hotspot
	Principles []principles.Table
	NeverFired []string
	Limits     Limits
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

// Vault gives the files of the report as an obs vault, by path: the cover with its two title lines, the chapters
// with the actions first and the record last, and the whole of each cut table as a file in rows/.
func Vault(r Report) map[string]string {
	files := map[string]string{}
	b := &book{files: files}
	classes := Classes(r)
	notes := []note{b.actions(r, classes)}
	if r.Overhaul != nil {
		notes = append(notes, b.overhaul(*r.Overhaul)...)
	}
	if len(r.Noted) > 0 {
		notes = append(notes, b.noted(r))
	}
	notes = append(notes, b.time(r), b.repeats(r), b.guards(r), b.sessions(r), b.unchecked(r), anything(r))
	var list strings.Builder
	for _, n := range notes {
		indent := ""
		if n.under {
			indent = "  "
		}
		fmt.Fprintf(&list, "%s- [[%s|%s]]\n", indent, n.slug, n.title)
		files[n.slug+".md"] = "---\ntitle: " + n.title + "\n---\n# " + n.title + "\n\n" + strings.TrimSpace(n.body) + "\n"
	}
	files["manifest.md"] = fmt.Sprintf("---\ntitle: \"SE: %s #%d\"\ndocument type: %s report\n---\n\n%s", r.Kind(), r.Number, r.Kind(), list.String())
	return files
}

// book writes the chapters; files takes the whole of each cut table.
type book struct{ files map[string]string }

func bluf(first string, more ...string) string {
	out := "> [!bluf]\n> " + first + "\n"
	for _, m := range more {
		out += ">\n> " + m + "\n"
	}
	return out + "\n"
}

// BottomLine gives the sentences that open the report: what went badly, and what changes.
func BottomLine(r Report) string {
	classes := Classes(r)
	var out []string
	if o := r.Overhaul; o != nil {
		var central []string
		for _, h := range o.Hotspots {
			if h.Kind == Central {
				central = append(central, code(h.File))
			}
		}
		if len(central) > 0 {
			out = append(out, fmt.Sprintf("A change reaches too far from %s, first of all %s.", count(len(central), "file", "files"), central[0]))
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
	for _, s := range shares {
		if s.What != Thinking && s.Part >= CostlyAt {
			out = append(out, fmt.Sprintf("The costliest step is %s, with %s of the working time.", code(s.What), percent(s.Part)))
			break
		}
	}
	if refusals, _ := Guards(r.Chats, r.Ops); len(refusals) > 0 {
		calls := count(total(refusals), "call", "calls")
		if len(refusals) == 1 {
			out = append(out, fmt.Sprintf("The guard %s refused %s.", code(refusals[0].Name), calls))
		} else {
			out = append(out, fmt.Sprintf("%d guards refused %s, first of all %s.", len(refusals), calls, code(refusals[0].Name)))
		}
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
	n := 0
	for _, c := range classes {
		n += len(c.Findings)
	}
	if n > 0 {
		out = append(out, fmt.Sprintf("%s in %s, each with one action.", count(n, "finding", "findings"), count(len(classes), "class", "classes")))
	}
	if len(r.NotChecked) > 0 {
		out = append(out, count(len(r.NotChecked), "part was", "parts were")+" not checked.")
	}
	return strings.Join(out, " ")
}

// noted is the chapter of the open notes. They are closed once the report is stored, so it holds each one whole.
func (b *book) noted(r Report) note {
	var rows [][]string
	for _, n := range r.Noted {
		text := strings.NewReplacer("|", "\\|", "\n", "<br>").Replace(strings.TrimSpace(n.Text))
		rows = append(rows, []string{text, code(n.Session), n.ID})
	}
	return note{slug: "notes", title: "Your notes", body: bluf(sentenceStart(count(len(rows), "open note is", "open notes are"))+
		" here. This report takes them: they are not open any more.") + b.table("", []string{"Note", "Session", "ID"}, rows)}
}

func (b *book) actions(r Report, cs []Class) note {
	var s strings.Builder
	s.WriteString(bluf(BottomLine(r)))
	if len(cs) == 0 {
		s.WriteString("There is nothing to change.\n")
		return note{slug: "what-we-change", title: "What we change", body: s.String()}
	}
	s.WriteString("Each class has one cause. One work item per class finds and fixes every instance of it. " +
		"No finding has two good options, so there is nothing to decide here. This report changed nothing.\n")
	for _, c := range cs {
		var rows [][]string
		for _, f := range c.Findings {
			rows = append(rows, []string{f.What, f.Evidence, f.Action})
		}
		s.WriteString("\n## " + c.Name + "\n\n" + b.table("", []string{"Finding", "Evidence", "Action"}, rows))
	}
	return note{slug: "what-we-change", title: "What we change", body: s.String()}
}

func (b *book) overhaul(o Overhaul) []note {
	kinds := map[string]int{}
	for _, h := range o.Hotspots {
		kinds[h.Kind]++
	}
	var s strings.Builder
	reach := "No file is central."
	if n := kinds[Central]; n > 0 {
		reach = "A change reaches too far from " + count(n, "central file", "central files") + "."
	}
	s.WriteString(bluf(fmt.Sprintf("%s There are %s, and %s.", reach, count(kinds[Copy], "group of copies", "groups of copies"),
		count(kinds[Old], "file with an old name", "files with old names"))))
	s.WriteString("This is an overhaul because " + o.Why + ".\n\n")
	fmt.Fprintf(&s, "A file is central when %d %% of the packages rebuild after a change and %d cards changed it in %d days. "+
		"Two files are copies when %d %% of their lines or names are the same. A commit of %d files or more counts for no file.\n",
		o.Limits.ReachPct, o.Limits.Cards, o.Limits.Days, o.Limits.CopyPct, Bulk)
	for _, k := range []struct{ kind, title, none string }{{Central, "Central files", "No file is central."}, {Copy, "Copies", "No file is a copy."}, {Old, "Old names", "No name is old."}} {
		var rows [][]string
		for _, h := range o.Hotspots {
			if h.Kind == k.kind {
				reach := "?"
				if h.Reach >= 0 {
					reach = fmt.Sprintf("%.0f %%", h.Reach*100)
				}
				row := []string{code(h.File), h.Finding}
				if k.kind == Central { // its reach and its cards make it central; a copy or an old name is one at any reach
					row = []string{code(h.File), reach, fmt.Sprint(h.Commits), fmt.Sprint(h.Cards), h.Finding}
				}
				rows = append(rows, row)
			}
		}
		s.WriteString("\n## " + k.title + "\n\n")
		if len(rows) == 0 {
			s.WriteString(k.none + "\n")
			continue
		}
		head := []string{"File", "Finding"}
		if k.kind == Central {
			head = []string{"File", "Reach", "Commits", "Cards", "Finding"}
		}
		s.WriteString(b.table(strings.ReplaceAll(strings.ToLower(k.title), " ", "-"), head, rows))
	}
	out := []note{{slug: "central-files", title: "Central files, copies and old names", body: s.String()}}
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
		"The principles are those of `PRINCIPLES.md`, in its order. Each one has its own table. A place may be right as it is: then " +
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
	var rows [][]string
	for _, x := range shares {
		runs, failed := "", ""
		if x.Runs > 0 {
			runs = fmt.Sprint(x.Runs)
			failed = fmt.Sprint(x.Failed)
		}
		rows = append(rows, []string{mark(x.What), percent(x.Part), runs, failed})
	}
	s.WriteString(b.table("time", []string{"Work", "Share", "Runs", "Failed or refused"}, rows))
	s.WriteString("\n## The slowest steps\n\nA shell line with several commands is named by the one that takes its time.\n\n")
	rows = nil
	for _, x := range Slowest(r.Chats, 10) {
		rows = append(rows, []string{code(short(x.Text, 110)), took(x.Took), percent(x.Part), x.Chat[:min(8, len(x.Chat))]})
	}
	if len(rows) == 0 {
		s.WriteString("No step has a start and an end.\n")
	} else {
		s.WriteString(b.table("", []string{"Step", "Time", "Share", "Session"}, rows))
	}
	if len(r.Steps) > 0 {
		s.WriteString("\n## The steps of the process\n\n")
		rows = nil
		var all time.Duration
		for _, m := range r.Steps {
			all += m.Duration
		}
		for _, m := range r.Steps {
			tokens := "?"
			if m.Tokens >= 0 {
				tokens = fmt.Sprint(m.Tokens)
			}
			rows = append(rows, []string{m.Step, percent(float64(m.Duration) / float64(max(all, 1))), fmt.Sprint(m.Runs), tokens})
		}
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
	var often [][]string
	for _, q := range seqs {
		if q.Count >= RepeatMin {
			often = append(often, []string{sequence(q), fmt.Sprint(q.Count)})
		}
	}
	if len(same) == 0 && len(often) == 0 {
		n.body = bluf("Nothing repeated three times or more.")
		return n
	}
	var s strings.Builder
	s.WriteString(bluf(fmt.Sprintf("%s ran three times or more in the same words, and %s of steps came back as often.",
		count(len(same), "command", "commands"), count(len(often), "sequence", "sequences"))))
	if len(same) > 0 {
		var rows [][]string
		for _, a := range same {
			rows = append(rows, []string{code(short(a.Text, 110)), fmt.Sprint(a.Runs), fmt.Sprint(a.Failed), percent(a.Part)})
		}
		s.WriteString("## The same words again\n\n" + b.table("same-command", []string{"Command", "Runs", "Failed", "Share"}, rows) + "\n")
	}
	if len(often) > 0 {
		s.WriteString("## The same sequence again\n\n" + b.table("sequences", []string{"Sequence", "Times"}, often))
	}
	n.body = s.String()
	return n
}

func (b *book) guards(r Report) note {
	n := note{slug: "guards", title: "Guards"}
	refusals, _ := Guards(r.Chats, r.Ops)
	overrides := r.overrides()
	var s strings.Builder
	s.WriteString(bluf(fmt.Sprintf("Guards refused %s. A guard was switched off %s.", count(total(refusals), "call", "calls"), count(total(overrides), "time", "times"))))
	s.WriteString(b.said(r))
	list := func(title, file, none string, gs []Guard) {
		s.WriteString("## " + title + "\n\n")
		if len(gs) == 0 {
			s.WriteString(none + "\n\n")
			return
		}
		var rows [][]string
		for _, g := range gs {
			rows = append(rows, []string{code(g.Name), fmt.Sprint(g.Count), code(short(g.Sample, 120))})
		}
		s.WriteString(b.table(file, []string{"Guard", "Calls", "What it said of one"}, rows) + "\n")
	}
	list("Refusals", "refusals", "No guard refused a call.", refusals)
	if len(refusals) > 0 {
		s.WriteString("A refusal that is wrong becomes a test.\n\n")
	}
	list("Overrides", "overrides", "Nobody switched a guard off.", overrides)
	if len(r.Changes) > 0 {
		var rows [][]string
		for _, c := range r.Changes {
			became := "stands"
			if c.Back != "" {
				became = "taken back by " + by(c.Back) + " after " + took(c.After)
			}
			rows = append(rows, []string{fmt.Sprint(c.No), code(c.Key), code(short(c.Was, 40)), code(short(c.Value, 40)), c.By, short(c.Why, 80), became})
		}
		s.WriteString("## Settings\n\nA changed setting is no fault. This is what became of each.\n\n" +
			b.table("settings", []string{"#", "Setting", "Before", "After", "By", "Why", "What became of it"}, rows) + "\n")
	}
	n.body = s.String()
	return n
}

// by names who changed a setting.
func by(who string) string {
	if who == "hand" {
		return "somebody, past the commands of SE,"
	}
	return "the " + who
}

// overrides gives the guards that somebody switched off, from the records of the settings and from the operation log.
func (r Report) overrides() []Guard {
	_, logged := Guards(nil, r.Ops)
	o := tally{}
	for _, g := range logged {
		for range g.Count {
			o.add(g.Name, g.Sample)
		}
	}
	for _, c := range r.Changes {
		if c.Off() {
			o.add(c.Key, by(c.By)+": "+c.Why)
		}
	}
	return o.sorted()
}

// said gives the table of what SE said to the agents and how often they heeded it (F22.b).
func (b *book) said(r Report) string {
	var s strings.Builder
	s.WriteString("## What SE said, and what the agents did\n\n")
	if len(r.Spoken) == 0 {
		return s.String() + "The log holds no warning and no finding of a session.\n\n"
	}
	if part, ok := spoken.Part(r.Spoken); ok {
		s.WriteString("The agents heeded " + percent(part) + " of what is settled")
		if was, ok := spoken.Part(r.Before); ok {
			s.WriteString("; before the last retro it was " + percent(was))
		}
		s.WriteString(".\n\n")
	}
	var rows [][]string
	for _, w := range r.Spoken {
		turns := "-"
		if len(w.Turns) > 0 {
			middle, most := w.Middle()
			turns = fmt.Sprintf("%d, %d", middle, most)
		}
		rows = append(rows, []string{code(w.Rule), w.Kind, fmt.Sprint(w.Given), fmt.Sprint(w.Heeded), fmt.Sprint(w.Ignored), fmt.Sprint(w.Off), fmt.Sprint(w.NotKnown), turns, fmt.Sprint(w.Agents)})
	}
	s.WriteString(b.table("said", []string{"Rule", "Kind", "Given", "Heeded", "Ignored", "Switched off", "Not known", "Turns until heeded (middle, most)", "Sessions"}, rows))
	s.WriteString("\nHeeded: the agent did not meet the rule again for " + fmt.Sprint(spoken.Window) + " turns, or the finding closed. Ignored: it met the rule again and the session ended so, or the finding stayed open. " +
		"Not known: the session ended too early. The numbers compare rules and retros; they judge no single case.\n\n")
	return s.String()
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
		var work time.Duration
		for _, c := range r.Chats {
			work += c.Work()
		}
		var rows [][]string
		for _, c := range r.Chats {
			v := c.Version
			if v == "" {
				v = "?"
			}
			rows = append(rows, []string{c.ID, percent(float64(c.Work()) / float64(max(work, 1))), fmt.Sprint(len(c.Calls)), fmt.Sprint(c.Entries), v})
		}
		s.WriteString("## Sessions\n\n" + b.table("sessions", []string{"Session", "Share of the working time", "Calls", "Lines", "Harness"}, rows) + "\n")
	}
	s.WriteString("## Missing\n\n" + b.missing(r.Missing, "No log is missing."))
	n.body = s.String()
	return n
}

func (b *book) missing(ms []Missing, none string) string {
	if len(ms) == 0 {
		return none + "\n"
	}
	var rows [][]string
	for _, m := range ms {
		rows = append(rows, []string{m.What, m.Why, m.Remedy})
	}
	return b.table("", []string{"What", "Why", "What helps"}, rows)
}

func (b *book) unchecked(r Report) note {
	line := "Everything this report covers was checked."
	if len(r.NotChecked) > 0 {
		line = sentenceStart(count(len(r.NotChecked), "part was", "parts were")) + " not checked."
	}
	return note{slug: "not-checked", title: "Not checked", body: bluf(line) + b.missing(r.NotChecked, "")}
}

// anything is the last chapter of every retro and overhaul (PG12.1). Its sentence names only what the run counted.
func anything(r Report) note {
	var s strings.Builder
	s.WriteString("This report read " + sources(r) + ".")
	for _, m := range r.Missing {
		s.WriteString(" Missing: " + m.What + ".")
	}
	s.WriteString("\n\nThe answer is **Nothing else**, unless you write a comment on this chapter.\n")
	return note{slug: "anything-else", title: "Anything else?", body: s.String()}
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
func subagents(chats []Chat) int {
	n := 0
	for _, c := range chats {
		if c.Sub() {
			n++
		}
	}
	return n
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
