package state

import (
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/process"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file knows which steps the person saw (F8.c). SE shows each step of the first chapters in the chat as it ends, and nothing waits for
// them. What they saw stands in a line of the next checkpoint, so another machine knows it too: "SE-Seen: 2.1 3f2a91bc".

// TextMark names the text of the step as it is now, in eight signs.
func TextMark(x sio.IO, s Step) (string, error) {
	h, err := wstate.OutputHash(workStep(s), wstate.InGit(x.VCS, x.Files))
	return h[:min(8, len(h))], err
}

// Seen gives the texts that the person saw, each as the step and its TextMark, from the checkpoints.
func Seen(g sio.VersionControl) (map[string]bool, error) {
	cs, _, err := g.Trailed("HEAD", vc.TrailerSeen)
	out := map[string]bool{}
	for _, c := range cs {
		for _, t := range c.Trailers {
			if t.Key == vc.TrailerSeen {
				out[t.Value] = true
			}
		}
	}
	return out, err
}

// unseen gives the steps that are shown to the person, are done, and that they did not see as they are now. The yes to the gate of the
// chapter takes them all.
func unseen(x sio.IO, st Status) ([]string, error) {
	var shown []Step
	for _, s := range st.Model {
		passed := slices.ContainsFunc(st.Model, func(g Step) bool { return g.Gate && g.Chapter == s.Chapter && st.Gate[g.ID] == wstate.GatePassed })
		if s.End == process.EndShown && slices.Contains(st.Done, s.ID) && !passed {
			shown = append(shown, s)
		}
	}
	if len(shown) == 0 {
		return nil, nil
	}
	seen, err := Seen(x.VCS)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, s := range shown {
		mark, err := TextMark(x, s)
		if err != nil {
			return nil, err
		}
		if seen[s.ID+" "+mark] {
			continue
		}
		if took, err := takenWith(x, st.Model, s); err != nil {
			return nil, err
		} else if !took {
			out = append(out, s.ID)
		}
	}
	return out, nil
}

// takenWith says whether the last yes of the person to the gate of the chapter took the step with this text: a later change of another step
// does not make it new to them.
func takenWith(x sio.IO, model []Step, s Step) (bool, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return false, err
	}
	marks := vc.Marks(cs)
	for i, c := range marks {
		b, ok := wstate.BlessIn(c)
		if !ok || !b.Own() || !slices.ContainsFunc(model, func(g Step) bool { return g.Gate && g.Chapter == s.Chapter && g.ID == c.Trailers.Get(vc.TrailerStep) }) {
			continue
		}
		since, err := x.VCS.Changed(c.ID)
		return wstate.SameCommit(marks, i, s.isOf) && !slices.ContainsFunc(since, s.owned), err
	}
	return false, nil
}

// Written stands in the first line of a step that is shown.
const Written = " is written. Nothing waits for you; say it when something is wrong."

// shownLeast is how many words a step that was shown has at least between its first line and its mark.
const shownLeast = 2

// seenForm is the end of the text of a step that SE shows (SeenMark).
var seenForm = regexp.MustCompile(`\(step (\S+), text ([0-9a-f]{8})\)`)

// SeenMark ends the text of a step for the chat, so that SE finds it in the record of the session.
func SeenMark(s Step, mark string) string { return "(step " + s.ID + ", text " + mark + ")" }

// SeenInChat gives the texts of steps that the agent showed in this chat before the person typed something, as Seen has them.
func SeenInChat(x sio.IO) []string {
	chat := x.Harness.Caller(x.Env).Chat
	entries, err := x.Harness.Transcript(chat)
	if chat == "" || err != nil {
		return nil
	}
	var out, shown []string
	for _, m := range harness.Messages(entries, chat) {
		switch m.Who {
		case harness.Agent:
			from := 0
			for _, at := range seenForm.FindAllStringSubmatchIndex(m.Text, -1) { // the mark alone shows nothing: its text stands before it
				id, before := m.Text[at[2]:at[3]], m.Text[from:at[0]]
				if _, text, ok := strings.Cut(before, Written); ok && strings.Contains(before, id) && len(strings.Fields(text)) > shownLeast {
					shown = append(shown, id+" "+m.Text[at[4]:at[5]])
				}
				from = at[1]
			}
		case harness.Person:
			for _, s := range shown {
				if !slices.Contains(out, s) {
					out = append(out, s)
				}
			}
			shown = nil
		}
	}
	return out
}

// newlySeen gives those of SeenInChat that no checkpoint names yet.
func newlySeen(x sio.IO) []string {
	now := SeenInChat(x)
	if len(now) == 0 {
		return nil
	}
	old, err := Seen(x.VCS)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(now, func(s string) bool { return old[s] })
}
