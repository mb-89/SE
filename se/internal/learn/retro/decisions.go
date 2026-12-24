package retro

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/msg"
)

// Decision is one thing in a retro that is the person's to decide: what is proposed, why, and the options where there are
// any (LN2.4, F22.e). The document of the retro holds it with its answer, so the answered document is the record.
type Decision struct {
	ID       string      `yaml:"id"` // "decision-01"; the last one is AnythingElse
	Title    string      `yaml:"title"`
	Says     string      `yaml:"says"` // what a yes does
	Findings []Finding   `yaml:"findings,omitempty"`
	Today    string      `yaml:"today,omitempty"` // what exists today: the options are compared with it
	Criteria []Criterion `yaml:"criteria,omitempty"`
	Options  []Option    `yaml:"options,omitempty"`
	Suggest  string      `yaml:"suggest,omitempty"` // the id of the recommended option
	Answer   *Answer     `yaml:"answer,omitempty"`
}

// Option is one way of a decision that a person can pick.
type Option struct {
	ID    string         `yaml:"id"`
	Text  string         `yaml:"text"`
	Marks map[string]int `yaml:"marks,omitempty"` // by the key of the criterion, -2 to 2: how much better than today
}

// Criterion is what the options are compared by; its weight is 1 to 5.
type Criterion struct {
	Key    string `yaml:"key"`
	Label  string `yaml:"label"`
	Weight int    `yaml:"weight"`
}

// Who an answer comes from: the person themselves, on the issue that asks it, or a session that says what the person said in
// its chat.
const (
	ByPerson  = "person"
	BySession = "session"
)

// Answer is what the person said to one version of a decision, on the issue that asks it (PG12). Source is the address of
// their comment; an answer that came through a session has none. With no act it is a comment alone.
type Answer struct {
	Act     string    `yaml:"act,omitempty"`
	Option  string    `yaml:"option,omitempty"`
	Text    string    `yaml:"text,omitempty"`
	Version string    `yaml:"version"`
	By      string    `yaml:"by"`
	Source  string    `yaml:"source,omitempty"`
	At      time.Time `yaml:"at"`
}

// The acts of a person on a decision, by the names that the answers of obs-html have. Ask leaves it open.
const (
	Bless   = "bless"
	Decline = "decline"
	AskBack = "ask"
	Pick    = "pick"
)

const idForm = "decision-%02d"

// AnythingElse is the last decision of every retro.
const AnythingElse = "anything-else"

// Decisions gives what the person decides in a retro that no agent has judged yet: the ad hoc scripts that become a tool or
// go (F22.i), what was done again and cost a piece of work, the
// commands that nobody uses, and the last question. For any other finding SE has one good way, and that is a plan and no question (LN2.11).
func Decisions(r Report) []Decision {
	var out []Decision
	ask := func(title, says string, fs []Finding) {
		if len(fs) > 0 {
			out = append(out, Decision{ID: fmt.Sprintf(idForm, len(out)+1), Title: title, Says: says, Findings: fs})
		}
	}
	ask(scriptsClass, "Each script goes the way that stands beside it.", each(Dispositions(r.Scripts), all, Disposed.moving))
	says := "One work item settles each file: it finds the cause, and a test or a rule holds what is right."
	if n := len(r.Redone); n > mostTold {
		says += fmt.Sprintf(" These cost the most of %d files.", n)
	}
	ask(redoneClass, says, each(told(r.Redone), all, Redone.costly))
	ask(unusedClass, "Each command leaves the project, with its help and its tests. Name the ones that stay.", each(r.Unused, all, Unused.finding))
	return append(out, Decision{ID: AnythingElse, Title: "Anything else?", Says: anything(r)})
}

// Each gives the decision with f done to each of its texts.
func (d Decision) Each(f func(string) string) Decision {
	d.Title, d.Says, d.Today = f(d.Title), f(d.Says), f(d.Today)
	d.Findings, d.Options, d.Criteria = slices.Clone(d.Findings), slices.Clone(d.Options), slices.Clone(d.Criteria)
	for i := range d.Criteria {
		d.Criteria[i].Label = f(d.Criteria[i].Label)
	}
	for i, x := range d.Findings {
		x.What, x.Evidence, x.Action = f(x.What), f(x.Evidence), f(x.Action)
		d.Findings[i] = x
	}
	for i := range d.Options {
		d.Options[i].Text = f(d.Options[i].Text)
	}
	return d
}

// Version names the decision of the retro as a person sees it: an answer to another text is no answer to this one.
func (d Decision) Version(retro int) string {
	d.Answer = nil
	b, _ := yaml.Marshal(d) // plain data always has a YAML text
	sum := sha256.Sum256(append(fmt.Appendf(nil, "%d\n", retro), b...))
	return hex.EncodeToString(sum[:8])
}

// Decided says whether the person closed the decision.
func (d Decision) Decided() bool {
	return d.Answer != nil && (d.Answer.Act == Bless || d.Answer.Act == Decline || d.Answer.Act == Pick)
}

// Chosen gives the option that the answer takes: the picked one, or the recommended one of a bless.
func (d Decision) Chosen() (Option, bool) {
	id := d.Suggest
	if d.Answer != nil && d.Answer.Act == Pick {
		id = d.Answer.Option
	}
	i := slices.IndexFunc(d.Options, func(o Option) bool { return o.ID == id })
	if i < 0 {
		return Option{}, false
	}
	return d.Options[i], true
}

// Decide writes the answer a to the decision id of ds, and gives what it became, such as "Blessed.". A decision has one
// answer: the same one again changes nothing, and another one after the decision is refused.
func Decide(retro int, ds []Decision, id string, a Answer) (string, error) {
	i := slices.IndexFunc(ds, func(d Decision) bool { return d.ID == id })
	if i < 0 {
		return "", msg.Refuse(errid.LearnRetroDecision, "the retro has no decision "+id, "a decision of the newest retro", "read the report of the newest retro again")
	}
	d := &ds[i]
	a.Text = strings.TrimSpace(a.Text)
	no := func(cause, expected, remedy string) (string, error) {
		return "", msg.Refuse(errid.LearnRetroAnswer, d.Title+": "+cause, expected, remedy)
	}
	if d.Answer != nil && d.Answer.Act == a.Act && d.Answer.Option == a.Option && d.Answer.Text == a.Text && d.Answer.Version == a.Version {
		return d.Answer.said(), nil
	}
	switch {
	case a.Version != d.Version(retro):
		return no("it has changed since you read it", "an answer to the text as it is now", "read the report of the newest retro again, then answer")
	case d.Decided():
		return no("it is decided already: "+d.Answer.said(), "one answer to each decision", "change the issue that came of it; the next retro asks again when it finds it again")
	case !slices.Contains([]string{"", Bless, Decline, AskBack, Pick}, a.Act), d.ID == AnythingElse && a.Act != "":
		return no("the answer "+a.Act+" is not one of it", "bless, decline, ask or pick; words alone on the last question", "the person answers on the issue")
	case a.Text == "" && (a.Act == "" || a.Act == Decline || a.Act == AskBack):
		return no("the answer has no words", "words with a no, a question or a comment", "the person writes them on the issue")
	case (a.Act == Pick) != (a.Option != ""):
		return no("an option goes with a pick", "a pick that names one option", "the person names the option on the issue")
	}
	next := *d
	next.Answer = &a
	if _, ok := next.Chosen(); !ok && (a.Act == Pick || a.Act == Bless && len(d.Options) > 0) {
		return no("no option is chosen", "one of its options", "the person names the option on the issue")
	}
	*d = next
	return a.said(), nil
}

// said gives the answer in words.
func (a Answer) said() string {
	return map[string]string{Bless: "Blessed.", Decline: "Declined.", AskBack: "Your question is with the session.", Pick: "Picked.", "": "Your words are kept."}[a.Act]
}

// Trailer is the key of the last lines of the commit that builds a blessed decision: "SE-Decision: retro-3/decision-02".
const Trailer = "SE-Decision"

// Name gives the name of the decision id of the retro in the trailer.
func Name(retro int, id string) string { return fmt.Sprintf("retro-%d/%s", retro, id) }

// Brief gives what the session needs to write the issue of the blessed decision d; "" when there is nothing to build.
func Brief(retro int, d Decision) string {
	if d.ID == AnythingElse || !d.Decided() || d.Answer.Act == Decline {
		return ""
	}
	var s strings.Builder
	fmt.Fprintf(&s, "blessed: %s, %s", Name(retro, d.ID), d.Title)
	if o, ok := d.Chosen(); ok {
		s.WriteString("\nthe chosen option: " + o.Text)
	} else {
		s.WriteString("\n" + d.Says)
	}
	if d.Answer.Text != "" {
		s.WriteString("\nthe person's words: " + d.Answer.Text)
	}
	for _, f := range d.Findings {
		fmt.Fprintf(&s, "\n- %s: %s; %s", f.What, f.Evidence, f.Action)
	}
	helps := "the requirement that the change helps"
	if d.Title == stepsRepeat {
		helps += ", and F22.e, for it builds a tool"
		s.WriteString("\nThe tool names this step under `replaces:` in its manifest.")
	}
	if d.Answer.By == BySession { // a project with no se-flow has no issues that SE knows of
		fmt.Fprintf(&s, "\nDo it in this project. A change of what the project does starts with its requirement in docs/need.md, and the later steps follow."+
			"\nWrite (%s) into that requirement, so that the next retro knows it is taken up.", Name(retro, d.ID))
		return s.String()
	}
	fmt.Fprintf(&s, "\nWrite one issue for all of it. It names %s. "+
		"It says: find and fix all of them, and any further one. No measured time goes into it."+
		"\nThe commit that builds it ends with the trailer %s: %s", helps, Trailer, Name(retro, d.ID))
	return s.String()
}

// Titled gives the title of the decision with its number.
func Titled(number int, d Decision) string { return fmt.Sprintf("%d. %s", number, d.Title) }

// decide gives the last chapters of the vault: what the person decides, with a chapter for each decision.
func decide(retro int, ds []Decision) []note {
	var under []note
	var rows strings.Builder
	open := 0
	for i, d := range ds {
		n := note{slug: d.ID, title: d.Title, under: true}
		if d.ID != AnythingElse {
			n.title = Titled(i+1, d) // the person names it by this number in the chat
		}
		var s strings.Builder
		if d.ID != AnythingElse {
			s.WriteString(bluf(d.Says))
			for _, f := range d.Findings {
				way := ""
				if len(d.Options) == 0 {
					way = "; " + f.Action
				}
				fmt.Fprintf(&s, "- %s: %s%s\n", f.What, f.Evidence, way)
			}
			for _, o := range d.Options {
				mark := ""
				if o.ID == d.Suggest {
					mark = " (recommended)"
				}
				fmt.Fprintf(&s, "- **%s**%s: %s\n", o.ID, mark, o.Text)
			}
			if len(d.Criteria) > 0 {
				s.WriteString("\n" + pugh(d))
			}
		} else {
			s.WriteString(d.Says + "\n")
		}
		state := "open"
		if a := d.Answer; a != nil {
			state = a.said()
			if o, ok := d.Chosen(); ok && a.Act == Pick {
				state += " " + o.Text
			}
			s.WriteString("\n**" + state + "**")
			if a.Text != "" {
				s.WriteString(" “" + a.Text + "”")
			}
			if a.Source != "" {
				s.WriteString(" ([on the issue](" + a.Source + "))")
			}
			if a.By == BySession {
				s.WriteString(" (through the session)")
			}
			s.WriteString("\n")
		}
		if d.ID != AnythingElse && !d.Decided() {
			open++
		}
		n.body = s.String()
		under = append(under, n)
		fmt.Fprintf(&rows, "- [[%s|%s]]: %s\n", d.ID, n.title, state)
	}
	line := "Nothing waits for your decision."
	if open > 0 {
		line = sentenceStart(count(open, "decision waits", "decisions wait")) + " for you."
	}
	return append([]note{{slug: decideSlug, title: "The person decides", body: bluf(line) + rows.String()}}, under...)
}

const decideSlug = "the-person-decides"

// Answered gives the files of the vault that change with the answers.
func Answered(retro int, ds []Decision) map[string]string {
	files := map[string]string{}
	for _, n := range decide(retro, ds) {
		files[n.slug+".md"] = n.file()
	}
	return files
}
