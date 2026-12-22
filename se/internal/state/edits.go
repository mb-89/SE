package state

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	wstate "se/internal/work/state"
)

// This file follows a line of the need to its tests: which lines changed since a step ended, whether their tests
// changed with them, and what the agent is told when the person changed a line by hand.

// line is a requirement whose words changed: its text at an earlier commit and now; "" for none.
type line struct{ id, was, now string }

// changedLines gives the items of a step's output whose words differ from those at the commit at.
func changedLines(x sio.IO, step Step, at string) (file string, out []line) {
	for _, h := range step.Holds {
		if h.Items == nil || strings.HasSuffix(h.In, "/") || at == "" {
			continue
		}
		old, err := x.VCS.Show(at, h.In)
		if err != nil {
			continue
		}
		now, err := x.Files.Read(h.In)
		if err != nil {
			continue
		}
		a, b := wstate.Items(string(old), h.Items.Prefix), wstate.Items(string(now), h.Items.Prefix)
		for _, id := range wstate.IDs(string(now)+"\n"+string(old), h.Items.Prefix) {
			if a[id] != b[id] {
				out = append(out, line{id, a[id], b[id]})
			}
		}
		file = h.In
	}
	return file, out
}

// testFiles gives the texts of the tests, by path: now, or at a commit.
func testFiles(x sio.IO, step Step, at string) map[string]string {
	out := map[string]string{}
	var walk func(dir string)
	walk = func(dir string) {
		names, err := x.Files.List(strings.TrimSuffix(dir, "/"))
		if err != nil {
			return
		}
		for _, n := range names {
			p := path.Join(dir, path.Base(n))
			if slices.Contains(wstate.Junk(), path.Base(n)) {
				continue
			}
			b, err := x.Files.Read(p)
			if err != nil {
				walk(p)
				continue
			}
			if at != "" {
				if b, err = x.VCS.Show(at, p); err != nil {
					continue
				}
			}
			out[p] = string(b)
		}
	}
	for _, o := range step.Owns {
		walk(o)
	}
	return out
}

// oldTests refuses the end of the tests when a line of the need changed since they last ended, and no test that names
// the line changed with it: such a test passes on the old words.
func oldTests(x sio.IO, model []Step, step Step) *cli.Answer {
	if !slices.ContainsFunc(step.Holds, func(h Hold) bool { return h.Tests == "fail" }) {
		return nil
	}
	st, err := ReadStatus(x)
	if err != nil || st.At[step.ID] == "" {
		return nil
	}
	at := st.At[step.ID]
	was, now := testFiles(x, step, at), testFiles(x, step, "")
	var lack []string
	for _, in := range step.Inputs {
		s, ok := findStep(model, in)
		if !ok {
			continue
		}
		_, ls := changedLines(x, s, at)
		for _, l := range ls {
			if l.was == "" || l.now == "" {
				continue // a new line has no old test; a line that went needs none
			}
			var a, b []string
			for _, t := range was {
				a = append(a, wstate.TestsOf(t, l.id)...)
			}
			for _, t := range now {
				b = append(b, wstate.TestsOf(t, l.id)...)
			}
			slices.Sort(a)
			slices.Sort(b)
			if slices.Equal(a, b) {
				lack = append(lack, fmt.Sprintf("%s now says %q, and its tests are still those of %q", l.id, l.now, l.was))
			}
		}
	}
	if len(lack) == 0 {
		return nil
	}
	a := cli.Refuse("step "+step.ID+" is not done; nothing committed: "+strings.Join(lack, "; "),
		"change the tests that name it, then se "+step.ID+`; where they fit the new words as they are: se step done `+step.ID+` --reason "<why>"`)
	return &a
}

// touchedLines names the lines that a checkpoint changes, each with the tests that name it: in a large project they may
// be far from the change.
func touchedLines(x sio.IO, step Step) []string {
	st, err := ReadStatus(x)
	if err != nil {
		return nil
	}
	_, ls := changedLines(x, step, st.At[step.ID])
	if len(ls) == 0 {
		return nil
	}
	var out []string
	for _, l := range ls {
		switch {
		case l.was == "":
			out = append(out, l.id+" is new")
		default:
			out = append(out, l.id+" changed ("+testsThatName(x, st.Model, l.id)+")")
		}
	}
	return []string{"lines: " + strings.Join(out, "; ")}
}

// testsThatName gives the files with a test that names the item.
func testsThatName(x sio.IO, model []Step, id string) string {
	var at []string
	for _, s := range model {
		if !slices.ContainsFunc(s.Holds, func(h Hold) bool { return h.Tests == "fail" }) {
			continue
		}
		for p, t := range testFiles(x, s, "") {
			if len(wstate.TestsOf(t, id)) > 0 {
				at = append(at, p)
			}
		}
	}
	if len(at) == 0 {
		return "no test names it"
	}
	slices.Sort(at)
	return "tests: " + strings.Join(at, ", ")
}

// Tell gives what the agent hears with the person's message: where the project stands, and each line that changed since
// its step ended. The person changes a line by hand and asks for something else; a test of the old words stays green.
func Tell(x sio.IO) string {
	if Mode(x) != "SE" {
		return ""
	}
	st, err := ReadStatus(x)
	if err != nil {
		return ""
	}
	var out []string
	for _, s := range st.Model {
		if !slices.Contains(st.Open, s.ID) {
			continue
		}
		file, ls := changedLines(x, s, st.At[s.ID])
		if len(ls) == 0 {
			continue
		}
		out = append(out, "SE: "+file+" changed since the step "+s.ID+" ended, and not through a step. It is the person's word, also when they "+
			"now ask for something else. Bring the tests and the code in line with it in this session, and say so in your answer:")
		for _, l := range ls {
			switch {
			case l.was == "":
				out = append(out, "- new: "+l.id+" "+l.now)
			case l.now == "":
				out = append(out, "- gone: "+l.id+" "+l.was)
			default:
				out = append(out, "- "+l.id+" was: "+l.was, "  "+l.id+" is now: "+l.now+" ("+testsThatName(x, st.Model, l.id)+")")
			}
		}
	}
	if len(out) == 0 && len(st.Done) > 0 {
		if st.Next == nil {
			return "SE: every step is green (" + strings.Join(ids(st.Model), ", ") + "); a change starts in " + Places(st.Model[0]) + "."
		}
		return "SE: the next step is " + st.Next.Label() + "."
	}
	return strings.Join(out, "\n")
}
