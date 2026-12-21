// The shapes of a work item (PS2.6, F56.b, F56.c): the plan card, the design input and the design output. The
// file names no path and refers only to #Item, so it can move to the generic template set unchanged (DEC-U78).
package templates

// #Card is a work package as the plan cuts it, with its group's values filled in.
#Card: {
	@extends(Item)

	// The kind of work.
	kind!: "spike" | "enabler" | "feature" | "port" | "tool" | "page" | "content"
	// The requirement facets and decisions it delivers.
	serves!: [...string] & [_, ...]
	// The work packages whose output it uses.
	in!: [...string]
	// One process sentence, about 10 words.
	do!: string & !=""
	// What it delivers, in a few words.
	out!: string & !=""
	// The files or folders it owns.
	where!: [...string] & [_, ...]
	// The checks that show it, as short phrases.
	test!: string & !=""
	// The standard names it writes or answers.
	names?: [...string]
	// A source and what to look for in it.
	refs?: [...string]
	// Inherited open points.
	open?: [...string]
	// Boilerplate that merges under the plan bless (F56.g).
	trivial?: bool
	// The element, from the group unless the card sets it.
	element?: string
	// Who reviews it, from the group unless the card sets it.
	review?: "person" | "agent"
	// The phase, from the group unless the card sets it.
	phase?: string
	// The agent's own guess of the build minutes (DEC-U50). A card without it is an error (DEC-U68).
	estimate_min!: int & >0
}

// #Part is a piece of a Markdown body: the text before its first heading, its headings in order, and one part per
// heading. The parts of a body are its "## " headings; the parts of a "## " part are its "### " headings.
#Part: {
	// The text before the first heading of this level.
	lead: string
	// The headings of this level, one per line, in order.
	outline: string
	// One part per heading, by its heading text.
	sections: {...}
}

// #DesignInput is the design input of a work package, with its design output once it is built.
#DesignInput: {
	@extends(Item)

	// The group of the package.
	group?: string
	// The requirement facets and decisions it delivers.
	serves!: [...string] & [_, ...]
	// The work packages whose output it uses.
	in!: [...string]
	// The files or folders it owns.
	where!: [...string] & [_, ...]
	// The agent's own guess of the build minutes (DEC-U50, DEC-U68).
	estimate_min!: int & >0
	// The Markdown body.
	body!: {
		// The title and the line "Outcome:" (DEC-U53).
		lead: string & =~"(?m)^Outcome: \\S"
		// "For the person" comes first; only the version list may stand before it (DEC-U51).
		outline: string & =~"^(Versions\n)?For the person(\n|$)"
		// One part per "## " heading.
		sections: {
			// The version list.
			Versions?: #Part
			// The executive summary the person blesses.
			"For the person"!: #Part & {lead: !=""}
			// The decisions, with reasons and what was rejected.
			Decisions!: #Part
			// Each way in and out: who calls, through what, which messages.
			Interfaces!: #Part
			// The tests the package writes.
			Tests!: #Part
			// The failure line of each test before the build.
			Red?: #Part
			// Questions for the person.
			Open?: #Part
			// The design output, written after the build (DEC-U80).
			"Design output"?: #DesignOutput
			...
		}
	}
}

// #DesignOutput is the design output part of a work package, written after the build.
#DesignOutput: {
	// The line "Outcome:" again, and whether it was reached (DEC-U53).
	lead: string & =~"(?m)^Outcome: \\S"
	// "For the person" first and "Time" last (DEC-U71).
	outline: string & =~"^For the person(\n|$)" & =~"(^|\n)Time$"
	// One part per "### " heading.
	sections: {
		// The executive summary the person blesses.
		"For the person"!: #Part & {lead: !=""}
		// The session's minutes: work, overhead and lost (DEC-U71).
		Time!: #Part & {lead: =~"\\*\\*Work:\\*\\*" & =~"\\*\\*Overhead:\\*\\*" & =~"\\*\\*Lost:\\*\\*"}
		...
	}
}
