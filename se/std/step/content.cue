// The base template of the outputs of the steps, se-std/step (TPL1). Each step template has its fields and may only
// narrow them. The gate keeps the template's name, its version and the history of a document, so no field repeats them.
//
// A rule across rows or fields stands in the hidden field _rules, by its text: at is the place that it is about, and
// holds says whether it holds. The gate judges the rules of a complete document.

template: {name: "step", version: "1.0.0", ancestry: []}

// A letter first, then letters, digits, dots, hyphens and underscores.
#Code: =~"^[A-Za-z][A-Za-z0-9._-]*$"

// A text that is not empty and holds no <placeholder> of a draft.
#Text: string & !="" & !~"<[a-z][^<>]*>"

// The answer to a question that only a reader can judge.
#Answer: close({
	met!: "yes" | "partly" | "no"
	// It stops the work until it is met.
	blocks?:   bool
	evidence!: #Text
})

// A choice that somebody else must make.
#OpenPoint: close({
	point!: #Text
	options!: [_, _, ...] & [...#Text]
})

// Step is the open shape that a child embeds; #Step is the closed template. A child writes the field step
// first, so that its own fields come after these.
Step: {
	// A short name of its own in the project.
	id!: #Code
	// What it is about, in one line.
	title!: #Text
	// What it comes to, in one sentence.
	bottom_line!: #Text
	// What it covers, in a few sentences.
	overview!: #Text
	// The step of the process that makes it.
	step?: =~"^[0-9]+\\.[0-9]+$"
	// The needs, goals or requirements it serves.
	serves?: [_, ...] & [...#Code]
	_rules: {...}
}

#Step: Step
