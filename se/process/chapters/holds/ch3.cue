// What the output of each step of chapter 3 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

// #Record are the fields of each requirement beside its ID and its statement, for each kind.
#Record: {
	kind: string
	fields: [
		{name: "Kind", says: kind, short: true},
		{name: "Phase", says: "the lifecycle phase it applies in", short: true},
		{name: "Verification", says: "test, analysis, inspection or demonstration, for each facet its own; a pass value only where one must be met", short: true, facets: true},
		{name: "Why", says: "what we win with it and what breaks without it, readable without the sources"},
		{name: "From", says: "the use case, value proposition or RAID entry it comes from", short: true},
		{name: "Adds", says: "what it says that its source does not: a condition, a number, a state or a pass value; empty means it is a tag, not a requirement"},
	]
}

// #Statement is the form of each requirement.
#Statement: "in the form \"[Condition,] {project} shall | should [provide <whom> with the ability to | be able to] <process verb> <object> [details]\": what, not how; the first sentence is the general rule, facets a, b, c each refine it with one idea in one sentence, exceptions come last"

uses: {
	"3.1": holds: [{
		in: "ch3/applicability-matrix/"
		table: {
			says: "Rows: the use cases, and the quality characteristics of ISO/IEC 25010. Columns: the lifecycle phases 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance, 7 refurbishment, 8 disposal. Mark each cell that applies; a marked cell with no requirement is a gap"
			rows: ["Functional suitability", "Performance efficiency", "Compatibility", "Interaction capability", "Reliability", "Security", "Maintainability", "Flexibility", "Safety"]
			columns: ["1", "2", "3", "4", "5a", "5b", "6", "7", "8"]
		}
		lines: [{name: "Settled", says: "the phases and the qualities that never apply, each with its reason"}]
		names: [{prefix: "UC", from: "ch2/use-cases/"}]
		open: [#Open[0], "whether every project takes these nine qualities and these phases"]
	}]
	"3.2": holds: [{
		in: "ch3/functional-requirements/"
		items: {
			prefix: "F"
			says:   "one functional requirement, " + #Statement
			labels: (#Record & {kind: "functional"}).fields
			one_of: ["shall", "should"]
		}
		names: [{prefix: "UC", from: "ch2/use-cases/"}]
		titles: [{by: "Need", from: "ch1/value-propositions/"}]
		open: [
			#Open[0],
			"in which step the constraints (C) and the interface requirements (IF) are written; here until then",
			"whether the place of a requirement in its priority is written down (PICK, Wiegers)",
			"whether each project keeps a glossary for its terms, and in which step",
		]
	}, {
		in: "ch3/functional-requirements/"
		items: {
			prefix: "IF"
			says:   "one interface requirement for each box of the context diagram, solution-free: what crosses, which way, which fixed outside standard, \"as defined in\" its definition; " + #Statement
			labels: (#Record & {kind: "interface"}).fields
			one_of: ["shall", "should"]
		}
	}, {
		in: "ch3/functional-requirements/"
		items: {
			prefix:   "C"
			says:     "one constraint, " + #Statement
			labels:   (#Record & {kind: "constraint"}).fields
			one_of:   ["shall", "should"]
			optional: true
		}
	}]
	"3.3": holds: [{
		in: "ch3/quality-requirements/"
		items: {
			prefix: "Q"
			says:   "one quality requirement, " + #Statement
			labels: (#Record & {kind: "quality, with its sub-characteristic"}).fields
			one_of: ["shall", "should"]
		}
		open: [#Open[0], "whether the scenario, the rating in the utility tree and the levels of Planguage are written down, or are only a help"]
	}]
	"3.4": holds: [{
		in:       "ch3/assumptions-into-raid/"
		register: [{prefix: "A", says: "each assumption"}]
		open: [#Open[0], "whether this step also brings the issues, dependencies, decisions and debts of the chapter into the register"]
	}]
}
