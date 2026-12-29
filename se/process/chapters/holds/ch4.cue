// What the output of each step of chapter 4 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"4.1": holds: [{
		in: "ch4/function-structure/"
		sections: [
			{name: "Function structure", says: "functions, typed flows, stores: ({project}'s overall function with its boundary flows); (each flow with its id, name, kind, type and format, unit where it has one, producer and consumers); (each store, for state sits in stores)"},
			{name: "Function DSM", says: "derived, never drawn by hand", short: true},
			{name: "Clusters", says: "each cluster with its functions, one or two levels: (the share of ties inside groups); (modularity Q); (the types crossing groups)"},
			{name: "Gaps", says: "missing or changed requirements", none: true},
			{name: "Renames count", says: "functions that only restate one requirement", none: true},
		]
		items: {
			prefix: "FN"
			says:   "each function: it turns an input flow into an output flow (verb plus noun), and names no technology"
			labels: [
				{name: "In", says: "the input flow and its type", two: true},
				{name: "Out", says: "the output flow and its type", two: true},
				{name: "Serves", says: "the requirement that it serves, or the function that it enables", short: true},
			]
		}
		names: [{prefix: "F", from: "ch3/functional-requirements/"}]
		skip:  ["Skip 4.1 when most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements."]
		person: ["the clusters, which you confirm together with the step"]
		open: [
			"which kinds a flow can have: the step names an artifact and a signal, its card also a store and a control. Until then those of the step",
			"by which tool the DSM and the clusters are derived, where the project has none. Until there is one, by hand",
		]
	}, {
		in: "ch4/function-structure/"
		items: {
			prefix:   "DR"
			says:     "each design rule: a type that about a third of the functions or more write or read, or a requirement that binds every function"
			optional: true
			labels: [
				{name: "Owner", says: "who owns it; none for a requirement", short: true, none: true},
				{name: "Version", says: "its version; none for a requirement", short: true, none: true},
				{name: "Contract tests", says: "the tests that hold it; none for a requirement, which has its own verification", short: true, none: true},
			]
		}
		skip:  ["Skip 4.1 when most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements."]
		open: ["where the design rules of chapter 4 stand, to which 5.6 also sends a requirement that binds every function, such as a limit of cost or time. Until then here, as DR1, DR2 and so on. A rule that 5.6 adds here puts out of date what reads 4.1, such as 4.3, 4.4 and 5.5: where one still holds, se step done says so"]
	}]
	"4.2": holds: [{
		in: "ch4/decision-criteria/"
		named: {
			says: "Criteria table: name, definition, how judged, source, requirement ids, ratings, weight"
			labels: [
				{name: "Definition", says: "what it means for a candidate to be better here, in one sentence"},
				{name: "How judged", says: "what the marker looks at, before and after a measurement exists (a proxy is named as one)"},
				{name: "Source", says: "the value proposition or requirement group it comes from", short: true},
				{name: "Requirement ids", says: "the ids it holds; each requirement sits in one criterion only", short: true},
				{name: "Ratings", says: "importance and difficulty, H, M or L, with the RAID entry they come from; none for a value proposition", short: true, none: true},
				{name: "Weight", says: "the weight that its band gives, fixed before the first candidate", short: true},
			]
		}
		sections: [
			{name: "Order", says: "The order, each place with its reason: (at most 11 criteria)"},
			{name: "Left out", says: "Groups left out, with their ratings", none: true},
			{name: "Findings", says: "Findings: cycles, unjudged pairs, a criterion that lost every pair", none: true},
		]
		person: [
			"every judgment between two criteria: the agent proposes the order, with a reason per place",
			"whether the function that rates the groups keeps its weights",
		]
		open: [
			"whether this step can ever be left out: it has no rule for it. Until then it is always done",
			"who draws the two lines through the order that give the three bands. Until then the agent draws them, and you may move them",
			"how the function works that rates the groups. Until then the scale of this step: H, M or L for importance and for difficulty",
			"by which tool the pairs are compared and the groups are rated, where the project has none. Until there is one, by hand",
		]
	}]
	"4.3": holds: [{
		in: "ch4/option-search/"
		items: {
			prefix: "O"
			says:   "Option list per cluster: name, what it does, source, flow types in and out, evidence"
			labels: [
				{name: "Cluster", says: "the cluster of 4.1 that it is an option for", short: true},
				{name: "Source", says: "where it comes from, with its link and the date it was seen", short: true},
				{name: "In", says: "its flow types in; none where it takes nothing in, as with not doing it at all", short: true, none: true},
				{name: "Out", says: "its flow types out, or none", short: true, none: true},
				{name: "Evidence", says: "shipped, shown, described, or only an idea", short: true, one_of: ["shipped", "shown", "described", "idea"]},
			]
		}
		sections: [
			{name: "Pruned options", says: "each with its reason", none: true},
			{name: "Coverage", says: "cluster × finder, with the count or the skip reason: (gate 4 asks that each cluster has options from prior art, and that trimming was tried)"},
			{name: "Miss check", says: "what a second searcher with a fresh context, no example list and the first list in hand found: what is new, and what the first search missed", fresh: "the clusters of 4.1, the criteria of 4.2 and the first list of options, with no example list"},
		]
		lines: [for f in ["Prior art", "TRIZ", "Analogy", "Trimming", "Heuristics", "SCAMPER", "Probe"] {{name: f, says: "for each cluster the count, or the reason why this finder was skipped"}}]
		skip_part: [{part: "the search for a cluster", rule: "Skip the search for a cluster with one obvious option that meets every requirement, when nobody proposes a second. It enters every candidate as a fixed block."}]
		open: [
			"whether the result of the miss check is written down. Until then it is",
			"what the cards for the seven finders say: the step names them, and nobody has given them. Until then its own lines are all there is",
			"what the knock-outs of 4.2 are, which the step names among its suppliers: 4.2 gives none. Until then a requirement prunes an option",
			"whether gate 4 takes a cluster whose search was let go by the rule of this step, for its list asks for options from prior art and for trimming in each cluster. Until then it does: the cluster stands in the coverage with the rule and the reason",
		]
	}]
	"4.4": holds: [{
		in: "ch4/morphological-box/"
		sections: [
			{name: "The box", says: "rows, options, fixed blocks: (the clusters of 4.1 as rows); (the options of 4.3 as cells); (a cluster with one option is a fixed block, not a row)"},
			{name: "Excluded pairs", says: "each with its reason (tool or person): (the cross-consistency check: each pair of rows that exchange a flow); (each condition under which a pair fits)", none: true},
			{name: "Unused options", says: "Options no line uses", none: true},
			{name: "New RAID assumptions", says: "each by its ID in the RAID register", short: true, none: true},
		]
		items: {
			prefix: "CD"
			says:   "Candidates: each a line through the box, with how it works, its seams, what it leans on and its feasibility doubts"
			labels: [
				{name: "Line", says: "its option in each row; what exists today is one line", short: true},
				{name: "How it works", says: "how it works as a whole"},
				{name: "Seams", says: "the seams between its options", short: true, none: true},
				{name: "Leans on", says: "what it leans on", short: true},
				{name: "Doubts", says: "its feasibility doubts: an option that is only described or an idea, a seam that was never built", none: true},
			]
		}
		register: [{prefix: "A", says: "each new assumption", optional: true}]
		skip_part: [{part: "the box", sections: ["The box", "Excluded pairs", "Unused options"], rule: "No box when only one row has more than one option: the options of that row are the candidates, each with the fixed blocks."}]
		person: ["the fits that the types cannot decide, and the lines through the box"]
		open: [
			"by which tool the fits are checked, where the project has none. Until there is one, by hand",
		]
	}]
}
