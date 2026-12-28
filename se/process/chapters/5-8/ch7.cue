// Chapter 7, Implementation: the steps to the gate (the board, PS1.4). Steps 7.1 and on carry the board's
// step models, row by row. Gate preparation and the gate come with the gate steps (PS5.1).
package model

uses: [=~"^7\\."]: tags: "chapter-7": true

// What the gate of the chapter passes on, line by line from the board. The board has it as a draft. A line
// that speaks of SE itself says the same for any project, and what only SE has, such as an ID in
// brackets, is left out. Gate preparation and the gate ask for each.
passes: "7": [
	"every step above has its inputs and its outputs",
	"every package of the plan is merged into main, or backlogged with its reason",
	"each spike held or failed; a failed one is a change request",
	"every green point is green: its integration test passes on main",
	"every test passes on main",
	"what the design allows in one part only is used in no other part; no code that traces to nothing",
	"no open error or critical finding; every note has a disposition",
	"every parked item and question is answered by the person, or carried on as a named gap",
	"the prose review read all prose outputs together; each break is a finding at its rule's severity",
	"no test or contract changed since gate 6 except through a change request",
]

uses: {
	"7.0": #Kickoff & {with: chapter: 7}
	"7.1": #Step & {
		name:   "Design input"
		inputs: ["7.0", "6.7", "6.3", "6.5"]
		owns:   ["ch7/design-input/"]
		model: {
			suppliers: [
				"6.7: the plan and the package's card.",
				"6.3: the contracts it uses and offers.",
				"6.5: the sentences and contract tests it must pass.",
				"Earlier packages: the findings handed forward.",
			]
			inputs: [
				"The package's card",
				"The findings handed to it",
			]
			process: [
				"1. Write (design front, agent): the package's design input, as late as possible: the change, its tests (red), its plan. Open points and decisions are marked, each with a proposal.",
				"2. Check (tool): every mechanical check runs before anyone reviews.",
				"3. Bless on the work item page: the person for what touches the product, an agent for enablers, spikes and tools. A bless freezes the input with its fingerprint.",
			]
			outputs: [
				"A blessed design input on the work item page",
				"Its tests, red",
			]
			customers: [
				"7.2",
			]
			enablers: [
				"Flow direction (`ch8/flow-direction.md`)",
				"The A3 report (Toyota)",
				"Story 10",
			]
			why: [
				"Written just before the work, the design input takes in what the packages before it found. No element is designed twice.",
			]
			skip: [
				"Never.",
			]
		}
	}
	"7.2": #Step & {
		name:   "Build"
		inputs: ["7.0", "7.1"]
		owns:   ["ch7/build/", for p in #Code {p}]
		model: {
			suppliers: [
				"7.1: the blessed design input",
				"The queue in the cockpit",
			]
			inputs: [
				"A ready package: its input blessed, the spikes it rests on done",
			]
			process: [
				"1. Take (tool): a worker takes a ready package, within the worker cap.",
				"2. Build (build front, agent): until its tests are green. It changes no test and no contract.",
				"3. Test (tool): SE runs the tests itself; the agent's claim is no evidence.",
				"4. Output (agent): the result per goal with evidence, the deviations, the checks handed to later packages, the learnings.",
			]
			outputs: [
				"The package's code with its tests green",
				"The output on the work item page",
			]
			customers: [
				"7.3",
			]
			enablers: [
				"Red, green, refactor (Beck); outside-in TDD (Freeman and Pryce)",
				"Harnesses for long-running agents (Anthropic, 2025)",
			]
			why: [
				"One small package at a time leaves no half-built work when a context ends, and the tests say when it is done.",
			]
			skip: [
				"Never.",
			]
		}
	}
	"7.3": #Step & {
		name:   "Output and merge"
		inputs: ["7.0", "7.2"]
		owns:   ["ch7/output-and-merge/"]
		model: {
			suppliers: [
				"7.2: the output",
			]
			inputs: [
				"The output on the work item page",
				"SE's own test run",
			]
			process: [
				"1. Check (tool): every mechanical check runs before the review.",
				"2. Bless the output, or send it back with a note, on the work item page.",
				"3. Merge (tool, DEC26): merge the package onto main, run the affected tests on the merged result, push the tested commit.",
				"4. Hand forward: each finding goes into a later package's design input.",
				"5. At a green point, its integration test runs.",
			]
			outputs: [
				"The package merged into main",
				"The findings handed forward",
				"The green points reached",
			]
			customers: [
				"Later packages",
				"The cockpit: the progress map",
				"Chapter 8",
			]
			enablers: [
				"The \"not rocket science\" rule",
				"A bless binds to the output's hash (DEC21)",
				"Stories 10 and 12",
			]
			why: [
				"Main passes its tests at every moment, and the person blesses what touches the product.",
			]
			skip: [
				"Never.",
			]
		}
	}
	"7.4": #Step & {
		name:   "When stuck (optional)"
		inputs: ["7.0", "7.2", "7.3"]
		owns:   ["ch7/when-stuck/"]
		tags: {"asks": true}
		model: {
			suppliers: [
				"7.2 and 7.3: a package that cannot pass",
			]
			inputs: [
				"The package, its failure and what the worker tried",
			]
			process: [
				"1. Name it (agent): a test that looks wrong; a contract that lacks something. It can also be a design input that does not say; a part of the outside world that does not answer as assumed.",
				"2. Route it (agent): a choice for the person -> a question, with the options and a recommendation. Also: a gap in an earlier chapter -> a change request (story 3.2). Also: a test defect -> a finding on the package, with the evidence.",
				"3. Park it (tool): the package and what waits on it are parked; the work goes on with the next ready package.",
				"4. Stop (tool): the run stops when no ready package is left, at a cap (time, cost, tries), or when main cannot be made green. It never stops to wait for an answer.",
			]
			outputs: [
				"Questions for the person",
				"Change requests",
				"Parked packages",
			]
			customers: [
				"The person",
				"Chapters 3 to 6: change requests",
				"7.2: unparked packages",
			]
			enablers: [
				"Write a note and go on (practitioner reports on unattended runs)",
				"Change requests and feed forward (story 3.2, F37)",
			]
			why: [
				"An agent alone at night either waits, guesses or works around a test. A note keeps the work moving and the choices with the person.",
			]
			skip: [
				"When nothing is stuck.",
			]
		}
	}
}
