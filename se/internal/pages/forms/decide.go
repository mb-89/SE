package forms

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"se/internal/msg"
	"se/internal/pages/acts"
	"se/internal/pages/data"
	"se/process/pages/decide"
)

// The two presses of a page of decisions (PG4), as the script of the page sends them.

type refused struct {
	ID    string   `json:"id"`
	Lines []string `json:"lines"`
}

type armed struct {
	Key     string    `json:"key,omitempty"`
	Direct  bool      `json:"direct,omitempty"`
	Lines   []string  `json:"lines,omitempty"`
	Refused []refused `json:"refused,omitempty"`
	Says    string    `json:"says,omitempty"`
}

// says gives a refusal for the line beside the button.
func says(err error) string {
	if r, ok := err.(*msg.Refusal); ok {
		return decide.Sentence(r.Cause) + " " + decide.Sentence(r.Remedy)
	}
	return decide.Sentence(err.Error())
}

func (s *served) arm(name string, body []byte) ([]byte, error) {
	var in struct {
		Item    string
		Answers []data.Answer
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, err
	}
	for i := range in.Answers { // who and when never come from a page
		in.Answers[i].By = ""
	}
	a, err := s.acts.Arm(name, in.Item, in.Answers)
	if err != nil {
		return json.Marshal(armed{Says: says(err)})
	}
	out := armed{Key: a.Key, Direct: a.Direct, Lines: a.Lines}
	for _, o := range a.Refused {
		out.Refused = append(out.Refused, refused{o.ID, decide.Refusal(o.Refusal)})
	}
	if n := len(out.Refused); n > 0 {
		out.Says = "Nothing sent."
		out.Lines = append(out.Lines, some(n)+" not sent: SE marks why.")
	}
	return json.Marshal(out)
}

func some(n int) string {
	if n == 1 {
		return "1 answer is"
	}
	return strconv.Itoa(n) + " answers are"
}

func (s *served) confirm(p data.Page, body []byte) ([]byte, error) {
	var in struct{ Key string }
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, err
	}
	d, err := s.acts.Confirm(p.Name, in.Key)
	if err != nil {
		return json.Marshal(sent{Says: says(err)})
	}
	ds, err := p.Decisions(data.Ask{Served: true, Item: d.Item})
	if err != nil {
		return json.Marshal(sent{Says: says(err)})
	}
	b, err := decide.Draw(decide.Drawing{Name: p.Name, Title: p.Title, Lead: p.Lead, Item: d.Item, Served: true, Decisions: ds,
		Outcomes: d.Outcomes, Left: d.Refused, Says: line(d), Failed: len(d.Refused) > 0}, s.in.Tokens)
	if err != nil {
		return json.Marshal(sent{Says: says(err)})
	}
	return json.Marshal(sent{Page: string(b), Says: line(d)})
}

// line says what became of a press: how many answers SE took, for whom and when; for one, what SE says about it.
func line(d acts.Done) string {
	took := slices.DeleteFunc(slices.Clone(d.Outcomes), func(o data.Outcome) bool { return o.Refusal != nil })
	out := []string{strconv.Itoa(len(took)) + " answers taken"}
	switch {
	case len(took) == 1 && took[0].Text != "":
		out[0] = strings.TrimSuffix(took[0].Text, ".")
	case len(took) == 1:
		out[0] = "1 answer taken"
	case len(took) == 0:
		out[0] = "Nothing taken"
	}
	if n := len(d.Refused); n > 0 {
		out = append(out, some(n)+" refused")
	}
	return strings.Join(out, ", ") + "."
}
