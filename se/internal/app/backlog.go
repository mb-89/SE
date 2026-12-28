package app

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/learn/notes"
	"se/internal/msg"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file gives what is in the backlog at a gate (F53.d): the items of the project, the points that reviews sent there, and the notes
// that a preparation put there. Each gate asks for all of it. What is done stands in the issue of one gate more, and then no more.

// parked is a thing in the backlog. Became is "done" or "dropped" when a preparation says so, or when the mark of an item is gone, and
// Proof the issue or the commit by which SE sees it in Git; "" for what only the person can say.
type parked struct{ Name, What, Where, Reason, Became, Proof string }

// says names the thing for the person.
func (p parked) says() string { return strings.TrimSpace(p.Name + " " + p.What) }

// stands gives why the thing is in the backlog, or what the preparation says of it with no proof.
func (p parked) stands() string {
	if p.Became != "" {
		return "the preparation says that it is " + p.Became + ", and SE sees no proof; your yes takes it out"
	}
	return cmp.Or(p.Reason, "no reason given")
}

// backlogged gives what is in the backlog at the gate g, and what left it since the last gate.
func backlogged(x sio.IO, g state.Step) ([]parked, error) {
	items, err := checks.Backlog(x)
	if err != nil {
		return nil, err
	}
	var out []parked
	for _, it := range items {
		out = append(out, parked{Name: it.ID, What: it.Title, Where: it.Path, Reason: it.Reason})
	}
	left, err := takenOut(x)
	if err != nil {
		return nil, err
	}
	out = append(out, left...)
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, err
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return nil, err
	}
	now, before := "", "" // the preparation of this gate, and those of the other passed ones: what they say of a thing was blessed
	var sent []parked
	for _, s := range model {
		if e, ok := gateOf(model, s); ok {
			text, err := outputOf(x, s)
			if err != nil {
				return nil, err
			}
			switch {
			case e.ID == g.ID:
				now += text + "\n"
			case st.Gate[e.ID] == wstate.GatePassed:
				before += text + "\n"
			}
			if chapterNumber(e) > chapterNumber(g) {
				continue
			}
			r, _, err := settled(x, s.ID)
			if err != nil {
				return nil, err
			}
			for _, n := range r.Entries {
				if n.Disposition == notes.Backlogged {
					sent = append(sent, parked{Name: n.Note, What: "(a note)", Where: notesPath(s.ID), Reason: n.Fields["reason"]})
				}
			}
		}
		if s.Gate && chapterNumber(s) > 0 && chapterNumber(s) < chapterNumber(g) {
			report, err := outputOf(x, s)
			if err != nil {
				return nil, err
			}
			ps, _ := wstate.Points(report)
			asItIs := wstate.SaidIn(report).Word == wstate.Failed && st.Gate[s.ID] == wstate.GatePassed // their yes left it as it was
			for _, p := range ps {
				if p.Disposition == "backlog" || asItIs && !p.Settled() {
					sent = append(sent, parked{Name: s.ID + " " + p.ID, What: p.Point, Where: state.Places(s), Reason: p.Problem})
				}
			}
			if asItIs {
				more, err := leftBehind(x, s, model, ps)
				if err != nil {
					return nil, err
				}
				sent = append(sent, more...)
			}
		}
	}
	for _, p := range sent {
		if w, _ := became(before, p.Name); w == "done" || w == "dropped" {
			continue
		}
		w, l := became(now, p.Name)
		if w == "done" || w == "dropped" {
			p.Became = w
			if p.Proof, err = proofIn(x, l); err != nil {
				return nil, err
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// leftBehind gives what a gate that passed as it is left open with no row in its report: an open question of the notes, and a point of an
// earlier gate for its chapter. points are the rows of the report.
func leftBehind(x sio.IO, g state.Step, model []state.Step, points []msg.OpenPoint) ([]parked, error) {
	var out []parked
	old, err := stillOpen(x, g, model, points)
	if err != nil {
		return nil, err
	}
	for _, name := range old {
		out = append(out, parked{Name: name, What: "(open since that gate)", Where: state.Places(g)})
	}
	for _, in := range g.Inputs {
		r, _, err := settled(x, in)
		if err != nil {
			return nil, err
		}
		for _, id := range questions(r) {
			if !slices.ContainsFunc(points, func(p msg.OpenPoint) bool { return hasName(cells(p), id) }) {
				out = append(out, parked{Name: id, What: "(a question of a note)", Where: notesPath(in)})
			}
		}
	}
	return out, nil
}

// takenOut gives each item whose mark of the backlog went since the newest bless of a gate, with the issue or the commit that took it.
func takenOut(x sio.IO) ([]parked, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return nil, err
	}
	marks := vc.Marks(cs)
	i := slices.IndexFunc(marks, func(c sio.Commit) bool {
		_, ok := wstate.BlessIn(c)
		return ok && gateID.MatchString(c.Trailers.Get(vc.TrailerStep)) // a yes to a choice shows no backlog
	})
	if i < 0 {
		return nil, nil
	}
	base := marks[i].ID
	paths, err := x.VCS.Changed(base + "..HEAD")
	if err != nil {
		return nil, err
	}
	var out []parked
	var log []sio.Commit
	for _, p := range paths {
		if !strings.HasSuffix(p, ".md") {
			continue
		}
		was, err := x.VCS.Show(base, p)
		if err != nil { // a new file
			continue
		}
		keys, _ := state.FrontMatter(was)
		now, _ := x.VCS.Show("HEAD", p)
		if nowKeys, _ := state.FrontMatter(now); keys["id"] == "" || keys["state"] != "backlogged" || nowKeys["state"] == "backlogged" {
			continue
		}
		if log == nil {
			if log, err = x.VCS.Log(base + "..HEAD"); err != nil {
				return nil, err
			}
		}
		out = append(out, parked{Name: keys["id"], What: keys["title"], Where: p, Became: "done", Proof: takenBy(log, p)})
	}
	return out, nil
}

// takenBy gives the issue of the newest commit of the log that has the file p, or the start of its ID.
func takenBy(log []sio.Commit, p string) string {
	i := slices.IndexFunc(log, func(c sio.Commit) bool { return slices.Contains(c.Files, p) })
	if i < 0 {
		return ""
	}
	return cmp.Or(log[i].Trailers.Get(vc.TrailerIssue), "the commit "+short(log[i].ID))
}

func short(id string) string { return id[:min(7, len(id))] }

var (
	issueRef  = regexp.MustCompile(`(?:[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)?#[0-9]+\b`)
	commitRef = regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)
)

// proofIn gives the issue or the commit that the line names and that Git shows as done: an issue whose merge is in the history, a commit
// that the main branch has. "" for none. SE asks GitHub nothing.
func proofIn(x sio.IO, line string) (string, error) {
	if refs := issueRef.FindAllString(line, -1); len(refs) > 0 {
		cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerIssue)
		if err != nil {
			return "", err
		}
		for _, r := range refs {
			for _, c := range cs {
				for _, t := range c.Trailers {
					if t.Key == vc.TrailerIssue && (t.Value == r || strings.HasPrefix(r, "#") && strings.HasSuffix(t.Value, r)) {
						return t.Value, nil
					}
				}
			}
		}
	}
	main, remote, err := x.VCS.DefaultBranch()
	if err != nil { // no main branch is known, so no commit is in it
		return "", nil
	}
	if remote != "" {
		main = "refs/remotes/" + remote + "/" + main
	}
	for _, r := range commitRef.FindAllString(line, -1) {
		if c, err := x.VCS.Head(r); err == nil {
			if lacks, err := x.VCS.Log(main + ".." + c.ID); err == nil && len(lacks) == 0 {
				return "the commit " + short(c.ID), nil
			}
		}
	}
	return "", nil
}

// became gives what a text says that became of the thing with the name, such as "gate-5 OP2" or "n-12", on one line: done, dropped or
// open, and the line; "" for nothing. The last line that says it counts.
func became(text, name string) (word, line string) {
	for _, l := range strings.Split(text, "\n") {
		rest, ok := l, true
		for _, n := range strings.Fields(name) { // each word of the name, in its order
			at := wordAt(rest, n)
			if ok = ok && at >= 0; ok {
				rest = rest[at:]
			}
		}
		if w := stateWord.FindString(l); ok && w != "" {
			word, line = strings.ToLower(w), l
		}
	}
	return word, line
}

// wordAt gives the end of the name in the text, where it stands as a word: n-2 is not in n-21. -1 for none.
func wordAt(text, name string) int {
	at := regexp.MustCompile(`(?:^|[^A-Za-z0-9-])` + regexp.QuoteMeta(name) + `(?:[^A-Za-z0-9-]|$)`).FindStringIndex(text)
	if at == nil {
		return -1
	}
	return min(at[1], strings.Index(text[at[0]:], name)+at[0]+len(name))
}
