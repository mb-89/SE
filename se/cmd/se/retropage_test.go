package main

import (
	"strings"
	"testing"
	"time"

	"se/internal/learn"
	"se/internal/learn/retro"
	"se/internal/pages/data"
)

// PG12 (F22.e): the page asks what the newest retro proposes; a press writes the answers into its document, and an answer
// to an older retro or to a changed text is refused.
func TestRetroPageAsksAndWrites(t *testing.T) {
	ds := []retro.Decision{
		{ID: "decision-01", Title: "Keep the results", Says: "SE keeps them.", Today: "nothing is kept", Suggest: "a", Findings: []retro.Finding{{What: "Tests ran twice", Evidence: "in three sessions"}},
			Options: []retro.Option{{ID: "a", Text: "For the changed files"}, {ID: "b", Text: "For all"}}},
		{ID: "decision-02", Title: "One place", Says: "One file."},
		{ID: "decision-03", Title: "Which way", Says: "Two ways.", Options: []retro.Option{{ID: "a", Text: "One"}, {ID: "b", Text: "Two"}}},
		{ID: retro.AnythingElse, Title: "Anything else?", Says: "What is missing."},
	}
	p := retroDecisions(func() (int, []retro.Decision, error) { return 4, ds, nil },
		func(by learn.Who, rs []learn.Reply) (out []learn.Outcome, err error) {
			for _, r := range rs {
				r.By, r.At = by.Name, time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
				o := learn.Outcome{ID: r.ID}
				if o.Text, err = retro.Decide(4, ds, r.ID, r.Answer); err != nil {
					return nil, err
				}
				out = append(out, o)
			}
			return out, nil
		})
	asks, err := p.Decisions(data.Ask{})
	if err != nil || len(asks) != 4 {
		t.Fatalf("%+v %v", asks, err)
	}
	for i, want := range []string{"bless pick decline ask", "bless decline ask", "pick decline ask", "bless"} {
		if got := strings.Join(asks[i].Acts, " "); got != want {
			t.Errorf("%s takes %s; want %s", asks[i].ID, got, want)
		}
	}
	if got := strings.Join(asks[0].Facts, "; "); got != "Tests ran twice: in three sessions; Today: nothing is kept" {
		t.Errorf("the facts: %s", got)
	}
	as := []data.Answer{
		{ID: "decision-01", Act: data.ActPick, Option: "b", Version: asks[0].Version},
		{ID: "decision-02", Act: data.ActAsk, Text: "Which file?", Version: asks[1].Version},
		{ID: "decision-03", Act: data.ActPick, Option: "a", Version: asks[2].Version},
		{ID: retro.AnythingElse, Act: data.ActBless, Version: asks[3].Version},
	}
	for _, a := range as { // the page and the retro agree on what a good answer is
		if r := data.Judge(asks, a); r != nil {
			t.Errorf("%s: %v", a.ID, r)
		}
	}
	got, err := p.Decide(data.Who{Actor: "person", Proof: "page button", Name: "Ana Example"}, as)
	if err != nil || len(got) != 4 || ds[0].Answer.Option != "b" || ds[0].Answer.By != "Ana Example" {
		t.Fatalf("%+v %v", got, err)
	}
	now, _ := p.Decisions(data.Ask{Item: "4"})
	if now[0].Off == "" || now[0].Answer.Act != data.ActPick || now[1].Off != "" || now[1].Answer.Text != "Which file?" || now[0].Version != asks[0].Version {
		t.Errorf("%+v", now)
	}
	if old, _ := p.Decisions(data.Ask{Item: "3"}); !strings.Contains(old[1].Off, "retro 4 is the newest") {
		t.Errorf("an older retro: %+v", old[1])
	}
}
