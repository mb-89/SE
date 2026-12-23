// The design input of a work package, se-std/item/designinput (PS2.6, SET1.5; F56.b, F56.c).

template: {name: "item/designinput", version: "1.0.0", ancestry: ["se-std/item"], uses: ["se-std/item/part", "se-std/item/designoutput"], home: "front-matter"}

// DesignInput is the design input of a work package, with its design output once it is built.
DesignInput: {
	Item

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

#DesignInput: DesignInput
