// Package acts turns a press on a page into the act of a person (PG4): the page sends what the person chose, SE says what
// it will do, and a key that works once and for five minutes confirms exactly that. Each outcome is a line in the log.
package acts

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/pages/data"
)

// lasts is how long a key works.
const lasts = 5 * time.Minute

// Nobody is the name of the person where Git knows none.
const Nobody = "the person at this machine"

// Module takes the presses on the pages of one workspace.
type Module struct {
	Page  func(name string) (data.Page, bool)
	Name  func() string // the name of the person as Git knows it; "" for none
	Clock sio.Clock
	Log   func(text string) error // one line in the log

	mu   sync.Mutex
	keys map[string]press
}

// press is what a key confirms.
type press struct {
	page, item string
	answers    []data.Answer
	until      time.Time
}

// Armed is the answer to the first press: the key, and what the panel says. Without a key there is nothing to confirm.
type Armed struct {
	Key     string
	Direct  bool     // no panel: the button said it all
	Lines   []string // what SE will do, one line for each answer
	Refused []data.Outcome
}

// Done is what became of a confirmed press.
type Done struct {
	Item     string
	By       string
	At       time.Time
	Outcomes []data.Outcome
	Refused  []data.Answer // the answers that were not taken, for the page that is drawn again
}

func refuse(id, cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{ID: "page/" + id, Cause: cause, Expectation: expectation, Remedy: remedy}
}

// read gives the page and what it asks now.
func (m *Module) read(page, item string) (data.Page, []data.Decision, error) {
	p, ok := m.Page(page)
	if !ok || p.Decisions == nil || p.Decide == nil {
		return p, nil, refuse("no-decision", "the page "+page+" asks for no decision", "a page with decisions", "open the page again")
	}
	ds, err := p.Decisions(data.Ask{Served: true, Item: item})
	return p, ds, err
}

// judge splits the answers into those that the decisions ds take now and the refusals of the others.
func judge(ds []data.Decision, answers []data.Answer) (good []data.Answer, refused []data.Outcome) {
	seen := map[string]bool{}
	for _, a := range answers {
		a.Text = strings.TrimSpace(a.Text)
		r := data.Judge(ds, a)
		if r == nil && seen[a.ID] {
			r = refuse("answer", "two answers to one decision", "one answer to each decision", "open the page again")
		}
		seen[a.ID] = true
		if r != nil {
			refused = append(refused, data.Outcome{ID: a.ID, Refusal: r})
			continue
		}
		good = append(good, a)
	}
	return good, refused
}

// Arm takes the first press: it reads the decisions of the page again, says what the answers will do and makes the key
// for them. An answer that is not possible now is refused by itself.
func (m *Module) Arm(page, item string, answers []data.Answer) (Armed, error) {
	_, ds, err := m.read(page, item)
	if err != nil {
		return Armed{}, err
	}
	good, refused := judge(ds, answers)
	out := Armed{Refused: refused}
	if len(good) == 0 {
		if len(refused) == 0 {
			return out, refuse("nothing", "nothing is chosen yet", "an answer to one decision at least", "choose, or write a comment")
		}
		return out, nil
	}
	out.Direct = len(refused) == 0
	for _, a := range good {
		d := of(ds, a.ID)
		out.Direct = out.Direct && d.Direct
		out.Lines = append(out.Lines, d.Title+" – "+d.Did(a))
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return Armed{}, err
	}
	out.Key = hex.EncodeToString(b)
	now := m.Clock.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.keys == nil {
		m.keys = map[string]press{}
	}
	for k, p := range m.keys {
		if now.After(p.until) {
			delete(m.keys, k)
		}
	}
	m.keys[out.Key] = press{page, item, good, now.Add(lasts)}
	return out, nil
}

func of(ds []data.Decision, id string) data.Decision {
	if i := slices.IndexFunc(ds, func(d data.Decision) bool { return d.ID == id }); i >= 0 {
		return ds[i]
	}
	return data.Decision{ID: id, Title: id}
}

// take gives the press of the key and spends it.
func (m *Module) take(page, key string) (press, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.keys[key]
	delete(m.keys, key)
	return p, ok && p.page == page && !m.Clock.Now().After(p.until)
}

// Confirm does what the key stands for, as the person at this machine. The decisions are read once more: one that changed
// since the first press is refused by itself.
func (m *Module) Confirm(page, key string) (Done, error) {
	p, ok := m.take(page, key)
	if !ok {
		m.note(Nobody, page, "a confirm", "refused, for its key is unknown, used or old")
		return Done{}, refuse("key", "this confirmation is unknown, used or older than five minutes", "each press is confirmed once, within five minutes",
			"press the button again")
	}
	pg, ds, err := m.read(page, p.item)
	if err != nil {
		return Done{}, err
	}
	who := data.Who{Actor: "person", Proof: "page button", Name: Nobody, At: m.Clock.Now()}
	if m.Name != nil {
		if n := strings.Join(strings.Fields(m.Name()), " "); n != "" {
			who.Name = n
		}
	}
	good, refused := judge(ds, p.answers)
	out := Done{Item: p.item, By: who.Name, At: who.At}
	if len(good) > 0 {
		if out.Outcomes, err = pg.Decide(who, good); err != nil {
			for _, a := range good {
				m.note(who.Name, page, what(ds, a), "not done: "+err.Error())
			}
			return Done{}, err
		}
	}
	out.Outcomes = append(out.Outcomes, refused...)
	for _, a := range p.answers {
		i := slices.IndexFunc(out.Outcomes, func(o data.Outcome) bool { return o.ID == a.ID })
		if i < 0 {
			continue
		}
		o, became := out.Outcomes[i], "done"
		if o.Refusal != nil {
			became = "refused: " + o.Refusal.Cause
			out.Refused = append(out.Refused, a)
		}
		m.note(who.Name, page, what(ds, a), became)
	}
	return out, nil
}

// what names an answer for the log.
func what(ds []data.Decision, a data.Answer) string {
	d := of(ds, a.ID)
	return fmt.Sprintf("%q %s", d.Title, strings.ToLower(d.Did(a)))
}

// note writes one line in the log: what, by whom, on which page, and how it ended. The line has the time.
func (m *Module) note(who, page, what, became string) {
	if m.Log != nil {
		_ = m.Log(what + " by " + who + " on the page " + page + ": " + became) // the press counts without its line too
	}
}
