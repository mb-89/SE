// The form se-std/form/prior-art (TPL1.5): what exists already, and what we take from it.

template: {name: "form/prior-art", version: "1.1.0", ancestry: ["se-std/form"], steps: ["1.4"]}

PriorArt: {
	Form
	// What exists already?
	found!: [_, ...] & [...close({
		// Its name.
		what!: #Text
		// What does it do well?
		good!: #Text
		// What does it lack for us?
		bad!: #Text
		// Where can a reader see it?
		source!: #Text
	})]
	// Where did we look?
	looked_in!: #Texts
	// Where did we not look, and why?
	not_in?: #Texts
	// What do we take over, and what do we do in another way?
	used!: #Texts
}

#PriorArt: PriorArt
