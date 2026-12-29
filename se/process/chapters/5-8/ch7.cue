// Chapter 7, Implementation: the steps to the gate, each with its step model, row by row. Gate preparation and the gate come with
// the gate steps (PS5.1).
package model

uses: [=~"^7\\."]: tags: "chapter-7": true

// What an agent reads of the chapter before its first step: where the steps come from, the steps in short, and what is not here.
intros: "7": "Steps after the implementation and integration processes of ISO/IEC/IEEE 15288 (6.4.7, 6.4.8) and the \"not rocket science\" rule. The parallel work follows the plan of 6.7, on two fronts. The enabler packages and spikes go first, through the same design input and output reviews as every package. The tests and the tools decide what is done, not the agent. 7.1 Design input: the design front writes the next package's design input and names its tests, as late as possible; a review blesses it on the work item page: with the flow that is the issue of the package, without it its file here. 7.2 Build: the build front writes the package's tests, makes them green and writes its output. 7.3 Output and merge: the person blesses the output, and SE merges it into main. Findings move forward into later packages. 7.4 When stuck (optional): a question for the person, a change request or a parked item. The work goes on with the next ready package. 7.5 Gate preparation, then Gate 7. Not here: new interfaces or integration tests (a change request goes back to chapter 6); the proof that {project} meets its requirements (chapter 8, which is not there yet)"

// What the gate of the chapter passes on. Gate preparation and the gate ask for each. "(tool)" says that a tool checks it.
passes: "7": [
	"every step above has its inputs and its outputs",
	"every package of the plan is merged into main, or backlogged with its reason",
	"each spike held or failed; a failed one is a change request",
	"every green point is green: its integration test passes on main (tool)",
	"every test passes on main (tool)",
	"each outside thing is reached from its one module only; no code region that traces to nothing (tools)",
	"no open error or critical finding (tool); every note has a disposition",
	"no package is parked any more; every item and question that was parked is answered by the person, or stands as a named gap: an issue with the flow, an entry in docs/raid.md without it",
	"the prose review read the texts of 7.2 and 7.3 together; each break is a finding at its rule's severity",
	"no test or contract changed during the work except through a change request (tool: diff against the commit that passed gate 6)",
]

uses: {
	"7.0": #Kickoff & {with: chapter: 7}
	"7.1": #Step & {
		name:   "Design input"
		inputs: ["7.0", "6.7", "6.4", "6.3", "6.5", "6.1", "6.2", "5.2", "5.4", "5.5", "5.6"]
		owns:   ["ch7/design-input/"]
		model: {
			suppliers: [
				"6.7: the plan and the package's card",
				"6.3: the contracts it uses and offers",
				"6.5: the sentences and contract tests it must pass",
				"6.4: the package and what it serves",
				"6.1: the usage that it must meet",
				"6.2: the findings that touch it",
				"5.2: what the spike taught, not its code",
				"5.4: the constraints",
				"5.5: the element that it builds",
				"5.6: the qualities and budgets each element must meet",
				"Earlier packages: the findings handed forward",
			]
			inputs: [
				"The package's card",
				"The findings handed to it",
			]
			process: [
				"1. Write (design front, agent): the package's design input, as late as possible: the change, its tests, each with what it proves, its plan. Open points and decisions are marked, each with a proposal.",
				"2. Check (tool): every mechanical check runs before anyone reviews.",
				"3. Bless on the work item page, which is the issue of the package with the flow, and its file here without it: the person for what touches the product, an agent for enablers, spikes and tools. A bless freezes the input with its fingerprint.",
			]
			outputs: [
				"A blessed design input on the work item page",
				"Its tests, named",
			]
			customers: [
				"7.2",
			]
			enablers: [
				"Flow: small packages, one after the other",
				"The A3 report (Toyota)",
				"A yes to each small work item",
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
				"2. Build (build front, agent): the tests of the package first, beside its code in src/, where they are red; then the code, until they are green. It changes no test in tests/, none that the yes to the design input covers, and no contract.",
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
		inputs: ["7.0", "7.2", "6.6", "6.7"]
		owns:   ["ch7/output-and-merge/"]
		model: {
			suppliers: [
				"7.2: the output",
				"6.6: the integration tests",
				"6.7: the green points",
			]
			inputs: [
				"The output on the work item page",
				"SE's own test run",
			]
			process: [
				"1. Check (tool): every mechanical check runs before the review.",
				"2. Bless the output, or send it back with a note, on the work item page.",
				"3. Merge (tool): merge the package onto main, run the affected tests on the merged result, push the tested commit.",
				"4. Hand forward: each finding goes into a later package's design input. Where none fits or none is left, it becomes an issue of its own with the flow, and without it an issue in the RAID register, docs/raid.md.",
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
				"Chapter 8, which is not there yet",
			]
			enablers: [
				"The \"not rocket science\" rule",
				"A bless binds to the output's hash",
				"A yes to each small work item; a build in streams",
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
		model: {
			suppliers: [
				"7.2 and 7.3: a package that cannot pass",
			]
			inputs: [
				"The package, its failure and what the worker tried",
			]
			process: [
				"1. Name it (agent): a test that looks wrong; a contract that lacks something; a design input that does not say; a part of the outside world that does not answer as assumed.",
				"2. Route it (agent): a choice for the person -> a question, with the options and a recommendation; a gap in an earlier chapter -> a change request; a test defect -> a finding on the package, with the evidence.",
				"3. Park it (tool): the package and what waits on it are parked; the work goes on with the next ready package. Its code goes out of src/ too, for the end of the next build takes all of src/ along: keep it on a branch of its own, and name that here. To free one, take its number out of the parked packages here. One that is still parked when no other is left is due again: it is merged, or the person puts it into the backlog of 6.7.",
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
				"Change requests and feed forward",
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
