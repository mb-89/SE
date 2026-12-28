// The template of a requirement, se-std/item/requirement: one file for each requirement, its parts a, b, c inside it. It
// holds each field of the requirement record (the method card), and it is provisional: the person has not seen the fields yet.
// It does not build on se-std/item, for a requirement has no title: its text says what it is.

template: {name: "item/requirement", version: "1.1.0", ancestry: [], home: "front-matter"}

#Text: string & =~"\\S"
// The phases of the life cycle in which it applies, each in quotes where it is a bare number.
#Phase: "1" | "2" | "3" | "4" | "5a" | "5b" | "6" | "7" | "8"
// A section with text.
#Said: close({
	lead!:     #Text
	outline?:  string
	sections?: {...}
})

#Requirement: close({
	// Capital letters and a number, such as F31. It is stable, and nothing else ever gets it. A part adds its letter: F31.a.
	id!: string & =~"^[A-Z]+-?[0-9]+$"
	// The template of this requirement.
	template?: #Text
	// What the file is, for everything that reads the items of a project.
	kind!: "requirement"
	// The kind of requirement.
	type!: "functional" | "quality" | "constraint" | "interface"
	// The qualities it touches, each with its sub-characteristic: "Performance: time behaviour".
	qualities?: [#Text, ...#Text]
	phases!: [#Phase, ...#Phase]
	// The use cases, the value propositions and the entries of the register that it comes from, the main one first.
	from!: [#Text, ...#Text]
	body!: close({
		// The text, before the first heading: the general rule, then a line for each part, "a. Name: what it refines".
		lead!:    #Text
		outline?: string
		sections!: close({
			// How it is verified: a test, an analysis, an inspection or a demonstration, and when it passes. A line can name its
			// parts: "a, b. Inspection of a sample".
			"Verification"!: #Said
			// What we win with it and what breaks without it, readable without the sources.
			"Why"!: #Said
			// What it says that its source does not: a condition, a number, a state or a pass value.
			"Adds"!: #Said
			// What the person decided after a day that the heading names, and the words that stood in the text before. SE reads none
			// of them as text of the requirement.
			[=~"^Decided since \\S"]: #Said
			// Changes that nobody decided yet. SE reads none of them as text of the requirement.
			"Proposed, not decided"?: #Said
		})
	})

	// A quality names its sub-characteristic.
	if type != _|_ if type == "quality" {
		qualities!: _
	}
})
