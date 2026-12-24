// Package late sizes the review of a late change: what the change reaches, and whether a reviewer reads nothing, the change or the chapter.
package late

import (
	"cmp"
	"errors"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/state"
	"se/internal/vc/trail"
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
	state.Item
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

// KindDecision is the kind of a decision in the trace.
const KindDecision = "decision"

// reviewed says whether a thing of the kind asks for a review when a change touches it (F37.e). One with no kind does, so
// that no review is too small.
func reviewed(kind string) bool {
	return slices.Contains([]string{"requirement", "interface", "budget", KindDecision, ""}, kind)
}

// SizeOf is the one rule for the size of a review: the whole gate when a decision of it changes, the change alone when it or
// what rests on it is a requirement, an interface, a budget or a decision, else the checks.
func SizeOf(gate state.Step, changed, touched []state.Item) (size, why string) {
	pick := func(from []state.Item, has func(state.Item) bool) []string {
		var out []string
		for _, it := range from {
			if has(it) && !slices.Contains(out, it.ID) {
				out = append(out, it.ID)
			}
		}
		return out
	}
	if ids := pick(changed, func(it state.Item) bool { return it.Kind == KindDecision && it.Gate == gate.ID }); len(ids) > 0 {
		return SizeFull, "the decision " + brief(ids) + " changed"
	}
	if ids := pick(changed, func(it state.Item) bool { return reviewed(it.Kind) }); len(ids) > 0 {
		return SizeDelta, brief(ids) + " changed since the last review"
	}
	if ids := pick(touched, func(it state.Item) bool { return reviewed(it.Kind) }); len(ids) > 0 {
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
func Base(g sio.VersionControl, gate state.Step) (sio.Commit, bool, error) {
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return sio.Commit{}, false, nil
	} else if err != nil {
		return sio.Commit{}, false, err
	}
	cs, _, err := g.Trailed("HEAD", trail.TrailerStep)
	if err != nil {
		return sio.Commit{}, false, err
	}
	for _, c := range trail.Marks(cs) {
		if id := c.Trailers.Get(trail.TrailerStep); (id == gate.ID || slices.Contains(gate.RenamedFrom, id)) && c.Trailers.Get(wstate.TrailerReview) == "" && c.Trailers.Get(wstate.TrailerReason) == "" {
			return c, true, nil
		}
	}
	return sio.Commit{}, false, nil
}

// ReviewOf gives the review of the gate for the files as they are now; false for a gate with no report yet, for one whose
// report says failed, and for one whose fixes are not blessed yet.
func ReviewOf(x sio.IO, model []state.Step, gate state.Step, trace state.Items, defined state.Definitions) (Review, bool, error) {
	last, ok, err := Base(x.VCS, gate)
	if err != nil || !ok {
		return Review{}, false, err
	}
	p, _, err := wstate.Proposal(gate.Holds, x.Files)
	if err != nil || p.Word == wstate.Failed { // it failed: the whole chapter again
		return Review{}, false, err
	}
	if _, blessed := wstate.BlessIn(last); p.Word == wstate.WithFixes && !blessed { // the change is the repair of its fixes, which the report logs: no second review
		return Review{}, false, nil
	}
	base := last.ID
	r := Review{Base: base}
	files, err := x.VCS.Changed(base)
	if err != nil {
		return Review{}, false, err
	}
	of := state.ChapterSteps(model, gate)
	for _, p := range files {
		s, ok := state.Owner(of, p)
		if !ok {
			continue
		}
		was, no := x.VCS.Show(base, p)
		if no != nil && !errors.Is(no, sio.ErrNotFound) {
			return Review{}, false, no
		}
		now, err := x.Files.Read(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return Review{}, false, err
		}
		if (no == nil) == (err == nil) && sameFile(p, string(was), string(now)) { // a file that comes or goes is a change, an empty one too
			continue
		}
		r.Paths, r.Edits = append(r.Paths, p), append(r.Edits, edits(s, p, string(was), string(now), defined)...)
	}
	if len(r.Paths) == 0 {
		r.Size, r.Why = SizeTools, "the text of the chapter is the one of the last review"
		return r, true, nil
	}
	all, err := trace(x)
	if err != nil {
		return Review{}, false, err
	}
	var changed, touched []state.Item
	var ids []string
	for i, e := range r.Edits {
		if j := slices.IndexFunc(all, func(it state.Item) bool { return it.ID == e.ID && it.Kind == KindDecision }); j >= 0 {
			r.Edits[i].Kind, r.Edits[i].Gate = KindDecision, all[j].Gate
		}
		if r.Edits[i].Kind == KindDecision {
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
	rework, check := Suspects(ids, all)
	for _, it := range all {
		if rework[it.ID] || check[it.ID] {
			touched = append(touched, it)
		}
	}
	r.Size, r.Why = SizeOf(gate, changed, touched)
	return r, true, nil
}

// kindText is the kind of a changed text or code that is no item.
const kindText = "text"

// kindIn gives the kind of what a step of SE's process writes, where the text itself does not say it; "" for another step.
func kindIn(s state.Step) string {
	return map[string]string{"3.2": "requirement", "3.3": "requirement", "5.1": KindDecision, "5.4": KindDecision, "5.6": "budget", "6.3": "interface"}[s.ID]
}

// edits gives the items that differ between the two texts of the file p of the step: the ones that the page defines, and the
// ones that the step asks for. A changed text with no changed item is one edit, named by its file. It has the kind that the
// step writes, else it is plain text; a file that is no page and no code has no kind.
func edits(s state.Step, p, was, now string, defined state.Definitions) []Edit {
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
		for _, d := range defined(p, side.text) {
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
			out = append(out, Edit{Item: state.Item{ID: id, Kind: h.kind, Path: p}, Was: h.was, Now: h.now})
		}
	}
	if len(out) > 0 {
		return out
	}
	if own != "" {
		return []Edit{{Item: state.Item{ID: own, Kind: found[own].kind, Path: p}, Was: was, Now: now}}
	}
	kind := cmp.Or(kindIn(s), kindText)
	if kind == kindText && path.Ext(p) != ".md" && !slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Tests != "" }) {
		kind = ""
	}
	return []Edit{{Item: state.Item{ID: p, Kind: kind, Path: p}, Was: was, Now: now}}
}

// Gate is a gate with its review after a late change.
type Gate struct {
	Step state.Step
	Review
}
