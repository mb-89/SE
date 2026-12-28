// What the output of each step of chapter 4 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"4.1": holds: [{
		in: "ch4/function-structure/"
		sections: [
			{name: "Function structure", says: "functions, typed flows, stores: (each flow with its type, an artifact or a signal, and its format; its producer and its consumer); (each store, for state sits in stores)"},
			{name: "Function DSM", says: "derived, never drawn by hand"},
			{name: "Clusters", says: "each cluster with its functions, one or two levels"},
			{name: "Gaps", says: "missing or changed requirements"},
			{name: "Renames count", says: "functions that only restate one requirement"},
		]
		items: {
			prefix: "FN"
			says:   "each function: it turns an input flow into an output flow (verb plus noun), and names no technology"
			labels: [
				{name: "In", says: "the input flow and its type"},
				{name: "Out", says: "the output flow and its type"},
				{name: "Serves", says: "the requirement that it serves, or the function that it enables", short: true},
			]
		}
		names: [{prefix: "F", from: "ch3/functional-requirements/"}]
		skip:  ["Skip 4.1 when most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements."]
		person: ["the clusters, which you confirm together with the step"]
	}, {
		in: "ch4/function-structure/"
		items: {prefix: "DR", says: "each design rule that binds every function, if there is one", optional: true}
		skip:  ["Skip 4.1 when most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements."]
		open: ["where the design rules of chapter 4 stand. Until then here, as DR1, DR2 and so on"]
	}]
	"4.2": holds: [{
		in: "ch4/decision-criteria/"
		named: {
			says: "Criteria table: name, definition, how judged, source, requirement ids, ratings, weight"
			labels: [
				{name: "Definition", says: "what the criterion means"},
				{name: "How judged", says: "how an option is judged on it"},
				{name: "Source", says: "the value proposition, or the shared source of its group: a risk, a dependency, a use case", short: true},
				{name: "Requirement ids", says: "the requirements in it", short: true},
				{name: "Ratings", says: "importance and difficulty, H, M or L; none for a value proposition", short: true, none: true},
				{name: "Weight", says: "the weight that its band gives", short: true},
			]
		}
		sections: [
			{name: "Order", says: "The order, each place with its reason"},
			{name: "Left out", says: "Groups left out, with their ratings"},
			{name: "Findings", says: "Findings: cycles, unjudged pairs, a criterion that lost every pair"},
		]
		person: ["the order of the criteria, which the agent proposes with a reason for each place"]
		open: ["whether this step can ever be left out: it has no rule for it"]
	}]
	"4.3": holds: [{
		in: "ch4/option-search/"
		items: {
			prefix: "O"
			says:   "Option list per cluster: name, what it does, source, flow types in and out, evidence"
			labels: [
				{name: "Cluster", says: "the cluster of 4.1 that it is an option for", short: true},
				{name: "Source", says: "where it comes from, with its link and the date it was seen", short: true},
				{name: "In", says: "its flow types in", short: true},
				{name: "Out", says: "its flow types out", short: true},
				{name: "Evidence", says: "shipped, shown, described, or only an idea", short: true, one_of: ["shipped", "shown", "described", "idea"]},
			]
		}
		sections: [
			{name: "Pruned options", says: "each with its reason"},
			{name: "Coverage", says: "cluster × finder, with the count or the skip reason"},
			{name: "Miss check", says: "what a second searcher with a fresh context, no example list and the first list in hand found: what is new, and what the first search missed"},
		]
		lines: [for f in ["Prior art", "TRIZ", "Analogy", "Trimming", "Heuristics", "SCAMPER", "Probe"] {{name: f, says: "for each cluster the count, or the reason why this finder was skipped"}}]
		skip_part: [{part: "the search for a cluster", rule: "Skip the search for a cluster with one obvious option that meets every requirement, when nobody proposes a second. It enters every candidate as a fixed block."}]
		open: ["whether the result of the miss check is written down. Until then it is"]
	}]
	"4.4": holds: [{
		in: "ch4/morphological-box/"
		sections: [
			{name: "The box", says: "rows, options, fixed blocks: (the clusters of 4.1 as rows); (the options of 4.3 as cells); (a cluster with one option is a fixed block, not a row)"},
			{name: "Excluded pairs", says: "each with its reason (tool or person)"},
			{name: "Unused options", says: "Options no line uses"},
			{name: "New RAID assumptions", says: "each by its ID in the RAID register, or that there is none"},
		]
		items: {
			prefix: "CD"
			says:   "Candidates: each a line through the box, with how it works, its seams, what it leans on and its feasibility doubts"
			labels: [
				{name: "Line", says: "its option in each row; what exists today is one line"},
				{name: "How it works", says: "how it works as a whole"},
				{name: "Seams", says: "the seams between its options"},
				{name: "Leans on", says: "what it leans on"},
				{name: "Doubts", says: "its feasibility doubts: an option that is only described or an idea, a seam that was never built", none: true},
			]
		}
		register: [{prefix: "A", says: "each new assumption", optional: true}]
		skip_part: [{part: "the box", rule: "No box when only one row has more than one option: the options of that row are the candidates, each with the fixed blocks."}]
		person: ["the fits that the types cannot decide, and the lines through the box"]
	}]
}
