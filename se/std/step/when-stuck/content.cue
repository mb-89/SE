// The template se-std/step/when-stuck (TPL1.33). Step 7.4: what holds a worker up, and the one thing it asks for.

template: {name: "step/when-stuck", version: "1.0.0", ancestry: ["se-std/step"]}

// WhenStuck is the open shape; #WhenStuck is the closed template.
WhenStuck: {
	Step
	step:   "7.4"
	card!:  #Code
	phase!: "design" | "build"
	// The move or check that failed, with its command.
	where!: #Text
	tried!: [_, ...] & [...close({
		attempt!: #Text
		result!:  #Text
	})]
	// The cause, or "unknown".
	cause!: #Text
	// What shows the cause, or what was looked at.
	evidence!: [_, ...] & [...#Text]
	// Two or more, each with what follows from it.
	options!: [_, _, ...] & [...close({
		option!:      #Text
		consequence!: #Text
	})]
	// The one decision or input that the person must give.
	ask!: #Text
}

#WhenStuck: WhenStuck
