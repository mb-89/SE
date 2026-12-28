// Chapter 4, Candidates: the steps to the fourth gate (the board, PS1.3). Steps 4.1 to 4.4 carry the board's
// step models, row by row. Gate preparation 4.5 and gate 4 come with the gate steps (PS5.1).
package model

uses: [=~"^4\\."]: tags: "chapter-4": true

// What the gate of the chapter passes on, line by line from the board. Gate preparation and the gate ask for each.
passes: "4": [
	"every step above has its outputs",
	"each function serves a requirement or enables another function, each F requirement has a function, and no function names a technology",
	"each flow is typed, has a producer and a consumer, and joins matching types",
	"each criterion traces to a value proposition or a requirement group, with its weight fixed before the candidates",
	"each cluster has options from prior art, and trimming was tried",
	"each excluded pair in the box has a reason, and each candidate is a consistent line through it",
	"the set has two or more candidates, or says why not",
]

uses: {
	"4.0": #Kickoff & {with: chapter: 4}
	"4.1": #Step & {
		name:   "Function structure"
		inputs: ["4.0", "2.2", "2.3", "3.2", "3.3", "3.4"]
		owns:   ["ch4/function-structure/"]
		tags: {"function-structure": true, "clustering": true, "methods": true, "asks": true}
		model: {
			suppliers: [
				"Chapter 3: requirements",
				"Chapter 2: context diagram, use cases",
				"RAID register: assumptions",
				"The person: answers",
			]
			inputs: [
				"F requirements: what the functions must do",
				"IF requirements and the context: the boundary flows",
				"Use cases: the order of the flows",
			]
			process: [
				"1. Black box: the overall function of the product with its boundary flows.",
				"2. Open the box: each function turns an input flow into an output flow (verb plus noun). Each flow has a type: an artifact or a signal, with its format. State sits in stores.",
				"3. Join the functions where an output's type matches an input's type.",
				"4. Derive the function DSM from the joins, by tool, and cluster it. Confirm or move each function. One or two levels.",
				"5. Close the flows: each flow has a producer and a consumer. Gaps go back to chapter 3.",
			]
			outputs: [
				"Function structure: functions, typed flows, stores.",
				"Function DSM (derived, never drawn by hand).",
				"Clusters.",
				"Gaps: missing or changed requirements.",
				"Renames count: functions that only restate one requirement.",
			]
			customers: [
				"4.3 Option search: options per cluster.",
				"4.4 Morphological box: clusters as rows; flow types show which options fit together.",
				"5.5 Element structure: crossing flows and shared stores become interfaces.",
				"Chapter 3: the gaps.",
			]
			enablers: [
				"Methods: function structure, clustering a structure.",
				"Tools: DSM derivation and clustering.",
				"Validators: flow closure, matching types, output differs from input, every F requirement has a function.",
				"The person, for the clusters.",
			]
			why: [
				"Requirements say what a person gets, not what passes inside SE. Only the typed flows give the interfaces (5.5) and the clusters (4.4). The step also finds functions no requirement names, and gaps in the requirements.",
			]
			skip: [
				"Skip 4.1 when all of these hold. Most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements.",
			]
		}
	}
	"4.2": #Step & {
		name:   "Decision criteria"
		inputs: ["4.0", "1.1", "1.5", "1.6", "3.2", "3.3", "3.4"]
		owns:   ["ch4/decision-criteria/"]
		tags:   {"decision-model": true, prioritization: true, "methods": true, "decision": true, "asks": true}
		model: {
			suppliers: [
				"Chapter 1: goal system, value propositions",
				"Chapter 3: requirements",
				"RAID register",
				"The person: the judgments",
			]
			inputs: [
				"Value propositions with their measures: the seed",
				"Requirements with their From trace: the groups",
				"RAID register: impact and probability per source",
			]
			process: [
				"1. Seed: each value proposition is one criterion, with the requirements that trace to it. The vision is the same for every candidate: no criterion.",
				"2. Fill up to 11: group the other requirements by their shared source (a risk, a dependency, a use case). A rating function gives each group its importance and difficulty, H/M/L, from data already collected (for a RAID source: its probability and impact). The person can change the function's weights. Take (H,H), then (H,M) and (M,H).",
				"3. Each criterion gets a definition and how it is judged.",
				"4. Order by pairwise judgments. The agent proposes, with a reason per place; the person decides.",
				"5. Weight: two lines through the order give three bands; the band gives the weight.",
				"No requirement is scored alone: 5.6 checks the winner against every requirement.",
				"All before any candidate exists.",
			]
			outputs: [
				"Criteria table: name, definition, how judged, source, requirement ids, ratings, weight.",
				"The order, each place with its reason.",
				"Groups left out, with their ratings.",
				"Findings: cycles, unjudged pairs, a criterion that lost every pair.",
			]
			customers: [
				"5.1 Pugh matrix: criteria and weights",
				"5.3 Combination search: what \"better\" means",
			]
			enablers: [
				"Methods: decision model, prioritization.",
				"Comparison tool: asks only the pairs not yet implied (10 to 26 questions for 11 criteria), computes the order, flags cycles.",
				"The person, for every judgment.",
			]
			why: [
				"Nobody can score every option on every requirement. The criteria are the few that tell candidates apart, fixed before any candidate exists, so nobody can tune them to make a favourite win. Requirements give no weights.",
			]
		}
	}
	"4.3": #Step & {
		name:   "Option search"
		inputs: ["4.1", "4.2"]
		owns:   ["ch4/option-search/"]
		tags:   {"option-finders": true, "asks": true}
		model: {
			suppliers: [
				"4.1: clusters and typed flows.",
				"4.2: criteria and knock-outs.",
				"The outside world: papers, products, open repositories, catalogs.",
				"Old systems: what the project or its people had before.",
				"The person: options they know.",
			]
			inputs: [
				"Clusters with their flow types: what an option must take in and give out.",
				"Criteria: what makes an option worth a cell.",
				"Requirements: what prunes an option.",
				"What exists today: the baseline and its parts.",
			]
			process: [
				"1. Per cluster, run the finders. Each searches a different way:",
				"prior art: written down or shipped, our old systems included. Search online, never from memory: memory only gives search words. Start from what changed (vendor changelogs, GitHub search of repositories and code, package registries, standards bodies). Use one query per function in its own verbs. Each option has a link and the date it was seen.",
				"TRIZ: a contradiction that looked impossible.",
				"analogy: the problem solved in another field.",
				"trimming: do not do it at all.",
				"heuristics: old engineering rules.",
				"SCAMPER: change what exists.",
				"probe: the cheapest runnable try, to see if it is an option at all.",
				"2. A finder may be skipped, with a named reason.",
				"3. Miss check: a second searcher with a fresh context, no example list and the first list in hand, is used. This searcher searches for what is new (this year's releases and standards). It also searches for what the first search missed.",
				"4. Record each option: what it does, its source, its flow types in and out. Record its evidence too: shipped, shown, described, or only an idea.",
				"5. Merge duplicates. Prune what breaks a requirement, with the reason.",
				"The search gives no scores: an agent that knows the score writes options that earn it.",
			]
			outputs: [
				"Option list per cluster: name, what it does, source, flow types in and out, evidence.",
				"Pruned options, each with its reason.",
				"Coverage: cluster × finder, with the count or the skip reason.",
			]
			customers: [
				"4.4 Morphological box: options fill the cells; flow types feed the fit check.",
				"5.3 Combination search: the whole list, pruned options included.",
				"5.4 Decision records: the roads not taken.",
				"Gate 4: coverage shows the search was wide.",
			]
			enablers: [
				"The seven finders: the first point above says how each one searches.",
				"Web search and researcher workers: as many in parallel as the configuration allows.",
				"Validators: each option has a source and flow types; each coverage cell has a count or a reason.",
				"The person, for options they know.",
			]
			why: [
				"One agent asked for \"options\" finds the obvious ones. Each finder searches a different way, and an agent can run each catalog to the end. Without the step, the box holds near-twins and the Pugh matrix compares variants of one idea. Coverage tells the gate an empty cell from a search nobody did.",
			]
			skip: [
				"Skip the search for a cluster with one obvious option that meets every requirement, when nobody proposes a second. It enters every candidate as a fixed block. Skip a finder only with a named reason.",
			]
		}
	}
	"4.4": #Step & {
		name:   "Morphological box"
		inputs: ["4.1", "4.3", "3.2", "3.3"]
		owns:   ["ch4/morphological-box/"]
		tags:   {"morphological-box": true, "methods": true, "morphology": true, "asks": true}
		model: {
			suppliers: [
				"4.1: clusters, flows, function DSM",
				"4.3: options with their flow types",
				"Chapter 3: requirements",
				"What exists today",
				"The person: fit judgments",
			]
			inputs: [
				"Clusters: the rows.",
				"Options: the cells.",
				"Flows between clusters: which rows must fit.",
				"Flow types of each option: in and out.",
				"The baseline as a line.",
			]
			process: [
				"1. Rows: the clusters of 4.1. Cells: the options of 4.3. A cluster with one option is a fixed block, not a row.",
				"2. Fit check, by tool first. Two rows need a check only where they exchange a flow. There, the producer's output type must match the consumer's input type. The person judges what the types cannot decide (Ritchey: cross-consistency). Each excluded pair gets a reason.",
				"3. Lines, by judgment: the agent draws the lines that make sense together, never a strange line only to use an option. What exists today is one line. Lines are not checked against every requirement: 5.6 checks the winner. Options no line uses are listed: likely useless or worse, open again at 5.3. The person may draw more lines, for example to use the box for ideas.",
				"4. Write each candidate: how it works, the seams between its options, what it leans on, and its feasibility. Its feasibility is in doubt where an option is only described or an idea, or a seam was never built. New assumptions go to RAID.",
				"No scores here: 5.1 judges.",
			]
			outputs: [
				"The box: rows, options, fixed blocks.",
				"Excluded pairs, each with its reason (tool or person).",
				"Candidates: each a line through the box, with how it works, its seams, what it leans on and its feasibility doubts.",
				"Options no line uses.",
				"New RAID assumptions.",
			]
			customers: [
				"Gate 4: the candidate set.",
				"5.1 Pugh matrix: the candidates; the baseline line is the datum.",
				"5.3 Combination search: the box, its exclusions, the unused options.",
				"5.5 Element structure: the winner's seams become interfaces.",
				"RAID register.",
			]
			enablers: [
				"Method: morphological box.",
				"Tools: fit check by flow type; the list of options no line uses.",
				"Validators: each row is a cluster, each option has a source, each exclusion a reason, each candidate is a consistent line.",
				"The person, for the fits types cannot decide and for the lines.",
			]
			why: [
				"The box shows the whole space and which parts cannot combine. Without it, the candidates are the first ideas, and the combination search has nothing to look back at. The excluded pairs are the only record of why a combination was never drawn.",
			]
			skip: [
				"No box when only one row has more than one option: the options of that row are the candidates, each with the fixed blocks.",
			]
		}
	}
}
