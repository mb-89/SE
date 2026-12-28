package app

import (
	"errors"
	"slices"
	"strings"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file brings the word failed of the person from the issue of a gate (F61.d). A yes comes with the merge of the branch. A send back merges
// nothing, so the flow tool leaves it as a commit with no file on the branch of the issue, work/<ID> on the remote, in the form of a word that the
// person says to SE itself: SE-Issue, SE-Failed with who and when, SE-Blessed-By, SE-Said with what they wrote, and the step with its evidence. SE
// fetches that branch, takes the word over into the branch of now, and asks GitHub nothing.

// sentBack looks at the issue of each gate that waits for the person, and of the last one that a merge passed, and takes a send back over. news says what it found, and unseen why it
// could not look: then SE does not know whether they said no.
func sentBack(x sio.IO) (news []string, unseen *cli.Note) {
	if state.Mode(x) != "SE" || !wstate.HasFlow(x.Files) {
		return nil, nil
	}
	remotes, err := x.VCS.Remotes()
	if err != nil || wstate.NoIssue(x.Files, remotes) != "" {
		return nil, nil
	}
	st, err := state.ReadStatus(x)
	if err != nil {
		return nil, nil
	}
	passed := "" // the last gate that a merge passed: they can take that yes back on its issue
	for _, g := range st.Model {
		if b, ok := st.Blessed[g.ID]; ok && g.Gate && b.Issue != state.NoIssue {
			passed = g.ID
		}
	}
	for _, g := range st.Model {
		waits := slices.Contains(st.HandIn, g.ID)
		if !g.Gate || !waits && g.ID != passed {
			continue
		}
		names, err := namesOf(x, g)
		if err != nil {
			return news, blind(g, err)
		}
		for _, name := range names { // unbatched: the one issue of a gate that waits
			line, err := takeOver(x, g, "work/"+name, st.Blessed[g.ID].At)
			if err != nil && !waits {
				break
			}
			if err != nil {
				return news, blind(g, err)
			}
			if line != "" {
				news = append(news, line)
				break
			}
		}
	}
	return news, unseen
}

func blind(g state.Step, err error) *cli.Note {
	return &cli.Note{Cause: "SE could not look at the issue of " + g.ID + " (" + strings.Join(strings.Fields(err.Error()), " ") + "), so it does not know whether the person sent it back",
		Remedy: "ask the person or look at the issue before you go on, or run se " + g.ID + " again with the remote in reach"}
}

// namesOf gives the names under which the report of now was handed in from this machine; the name of the gate where the list knows none.
func namesOf(x sio.IO, g state.Step) ([]string, error) {
	mark, err := state.Mark(x, g.ID)
	if err != nil {
		return nil, err
	}
	b, err := x.Files.Read(namesPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return nil, err
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if id, what, _ := strings.Cut(l, " "); what == mark && (id == g.ID || strings.HasPrefix(id, g.ID+".")) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return []string{g.ID}, nil
	}
	return out, nil
}

// takeOver brings the newest word failed on the branch of the issue that is about the report of now; "" for none. The yes of a merge that is
// here already and that the person gave later stands.
func takeOver(x sio.IO, g state.Step, branch string, yes time.Time) (string, error) {
	if err := x.VCS.Fetch("origin", branch); errors.Is(err, sio.ErrNotFound) {
		return "", nil // not handed in, or merged
	} else if err != nil {
		return "", err
	}
	cs, _, err := x.VCS.Trailed("origin/"+branch, vc.TrailerStep)
	if err != nil {
		return "", err
	}
	output, err := state.OutputAt(x.VCS, "HEAD", g)
	if err != nil {
		return "", err
	}
	for _, c := range vc.Marks(cs) {
		w, ok := wstate.FailIn(c)
		if !ok || c.Trailers.Get(vc.TrailerStep) != g.ID || c.Trailers.Get(vc.TrailerOutput) != output || !w.At.After(yes) {
			continue
		}
		if !w.Own() {
			return g.ID + ": its issue was sent back, and nothing there says that the person did it (" + vc.TrailerBlessedBy + ": " + vc.ByPerson + "), so it is no word of theirs; ask them", nil
		}
		if _, err := x.VCS.CommitEmpty(g.ID+": "+wstate.Failed+", sent back on its issue", c.Trailers); err != nil {
			return "", err
		}
		return g.ID + ": " + w.By + " sent it back on its issue: " + wstate.SaysFailed, nil
	}
	return "", nil
}

// looks gives what SE does before it asks another part for the answer of a request: se next first takes over what the person said on an issue.
func looks(x sio.IO) map[string]func() []string {
	return map[string]func() []string{nextName: func() []string {
		news, unseen := sentBack(x)
		if len(news) > 0 {
			derived(x)
		}
		if unseen != nil {
			news = append(news, "warning: "+unseen.Cause+"; remedy: "+unseen.Remedy)
		}
		return news
	}}
}
