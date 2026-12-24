package learn

import (
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
)

// showCount counts the files that Git shows.
type showCount struct {
	sio.VersionControl
	n int
}

func (s *showCount) Show(ref, p string) ([]byte, error) {
	s.n++
	return s.VersionControl.Show(ref, p)
}

// serves: F22.g
// An overhaul proposes to drop each command that nobody ran for a long time, and the person decides. A kind of command that
// the log does not name for so long is not judged, and the report says so. A retro that is no overhaul does not ask.
func TestOverhaulProposesToDropWhatNobodyUses(t *testing.T) {
	x, tree, g, _, c := retroWorld(t)
	_ = tree.Seed("m/module.yaml", []byte("commands:\n  - name: trace\n  - name: raid\n  - name: check\n  - name: retro\n  - name: retro answer\n  - name: services\n  - name: cockpit\n"))
	commit := func(at time.Time, m string) {
		g.Clock = clock.NewFake(at)
		if _, err := g.CommitAll(m, false); err != nil {
			t.Fatal(err)
		}
		g.Clock = c
	}
	commit(nine.AddDate(0, 0, -80), "the commands") // the first commit of the last 90 days
	b, _ := tree.Read("m/module.yaml")
	_ = tree.Seed("m/module.yaml", append(b, "  - name: fresh\n"...))
	commit(nine.AddDate(0, 0, -3), "a new command")
	day := func(n int) string { return nine.AddDate(0, 0, -n).Format(time.RFC3339) }
	_ = tree.Seed(".se/op.log", []byte("# format: op-log/1\n"+
		day(200)+"\tcli\tse check --all\tok\n"+
		day(150)+"\tcli\tse raid add x\tok\n"+
		day(20)+"\tcli\tse services\tasked\n"+
		day(10)+"\tcli\tse retro answer 7\tok\n"+
		day(5)+"\tcli\tse check a.md\tok\n"))
	ask := Ask{Commands: []Command{{Name: "trace"}, {Name: "raid"}, {Name: "check"}, {Name: "retro"}, {Name: "retro answer"}, {Name: "services", Sent: true}, {Name: "cockpit", Sent: true}, {Name: "fresh"}}}
	for i, c := range ask.Commands {
		ask.Commands[i].Source, ask.Commands[i].Since = "m/module.yaml", "name: "+c.Name+"\n"
	}
	if r := mustRetro(t, x, ask); len(r.Report.Unused) != 0 {
		t.Errorf("no overhaul, and it asks: %+v", r.Report.Unused)
	}
	ask.Overhaul = true
	shows := &showCount{VersionControl: g}
	x.VCS = shows
	r := mustRetro(t, x, ask)
	if shows.n != 1 { // one file brought all the commands
		t.Errorf("Git showed the file %d times; want 1", shows.n)
	}
	var got []string
	for _, u := range r.Report.Unused {
		got = append(got, u.Name)
	}
	if strings.Join(got, ", ") != "raid, retro, trace" { // se retro answer is no run of se retro
		t.Errorf("unused: %v", got)
	}
	if !names(r.Report.NotChecked, "2 commands", "less than 90 days") { // the cockpit, whose kind the log names for 20 days, and the new one
		t.Errorf("not checked: %+v", r.Report.NotChecked)
	}
	b, _ = tree.Read(r.Dir + "/decision-01.md")
	for _, want := range []string{"Commands that nobody uses", "`se raid`: the last run was on 2025-08-11", "`se trace`: no run in the operation log, which names such runs since 2025-06-22"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the decision does not say %q:\n%s", want, b)
		}
	}
}
