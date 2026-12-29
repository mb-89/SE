// What the output of each step of chapter 7 must say (F61.i), for each package of the plan. A step is green only when its output says it. skip
// holds the rules that let an output go; an output with none is always asked. person holds what the person decides, open what they have still
// to answer.
package model

uses: {
	"7.1": holds: [{
		in: "ch7/design-input/"
		files: {prefix: "W", says: "A blessed design input on the work item page", of: "ch6/work-packages/", one: true, done: "ch7/output-and-merge/", later: "ch6/work-plan/#Backlog", order: "ch6/work-plan/#Streams", last: "ch7/when-stuck/#Parked packages", bare: ["Files", "Tests"], parts: [
			{name: "Change", says: "the change that the package makes"},
			{name: "Tests", says: "Its tests, named", bare: true},
			{name: "Plan", says: "its plan"},
			{name: "Open points", says: "the open points and decisions, each with a proposal; or none", none: true},
			{name: "Handed on", says: "the findings of 6.2 and of earlier packages that were handed to it, and each open change request in docs/raid.md that touches it; or none", none: true},
			{name: "Checks", says: "every mechanical check that ran before anyone reviews"},
		]}
		person: ["the design input of each package that touches the product: bless it. An agent blesses that of an enabler, a spike or a tool, and a trivial package of the plan goes under the bless of the plan"]
		open: ["whether the tests have to be there, red, before the bless. Until then each is only named here, with what it proves, and the build writes it first, beside the code in src/, where it is red"]
	}]
	"7.2": holds: [{
		in: "ch7/build/"
		files: {prefix: "W", says: "The output on the work item page", of: "ch6/work-packages/", after: "ch7/design-input/", done: "ch7/output-and-merge/", later: "ch6/work-plan/#Backlog", order: "ch6/work-plan/#Streams", last: "ch7/when-stuck/#Parked packages", bare: ["Files", "Tests"], parts: [
			{name: "Code", says: "The package's code with its tests green", bare: true},
			{name: "Result", says: "the result per goal with evidence; of a spike first whether it held or failed"},
			{name: "Deviations", says: "the deviations; or none", none: true},
			{name: "Checks handed on", says: "the checks handed to later packages; or none", none: true},
			{name: "Learnings", says: "the learnings", none: true},
			{name: "Test command", says: "the one command that runs the tests of this package, from the top folder: SE runs that of each package that is built", short: true, bare: true},
		]}
		open: ["where SE may ask for the command that runs the tests. Until then in the file of each package, below \"Test command\"", "what a package gives whose card says none for its files and its tests, such as a spike. Until then its result: \"Code\", \"Tests\" and \"Test command\" may say none, nothing that it tried stays in src/, and no test is asked for"]
	}, {
		in:      "src/"
		tests:   "pass"
		command: "ch7/build/"
	}]
	"7.3": holds: [{
		in: "ch7/output-and-merge/"
		files: {prefix: "W", says: "The package merged into main", of: "ch6/work-packages/", after: "ch7/build/", done: "ch7/output-and-merge/", later: "ch6/work-plan/#Backlog", order: "ch6/work-plan/#Streams", last: "ch7/when-stuck/#Parked packages", parts: [
			{name: "Checks", says: "every mechanical check that ran before the review"},
			{name: "Merge", says: "the commit that brings it to main, as Git names it, with the affected tests that ran on the merged result", commit: true},
			{name: "Handed forward", says: "The findings handed forward", none: true},
			{name: "Goes into", says: "for each finding, the later package whose design input takes it, by its number; where no later package takes it, its issue or its entry in docs/raid.md; or none", short: true, none: true},
			{name: "Green points", says: "The green points reached", short: true, none: true},
		]}
		person: ["the output of each package, but for a trivial one, which goes under the bless of the plan: bless it, or send it back with a note"]
		open: ["who blesses the output of an enabler, a spike or a tool. Until then you", "what becomes of a finding when no later package fits, or none is left. Until then it becomes an issue of its own with the flow, and without it an issue in the RAID register, docs/raid.md"]
	}]
	"7.4": holds: [{
		in: "ch7/when-stuck/"
		sections: [
			{name: "Trouble", says: "a test that looks wrong; a contract that lacks something; a design input that does not say; or a part of the outside world that does not answer as assumed"},
			{name: "Tried", says: "the package, its failure and what the worker tried"},
			{name: "Questions for the person", says: "each choice for the person, with the options and a recommendation; or none", none: true},
			{name: "Change requests", says: "each gap in an earlier chapter, with its issue or its entry in the RAID register; or none", none: true},
			{name: "Findings", says: "each test defect, as a finding on the package, with the evidence; or none", none: true},
			{name: "Parked packages", says: "the package and what waits on it, by their numbers, and no other package; or none, once the last one is free", none: true},
		]
		skip: ["When nothing is stuck."]
		open: ["at which time, which cost and how many tries the run stops. Until then at the limits that the settings of the flow give one run; without the flow no limit ends it: it goes on until each package is merged, stands in the backlog or is parked here, or main cannot be made green", "where a change request goes. Until then an issue of its own with the flow, and without it an issue in the RAID register, docs/raid.md"]
	}]
}
