// The prose review (F32): one reviewer reads all prose outputs of a chapter together. Defined once, used per chapter.
package model

#ProseReview: #StepDef & {
	#params: close({
		chapter: int & >=1
		// The uses whose prose outputs the review reads.
		reads: [string, ...string]
	})
	with:   #params
	name:   "Prose review"
	inputs: with.reads
	owns:   ["ch\(with.chapter)/prose-review/"]
	tags:   {"prose-review": true, "chapter-\(with.chapter)": true}
	holds: [{
		in: "ch\(with.chapter)/prose-review/"
		sections: [
			{name: "Bottom line", says: "how many breaks there are, and which to repair first"},
			{name: "Findings", says: "each break with its file, line, rule and repair, or that there is none"},
		]
	}]
	model: {
		suppliers: [
			"The steps whose outputs it reads.",
			"The prose rules (F32).",
		]
		inputs: [
			"Every Markdown output of those steps",
			"The levels `finding.prose.*`",
		]
		process: [
			"1. Check (tool): `se check` on the outputs reports each break that a tool can decide.",
			"2. Review (agent `se-prose-review`): it reads all outputs together and reports each break that the tool cannot decide.",
			"3. Report (agent): write the reviewer's answer to `ch\(with.chapter)/prose-review/report.md`, bottom line first.",
		]
		outputs: [
			"`ch\(with.chapter)/prose-review/report.md`: one finding per break, at the level of its rule",
		]
		customers: [
			"The gate preparation of the chapter",
		]
		enablers: [
			"Simple technical English (ASD-STE100)",
		]
		why: [
			"Prose that breaks the rules costs every later reader. Only a review of all outputs together finds a fact written twice.",
		]
	}
}
