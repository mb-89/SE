package state

import (
	"cmp"
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	itemtext "se/internal/items"
	"se/internal/msg"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file sizes the review of a late change (F37.e, F61.f). A gate is compared with the text that the person blessed, or that
// its report was written on while nobody blessed it yet. What the change touches decides how much a reviewer reads: nothing, the change, or the chapter.

// The sizes of a review.
const (
	SizeTools = "tools" // the checks of SE alone, and what was said of the gate stands
	SizeDelta = "delta" // the change alone
	SizeFull  = "full"  // the whole chapter
)

// Edit is an item, or a file with no item, whose text is not the one that was reviewed.
type Edit struct {
	Item
	Was, Now string
}

// Review is the review of a gate after a late change.
type Review struct {
	Size, Why string
	Base      string // the commit that the change is measured from
	Edits     []Edit
	Paths     []string // the changed files
}

// Says names the review in words: "review of the change only, F12 changed since the last review".
func (r Review) Says() string {
	return map[string]string{SizeTools: "checks only, ", SizeDelta: "review of the change only, ", SizeFull: "review of the whole chapter, "}[r.Size] + r.Why
}

// Part is the heading of the part of the report about the change alone.
func (r Review) Part() string { return "Change since " + r.Base[:min(7, len(r.Base))] }

const kindDecision = "decision"

// reviewed says whether a thing of the kind asks for a review when a change touches it (F37.e). One with no kind does, so
// that no review is too small.
func reviewed(kind string) bool {
	return slices.Contains([]string{"requirement", "interface", "budget", kindDecision, ""}, kind)
}

// sizeOf is the one rule for the size of a review: the whole gate when a decision of it changes, the change alone when it or
// what rests on it is a requirement, an interface, a budget or a decision, else the checks.
func sizeOf(gate Step, changed, touched []Item) (size, why string) {
	pick := func(from []Item, has func(Item) bool) []string {
		var out []string
		for _, it := range from {
			if has(it) && !slices.Contains(out, it.ID) {
				out = append(out, it.ID)
			}
		}
		return out
	}
	if ids := pick(changed, func(it Item) bool { return it.Kind == kindDecision && it.Gate == gate.ID }); len(ids) > 0 {
		return SizeFull, "the decision " + brief(ids) + " changed"
	}
	if ids := pick(changed, func(it Item) bool { return reviewed(it.Kind) }); len(ids) > 0 {
		return SizeDelta, brief(ids) + " changed since the last review"
	}
	if ids := pick(touched, func(it Item) bool { return reviewed(it.Kind) }); len(ids) > 0 {
		return SizeDelta, brief(ids) + " rests on what changed since the last review"
	}
	return SizeTools, "no requirement, interface, budget or decision was touched"
}

// brief names the first three of ids and counts the others.
func brief(ids []string) string {
	if len(ids) > 3 {
		return strings.Join(ids[:3], ", ") + " and more"
	}
	return strings.Join(ids, ", ")
}

// Base gives the commit on which the gate was last reviewed: the newest checkpoint of its report, or the merge that brought it in
// blessed. A checkpoint with a reason (se step done of an older SE) is no review. false for a gate that has none, and for one whose
// review stands in one commit with a newer checkpoint of its chapter: a squash took the review and the later change together, so the text
// that was reviewed is nowhere.
func Base(g sio.VersionControl, gate Step, chapter ...Step) (string, bool, error) {
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return "", false, nil
	}
	cs, _, err := g.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return "", false, err
	}
	later := map[string]bool{} // the commits with a checkpoint of the chapter that is newer than each review met so far
	for _, c := range vc.Marks(cs) {
		id := c.Trailers.Get(vc.TrailerStep)
		if (id == gate.ID || slices.Contains(gate.RenamedFrom, id)) && c.Trailers.Get(wstate.TrailerReview) == "" && c.Trailers.Get(trailerReason) == "" {
			return c.ID, !later[c.ID], nil
		}
		if slices.Contains(gate.Inputs, id) || slices.ContainsFunc(chapter, func(s Step) bool { return s.ID == id }) {
			later[c.ID] = true
		}
	}
	return "", false, nil
}

// saidAt gives what the report of the gate says in the commit.
func saidAt(g sio.VersionControl, gate Step, commit string) (wstate.Said, error) {
	f, err := wstate.AtCommit(g, commit)
	if err != nil {
		return wstate.Said{}, err
	}
	p, _, err := wstate.Proposal(gate.Holds, f)
	return p, err
}

// ReviewOf gives the review of the gate for the files as they are now; false for a gate with no report yet, for one whose last
// report says failed, and for one with fixes that are not logged yet: what changed since is their repair, and one review is enough
// (F61.d). The last report is the committed one: a new one that the reviewer just wrote is the answer to this review.
func ReviewOf(x sio.IO, model []Step, gate Step, trace Items) (Review, bool, error) {
	base, ok, err := Base(x.VCS, gate, ChapterSteps(model, gate)...)
	if err != nil || !ok {
		return Review{}, false, err
	}
	if p, err := saidAt(x.VCS, gate, base); err != nil || p.Word == wstate.Failed || len(p.Unanswered()) > 0 {
		return Review{}, false, err
	}
	r := Review{Base: base}
	if r.Paths, r.Edits, err = changedSince(x, model, gate, base); err != nil {
		return Review{}, false, err
	}
	if len(r.Paths) == 0 {
		r.Size, r.Why = SizeTools, "the text of the chapter is the one of the last review"
		return r, true, nil
	}
	all, err := trace(x)
	if err != nil {
		return Review{}, false, err
	}
	var changed, touched []Item
	var ids []string
	for i, e := range r.Edits {
		if j := slices.IndexFunc(all, func(it Item) bool { return it.ID == e.ID && it.Kind == kindDecision }); j >= 0 {
			r.Edits[i].Kind, r.Edits[i].Gate = kindDecision, all[j].Gate
		}
		if r.Edits[i].Kind == kindDecision {
			r.Edits[i].Gate = cmp.Or(r.Edits[i].Gate, gate.ID) // it stands in the chapter that this gate closes
		}
		if e.Now == "" && r.Edits[i].Kind != kindText {
			it := r.Edits[i].Item // what rested on it has no link any more that the trace could follow
			if !reviewed(it.Kind) {
				it.Kind = ""
			}
			r.Edits[i].Item = it
		}
		changed, ids = append(changed, r.Edits[i].Item), append(ids, e.ID)
	}
	rework, check := suspects(ids, all)
	for _, it := range all {
		if rework[it.ID] || check[it.ID] {
			touched = append(touched, it)
		}
	}
	r.Size, r.Why = sizeOf(gate, changed, touched)
	return r, true, nil
}

// changedSince gives the files of the chapter of the gate that differ from the commit base, and each thing in them that does.
func changedSince(x sio.IO, model []Step, gate Step, base string) (paths []string, es []Edit, err error) {
	files, err := x.VCS.Changed(base)
	if err != nil {
		return nil, nil, err
	}
	of := ChapterSteps(model, gate)
	for _, p := range files {
		var own []Step // several steps can write in one file, each in its part
		for _, s := range of {
			if s.owned(p) && (len(own) == 0 || workStep(s).Parted() && workStep(own[0]).Parted()) {
				own = append(own, s)
			}
		}
		if len(own) == 0 {
			continue
		}
		was, no := x.VCS.Show(base, p)
		if no != nil && !errors.Is(no, sio.ErrNotFound) {
			return nil, nil, no
		}
		now, err := x.Files.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, nil, err
		}
		changed := false
		for _, s := range own {
			before, after := s.partOf(p, string(was)), s.partOf(p, string(now))
			if (no == nil) == (err == nil) && sameFile(p, before, after) { // a file that comes or goes is a change, an empty one too
				continue
			}
			changed, es = true, append(es, edits(s, p, before, after)...)
		}
		if changed {
			paths = append(paths, p)
		}
	}
	return paths, es, nil
}

// partOf gives what the step has written in the text of the file p: all of it, or the part below its heading.
func (s Step) partOf(p, text string) string {
	for _, o := range s.Owns {
		if file, heading := wstate.PlaceOf(o); file == p && heading != "" {
			body, _, _ := wstate.Below(strings.ReplaceAll(text, "\r\n", "\n"), heading)
			return body
		}
	}
	return text
}

// NotInFixes gives each thing of the chapter that changed since the reviewer said "passed with fixes" and that no fix names: an item by
// its ID, another change by its file. SE cannot tell a repair from another change, so the person sees it. None for another word.
func NotInFixes(x sio.IO, model []Step, gate Step) ([]string, error) {
	now, _, err := wstate.Proposal(gate.Holds, x.Files)
	if err != nil || now.Word != wstate.WithFixes {
		return nil, err
	}
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return nil, err
	}
	for _, c := range vc.Marks(cs) { // back over the checkpoints that log the fixes, to the one of the reviewer
		if id := c.Trailers.Get(vc.TrailerStep); id != gate.ID && !slices.Contains(gate.RenamedFrom, id) || c.Trailers.Get(wstate.TrailerReview) != "" {
			continue
		}
		p, err := saidAt(x.VCS, gate, c.ID)
		if err != nil || p.Word != wstate.WithFixes {
			return nil, err
		}
		if len(p.Unanswered()) < len(p.Fixes) {
			continue
		}
		_, es, err := changedSince(x, model, gate, c.ID)
		var out []string
		for _, e := range es {
			if !slices.Contains(out, e.ID) && !slices.ContainsFunc(now.Fixes, func(f string) bool { return wordIn(f, e.ID) }) {
				out = append(out, e.ID)
			}
		}
		return out, err
	}
	return nil, nil
}

// wordIn says whether the text names the ID or the file as a word: F1 is not in F12.
func wordIn(text, name string) bool {
	return regexp.MustCompile(`(?:^|[^\w/-])` + regexp.QuoteMeta(name) + `(?:[^\w/-]|$)`).MatchString(text)
}

// ChapterSteps gives the steps of the chapter that the gate closes, without the gate and its preparation, whose text is
// written anew each time.
func ChapterSteps(model []Step, gate Step) []Step {
	var out []Step
	for _, s := range model {
		read := slices.ContainsFunc(model, func(p Step) bool { return slices.Contains(gate.Inputs, p.ID) && slices.Contains(p.Inputs, s.ID) })
		if !s.Gate && !slices.Contains(gate.Inputs, s.ID) && (read || gate.Chapter > 0 && s.Chapter == gate.Chapter) {
			out = append(out, s)
		}
	}
	return out
}

// kindText is the kind of a changed text or code that is no item.
const kindText = "text"

// kindIn gives the kind of what a step of SE's process writes, where the text itself does not say it; "" for another step.
func kindIn(s Step) string {
	return map[string]string{"3.2": "requirement", "3.3": "requirement", "5.1": kindDecision, "5.4": kindDecision, "5.6": "budget", "6.3": "interface"}[s.ID]
}

// edits gives the items that differ between the two texts of the file p of the step: the ones that the page defines, and the
// ones that the step asks for. A changed text with no changed item is one edit, named by its file. It has the kind that the
// step writes, else it is plain text; a file that is no page and no code has no kind.
func edits(s Step, p, was, now string) []Edit {
	type half struct{ kind, was, now string }
	found := map[string]*half{}
	var order []string
	own := ""
	put := func(id, kind, text string, old bool) {
		h := found[id]
		if h == nil {
			h = &half{}
			found[id], order = h, append(order, id)
		}
		h.kind = cmp.Or(h.kind, kind)
		if old {
			h.was = strings.TrimSpace(h.was + "\n" + text)
		} else {
			h.now = strings.TrimSpace(h.now + "\n" + text)
		}
	}
	for _, side := range []struct {
		text string
		old  bool
	}{{was, true}, {now, false}} {
		if path.Ext(p) != ".md" || side.text == "" {
			continue
		}
		asked := map[string]bool{}
		for _, h := range s.Holds {
			for _, it := range wstate.ItemTexts(h, side.text) {
				asked[it.ID] = true
				put(it.ID, kindIn(s), it.Text, side.old)
			}
		}
		for _, d := range itemtext.Definitions(p, []byte(side.text)) {
			if d.Own {
				own = d.ID
				put(d.ID, d.Kind, side.text, side.old)
			} else if asked[d.ID] {
				put(d.ID, d.Kind, "", side.old)
			} else {
				put(d.ID, cmp.Or(d.Kind, kindIn(s)), d.Text, side.old)
			}
		}
	}
	var out []Edit
	for _, id := range order {
		h := found[id]
		if !samePage(h.was, h.now) && (id != own || len(order) == 1) {
			out = append(out, Edit{Item: Item{ID: id, Kind: h.kind, Path: p}, Was: h.was, Now: h.now})
		}
	}
	if len(out) > 0 {
		var was0, now0 []string
		for _, id := range order {
			if id != own {
				was0, now0 = append(was0, id, found[id].was), append(now0, id, found[id].now)
			}
		}
		if a, b := without(outside(was, was0), outside(now, now0)), without(outside(now, now0), outside(was, was0)); len(a)+len(b) > 0 { // the page says more than its items
			it := Item{ID: p, Kind: cmp.Or(kindIn(s), kindText), Path: p}
			if own != "" {
				it.ID, it.Kind = own, found[own].kind
			}
			out = append(out, Edit{Item: it, Was: strings.Join(a, "\n"), Now: strings.Join(b, "\n")})
		}
		return out
	}
	if own != "" {
		return []Edit{{Item: Item{ID: own, Kind: found[own].kind, Path: p}, Was: was, Now: now}}
	}
	kind := cmp.Or(kindIn(s), kindText)
	if kind == kindText && path.Ext(p) != ".md" && !slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Tests != "" }) {
		kind = ""
	}
	return []Edit{{Item: Item{ID: p, Kind: kind, Path: p}, Was: was, Now: now}}
}

// outside gives the lines of a page that stand in none of its items. items are the IDs and the texts of these, in turn.
func outside(text string, items []string) []string {
	head, body := cutFront(lf(text))
	var out []string
	for _, l := range append(strings.Split(head, "\n"), blocks(body)...) {
		t := strings.Join(strings.Fields(strings.TrimLeft(l, " \t>#*|+-")), " ")
		mine := t == ""
		for i := 0; i+1 < len(items); i += 2 {
			mine = mine || strings.HasPrefix(t, items[i]) && wordIn(t, items[i]) || strings.Contains(strings.Join(strings.Fields(items[i+1]), " "), t)
		}
		if !mine {
			out = append(out, l)
		}
	}
	return out
}

// without gives the lines a that are not in b.
func without(a, b []string) []string {
	return slices.DeleteFunc(slices.Clone(a), func(l string) bool { return slices.Contains(b, l) })
}

// carries names the checkpoint whose word a checkpoint of the gate carries on: the newest with a word of its own, or the yes to it.
func carries(g sio.VersionControl, gate Step) (string, error) {
	cs, _, err := g.Trailed("HEAD", vc.TrailerStep)
	var word *sio.Commit
	for _, c := range vc.Marks(cs) {
		if id := c.Trailers.Get(vc.TrailerStep); id != gate.ID && !slices.Contains(gate.RenamedFrom, id) || c.Trailers.Get(wstate.TrailerReview) != "" {
			continue
		}
		same := func(key string) bool { return c.Trailers.Get(key) == word.Trailers.Get(key) }
		if word != nil && !(same(vc.TrailerInputs) && same(vc.TrailerOutput)) {
			break
		}
		b, ok := wstate.BlessIn(c)
		if ok = ok && b.Own(); word == nil || ok {
			word = &c
		}
		if ok { // the yes itself, and no copy of its evidence that another branch brought again
			break
		}
	}
	if word == nil {
		return "", err
	}
	return wstate.CarriesOn(word.ID), err
}

// Late is the review of a gate after a late change.
type Late struct {
	Gate Step
	Review
}

// Carry writes that what was said of the gate stands for the text of now, which SE checked alone (F37.e), and gives the line
// that says so.
func (l Late) Carry(x sio.IO, model []Step) (string, *cli.Answer) {
	ts, err := trailers(x, model, l.Gate)
	if err == nil {
		var on string
		if on, err = carries(x.VCS, l.Gate); err == nil {
			_, err = x.VCS.CommitEmpty(l.Gate.ID+": "+l.Says(), append(ts, sio.Trailer{Key: wstate.TrailerReview, Value: l.Says() + on}))
		}
	}
	if err != nil {
		a := cli.Fail(errid.VcGit, "cannot write that the checks were enough for "+l.Gate.ID+" ("+err.Error()+")", "se "+l.Gate.ID)
		return "", &a
	}
	return l.Gate.ID + ": no new review, " + l.Why, nil
}
