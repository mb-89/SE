// What the output of each step of chapter 7 must say (F61.i), once for each package: <W> stands for it. A step is green only when its output
// says it. skip holds the rules that let an output go; an output with none is always asked. person holds what the person decides, open what
// they have still to answer.
package model

uses: {
	"7.1": holds: [{
		in: "ch7/<W>/design-input.md"
		sections: [
			{name: "Change", says: "the change that the package makes"},
			{name: "Tests", says: "Its tests, red"},
			{name: "Plan", says: "its plan"},
			{name: "Open points", says: "the open points and decisions, each with a proposal; or that there is none"},
			{name: "Handed on", says: "what the packages before it handed to it, and what became of each; or that there is none"},
			{name: "Checks", says: "every mechanical check that ran before anyone reviews"},
		]
		lines: [{name: "Test command", says: "the command that runs the tests of this package alone, from the top folder"}]
		person: ["A blessed design input on the work item page"]
		open: ["Does a trivial package ask the person for nothing, from the plan to the merge?", "Which comes first for an agent that has both fronts, a ready package or the next design input?"]
		tests:   "fail"
		command: "ch7/<W>/design-input.md"
	}]
	"7.2": holds: [{
		in: "ch7/<W>/output.md"
		sections: [
			{name: "Code", says: "The package's code with its tests green"},
			{name: "The output on the work item page", says: "the result per goal with evidence"},
			{name: "Deviations", says: "the deviations from the design input; or that there is none"},
			{name: "Checks handed on", says: "the checks handed to later packages; or that there is none"},
			{name: "Learnings", says: "the learnings"},
		]
		tests:   "pass"
		command: "ch7/<W>/design-input.md"
	}]
	"7.3": holds: [{
		in: "ch7/<W>/merge.md"
		sections: [
			{name: "Merge", says: "The package merged into main"},
			{name: "Findings", says: "The findings handed forward"},
			{name: "For later packages", says: "a line for each finding, as: for W3: what it needs to know; or that there is none"},
			{name: "Green points", says: "The green points reached"},
		]
		person: ["the output of the package: bless it, or send it back with a note"]
		open: ["Who blesses the output of an enabler, a spike or a tool?", "What becomes of a finding when no later package fits, or none is left?"]
	}]
	"7.4": holds: [{
		in: "ch7/<W>/stuck.md"
		sections: [
			{name: "Trouble", says: "a test that looks wrong; a contract that lacks something; a design input that does not say; or a part of the outside world that does not answer as assumed"},
			{name: "Tried", says: "the failure, and what the worker tried"},
			{name: "Questions for the person", says: "each choice for the person, with the options and a recommendation; or that there is none"},
			{name: "Change requests", says: "each gap in an earlier chapter; or that there is none"},
			{name: "Findings", says: "each test defect, as a finding on the package, with the evidence; or that there is none"},
			{name: "Parked packages", says: "the package and what waits on it"},
		]
		skip: ["When nothing is stuck."]
		open: ["At which time, which cost and how many tries does the run stop?"]
	}]
}
