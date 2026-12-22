// The template se-std/step/delta (TPL1.4). Step 1.3: what changes against a named baseline.

import "list"

template: {name: "step/delta", version: "1.0.0", ancestry: ["se-std/step"]}

// C and a number, such as C1.
#C: =~"^C[0-9]+$"

// I and a number, such as I1.
#I: =~"^I[0-9]+$"

// Delta is the open shape; #Delta is the closed template.
Delta: {
	Step
	step: "1.3"
	// What it changes, by its ID and its version.
	baseline!: #Text
	// Why the baseline has to change.
	reason!: #Text
	// Only what differs from the baseline. An added thing has no From, a removed one no To.
	changes!: [_, ...] & [...close({
		id!:      #C
		kind!:    "add" | "change" | "remove"
		subject!: #Text
		from?:    #Text
		to?:      #Text
		reason!:  #Text
		// The requirements that ask for it.
		traces_to!: [_, ...] & [...#Code]
	})]
	// What the changes touch outside the baseline. None: it touches nothing.
	impact?: [...close({
		id!:   #I
		item!: #Text
		touched_by!: [_, ...] & [...or(_changes)]
		needs!: #Text
	})]
	_changes: [for c in changes {c.id}]
	_rules: {
		"each change has an ID of its own": {at: "/changes", holds: list.UniqueItems(_changes)}
		"an added thing has only To, a removed one only From, and a changed one both": {
			at: "/changes"
			holds: !list.Contains([for c in changes {(c.from != _|_) == (c.kind != "add") && (c.to != _|_) == (c.kind != "remove")}], false)
		}
	}
}

#Delta: Delta
