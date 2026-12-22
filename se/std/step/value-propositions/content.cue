// The template se-std/step/value-propositions (TPL1.6). Step 1.5: who gains what, and how sure that is.

import "list"

template: {name: "step/value-propositions", version: "1.0.0", ancestry: ["se-std/step"]}

// VP and a number, such as VP1.
#VP: =~"^VP[0-9]+$"

// ValuePropositions is the open shape; #ValuePropositions is the closed template.
ValuePropositions: {
	Step
	step: "1.5"
	propositions!: [_, ...] & [...close({
		id!: #VP
		// One group of people.
		for_whom!: #Text
		// The problem or goal, in their words.
		need!:    #Text
		offer!:   #Text
		benefit!: #Text
		// What they use now, or "none".
		alternative!: #Text
	})]
	// What supports each proposition: a guess shows as a guess.
	support!: [_, ...] & [...close({
		proposition!: or(_propositions)
		basis!:       "evidence" | "assumption"
		// The source of the evidence, or the test of the assumption.
		source_or_test!: #Text
	})]
	// What a reader could expect and does not get.
	not_offered?: [...#Text]
	_propositions: [for p in propositions {p.id}]
	_supported: [for s in support {s.proposition}]
	_rules: {
		"each proposition has an ID of its own": {at: "/propositions", holds: list.UniqueItems(_propositions)}
		"each proposition has a row that supports it": {
			at: "/support"
			holds: !list.Contains([for p in _propositions {list.Contains(_supported, p)}], false)
		}
	}
}

#ValuePropositions: ValuePropositions
