package app

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file hands a gate to the person (F61.d). A gate is an issue like every other: SE writes its text from the report, an agent
// hands it in with the flow tool, and the bless comes back with the merge of the branch (wstate.BlessIn). SE asks GitHub nothing.
// A project without the flow tool has no issues: there the person answers in the chat, or in a terminal of their own (blessHere).

// ownTerminal says whether a person typed the command in a terminal of their own: no agent, and nothing inside or below a session.
func ownTerminal(x sio.IO, t cli.Term) bool {
	return state.OwnTerminal(x, t)
}

// issuePath is the file with the text of the issue. It stays on this machine.
func issuePath(id string) string { return ".se/issues/" + id + ".md" }

// namesPath keeps which name each hand-in of a gate got, on this machine: "gate-6.2 <the evidence>".
const namesPath = ".se/issues/names.txt"

// issueID gives the ID of the next issue of the gate s: its name, and a name with a number once that is used up, as gate-6.2. The flow tool
// gives each ID, and each branch work/<ID>, to one issue only. A name is used up once the default branch, at ref ("" for none), has what was
// handed in under it, with a yes or without one; until then the gate keeps it, also after a send back. evidence is that of now. A gap in the
// numbers does no harm.
func issueID(x sio.IO, s state.Step, ref, evidence string) (string, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return "", err
	}
	there, err := broughtTo(x, s, ref)
	if err != nil {
		return "", err
	}
	blessed := map[string]bool{}
	for _, c := range vc.Marks(cs) {
		if b, ok := wstate.BlessIn(c); ok && c.Trailers.Get(vc.TrailerStep) == s.ID {
			blessed[b.Issue] = true
			there.marks[c.Trailers.Get(vc.TrailerInputs)+" "+c.Trailers.Get(vc.TrailerOutput)] = true
		}
	}
	b, err := x.Files.Read(namesPath)
	if err != nil && !errors.Is(err, sio.ErrNotFound) {
		return "", err
	}
	last, taken := "", false
	for _, l := range strings.Split(string(b), "\n") {
		id, what, _ := strings.Cut(l, " ")
		if id != s.ID && !strings.HasPrefix(id, s.ID+".") {
			continue
		}
		if id != last {
			last, taken = id, false
		}
		taken = taken || there.has(what)
	}
	id := last
	if last == "" || taken {
		n := max(len(blessed), there.count()) + 1
		if taken { // never a name of before
			n = max(n, number(last, s.ID)+1)
		}
		if id = nameOf(s.ID, n); last == "" && ref != "" { // a new clone: the branch of the open issue is on the remote
			if id, err = waiting(x, s, ref, n, there); err != nil {
				return "", err
			}
		}
	}
	if l := id + " " + evidence + "\n"; !strings.Contains("\n"+string(b), "\n"+l) {
		return id, x.Files.Write(namesPath, append(b, l...), process.ModuleName)
	}
	return id, nil
}

// nameOf gives the n-th name of the gate, counted from 1.
func nameOf(gate string, n int) string {
	if n < 2 {
		return gate
	}
	return gate + "." + strconv.Itoa(n)
}

// waiting gives the name whose branch is on the remote, holds a report of the gate that the default branch does not have, and is a part of this
// branch: its issue waits. Else the n-th name.
func waiting(x sio.IO, s state.Step, ref string, n int, there brought) (string, error) {
	remote, _, _ := strings.Cut(ref, "/")
	for k := n; k > 0; k-- { // unbatched: few names, and only in a clone that knows none
		branch := "work/" + nameOf(s.ID, k)
		if x.VCS.Fetch(remote, branch) != nil {
			continue
		}
		own, err := x.VCS.Log("HEAD.." + remote + "/" + branch)
		if err != nil || len(own) > 0 {
			continue
		}
		cs, _, err := x.VCS.Trailed(remote+"/"+branch, vc.TrailerStep)
		if err != nil {
			return "", err
		}
		for _, c := range vc.Marks(cs) {
			if t := c.Trailers; t.Get(vc.TrailerStep) == s.ID {
				if !there.has(t.Get(vc.TrailerInputs) + " " + t.Get(vc.TrailerOutput)) {
					return nameOf(s.ID, k), nil
				}
				break
			}
		}
	}
	return nameOf(s.ID, n), nil
}

// number gives the number in the name of an issue of the gate, 1 for its first.
func number(id, gate string) int {
	n, err := strconv.Atoi(strings.TrimPrefix(id, gate+"."))
	if err != nil {
		return 1
	}
	return n
}

// brought is what a branch has of the reports of a gate: the evidence at each checkpoint, and the text at each commit that changed it. A
// squash by hand can lose the checkpoints, and has the text.
type brought struct{ marks, outputs, texts map[string]bool }

// broughtTo looks at the branch at ref; nothing for "".
func broughtTo(x sio.IO, s state.Step, ref string) (brought, error) {
	b := brought{map[string]bool{}, map[string]bool{}, map[string]bool{}}
	if ref == "" {
		return b, nil
	}
	cs, _, err := x.VCS.Trailed(ref, vc.TrailerStep)
	if err != nil {
		return b, err
	}
	for _, c := range vc.Marks(cs) {
		if t := c.Trailers; t.Get(vc.TrailerStep) == s.ID {
			b.marks[t.Get(vc.TrailerInputs)+" "+t.Get(vc.TrailerOutput)], b.outputs[t.Get(vc.TrailerOutput)] = true, true
		}
	}
	if cs, err = x.VCS.Log(ref); err != nil {
		return b, err
	}
	for _, c := range cs { // unbatched: the few commits that changed the report
		if !slices.ContainsFunc(c.Files, func(p string) bool { return wstate.OwnerOf(s.Owns, p) != "" }) {
			continue
		}
		h, err := state.OutputAt(x.VCS, c.ID, s)
		if err != nil {
			return b, err
		}
		b.texts[h] = true
	}
	return b, nil
}

// has says whether what was handed in with the evidence is there.
func (b brought) has(evidence string) bool {
	_, out, _ := strings.Cut(evidence, " ")
	return b.marks[evidence] || b.texts[out] && !b.outputs[out]
}

func (b brought) count() int { return max(len(b.marks), len(b.texts)) }

// onRemote gives the default branch as the remote has it now, "" where there is none; unseen says why the last known state counts.
func onRemote(x sio.IO) (ref string, unseen error) {
	def, remote, err := x.VCS.DefaultBranch()
	if err != nil || remote == "" {
		return "", err
	}
	unseen = x.VCS.Fetch(remote, def)
	if ref = remote + "/" + def; !known(x, ref) {
		return "", unseen
	}
	return ref, unseen
}

func known(x sio.IO, ref string) bool { _, err := x.VCS.Tip(ref); return err == nil }

// different says whether the work since ref changes a file there. After a merge by hand, or a rebase, each text is there already, and the
// flow tool takes no such branch.
func different(x sio.IO, ref string) (bool, error) {
	cs, err := x.VCS.Log(ref + "..HEAD")
	if err != nil {
		return false, err
	}
	seen := map[string]bool{}
	for _, c := range cs { // unbatched: the files of one branch, and the first that differs ends it
		for _, p := range c.Files {
			if seen[p] {
				continue
			}
			seen[p] = true
			mine, no := x.VCS.Show("HEAD", p)
			there, none := x.VCS.Show(ref, p)
			if (no == nil) != (none == nil) || !bytes.Equal(mine, there) {
				return true, nil
			}
		}
	}
	return false, nil
}

// handIn brings the gate s to the person: as an issue where one can carry their yes, else with the text for the chat and their yes in a
// terminal of their own.
func handIn(x sio.IO, s state.Step, t cli.Term) cli.Answer {
	if !s.Gate {
		return askStep(x, s, t)
	}
	remotes, err := x.VCS.Remotes()
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read the remotes ("+err.Error()+")", "se "+s.ID+" again")
	}
	p, err := pageOf(x, s)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot write what the person decides on at "+s.ID+" ("+why(err)+")", "se "+s.ID+" again")
	}
	if none := wstate.NoIssue(x.Files, remotes); none != "" {
		return blessHere(x, s, p, none, t)
	}
	ref, unseen := onRemote(x)
	if ref != "" {
		if new, err := different(x, ref); err != nil {
			return cli.Fail(errid.VcGit, "cannot compare the branch with "+ref+" ("+err.Error()+")", "se "+s.ID+" again")
		} else if !new {
			prep := strings.Join(s.Inputs, ", ")
			return cli.Result(s.ID+": ready for the person, and "+ref+" has all of it already, with no yes on record: the merge of another issue, or one by hand, brought it there. The flow tool takes no branch without a difference.").
				Warn("no new issue can be handed in for "+s.ID+" now", "is an issue of "+s.ID+" still open, and its branch as it was? Then their Bless there is enough, and there is nothing to do. Else write into the gate preparation why it is handed in again, end it with se "+prep+", and run se "+s.ID+" again: SE's own checks are enough, the issue gets a new name, and an older open one can be closed")
		}
	}
	mark, err := state.Mark(x, s.ID)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read what "+s.ID+" stands on ("+err.Error()+")", "se "+s.ID+" again")
	}
	id, err := issueID(x, s, ref, mark)
	if err == nil {
		err = x.Files.Write(issuePath(id), []byte(p.issue(id, s.ID, cmp.Or(s.Name, "The gate of the chapter"), x.Clock.Now())), process.ModuleName)
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write the text of the issue of "+s.ID+" ("+err.Error()+")", "se "+s.ID+" again")
	}
	branch, err := x.VCS.Branch()
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot read the branch ("+err.Error()+")", "se "+s.ID+" again")
	}
	done := cli.Result(s.ID + ": ready for the person, as an issue; its text is in " + issuePath(id) + "\n" +
		"hand it in: git push origin " + branch + ":work/" + id + ", then new step " + issuePath(id) + " with the flow tool\n" +
		toIssues(p.points) + "only their own press on Bless on that issue passes " + s.ID + ", and no yes that an agent writes down; it comes back with the merge of the branch; a send back is the word failed: a new preparation on this branch, and then a second gate")
	if unseen != nil {
		done = done.Warn("the remote was not reached ("+unseen.Error()+"), so the name "+id+" follows from what this clone knew before", "when the flow tool says that the name is used up, run se "+s.ID+" again with the remote in reach")
	}
	return done
}

// standsOn names the work that is done behind the gate, for the person who says failed: nothing of it is undone. "" for none.
func standsOn(x sio.IO, gate string) string {
	st, err := state.ReadStatus(x)
	if err != nil {
		return ""
	}
	if ids := st.StandsOn(gate); len(ids) > 0 {
		return "\nthis work stands on " + gate + " and stays as it is until the chapter changes: " + st.Ranges(ids)
	}
	return ""
}

// toIssues names each point that goes to an issue, a line for the agent: SE asks GitHub nothing, so that issue does not know of it
// (PS2.12). "" for none.
func toIssues(points []wstate.Point) string {
	var out []string
	for _, p := range points {
		if strings.Contains(p.Where, "#") {
			out = append(out, p.ID+" into "+p.Where+" ("+p.Point+")")
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "write each point into its issue, which does not know of it: " + strings.Join(out, ", ") + "\n"
}

// byWeight gives the points in the order of how much they matter, the most first.
func byWeight(points []wstate.Point) []wstate.Point {
	weight := map[string]int{"H": 0, "M": 1, "L": 2}
	of := func(p wstate.Point) int { return weight[p.Impact]*3 + weight[p.Difficulty] }
	out := slices.Clone(points)
	slices.SortStableFunc(out, func(a, b wstate.Point) int { return of(a) - of(b) })
	return out
}

// blessHere asks the person for their verdict on the gate s, in a terminal of their own or in the chat (chatWord). Their word writes the lines that the merge of
// a blessed issue has. An agent, and a person who types inside a session, get the text for the chat, and the answer that the gate waits. none says
// why no issue carries the yes.
func blessHere(x sio.IO, s state.Step, p page, none string, t cli.Term) cli.Answer {
	text := p.text()
	if !ownTerminal(x, t) {
		mark, err := state.Mark(x, s.ID)
		if err != nil {
			return cli.Fail(errid.StateRead, "cannot read what "+s.ID+" stands on ("+err.Error()+")", "se "+s.ID+" again")
		}
		q := askOf(s, mark)
		if deaf := unheard(x); deaf != "" { // a number would ask for a yes that nobody sees
			return cli.Result(s.ID+": ready for the person; "+none+". Send them this text in the chat, as the end of your message and word for word:\n\n"+text+"\n\n"+q.typed()+"\n\n"+
				p.forAgent()+toIssues(p.points)+"The work goes on behind this gate, and what stands on it is provisional until their verdict.").
				Warn("only the person passes "+s.ID+", and a verdict in this chat is not seen: "+deaf, fmt.Sprintf("the person types se %s in a terminal of their own and answers yes or no", s.ID)+state.Caller(x).Below())
		}
		word, doubt := chatWord(x, text, q)
		text += "\n\n" + q.line()
		switch word {
		case "yes":
			return taken(state.BlessStep(x, s.ID, vc.ByWords), vc.ByWords, chapterName(s)+" is passed", opensAgain)
		case "no":
			return saysFailed(x, s, vc.ByWords)
		}
		if doubt != "" {
			doubt = ": " + doubt
		}
		return cli.Result(s.ID+": ready for the person; "+none+". Send them this text in the chat, as the end of your message and word for word:\n\n"+text+"\n\n"+p.forAgent()+toIssues(p.points)+
			"After their answer run se "+s.ID+" again: SE looks for it in the chat itself. The work goes on behind this gate, and what stands on it is provisional until their verdict.").
			Warn("only the person passes "+s.ID+doubt, fmt.Sprintf("the person types yes %[1]s or no %[1]s in the chat, or se %[2]s in a terminal of their own and answers yes or no", q.number, s.ID)+state.Caller(x).Below())
	}
	switch strings.ToLower(t.Ask(text + "\n\nAll the rest is in " + p.where + "." + strings.Join(append([]string{""}, p.behind...), "\n- ") +
		"\n\nyes passes it, no says failed, and anything else leaves it open:")) {
	case "y", "yes":
		return taken(state.BlessStep(x, s.ID, vc.ByPerson), vc.ByPerson, chapterName(s)+" is passed", opensAgain)
	case "n", "no":
		return saysFailed(x, s, vc.ByPerson)
	}
	return cli.Result("no verdict: " + s.ID + " waits")
}

// opensAgain says what takes back a yes to a gate.
const opensAgain = "a change of the chapter opens it again"

// saysFailed records that the person says failed, and names what stands on the gate.
func saysFailed(x sio.IO, s state.Step, by string) cli.Answer {
	stands := standsOn(x, s.ID)
	a := state.FailStep(x, s.ID, by)
	if a.Kind == cli.Done {
		a.Result += stands
	}
	return a
}

// outputOf gives the text of what the step wrote.
func outputOf(x sio.IO, s state.Step) (string, error) {
	var out []string
	for _, p := range s.Owns {
		t, err := wstate.Text(x.Files, p)
		if err != nil {
			return "", err
		}
		out = append(out, t)
	}
	return strings.Join(out, "\n"), nil
}
