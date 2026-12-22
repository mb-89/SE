// The template se-std/step/usage-in-the-stories (TPL1.26). Step 6.1: who uses which element in a story, and what they get.

import "list"

template: {name: "step/usage-in-the-stories", version: "1.0.0", ancestry: ["se-std/step"]}

// U and a number, such as U1.
#U: =~"^U[0-9]+$"

// UsageInTheStories is the open shape; #UsageInTheStories is the closed template.
UsageInTheStories: {
	Step
	step: "6.1"
	serves!: [_, ...] & [...#Code]
	// The story, by its ID.
	story!: #Code
	usages!: [_, ...] & [...close({
		id!: #U
		// The number of the step in the story.
		story_step!: int & >0
		actor!:      #Text
		element!:    #Text
		does!:       #Text
		gets!:       #Text
	})]
	questions!: close({
		// Does each step of the story have a usage?
		C1!: #Answer
		// Is each element that is used one of the element structure?
		C2!: #Answer
	})
	_rules: "each usage has an ID of its own": {at: "/usages", holds: list.UniqueItems([for u in usages {u.id}])}
}

#UsageInTheStories: UsageInTheStories
