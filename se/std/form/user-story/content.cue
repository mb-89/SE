// The form se-std/form/user-story (TPL1.11): what a person does, and what the product does.

template: {name: "form/user-story", version: "2.0.0", ancestry: ["se-std/form"], steps: ["2.1"]}

UserStory: {
	Form
	id!: =~"^S[0-9]+$"
	// Who wants it?
	as_a!:    #Text
	i_want!:  #Text
	so_that!: #Text
	// Which values does it come from?
	from!: #Refs
	// What does the person do, step by step?
	story!: [_, ...] & [...close({
		you_do!:  #Text
		it_does!: #Text
	})]
	// Which risks and assumptions does it rely on?
	relies_on?: #Refs
}

#UserStory: UserStory
