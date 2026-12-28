package app

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/state"
	"se/internal/vc"
	wstate "se/internal/work/state"
)

// This file hands a gate to the person (F61.d). A gate is an issue like every other: SE writes its text from the report, an agent
// hands it in with the flow tool, and the bless comes back with the merge of the branch (wstate.BlessIn). SE asks GitHub nothing.
// A project without the flow tool has no issues: there the person answers in the chat, or y in a terminal of their own (blessHere).

// ownTerminal says whether a person typed the command in a terminal of their own: no agent, and nothing inside or below a session.
func ownTerminal(x sio.IO, t cli.Term) bool {
	return state.OwnTerminal(x, t)
}

// issuePath is the file with the text of the issue. It stays on this machine.
func issuePath(id string) string { return ".se/issues/" + id + ".md" }

// issueID gives the ID of the next issue of the gate s: its name, and a name with a number once that is used up, as gate-6.2. The flow tool
// gives each ID, and each branch work/<ID>, to one issue only. A name is used up by a bless, and by each report of the gate that the default
// branch has at ref ("" for none): its issue may have been merged by hand, with no yes. A gap in the numbers does no harm.
func issueID(x sio.IO, s state.Step, ref string) (string, error) {
	cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
	if err != nil {
		return "", err
	}
	blessed := map[string]bool{}
	for _, c := range vc.Marks(cs) {
		if b, ok := wstate.BlessIn(c); ok && c.Trailers.Get(vc.TrailerStep) == s.ID {
			blessed[b.Issue] = true
		}
	}
	used := len(blessed)
	if ref != "" {
		if cs, _, err = x.VCS.Trailed(ref, vc.TrailerStep); err != nil {
			return "", err
		}
		there := map[string]bool{}
		for _, c := range vc.Marks(cs) {
			if t := c.Trailers; t.Get(vc.TrailerStep) == s.ID {
				there[t.Get(vc.TrailerInputs)+" "+t.Get(vc.TrailerOutput)] = true
			}
		}
		if len(there) == 0 { // a squash by hand can lose the checkpoints, and has the report
			files, err := x.VCS.Files(ref)
			if err != nil {
				return "", err
			}
			if slices.ContainsFunc(files, func(p string) bool { return wstate.OwnerOf(s.Owns, p) != "" }) {
				there[""] = true
			}
		}
		used = max(used, len(there))
	}
	if used == 0 {
		return s.ID, nil
	}
	return s.ID + "." + strconv.Itoa(used+1), nil
}

// onRemote gives the default branch as the remote has it now, "" where there is none; unseen says why the last known state counts.
func onRemote(x sio.IO) (ref string, unseen error) {
	def, remote, err := x.VCS.DefaultBranch()
	if err != nil || remote == "" {
		return "", nil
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
			return cli.Result(s.ID+": ready for the person, and "+ref+" has all of it already, with no yes on record: a merge by hand gives none. The flow tool takes no branch without a difference.").
				Warn("no issue can be handed in for "+s.ID+" now", "write into the gate preparation why it is handed in again, end it with se "+prep+", and run se "+s.ID+" again: SE's own checks are enough, and the issue gets a new name")
		}
	}
	id, err := issueID(x, s, ref)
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
		toIssues(p.points) + "only their own press on Bless on that issue passes " + s.ID + ", and no yes that an agent writes down; it comes back with the merge of the branch; a send back is work on this branch")
	if unseen != nil {
		done = done.Warn("the remote was not reached ("+unseen.Error()+"), so the name "+id+" follows from what this clone knew before", "when the flow tool says that the name is used up, run se "+s.ID+" again with the remote in reach")
	}
	return done
}

// standsOn names the work that is done behind the gate, for the person who says no: nothing of it is undone. "" for none.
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
func toIssues(points []msg.OpenPoint) string {
	var out []string
	for _, p := range points {
		if strings.Contains(p.Disposition, "#") {
			out = append(out, p.ID+" into "+p.Disposition+" ("+p.Point+")")
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "write each point into its issue, which does not know of it: " + strings.Join(out, ", ") + "\n"
}

// byWeight gives the points in the order of how much they matter, the most first.
func byWeight(points []msg.OpenPoint) []msg.OpenPoint {
	weight := map[string]int{"high": 0, "medium": 1, "low": 2}
	out := slices.Clone(points)
	slices.SortStableFunc(out, func(a, b msg.OpenPoint) int { return weight[a.Criticality] - weight[b.Criticality] })
	return out
}

// blessHere asks the person for their bless of the gate s, in a terminal of their own or in the chat (chatYes). The yes writes the lines that the merge of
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
		text += "\n\n" + q.line()
		yes, doubt := chatYes(x, p.is, q)
		if yes {
			return state.BlessStep(x, s.ID, vc.ByWords)
		}
		if doubt != "" {
			doubt = ": " + doubt
		}
		return cli.Result(s.ID+": ready for the person; "+none+". Send them this text in the chat, as the end of your message and word for word:\n\n"+text+"\n\n"+toIssues(p.points)+
			"After their answer run se "+s.ID+" again: SE looks for it in the chat itself. The work goes on behind this gate, and what stands on it is provisional until their yes.").
			Warn("only the person passes "+s.ID+doubt, fmt.Sprintf("the person types yes %s in the chat, or se %s in a terminal of their own and answers y", q.number, s.ID)+state.Caller(x).Below())
	}
	if !t.Confirm(text + "\n\nBless this gate?") {
		return cli.Result("no bless: " + s.ID + " waits; tell the agent what to change" + standsOn(x, s.ID))
	}
	return state.BlessStep(x, s.ID, vc.ByPerson)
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
