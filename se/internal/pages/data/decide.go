package data

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"se/internal/msg"
)

// The acts of a decision (PG4). A yes is a bless.
const (
	ActBless   = "bless"   // yes, as it stands; with Suggest, that option
	ActDecline = "decline" // no
	ActAsk     = "ask"     // a question; the decision stays open
	ActPick    = "pick"    // yes, with another option
)

// Decision is one thing that a page asks the person to decide: a gate, a release, a proposal of a retro.
type Decision struct {
	ID, Title string
	Says      string   // what a yes does, in one or two sentences
	Facts     []string // what it rests on, one line each
	Options   []Option // the ways to do it; none: only the one that Says tells
	Suggest   string   // the ID of the option that SE recommends; "" for none
	Acts      []string // what the person may do: ActBless, ActDecline, ActAsk and ActPick
	Button    string   // the words of the yes, such as "Bless gate 3"; "" is "Bless"
	Reason    string   // the label of a text that a yes needs too; "" for none. A no and a question always need theirs
	Press     bool     // it takes only a yes, by a button of its own; else its answer goes with the others by Send
	Direct    bool     // of a Press: the button says it all: one press, and no panel
	Off       string   // why it cannot be decided now; "" when it can
	Version   string   // a hash of what the person sees: an answer to another version is refused
	Answer    *Answer  // what was said before; nil for nothing
}

// Option is one way to do what a decision is about.
type Option struct{ ID, Text string }

// Answer is what the person says to one decision. Without an act it is a comment, and the decision stays open.
type Answer struct {
	ID      string    `json:"id"`
	Act     string    `json:"act,omitempty"`
	Option  string    `json:"option,omitempty"` // of ActPick
	Text    string    `json:"text,omitempty"`
	Version string    `json:"version"`
	By      string    `json:"by,omitempty"` // the page never says these two
	At      time.Time `json:"at,omitzero"`
}

// Closes says whether the answer settles its decision.
func (a Answer) Closes() bool { return a.Act != "" && a.Act != ActAsk }

// Who is the person who pressed the button, with the proof of it.
type Who struct {
	Actor, Proof string // "person", "page button"
	Name         string // as Git knows it, never the address
	At           time.Time
}

// Outcome is what became of one answer: what SE did, in one sentence, or its refusal.
type Outcome struct {
	ID, Text string
	Refusal  *msg.Refusal
}

// Judge gives the refusal of the answer a to one of the decisions ds, or nil.
func Judge(ds []Decision, a Answer) *msg.Refusal {
	no := func(cause, expectation, remedy string) *msg.Refusal {
		return &msg.Refusal{ID: "page/answer", Cause: cause, Expectation: expectation, Remedy: remedy}
	}
	i := slices.IndexFunc(ds, func(d Decision) bool { return d.ID == a.ID })
	if i < 0 {
		return no("the page does not ask about "+a.ID, "an answer to a decision of the page", "open the page again")
	}
	d := ds[i]
	has := func(id string) bool { return slices.ContainsFunc(d.Options, func(o Option) bool { return o.ID == id }) }
	text := strings.TrimSpace(a.Text)
	switch {
	case d.Off != "":
		return no(d.Off, "a decision that is open", "open the page again")
	case a.Version != d.Version:
		return no("this decision has changed since you saw it", "an answer to what the decision says now", "read it again, and answer again")
	case a.Act == "" && text == "":
		return no("the answer to "+d.Title+" is empty", "a choice or a comment", "choose, or write a comment")
	case a.Act != "" && !slices.Contains(d.Acts, a.Act):
		return no("this decision does not take the answer "+a.Act, "one of "+strings.Join(d.Acts, ", "), "open the page again")
	case a.Act == ActAsk && text == "":
		return no("the question is empty", "a question in words", "write your question")
	case a.Act == ActDecline && text == "":
		return no("the reason of the no is missing", "a no says why", "write why not")
	case a.Closes() && d.Reason != "" && text == "":
		return no("a text is missing: "+d.Reason, "a text beside the choice", "write it")
	case a.Act == ActPick && (!has(a.Option) || a.Option == d.Suggest):
		return no("no such other option", "one of the options that the decision names", "choose one of them")
	case a.Act != ActPick && a.Option != "":
		return no("an option without the choice of it", "an option comes with a pick", "open the page again")
	}
	return nil
}

// Did says in a few words what the answer a means for d: "Blessed", "Picked: Use a cache", "Declined", "Asked".
func (d Decision) Did(a Answer) string {
	name := func(id string) string {
		for _, o := range d.Options {
			if o.ID == id {
				return o.Text
			}
		}
		return id
	}
	switch a.Act {
	case ActBless:
		if d.Suggest != "" {
			return "Blessed: " + name(d.Suggest)
		}
		return "Blessed"
	case ActPick:
		return "Picked: " + name(a.Option)
	case ActDecline:
		return "Declined"
	case ActAsk:
		return "Asked"
	}
	return "Commented"
}

// Yes gives the words of the yes.
func (d Decision) Yes() string { return cmp.Or(d.Button, "Bless") }
