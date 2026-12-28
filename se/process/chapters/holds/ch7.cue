// What the output of each step of chapter 7 must say (F61.i), for each package of the plan. A step is green only when its output says it. skip
// holds the rules that let an output go; an output with none is always asked. person holds what the person decides, open what they have still
// to answer.
package model

uses: {
	"7.1": holds: [{
		in: "ch7/design-input/"
		items: {prefix: "W", mark: "Change", says: "A blessed design input on the work item page", labels: [
			{name: "Change", says: "the change that the package makes"},
			{name: "Tests", says: "Its tests, red"},
			{name: "Plan", says: "its plan"},
			{name: "Open points", says: "the open points and decisions, each with a proposal; or none", none: true},
			{name: "Handed on", says: "the findings of earlier packages that were handed to it; or none", none: true},
			{name: "Checks", says: "every mechanical check that ran before anyone reviews"},
		]}
		names:  [{prefix: "W", from: "ch6/work-plan/", mark: "Stream", own: true, one: true, done: {in: "ch7/output-and-merge/", mark: "Merge"}, last: "ch7/when-stuck/#Parked packages"}]
		person: ["the design input of each package that touches the product: bless it. An agent blesses that of an enabler, a spike or a tool, and a trivial package of the plan goes under the bless of the plan"]
		open: ["Until you say something else, the tests are only named here, each with what it proves, and written first in the build, where they are red. Do they have to be there before the bless?"]
	}]
	"7.2": holds: [{
		in: "ch7/build/"
		items: {prefix: "W", mark: "Code", says: "The output on the work item page", labels: [
			{name: "Code", says: "The package's code with its tests green"},
			{name: "Result", says: "the result per goal with evidence"},
			{name: "Deviations", says: "the deviations; or none", none: true},
			{name: "Checks handed on", says: "the checks handed to later packages; or none", none: true},
			{name: "Learnings", says: "the learnings"},
		]}
		names: [{prefix: "W", from: "ch6/work-plan/", mark: "Stream", own: true, after: {in: "ch7/design-input/", mark: "Change"}, done: {in: "ch7/output-and-merge/", mark: "Merge"}, last: "ch7/when-stuck/#Parked packages"}]
		lines: [{name: "Test command", says: "the one command that runs the tests of the packages that are built, from the top folder: SE needs it to run them"}]
		open: ["Where may SE ask for the command that runs the tests?"]
	}, {
		in:      "src/"
		tests:   "pass"
		command: "ch7/build/"
	}]
	"7.3": holds: [{
		in: "ch7/output-and-merge/"
		items: {prefix: "W", mark: "Merge", says: "The package merged into main", labels: [
			{name: "Checks", says: "every mechanical check that ran before the review"},
			{name: "Merge", says: "the commit that brings it to main, as Git names it, with the affected tests that ran on the merged result", commit: true},
			{name: "Handed forward", says: "The findings handed forward", none: true},
			{name: "Goes into", says: "for each finding, the later package whose design input takes it, by its number; or none", none: true},
		]}
		sections: [{name: "Green points", says: "The green points reached"}]
		names:    [{prefix: "W", from: "ch6/work-plan/", mark: "Stream", own: true, after: {in: "ch7/build/", mark: "Code"}, done: {in: "ch7/output-and-merge/", mark: "Merge"}, last: "ch7/when-stuck/#Parked packages"}]
		person: ["the output of each package, but for a trivial one, which goes under the bless of the plan: bless it, or send it back with a note"]
		open: ["Who blesses the output of an enabler, a spike or a tool?", "What becomes of a finding when no later package fits, or none is left?"]
	}]
	"7.4": holds: [{
		in: "ch7/when-stuck/"
		sections: [
			{name: "Trouble", says: "a test that looks wrong; a contract that lacks something; a design input that does not say; or a part of the outside world that does not answer as assumed"},
			{name: "Tried", says: "the package, its failure and what the worker tried"},
			{name: "Questions for the person", says: "each choice for the person, with the options and a recommendation; or none", none: true},
			{name: "Change requests", says: "each gap in an earlier chapter; or none", none: true},
			{name: "Findings", says: "each test defect, as a finding on the package, with the evidence; or none", none: true},
			{name: "Parked packages", says: "the package and what waits on it, by their numbers, and no other package"},
		]
		skip: ["When nothing is stuck."]
		open: ["At which time, which cost and how many tries does the run stop?"]
	}]
}
