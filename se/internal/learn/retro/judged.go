package retro

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/api"
	"se/internal/errid"
	"se/internal/msg"
)

// judged is one finding as an agent gives it: with an action, or with a decision when two or more ways are good (F22.d).
type judged struct {
	Class, What, Evidence, Action string
	Note                          string // the id of the open note that it answers; alone with what, no finding is needed for that note
	Issue                         int
	Decision                      *struct {
		Today    string
		Criteria []Criterion
		Ways     []way
	}
}

// dropped says whether it only tells why a note needs no finding.
func (j judged) dropped() bool {
	return j.Note != "" && j.Class == "" && j.Evidence == "" && j.Action == "" && j.Decision == nil && j.Issue == 0
}

// Became gives, by the id of a note, what became of it in findings that Judge took (F54.c).
func Became(text string, clean func(string) string) map[string]string {
	var in []judged
	_ = yaml.Unmarshal([]byte(text), &in) // Judge named each fault
	out := map[string]string{}
	for _, j := range in {
		if says := clean(strings.Join(strings.Fields(j.What), " ")); j.Note != "" && j.dropped() {
			out[j.Note] = "no finding: " + says
		} else if j.Note != "" {
			out[j.Note] = "a finding of " + clean(j.Class) + ": " + says
		}
	}
	return out
}

// filed says whether the finding only names the issue of what the report has already.
func (j judged) filed() bool {
	return j.Issue > 0 && j.Evidence == "" && j.Action == "" && j.Decision == nil
}

// file writes the issue to the finding of its class in cs, or with no what to each one there that has none and is no
// decision; false: there is none.
func (j judged) file(cs []Class) bool {
	any := false
	for _, c := range cs {
		for i, f := range c.Findings {
			if strings.EqualFold(c.Name, j.Class) && (f.What == j.What || j.What == "" && f.Issue == 0 && !f.decision()) {
				c.Findings[i].Issue, any = j.Issue, true
			}
		}
	}
	return any
}

// decision says whether the finding waits for a decision of the person, or got one.
func (f Finding) decision() bool { return strings.HasPrefix(f.Action, choiceMark) }

// Unfiled counts the findings that go into an issue and have none: those with one good way (F22.d). The
// ad hoc scripts and what was done again wait for the person.
func Unfiled(cs []Class) int {
	n := 0
	for _, c := range cs {
		for _, f := range c.Findings {
			if f.Issue == 0 && !f.decision() && !here(c.Name) && !waits(c.Name) {
				n++
			}
		}
	}
	return n
}

type way struct {
	Name, Action string
	Marks        map[string]int
}

// choiceMark begins the action of a finding that waits for a decision: its row links there.
const choiceMark = "[["

// Each gives the class with f done to each of its texts.
func (c Class) Each(f func(string) string) Class {
	c.Name, c.Findings = f(c.Name), each(c.Findings, func(x Finding) Finding { return x.Each(f) })
	return c
}

// Each gives the finding with f done to each of its texts.
func (x Finding) Each(f func(string) string) Finding {
	x.What, x.Evidence, x.Action = f(x.What), f(x.Evidence), f(x.Action)
	return x
}

var keyForm = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// settle takes the ways out that change nothing or that stand there twice. With one way left, it is the action. It gives the
// faults of the finding.
func (j *judged) settle() (faults []string) {
	for _, x := range []struct{ name, text string }{{"class", j.Class}, {"what", j.What}, {"evidence", j.Evidence}} {
		if x.text == "" {
			faults = append(faults, "no "+x.name)
		}
	}
	d := j.Decision
	if d != nil {
		var good []way
		for _, w := range d.Ways {
			same := func(o way) bool { return strings.EqualFold(o.Action, w.Action) }
			if w.Action != "" && !strings.EqualFold(w.Action, d.Today) && !slices.ContainsFunc(good, same) {
				good = append(good, w)
			}
		}
		if d.Ways = good; len(good) < 2 {
			j.Decision = nil
			if len(good) == 1 {
				j.Action = good[0].Action
			}
		}
	}
	if j.Decision == nil {
		if j.Action == "" {
			faults = append(faults, "no action")
		}
		return faults
	}
	if d.Today == "" {
		faults = append(faults, "no today")
	}
	if len(d.Criteria) == 0 {
		faults = append(faults, "no criteria")
	}
	for i, k := range d.Criteria {
		same := func(o Criterion) bool { return o.Key == k.Key }
		if !keyForm.MatchString(k.Key) || k.Label == "" || k.Weight < 1 || k.Weight > 5 || slices.ContainsFunc(d.Criteria[:i], same) {
			faults = append(faults, fmt.Sprintf("criterion %d needs a key of its own (a-z, 0-9, -), a label and a weight from 1 to 5", i+1))
		}
	}
	for _, w := range d.Ways {
		if w.Name == "" {
			faults = append(faults, "a way has no name")
		}
		for _, k := range d.Criteria {
			if m, ok := w.Marks[k.Key]; !ok || m < -2 || m > 2 {
				faults = append(faults, fmt.Sprintf("the way %s needs a mark from -2 to 2 for %s", w.Name, k.Key))
			}
		}
	}
	return faults
}

// asDecision gives the decision of the contested finding. The recommended option is the one with the best marks, when one is
// better than the others and than today.
func (j judged) asDecision(id string) Decision {
	d := Decision{ID: id, Title: j.What, Says: "The recommended option is done, or the one that you pick.", Today: j.Decision.Today, Criteria: j.Decision.Criteria,
		Findings: []Finding{plan(j.What, j.Evidence, "the chosen option")}}
	best, ties := 0, 0
	for i, w := range j.Decision.Ways {
		o := Option{ID: string(rune('A' + i)), Text: w.Name + ": " + w.Action, Marks: w.Marks}
		d.Options = append(d.Options, o)
		sum := 0
		for _, k := range d.Criteria {
			sum += k.Weight * w.Marks[k.Key]
		}
		switch {
		case sum > best:
			best, ties, d.Suggest = sum, 0, o.ID
		case sum == best:
			ties++
		}
	}
	if ties > 0 || d.Suggest == "" {
		d.Suggest, d.Says = "", "The option that you pick is done."
	}
	return d
}

// Judge adds the findings in text, a YAML list, to the classes and the decisions of a retro, each text through clean, and
// gives their number. A class with the name of one that is there joins it. A finding with two or more good ways is a decision
// of the person (F22.d); every other one has its action, and asks nobody. A finding that its class has already takes the place
// of the old one, but not once its decision is answered. A finding with only its class, its what and an issue says where that
// finding went; with no what, where the whole class went. With a fault, it names all of them and adds nothing.
func Judge(cs []Class, ds []Decision, text string, clean func(string) string) ([]Class, []Decision, int, error) {
	refuse := func(cause string) error {
		return msg.Refuse(errid.LearnRetroFinding, "the findings are not added: "+cause,
			"a YAML list of findings, each with class, what, evidence, and an action or a decision (today, criteria, ways)",
			"correct them, and give all of them again, such as: "+
				`- {class: Slow checks, what: the check takes long, evidence: 31 % of the time, action: check only what changed}, and for a note that needs none: - {note: n-1a2b3c, what: it is done}`)
	}
	var in []judged
	dec := yaml.NewDecoder(bytes.NewReader([]byte(text)))
	dec.KnownFields(true)
	if err := dec.Decode(&in); err != nil && !errors.Is(err, io.EOF) {
		return nil, nil, 0, refuse(api.YAMLCause(err))
	}
	if len(in) == 0 {
		return nil, nil, 0, refuse("there is none")
	}
	out := make([]Class, len(cs))
	for i, c := range cs {
		c.Findings = slices.Clone(c.Findings)
		out[i] = c
	}
	last := len(ds) // AnythingElse stays the last one
	for last > 0 && ds[last-1].ID == AnythingElse {
		last--
	}
	open, end := slices.Clone(ds[:last]), ds[last:]
	one := func(s *string) { *s = clean(strings.Join(strings.Fields(*s), " ")) }
	var faults []string
	none := 0
	for i := range in {
		j := &in[i]
		for _, s := range []*string{&j.Class, &j.What, &j.Evidence, &j.Action} {
			one(s)
		}
		if d := j.Decision; d != nil {
			one(&d.Today)
			for k := range d.Criteria {
				one(&d.Criteria[k].Label)
			}
			for k := range d.Ways {
				one(&d.Ways[k].Name)
				one(&d.Ways[k].Action)
			}
		}
		if j.dropped() {
			if none++; j.What == "" {
				faults = append(faults, fmt.Sprintf("finding %d: no what: why does the note %s need no finding?", i+1, j.Note))
			}
			continue
		}
		if j.filed() {
			if !j.file(out) {
				faults = append(faults, fmt.Sprintf("finding %d: the report has no such finding without an issue", i+1))
			}
			continue
		}
		bad := j.settle()
		if j.Issue < 0 {
			bad = append(bad, "the issue is no number of one")
		}
		was := slices.IndexFunc(open, func(d Decision) bool { return d.Title == j.What })
		if was >= 0 && open[was].Answer != nil {
			bad = append(bad, "the person answered it already")
		}
		if len(bad) > 0 {
			faults = append(faults, fmt.Sprintf("finding %d: %s", i+1, strings.Join(bad, ", ")))
			continue
		}
		if j.Decision != nil {
			if was < 0 {
				was, open = len(open), append(open, Decision{ID: fmt.Sprintf(idForm, next(open))})
			}
			open[was] = j.asDecision(open[was].ID)
			j.Action = choiceMark + open[was].ID + "\\|your decision]]"
		} else if was >= 0 {
			open = slices.Delete(open, was, was+1)
		}
		at := slices.IndexFunc(out, func(c Class) bool { return strings.EqualFold(c.Name, j.Class) })
		if at < 0 {
			at, out = len(out), append(out, Class{Name: j.Class})
		}
		c, f := &out[at], Finding{j.What, j.Evidence, j.Action, j.Issue}
		if k := slices.IndexFunc(c.Findings, func(o Finding) bool { return o.What == f.What }); k >= 0 {
			if f.Issue == 0 {
				f.Issue = c.Findings[k].Issue
			}
			c.Findings[k] = f
		} else {
			c.Findings = append(c.Findings, f)
		}
	}
	if len(faults) > 0 {
		return nil, nil, 0, refuse(strings.Join(faults, "; "))
	}
	return out, append(open, end...), len(in) - none, nil
}

// next gives the number after the highest of the decisions ds.
func next(ds []Decision) int {
	n := 0
	for _, d := range ds {
		k, _ := strconv.Atoi(strings.TrimPrefix(d.ID, "decision-"))
		n = max(n, k)
	}
	return n + 1
}

// pugh gives the decision matrix of d for obs: today is the datum, each option a candidate.
func pugh(d Decision) string {
	type criterion struct {
		Key    string `yaml:"key"`
		Label  string `yaml:"label"`
		Weight int    `yaml:"weight"`
		Better string `yaml:"better"`
		Kind   string `yaml:"kind"`
	}
	type candidate struct {
		Key   string         `yaml:"key"`
		Label string         `yaml:"label"`
		Marks map[string]int `yaml:"marks"`
	}
	m := struct {
		Title      string              `yaml:"title"`
		Criteria   []criterion         `yaml:"criteria"`
		Datum      map[string][]string `yaml:"datum"`
		Candidates []candidate         `yaml:"candidates"`
	}{Title: d.Title, Datum: map[string][]string{"prefer": {"today"}}}
	none := map[string]int{}
	for _, k := range d.Criteria {
		m.Criteria = append(m.Criteria, criterion{k.Key, k.Label, k.Weight, "higher", "judged"})
		none[k.Key] = 0
	}
	m.Candidates = []candidate{{"today", "Today: " + d.Today, none}}
	for _, o := range d.Options {
		m.Candidates = append(m.Candidates, candidate{o.ID, o.Text, o.Marks})
	}
	b, _ := yaml.Marshal(m) // plain data always has a YAML text
	return "```pugh\n" + string(b) + "```\n"
}
