package main

import (
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/learn"
	"se/internal/learn/retro"
	"se/internal/module"
	"se/internal/pages/data"
)

// retroPage gives the page on which a person decides about the proposals of the newest retro (PG12, F22.e). Learn has the
// decisions and keeps the answers; Pages draws them and proves the person.
func retroPage(h module.Host, top string) []data.Page {
	reach := sync.OnceValue(func() sio.IO {
		x := modules(top, h.Env, new([]*vcs.Real), nil, h.Memory, time.Time{})
		x.Programs = nil // a press waits for no program: the page of the report is built with the next retro
		return x
	})
	return []data.Page{retroDecisions(
		func() (int, []retro.Decision, error) { return learn.Decisions(reach().Files) },
		func(by learn.Who, rs []learn.Reply) ([]learn.Outcome, error) { return learn.Decide(reach(), by, rs) })}
}

// retroDecisions makes the page from the two functions of Learn.
func retroDecisions(read func() (int, []retro.Decision, error), decide func(learn.Who, []learn.Reply) ([]learn.Outcome, error)) data.Page {
	return data.Page{Name: "retro", Title: "Retro", Lead: "Say what SE does with each proposal of the newest retro.",
		Decisions: func(ask data.Ask) ([]data.Decision, error) {
			n, ds, err := read()
			if err != nil {
				return nil, err
			}
			off := ""
			if ask.Item != "" && ask.Item != strconv.Itoa(n) {
				off = "retro " + strconv.Itoa(n) + " is the newest: open the page with no item"
			}
			var out []data.Decision
			for _, d := range ds {
				out = append(out, decisionOf(n, d, off))
			}
			return out, nil
		},
		Decide: func(who data.Who, as []data.Answer) ([]data.Outcome, error) {
			var rs []learn.Reply
			for _, a := range as {
				rs = append(rs, learn.Reply{ID: a.ID, Answer: retro.Answer{Act: a.Act, Option: a.Option, Text: a.Text, Version: a.Version}})
			}
			got, err := decide(learn.Who{Actor: who.Actor, Proof: who.Proof, Name: who.Name}, rs)
			var out []data.Outcome
			for _, o := range got {
				out = append(out, data.Outcome(o))
			}
			return out, err
		}}
}

// decisionOf gives the decision d of the retro n as a page asks it.
func decisionOf(n int, d retro.Decision, off string) data.Decision {
	out := data.Decision{ID: d.ID, Title: d.Title, Says: strings.ReplaceAll(d.Says, "**", ""), Suggest: d.Suggest, Version: d.Version(n), Off: off,
		Acts: []string{data.ActBless, data.ActPick, data.ActDecline, data.ActAsk}}
	if d.ID == retro.AnythingElse {
		out.Acts, out.Button = out.Acts[:1], "Nothing else"
	} else if len(d.Options) > 0 && d.Suggest == "" { // nothing is recommended: a yes names its option
		out.Acts = out.Acts[1:]
	} else if len(d.Options) < 2 {
		out.Acts = slices.Delete(out.Acts, 1, 2)
	}
	for _, f := range d.Findings {
		fact := f.What + ": " + f.Evidence
		if f.What == d.Title {
			fact = f.Evidence
		}
		out.Facts = append(out.Facts, fact)
	}
	if d.Today != "" {
		out.Facts = append(out.Facts, "Today: "+d.Today)
	}
	for _, o := range d.Options {
		out.Options = append(out.Options, data.Option{ID: o.ID, Text: o.Text})
	}
	if a := d.Answer; a != nil {
		out.Answer = &data.Answer{ID: d.ID, Act: a.Act, Option: a.Option, Text: a.Text, Version: a.Version, By: a.By, At: a.At}
		if d.Decided() && off == "" {
			out.Off = "it is decided already"
		}
	}
	return out
}
