// The form se-std/form/scope (TPL1.8): what the first version has, what it never gets, and what comes later.

template: {name: "form/scope", version: "1.0.0", ancestry: ["se-std/form"], steps: ["1.7"]}

Scope: {
	Form
	// What does the first version have?
	scope!: #Texts
	// What does it leave out for good?
	non_goals!: [_, ...] & [...close({
		what!: #Text
		why!:  #Text
	})]
	// What comes later?
	later?: [_, ...] & [...close({
		what!: #Text
		// What must the first version keep free for it?
		room!: #Text
	})]
}

#Scope: Scope
