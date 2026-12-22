// The template se-std/step/decision-record (TPL1.23). Step 5.4, and each decision item: what was decided and why.

import "list"

template: {name: "step/decision-record", version: "1.0.0", ancestry: ["se-std/step"]}

// A and a number, such as A1.
#A: =~"^A[0-9]+$"

// DecisionRecord is the open shape; #DecisionRecord is the closed template.
DecisionRecord: {
	Step
	step: "5.4"
	// Who wrote it: the step 5.4, or a decision item.
	source!: "step" | "item"
	// The card that the decision belongs to.
	card!: #Code
	serves!: [_, ...] & [...#Code]
	status!: "proposed" | "decided" | "superseded"
	// The record that replaces it, once it is superseded.
	superseded_by?: #Code
	// What to decide, and why now.
	question!: #Text
	// Two or more. One of them can be to do nothing.
	options!: [_, _, ...] & [...close({
		id!:      #A
		option!:  #Text
		for!:     #Text
		against!: #Text
	})]
	chosen!: or(_options)
	// Why, by what speaks for and against it.
	why!: #Text
	// What changes, what becomes harder, and what it touches.
	consequences!: [_, ...] & [...#Text]
	_options: [for o in options {o.id}]
	_rules: {
		"each option has an ID of its own": {at: "/options", holds: list.UniqueItems(_options)}
		"a superseded record names the one that replaces it, and no other does": {
			at:    "/superseded_by"
			holds: (status == "superseded") == (superseded_by != _|_)
		}
	}
}

#DecisionRecord: DecisionRecord
