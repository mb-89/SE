// The form se-std/form/user-story (TPL1.11, with TPL1.26): what a person does, and what the product does. Step 6.1 adds the
// usage.

template: {name: "form/user-story", version: "1.0.0", ancestry: ["se-std/form"], steps: ["2.1", "6.1"]}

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
	// How does a reader try it?
	usage?: [_, ...] & [...close({
		try_this!: #Text
		see_this!: #Text
	})]
}

#UserStory: UserStory
