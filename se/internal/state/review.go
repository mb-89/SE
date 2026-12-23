package state

import (
	"cmp"
	"errors"
	"path"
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
// blessed. A checkpoint with a reason (se step done of an older SE) is no review. false for a gate that has none.
func Base(g sio.VersionControl, gate Step) (string, bool, error) {
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return "", false, nil
	}
	cs, _, err := g.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return "", false, err
	}
	for _, c := range vc.Marks(cs) {
		if id := c.Trailers.Get(vc.TrailerStep); (id == gate.ID || slices.Contains(gate.RenamedFrom, id)) && c.Trailers.Get(wstate.TrailerReview) == "" && c.Trailers.Get(trailerReason) == "" {
			return c.ID, true, nil
		}
	}
	return "", false, nil
}

// ReviewOf gives the review of the gate for the files as they are now; false for a gate with no report yet, and for one whose
// report says failed.
func ReviewOf(x sio.IO, model []Step, gate Step, trace Items) (Review, bool, error) {
	base, ok, err := Base(x.VCS, gate)
	if err != nil || !ok {
		return Review{}, false, err
	}
	if p, _, err := wstate.Proposal(gate.Holds, x.Files); err != nil || p.Word == wstate.Failed { // it failed: the whole chapter again
		return Review{}, false, err
	}
	r := Review{Base: base}
	files, err := x.VCS.Changed(base)
	if err != nil {
		return Review{}, false, err
	}
	of := ChapterSteps(model, gate)
	for _, p := range files {
		s, ok := Owner(of, p)
		if !ok {
			continue
		}
		was, err := x.VCS.Show(base, p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return Review{}, false, err
		}
		now, err := x.Files.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return Review{}, false, err
		}
		if same(string(was), string(now)) {
			continue
		}
		r.Paths, r.Edits = append(r.Paths, p), append(r.Edits, edits(s, p, string(was), string(now))...)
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

// same says whether two texts have the same words: a new layout is no change.
func same(a, b string) bool { return slices.Equal(strings.Fields(a), strings.Fields(b)) }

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
		if !same(h.was, h.now) && (id != own || len(order) == 1) {
			out = append(out, Edit{Item: Item{ID: id, Kind: h.kind, Path: p}, Was: h.was, Now: h.now})
		}
	}
	if len(out) > 0 {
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
		_, err = x.VCS.CommitEmpty(l.Gate.ID+": "+l.Says(), append(ts, sio.Trailer{Key: wstate.TrailerReview, Value: l.Says()}))
	}
	if err != nil {
		a := cli.Fail(errid.VcGit, "cannot write that the checks were enough for "+l.Gate.ID+" ("+err.Error()+")", "se "+l.Gate.ID)
		return "", &a
	}
	return l.Gate.ID + ": no new review, " + l.Why, nil
}

// Item is one node of the trace (C30): its id, kind, gate (a decision only), file and the ids it rests on, a part of an item
// as it names it (F1.a). A code file and a test are items too.
type Item struct {
	ID, Kind, Gate, Path string
	Title, State, Reason string // State is "backlogged" for an item in the backlog, with its Reason
	Traces               []string
}

// Items gives the trace of the project (E6, C30).
type Items func(x sio.IO) ([]Item, error)

// partOf gives the item and the letter of a part of it: F1 and a for F1.a, "" for any other ID.
func partOf(id string) (whole, letter string) {
	if len(id) < 3 || id[len(id)-1] < 'a' || id[len(id)-1] > 'z' {
		return "", ""
	}
	whole, letter = id[:len(id)-1], id[len(id)-1:]
	whole = strings.TrimSuffix(whole, ".")
	if last := whole[len(whole)-1]; last < '0' || last > '9' {
		return "", ""
	}
	return whole, letter
}

// suspects gives the items to rework, those that rest on a changed item, and the items to check, all that rest on these, to
// the end of the trace. A changed item is in neither. A change of a part of an item (F1.a) reaches what rests on that part
// or on the whole.
func suspects(changed []string, all []Item) (rework, check map[string]bool) {
	rework, check = map[string]bool{}, map[string]bool{}
	is := map[string]bool{}
	below := map[string][]string{} // an ID as the items name it -> the items that rest on it
	for _, it := range all {
		is[it.ID] = true
	}
	for _, it := range all {
		for _, on := range it.Traces {
			below[on] = append(below[on], it.ID)
			if w, _ := partOf(on); w != "" && !is[on] {
				below[w+".*"] = append(below[w+".*"], it.ID)
			}
		}
	}
	from := func(id string) []string { return slices.Concat(below[id], below[id+".*"]) }
	done := map[string]bool{}
	for _, id := range changed {
		done[id] = true
	}
	var next []string
	for _, id := range changed {
		direct := from(id)
		if w, letter := partOf(id); w != "" && !is[id] {
			direct = slices.Concat(below[w], below[w+"."+letter])
		}
		for _, on := range direct {
			if !done[on] {
				done[on], rework[on], next = true, true, append(next, on)
			}
		}
	}
	for ; len(next) > 0; next = next[1:] {
		for _, on := range from(next[0]) {
			if !done[on] {
				done[on], check[on], next = true, true, append(next, on)
			}
		}
	}
	return rework, check
}
