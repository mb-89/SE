// The form se-std/form/value-propositions (TPL1.6): what gets better, for whom, and how we see it.

import "list"

template: {name: "form/value-propositions", version: "1.0.0", ancestry: ["se-std/form"], steps: ["1.5"]}

ValuePropositions: {
	Form
	values!: [_, ...] & [...close({
		id!:   =~"^V[0-9]+$"
		name!: #Text
		// Who gets it?
		for!: #Text
		// Which need does it answer?
		need!: #Text
		// What does the product do for it?
		offer!: #Text
		// How will we see that it works?
		measure!: #Text
	})]
	_rules: "each value has an ID of its own": {at: "/values", holds: list.UniqueItems([for v in values {v.id}])}
}

#ValuePropositions: ValuePropositions
