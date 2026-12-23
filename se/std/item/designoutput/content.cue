// The design output of a work package, se-std/item/designoutput (PS2.6, SET1.5; F56.b, F56.c).

template: {name: "item/designoutput", version: "1.0.0", ancestry: [], uses: ["se-std/item/part"], home: "front-matter"}

// DesignOutput is the design output part of a work package, written after the build.
DesignOutput: {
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

#DesignOutput: DesignOutput
