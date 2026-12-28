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

// This file sizes the review of a late change (F37.e, F61.f). A gate is compared with the text that the person passed. What the change touches decides how much a reviewer reads: nothing, the change, or the chapter.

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
	To        string // the checkpoint of the gate preparation that handed it over; "" for none yet
	Edits     []Edit
	Paths     []string // the changed files
	Touched   []string // the files with what the change touches
}

// whole and changeOnly begin the words of a review.
const (
	whole      = "review of the whole chapter, "
	changeOnly = "review of the change only, "
)

// Says names the review in words: "review of the change only, F12 changed since the last passed gate".
func (r Review) Says() string {
	return map[string]string{SizeTools: "checks only, ", SizeDelta: changeOnly, SizeFull: whole}[r.Size] + r.Why
}

// Part is the heading of the part of the report about the change alone.
// It names both ends, so a report on an older text is seen.
func (r Review) Part() string { return "Change since " + short(r.Base) + " up to " + short(r.To) }

func short(id string) string { return id[:min(7, len(id))] }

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

// Base gives the commit on which the gate was last reviewed: the newest checkpoint of its report, or the merge that brought it in
// blessed. A checkpoint with a reason (se step done of an older SE) is no review. false for a gate that has none, and for one whose
// review stands in one commit with a newer checkpoint of its chapter: a squash took the review and the later change together, so the text
// that was reviewed is nowhere. The same holds where the report that is committed is none that a checkpoint names, and where a checkpoint rests
// on one that is gone: then nobody knows what the last review said.
func Base(g sio.VersionControl, gate Step, chapter ...Step) (string, bool, error) {
	c, ok, err := newest(g, gate, chapter, func(sio.Commit) bool { return true })
	return c.ID, ok, err
}

// passedAt gives the commit with the last yes of the person to the gate; false as Base.
func passedAt(g sio.VersionControl, gate Step, chapter ...Step) (string, bool, error) {
	c, ok, err := newest(g, gate, chapter, func(c sio.Commit) bool { b, ok := wstate.BlessIn(c); return ok && b.Own() })
	return c.ID, ok, err
}

// newest gives the newest review of the gate that is as is asks.
func newest(g sio.VersionControl, gate Step, chapter []Step, is func(sio.Commit) bool) (sio.Commit, bool, error) {
	none := sio.Commit{}
	if _, err := g.Head("HEAD"); errors.Is(err, sio.ErrNotFound) {
		return none, false, nil
	}
	cs, _, err := g.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return none, false, err
	}
	marks := vc.Marks(cs)
	if ok, err := explained(g, gate, marks); err != nil || !ok {
		return none, false, err
	}
	later := map[string]bool{} // the commits with a checkpoint of the chapter that is newer than each review met so far
	for i, c := range marks {
		id := c.Trailers.Get(vc.TrailerStep)
		if gate.isOf(c) && adrift(c, gate, marks[i+1:]) {
			return none, false, nil
		}
		if gate.isOf(c) && !wstate.ChecksOnly(c) && c.Trailers.Get(trailerReason) == "" && is(c) {
			return c, !later[c.ID], nil
		}
		if slices.Contains(gate.Inputs, id) || slices.ContainsFunc(chapter, func(s Step) bool { return s.ID == id }) {
			later[c.ID] = true
		}
	}
	return none, false, nil
}

// isOf says whether the checkpoint is one of the step.
func (s Step) isOf(c sio.Commit) bool {
	id := c.Trailers.Get(vc.TrailerStep)
	return id == s.ID || slices.Contains(s.RenamedFrom, id)
}

// adrift says whether the checkpoint c of the gate rests on a commit (wstate.StandsOn) that is not among the older ones.
func adrift(c sio.Commit, gate Step, older []sio.Commit) bool {
	on := wstate.StandsOn(c)
	return on != "" && !gate.has(older, on)
}

// has says whether one of the checkpoints of the step is the commit.
func (s Step) has(marks []sio.Commit, id string) bool {
	return slices.ContainsFunc(marks, func(o sio.Commit) bool { return s.isOf(o) && strings.HasPrefix(o.ID, id) })
}

// explained says whether the report of the gate that is committed is the one at its newest checkpoint: a squash by hand can bring another
// one, whose word nobody knows. true for a gate with no checkpoint.
func explained(g sio.VersionControl, gate Step, marks []sio.Commit) (bool, error) {
	i := slices.IndexFunc(marks, gate.isOf)
	if i < 0 {
		return true, nil
	}
	head, err := g.Head("HEAD")
	if err != nil || head.ID == marks[i].ID {
		return err == nil, err
	}
	var hash [2]string
	for n, id := range []string{head.ID, marks[i].ID} {
		f, err := wstate.AtCommit(g, id)
		if err != nil {
			return false, err
		}
		if hash[n], err = wstate.OutputHash(workStep(gate), f); err != nil {
			return false, err
		}
	}
	return hash[0] == hash[1], nil
}

// ReviewOf gives the review of the gate for the files as they are now; false where the whole chapter is due: for a gate with no report yet,
// and for one that the person never passed. SE's checks alone are enough when nothing that needs a reviewer changed since the last report. Else what
// changed since the last passed gate is reviewed, and what that change touches. What a listed fix names is made with no second review.
func ReviewOf(x sio.IO, model []Step, gate Step, trace Items) (Review, bool, error) {
	of := ChapterSteps(model, gate)
	last, ok, err := newest(x.VCS, gate, of, func(sio.Commit) bool { return true })
	if err != nil || !ok {
		return Review{}, false, err
	}
	var r Review
	if !wstate.Fails(last) { // after the word failed there is a second gate, whatever changed
		if r, err = reviewSince(x, model, gate, trace, last.ID); err != nil {
			return Review{}, false, err
		}
	}
	if r.Size != SizeTools {
		yes, ok, err := passedAt(x.VCS, gate, of...)
		if err != nil || !ok {
			return Review{}, false, err
		}
		if yes != last.ID {
			if r, err = reviewSince(x, model, gate, trace, yes); err != nil {
				return Review{}, false, err
			}
		}
		if r.Size == SizeTools { // the text is that of the last passed gate again, and a newer report is not on it
			r.Size, r.Why = SizeDelta, "the last word on it is older than the last report"
		}
	}
	r.To, err = prepared(x.VCS, gate)
	return r, err == nil, err
}

// prepared gives the newest checkpoint of the preparation of the gate, "" for none.
func prepared(g sio.VersionControl, gate Step) (string, error) {
	cs, _, err := g.Trailed("HEAD", vc.TrailerStep)
	marks := vc.Marks(cs)
	if i := slices.IndexFunc(marks, gate.prepares); i >= 0 {
		return marks[i].ID, err
	}
	return "", err
}

// prepares says whether the checkpoint is one of the preparation of the gate.
func (s Step) prepares(c sio.Commit) bool {
	return slices.Contains(s.Inputs, c.Trailers.Get(vc.TrailerStep))
}

// reviewSince sizes the review of what changed in the chapter of the gate since the commit base.
func reviewSince(x sio.IO, model []Step, gate Step, trace Items, base string) (r Review, err error) {
	r.Base = base
	if r.Paths, r.Edits, err = changedSince(x, model, gate, base); err != nil {
		return Review{}, err
	}
	if len(r.Paths) == 0 {
		r.Size, r.Why = SizeTools, "the text of the chapter is the one of the last review"
		return r, nil
	}
	fixes, err := fixesAt(x.VCS, gate, base)
	if err != nil {
		return Review{}, err
	}
	n, owns := len(r.Edits), ownsOf(model, gate)
	r.Edits = slices.DeleteFunc(r.Edits, func(e Edit) bool {
		return slices.ContainsFunc(fixes, func(f string) bool { return namedBy(f, e, owns) })
	})
	if n > 0 && len(r.Edits) == 0 {
		r.Size, r.Why = SizeTools, "only the listed fixes changed it"
		return r, nil
	}
	all, err := trace(x)
	if err != nil {
		return Review{}, err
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
			if it.Path != "" && !slices.Contains(r.Paths, it.Path) && !slices.Contains(r.Touched, it.Path) {
				r.Touched = append(r.Touched, it.Path)
			}
		}
	}
	r.Size, r.Why = sizeOf(gate, changed, touched)
	return r, nil
}

var partForm = regexp.MustCompile(`(?m)^#+[ \t]*Change since ([0-9a-f]{7}) up to ([0-9a-f]{7})\b`)

// fixesAt gives the listed fixes that the person passed the gate with in the commit; none for a commit with no yes of theirs.
func fixesAt(g sio.VersionControl, gate Step, commit string) ([]string, error) {
	yes, ok, err := passedAt(g, gate)
	if err != nil || !ok || yes != commit {
		return nil, err
	}
	f, err := wstate.AtCommit(g, commit)
	if err != nil {
		return nil, err
	}
	said, err := wstate.SaidOf(gate.Holds, f)
	return said.Fixes, err
}

// namedBy says whether the listed fix names what changed: an item by its ID, and a text with none by its file or its folder. An item that a
// change of asks for a review does not count by its file alone, for the file holds others.
func namedBy(fix string, e Edit, owns []string) bool {
	if e.ID != e.Path && reviewed(e.Kind) {
		return wordIn(fix, e.ID)
	}
	return wordIn(fix, e.ID) || e.Path != "" && placeOf(fix, e.Path, owns)
}

var readForm = regexp.MustCompile(`(?m)^[-*\s]*Read: ([0-9a-f]{7})\b`)

// ReadOlder says whether the report of the gate is on an older text than the newest preparation handed over, as its line "Read:" says. After
// a review of a change alone or SE's own checks the line is of an older review.
func ReadOlder(x sio.IO, gate Step, report string) (bool, error) {
	m := readForm.FindStringSubmatch(report)
	if m == nil || partForm.MatchString(report) {
		return false, nil
	}
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	for _, c := range vc.Marks(cs) {
		if gate.isOf(c) && wstate.ChecksOnly(c) {
			return false, err
		}
		if gate.prepares(c) {
			return !strings.HasPrefix(c.ID, m[1]), err
		}
	}
	return false, err
}

// Handed gives the newest checkpoint of the preparation of the gate, in short; "" for none.
func Handed(x sio.IO, gate Step) (string, error) {
	id, err := prepared(x.VCS, gate)
	return short(id), err
}

// ChangeSays gives what the newest preparation of the gate says of the change that a delta review was on, such as "F12 changed since the last
// passed gate"; "" where the whole chapter was reviewed.
func ChangeSays(x sio.IO, gate Step) (string, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	marks := vc.Marks(cs)
	if i := slices.IndexFunc(marks, gate.prepares); i >= 0 {
		if why, ok := strings.CutPrefix(marks[i].Trailers.Get(wstate.TrailerReview), changeOnly); ok {
			return why, err
		}
	}
	return "", err
}

// changedSince gives the files of the chapter of the gate that differ from the commit base, and each thing in them that does.
func changedSince(x sio.IO, model []Step, gate Step, base string) (paths []string, es []Edit, err error) {
	files, err := x.VCS.Changed(base)
	if err != nil {
		return nil, nil, err
	}
	of := ChapterSteps(model, gate)
	for _, p := range files {
		s, ok := Owner(of, p)
		if !ok {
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
		if (no == nil) == (err == nil) && sameFile(p, string(was), string(now)) { // a file that comes or goes is a change, an empty one too
			continue
		}
		paths, es = append(paths, p), append(es, edits(s, p, string(was), string(now))...)
	}
	return paths, es, nil
}

// wordIn says whether the text names the ID or the file as a word: F1 is not in F12.
func wordIn(text, name string) bool {
	return regexp.MustCompile(`(?:^|[^\w/-])` + regexp.QuoteMeta(name) + `(?:[^\w/-]|$)`).MatchString(text)
}

// placeOf says whether the text names the file, or a folder that has it: ch1/vision/ names what is in it. A folder above the outputs of the steps,
// which are owns, names none of them.
func placeOf(text, file string, owns []string) bool {
	for p := file; p != "" && wstate.OwnerOf(owns, p) != ""; {
		if wordIn(text, p) || wordIn(text, strings.TrimSuffix(p, "/")) {
			return true
		}
		i := strings.LastIndex(strings.TrimSuffix(p, "/"), "/")
		p = p[:i+1]
	}
	return false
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

// carries names the checkpoint whose word a checkpoint of the gate carries on, the newest with a word of its own.
func carries(g sio.VersionControl, gate Step) (string, error) {
	cs, _, err := g.Trailed("HEAD", vc.TrailerStep)
	var word *sio.Commit
	for _, c := range vc.Marks(cs) {
		if !gate.isOf(c) || wstate.ChecksOnly(c) {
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
