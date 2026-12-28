package app

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/vc"
)

// waitingOnIssue gives a project of the flow whose gate-5 waits on its issue, with the next chapter begun behind it, and the send back of the issue as
// the flow tool leaves it: by whom, when and with which words.
func waitingOnIssue(t *testing.T) (x sio.IO, write func(p, text string), sendsBack func(by, at, said string)) {
	t.Helper()
	x, write = gates(t, nil, true)
	g := x.VCS.(*vcs.Fake)
	far := g.InitBare("https://github.com/o/r.git")
	tip := func(ref string) string {
		t.Helper()
		id, err := g.Tip(ref)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	far.Refs["main"] = tip("main")
	write(fivesteps.Path, strings.Replace(twoGates, `"6.1": #Step & {inputs: ["5.1"]`, `"6.1": #Step & {inputs: ["gate-5"]`, 1)) // the next chapter reads from the gate
	if _, err := x.VCS.Commit("process", nil, []string{fivesteps.Path}); err != nil {
		t.Fatal(err)
	}
	overTheGate(t, x, write)
	ends(t, x, "", "gate-5", ":work/gate-5, then new step")
	write("ch6/a/a.md", "the next chapter, behind the gate")
	ends(t, x, "", "6.1", "committed")
	far.Refs["work/gate-5"] = tip("HEAD")
	return x, write, func(by, at, said string) {
		t.Helper()
		cs, _, err := g.Trailed(far.Refs["work/gate-5"], vc.TrailerStep)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(vc.Marks(cs), func(c sio.Commit) bool { return c.Trailers.Get(vc.TrailerStep) == "gate-5" })
		ts := sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#7"}, {Key: vc.TrailerFailed, Value: "kim " + at}}
		if by != "" {
			ts = append(ts, sio.Trailer{Key: vc.TrailerBlessedBy, Value: by})
		}
		ts = append(ts, sio.Trailer{Key: vc.TrailerSaid, Value: said})
		for _, k := range []string{vc.TrailerStep, vc.TrailerInputs, vc.TrailerOutput} {
			ts = append(ts, sio.Trailer{Key: k, Value: vc.Marks(cs)[i].Trailers.Get(k)})
		}
		was, err := g.Branch()
		if err != nil {
			t.Fatal(err)
		}
		if err := g.CheckoutNew("far" + at); err != nil {
			t.Fatal(err)
		}
		if far.Refs["work/gate-5"], err = g.CommitEmpty("Sent back work/gate-5", ts); err != nil {
			t.Fatal(err)
		}
		if err := g.Checkout(was); err != nil {
			t.Fatal(err)
		}
	}
}

func gateIs(t *testing.T, x sio.IO, when, want, waits string) {
	t.Helper()
	st, err := state.ReadStatus(x)
	if err != nil || st.Gate["gate-5"] != want || !strings.Contains(st.Waits["gate-5"], waits) {
		t.Errorf("%s: the gate is %q, waiting for %q, %v; want %s, %q", when, st.Gate["gate-5"], st.Waits["gate-5"], err, want, waits)
	}
}

// serves: F61.d, F64.c
// The person sends a gate back on its issue: SE finds it, with their words, at se next, se state and the gate itself. The gate failed, the next
// step is its new preparation, and the work behind it is marked. One that an agent or an older tool sent back is no word of the person.
func TestASendBackOnTheIssueFailsTheGate(t *testing.T) {
	for door, look := range map[string]func(x sio.IO) string{
		"se next":   func(x sio.IO) string { return strings.Join(looks(x)[nextName](), "\n") },
		"se state":  func(x sio.IO) string { _, out, _ := run(x, "", "state"); return out },
		"se gate-5": func(x sio.IO) string { _, out, errs := run(x, "", "gate-5"); return out + errs },
		"se 5.2":    func(x sio.IO) string { _, out, errs := run(x, "", "5.2"); return out + errs },
	} {
		x, write, sendsBack := waitingOnIssue(t)
		if out := look(x); strings.Contains(out, "sent it back") {
			t.Fatalf("%s: nobody sent it back: %s", door, out)
		}
		gateIs(t, x, door+", before", "open", "waits for the verdict of the person")
		sendsBack("session", "2026-12-24T10:00:00Z", "an agent wrote this")
		if out := look(x); door != "se 5.2" && !strings.Contains(out, "nothing there says that the person did it") {
			t.Errorf("%s: a send back by an agent: %s", door, out)
		}
		sendsBack("", "2026-12-24T10:30:00Z", "an older tool wrote this")
		look(x)
		gateIs(t, x, door+", by an agent and by an older tool", "open", "waits for the verdict of the person")

		sendsBack(vc.ByPerson, "2026-12-24T11:00:00Z", "the light is too weak")
		look(x)
		gateIs(t, x, door, "not ready", `the person says failed: a new preparation, and then a second gate; they wrote: "the light is too weak"`)
		_, out, _ := run(x, "", "state")
		for _, w := range []string{"5.2 (gate-5: the person says failed", "on the failed gate-5 stand: 6.1"} {
			if !strings.Contains(out, w) {
				t.Errorf("%s: se state says nothing of %q: %s", door, w, out)
			}
		}
		n := func() int { cs, _, _ := x.VCS.Trailed("HEAD", vc.TrailerFailed); return len(cs) }
		was := n()
		if look(x); n() != was {
			t.Errorf("%s takes the same word over once more", door)
		}
		write("ch5/a/a.md", "the text of the chapter, brighter")
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "handed over again")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", "The second gate. "+review())
		ends(t, x, "", "gate-5", "ready for the person, as an issue")
		gateIs(t, x, door+", the second gate", "open", "waits for the verdict of the person")
	}
}

// serves: F61.d
// Where the remote is out of reach SE says that it does not know whether the person sent the gate back, and passes nothing.
func TestTheIssueIsOutOfReach(t *testing.T) {
	x, write := gates(t, nil, true)
	overTheGate(t, x, write)
	const says = "SE could not look at the issue of gate-5"
	for _, door := range []string{"gate-5", "state"} {
		if _, _, errs := run(x, "", door); !strings.Contains(errs, says) || !strings.Contains(errs, "it does not know whether the person sent it back; remedy: ask the person") {
			t.Errorf("se %s: %q", door, errs)
		}
	}
	if lines := looks(x)[nextName](); len(lines) != 1 || !strings.Contains(lines[0], says) {
		t.Errorf("se next: %q", lines)
	}
	gateIs(t, x, "out of reach", "open", "waits for the verdict of the person")
}

// serves: F61.d
// The later word of the person on the same report counts, in whatever order the two reach this branch. After a yes on another report a no on
// the old one says nothing.
func TestTheLaterWordOfThePersonCounts(t *testing.T) {
	merge := func(t *testing.T, x sio.IO, at string) {
		t.Helper()
		cs, _, err := x.VCS.Trailed("HEAD", vc.TrailerStep)
		if err != nil {
			t.Fatal(err)
		}
		marks := vc.Marks(cs)
		i := slices.IndexFunc(marks, func(c sio.Commit) bool {
			return c.Trailers.Get(vc.TrailerStep) == "gate-5" && c.Trailers.Get(vc.TrailerFailed) == ""
		})
		ts := sio.Trailers{{Key: vc.TrailerIssue, Value: "o/r#7"}, {Key: vc.TrailerBlessed, Value: "kim " + at}, {Key: vc.TrailerBlessedBy, Value: vc.ByPerson}}
		for _, k := range []string{vc.TrailerStep, vc.TrailerInputs, vc.TrailerOutput} {
			ts = append(ts, sio.Trailer{Key: k, Value: marks[i].Trailers.Get(k)})
		}
		if _, err := x.VCS.CommitEmpty("Merge work/gate-5", ts); err != nil {
			t.Fatal(err)
		}
	}
	const early, late = "2026-12-24T10:00:00Z", "2026-12-24T12:00:00Z"
	for name, c := range map[string]struct {
		no, yes string
		noFirst bool
		want    string
	}{
		"yes after no":                           {early, late, true, "passed"},
		"no after yes":                           {late, early, false, "not ready"},
		"no after yes, and the merge comes last": {late, early, true, "not ready"},
		"yes after no, and the no comes last":    {early, late, false, "passed"},
	} {
		x, write, sendsBack := waitingOnIssue(t)
		if !c.noFirst {
			merge(t, x, c.yes)
		}
		sendsBack(vc.ByPerson, c.no, "not yet")
		run(x, "", "gate-5")
		if c.noFirst {
			merge(t, x, c.yes)
		}
		run(x, "", "gate-5")
		gateIs(t, x, name, c.want, "")
		if name != "no after yes" {
			continue
		}
		write("ch5/a/a.md", "the text of the chapter, brighter") // the second gate is another report: the old no is not about it
		ends(t, x, "", "5.1", "committed")
		write("ch5/gate-prep/p.md", "handed over again")
		ends(t, x, "", "5.2", "committed")
		write("ch5/gate/r.md", "The second gate. "+review())
		ends(t, x, "", "gate-5", "as an issue")
		blesses(t, x, "gate-5")
		run(x, "", "gate-5")
		gateIs(t, x, "a yes to the second gate", "passed", "")
	}
}
