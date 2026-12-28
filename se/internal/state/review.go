package state

import (
	"slices"
	"strings"
)

// This file sizes the review of a change (F37.e) for the forecast of se change, and names the steps of a chapter.

// The sizes of a review.
const (
	SizeTools = "tools" // the checks of SE alone
	SizeDelta = "delta" // the change alone
	SizeFull  = "full"  // the whole chapter
)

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
		return SizeDelta, brief(ids) + " changed since the last passed gate"
	}
	if ids := pick(touched, func(it Item) bool { return reviewed(it.Kind) }); len(ids) > 0 {
		return SizeDelta, brief(ids) + " rests on what changed since the last passed gate"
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

// ChapterSteps gives the steps of the chapter that the gate closes, without the gate and its preparation, whose text is
// written anew each time.
func ChapterSteps(model []Step, gate Step) []Step {
	var out []Step
	for _, s := range model {
		read := slices.ContainsFunc(model, func(p Step) bool { return slices.Contains(gate.Inputs, p.ID) && slices.Contains(p.Inputs, s.ID) })
		if !s.Gate && !slices.Contains(gate.Inputs, s.ID) && (read && (gate.Chapter == 0 || s.Chapter == 0) || gate.Chapter > 0 && s.Chapter == gate.Chapter) { // a preparation may read an earlier chapter
			out = append(out, s)
		}
	}
	return out
}
