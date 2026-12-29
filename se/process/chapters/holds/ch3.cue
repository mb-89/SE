// What the output of each step of chapter 3 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

// #Record are the fields of each requirement beside its ID and its statement, for each kind.
#Record: {
	kind: string
	kinds: [string, ...string]
	fields: [
		{name: "Kind", says: kind, short: true, one_of: kinds},
		{name: "Phase", says: "the lifecycle phase it applies in", short: true, one_of: #Phases},
		{name: "Verification", says: "test, analysis, inspection or demonstration, for each facet its own; a pass value only where one must be met", short: true, facets: true, one_of: ["test", "analy", "inspect", "demonstrat"]},
		{name: "Why", says: "what we win with it and what breaks without it, readable without the sources"},
		{name: "From", says: "the use case, value proposition or RAID entry it comes from", short: true},
		{name: "Adds", says: "what it says that its source does not: a condition, a number, a state or a pass value; empty means it is a tag, not a requirement", short: true},
	]
}

// #Phases are the phases of the lifecycle, by their numbers.
#Phases: ["1", "2", "3", "4", "5a", "5b", "6", "7", "8"]

// #SubCharacteristics are those of the qualities of ISO/IEC 25010:2023.
#SubCharacteristics: ["completeness", "correctness", "appropriateness", "time behaviour", "resource utilization", "capacity", "co-existence", "interoperability",
	"appropriateness recognizability", "learnability", "operability", "user error protection", "user engagement", "inclusivity", "user assistance", "self-descriptiveness",
	"faultlessness", "availability", "fault tolerance", "recoverability", "confidentiality", "integrity", "non-repudiation", "accountability", "authenticity", "resistance",
	"modularity", "reusability", "analysability", "modifiability", "testability", "adaptability", "scalability", "installability", "replaceability",
	"operational constraint", "risk identification", "fail safe", "hazard warning", "safe integration"]

// #Statement is the form of each requirement.
#Statement: "in the form \"[Condition,] {project} shall | should [provide <whom> with the ability to | be able to] <process verb> <object> [details]\": what, not how; the first sentence is the general rule, facets a, b, c each refine it with one idea in one sentence, exceptions come last; every number has a unit and a source, or a * marks it as a guess"

uses: {
	"3.1": holds: [{
		in: "ch3/applicability-matrix/"
		table: {
			says: "Rows: the use cases, and the quality characteristics of ISO/IEC 25010. Columns: the lifecycle phases 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance, 7 refurbishment, 8 disposal. Mark each cell that applies; a marked cell with no requirement is a gap. A quality that \"Settled\" names needs no row"
			rows: ["Functional suitability", "Performance efficiency", "Compatibility", "Interaction capability", "Reliability", "Security", "Maintainability", "Flexibility", "Safety"]
			columns: #Phases
			settled: "Settled"
		}
		lines: [{name: "Settled", says: "the phases and the qualities that never apply, each with its reason; none, when each applies", none: true}]
		names: [{prefix: "UC", from: "ch2/use-cases/"}]
		open: #Open
	}]
	"3.2": holds: [{
		in: "ch3/functional-requirements/"
		items: {
			prefix: "F"
			says:   "one functional requirement; each use case's main path, variations and failures have requirements, and each value proposition and goal is delivered by named requirements: here each is named, and the gate judges it; " + #Statement
			labels: (#Record & {kind: "functional", kinds: ["functional"]}).fields
			one_of: ["shall", "should"]
			saved:  true
		}
		open: [
			#Open[0],
			"whether the place of a requirement in its priority is written down (PICK, Wiegers)",
			"in which step the glossary is written, where alone the terms of the requirements live",
		]
	}, {
		in: "ch3/functional-requirements/"
		items: {
			prefix: "IF"
			says:   "one interface requirement for each box of the context diagram, solution-free: what crosses, which way, which fixed outside standard, \"as defined in\" its definition; " + #Statement
			labels: (#Record & {kind: "interface", kinds: ["interface"]}).fields
			one_of: ["shall", "should"]
			saved:  true
		}
	}, {
		in: "ch3/functional-requirements/"
		items: {
			prefix:   "C"
			says:     "one constraint, " + #Statement
			labels:   (#Record & {kind: "constraint", kinds: ["constraint"]}).fields
			one_of:   ["shall", "should"]
			optional: true
			saved:    true
		}
	}]
	"3.3": holds: [{
		in: "ch3/quality-requirements/"
		items: {
			prefix: "Q"
			says:   "one quality requirement, with its scenario and measure: source, stimulus, artifact, environment, response, response measure; " + #Statement
			labels: (#Record & {kind: "quality, with its sub-characteristic", kinds: #SubCharacteristics}).fields
			one_of: ["shall", "should"]
			saved:  true
		}
		names: [{prefix: "UC", from: "ch2/use-cases/", also: "ch3/functional-requirements/"}]
		titles: [{by: "Need", from: "ch1/value-propositions/", also: "ch3/functional-requirements/"}]
		open: [#Open[0], "in which field of the record the scenario and its measure stand", "whether the rating in the utility tree and the levels of Planguage are written down, or are only a help"]
	}]
	"3.4": holds: [{
		in:       "ch3/assumptions-into-raid/"
		register: [
			{prefix: "A", says: "each assumption (or none, on a line of its own)", none: true},
			{prefix: "DEP", says: "each dependency", optional: true},
			{prefix: "I", says: "each issue", optional: true},
			{prefix: "R", says: "each risk", optional: true},
			{prefix: "DEC", says: "each decision", optional: true},
			{prefix: "D", says: "each debt", optional: true},
		]
		open: [#Open[0], "whether this step brings only assumptions into the register, as its name says, or each entry of the chapter"]
	}]
}
