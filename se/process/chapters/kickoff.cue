// The kickoff of a chapter, defined once and used in each chapter with its number (PS1.3, F43).
package model

#Kickoff: #StepDef & {
	#params: close({chapter: int & >=1})
	with:    #params
	name:    "Kickoff"
	owns:    ["ch\(with.chapter)/kickoff/"]
	let list = [if goals["\(with.chapter)"] != _|_ {goals["\(with.chapter)"]}, []][0]
	_upTo: {for i, g in list {
		"\(i)": [if i > 0 {"\(_upTo["\(i-1)"]); (\(g))"}, "(\(g))"][0]
	}}
	holds: [{
		in: "ch\(with.chapter)/kickoff/"
		sections: [{
			name: "Goals"
			says: [if titles["\(with.chapter)"] != _|_ {"chapter \(with.chapter), \(titles["\(with.chapter)"]): "}, ""][0] + "the goals of the chapter, written down; its gate judges against them" + [if intros["\(with.chapter)"] != _|_ {". The chapter: \(intros["\(with.chapter)"])"}, ""][0] + [if len(list) > 0 {". The goals of this chapter: " + _upTo["\(len(list)-1)"]}, ""][0] + [if reads["\(with.chapter)"] != _|_ {". Read the guidance for the whole chapter first, each card with se help <its name>: " + reads["\(with.chapter)"] + ". For every chapter: step model; bootstrapping; glossary"}, ""][0]
		}]
		open: [
			"whether a project takes the goals of the chapter as they stand here, or writes its own. Until then it takes them",
			"where it is written down whether the work is clear, complicated, complex or chaotic (Cynefin). Until then nobody asks for it",
			"which steps of the chapter run side by side: until then SE has them one after the other",
			"whether SE stops an agent that goes on from the chapter before, as a fresh agent starts each chapter. Until then it stops nobody",
		]
	}]
}

// The title of each chapter, keyed by its number.
titles: [=~"^[0-9]+$"]: string & !=""
titles: {
	"1": "Vision and value propositions"
	"2": "Function and usage"
	"3": "Requirements"
	"4": "Candidates"
	"5": "Architecture"
	"6": "Interfaces, integration tests and plan"
	"7": "Implementation"
}

// The cards that come with the steps of each chapter, keyed by its number (cards.cue).
reads: [=~"^[0-9]+$"]: string & !=""

// What holds for a chapter as a whole, keyed by its number. Where its steps come from is a page of help.
intros: [=~"^[0-9]+$"]: string & !=""
intros: {
	"1": "Steps side by side run in parallel"
	"2": "Stakeholders are part of the context"
	"3": "Phases: 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance, 7 refurbishment, 8 disposal. Qualities from ISO/IEC 25010:2023"
	"4": "4.1 Function structure: functions as transformations of typed flows, each serving an F requirement or enabling another function. The function DSM follows from the flows; its clusters are the rows of 4.4. 4.2 Decision criteria: the value propositions, filled up to 11 with rated requirement groups, ordered by pairwise comparison and weighted before any candidate exists. 4.3 Option search: the heavy research step. For each function cluster, the finders search for options: prior art and benchmarks, TRIZ, analogy, trimming (not doing it at all), heuristics, SCAMPER, probes. Each finder runs or is skipped with a named reason. 4.4 Morphological box: one row per function cluster, its options in the cells. It marks which options do not fit together. Each candidate is a consistent line through the box, chosen with judgment, with one card: how it works, its seams, what it leans on. Gate 4 approves the candidate set, never a winner. The Pugh matrix (5.1) evaluates it"
	"5": "A step with (optional) in its name is optional. 5.1 Pugh matrix: mark every option per facet against what exists today, pick the best per facet that fits, and check the result as a whole against the lines. Fresh agents score, without the composer's reasoning. Only conflicts need a judgment. Feasibility is no criterion. The matrix proposes a winner and shows how few changes flip it. 5.2 Spikes (optional): an experiment for each guessed mark that can flip the winner, and for each feasibility doubt of a candidate that can win; then back to the matrix. Skipped when the choice holds and nothing that can win is in doubt. 5.3 Synergies: search the box for options that do more together than apart, and for combinations that show something chapters 3 and 4 missed (flagged as findings); then the winner is declared, here and not before. 5.4 Decision records: one per architectural decision, in the RAID register, with its rejected options and the requirement that forced it. 5.5 Element structure: the winner becomes elements. A tool seeds one element per option of the winner and proposes clusters; the agent merges or splits, each move with its driver. The allocation (functions to elements), the element DSM and the interfaces follow. 5.6 Allocation and fit: every requirement reaches the structure level by level: through its functions, or through a design rule of chapter 4; no path jumps to an element. A number budget is split over the elements on its path. A fresh agent walks the quality scenarios: addressed, at risk (a RAID risk) or unaddressed (a RAID issue). A failure sends the work back to 5.5, 5.1 or 4.4"
}

// The goals of each chapter, keyed by its number.
goals: [=~"^[0-9]+$"]: [string & !="", ...string & !=""]
goals: {
	"1": [
		"The problem is named, with evidence",
		"What {project} is for and why, not how: vision, goal system, the bet",
		"Each value proposition answers a need and has a success measure",
		"Scope and non-goals are clear, and the pitch survives a hostile FAQ",
	]
	"2": [
		"Use, not design: what a person does with {project}, step by step",
		"Each value proposition shows up in a story step",
		"Each use case comes from stories, with its variations and failures",
		"The context shows who and what {project} touches",
	]
	"3": [
		"Each use case path, variation and failure becomes requirements",
		"Each value proposition and goal is delivered by named requirements",
		"Each requirement says what, not how, and can be verified",
		"Each lifecycle phase and quality is checked for gaps",
	]
	"4": [
		"Real alternatives: outside frameworks, and the option of not building a part, sit in the box beside our own designs",
		"No favourite built in: no function names a technology, and the criteria and weights stand before the first candidate",
		"Each candidate is judged on what the value propositions need, through the requirements",
		"Lean: options and candidates only at the grade of detail that shows feasibility",
	]
	"5": [
		"A choice anyone can check: change a weight or a mark and see whether the winner holds",
		"Better than today, or keep today: the datum is what exists now",
		"Close calls rest on evidence, not on guesses",
		"Every requirement has a home in the structure, and each decision is recorded once",
	]
	"6": [
		"The outside is written first, as a user would like to use {project}; the inside must meet it. The APIs stay simple",
		"Each interface between elements is decided once, before the cut, because no single package can decide it",
		"Each check is made once, at the lowest level that can make it",
		"A plan that workers follow without waiting: ready packages, contracts as hand-offs, green points as the only milestones",
	]
	"7": [
		"Every test of chapter 6 passes, and no test or contract changed to make it pass",
		"Main passes its tests at every moment",
		"The person's queue stays small: SE does not build faster than the person can review",
		"Findings move forward into later packages; nothing is detailed further ahead than needed",
	]
}
