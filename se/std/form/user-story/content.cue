// The form se-std/form/user-story (TPL1.11): what a person does, and what the product does.

template: {name: "form/user-story", version: "2.1.0", ancestry: ["se-std/form"], steps: ["2.1"]}

UserStory: {
	Form
	id!: =~"^S[0-9]+$"
	// Who wants it?
	as_a!:    #Text
	// What do they want to do?
	i_want!: #Text
	// What do they get from it?
	so_that!: #Text
	// Which values does it come from?
	from!: #Refs
	// What does the person do, step by step?
	story!: [_, ...] & [...close({
		// One step of the person.
		you_do!: #Text
		// What the product does in answer.
		it_does!: #Text
	})]
	// Which risks and assumptions does it rely on?
	relies_on?: #Refs
}

#UserStory: UserStory
