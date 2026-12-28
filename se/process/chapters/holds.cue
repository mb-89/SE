// What the output of each step of the chapters must say (F61.i). A step is green only when its output says it; an
// empty or senseless output gives a finding that names what is missing. The items carry the trace: V value, S story,
// UC use case, F and Q requirement, E element, W work package. A step with skip may be left out with a reason.
package model

uses: {
	"1.1": holds: [{
		in:       "ch1/vision/"
		sections: [{name: "Vision", says: "what is different for whom once this exists"}, {name: "Goals", says: "the goals, and which one wins when two conflict"}]
	}]
	"1.2": holds: [{
		in:       "ch1/as-is/"
		sections: [{name: "Today", says: "what people do now without it, and what that costs them"}]
	}]
	"1.3": holds: [{
		in:       "ch1/delta/"
		sections: [{name: "Gap", says: "what is missing between today and the vision"}, {name: "Why now", says: "what makes this the time to do it"}]
	}]
	"1.4": holds: [{
		in:       "ch1/prior-art/"
		sections: [{name: "Found", says: "what exists already, each with its source"}, {name: "Used", says: "what we take over, and what we do in another way"}]
		skip:     true
	}]
	"1.5": holds: [{
		in:    "ch1/value-propositions/"
		items: {prefix: "V", says: "one value, for whom", labels: [{name: "Need", says: "the need it answers"}, {name: "Measure", says: "how we will see that it works"}]}
	}]
	"1.6": holds: [{
		in:    "ch1/top-risks/"
		items: {prefix: "K", says: "one risk that can sink the project", labels: [{name: "Sign", says: "what shows that it happens"}, {name: "Answer", says: "what we do about it"}]}
	}]
	"1.7": holds: [{
		in:       "ch1/scope-and-non-goals/"
		sections: [{name: "Scope", says: "what the first release has"}, {name: "Non-goals", says: "what it leaves out, and why"}]
	}]
	"1.8": holds: [{
		in:       "ch1/pr-faq-pressure-test/"
		sections: [{name: "Announcement", says: "the release as its users would read it"}, {name: "Hard questions", says: "the questions of a hostile reader, each with its answer"}]
		skip:     true
	}]
	"1.9": holds: [{
		in:       "ch1/pitch/"
		sections: [{name: "Pitch", says: "who needs what, why, and why this way, in one paragraph"}]
	}]
	"2.1": holds: [{
		in:    "ch2/user-stories/"
		items: {prefix: "S", says: "one story: who does what, step by step, and what they get"}
		names: [{prefix: "V", from: "ch1/value-propositions/"}]
	}]
	"2.2": holds: [{
		in:       "ch2/context/"
		sections: [{name: "Outside", says: "each person, program and file outside the system"}, {name: "Flows", says: "what crosses the border, and which way"}]
	}]
	"2.3": holds: [{
		in:    "ch2/use-cases/"
		items: {prefix: "UC", says: "one goal reached in one sitting, with its variations or the word that it has none", labels: [{name: "Main path", says: "the steps that work"}, {name: "Failures", says: "what can go wrong, and what then happens"}]}
		names: [{prefix: "S", from: "ch2/user-stories/"}]
	}]
	"3.1": holds: [{
		in:       "ch3/applicability-matrix/"
		sections: [{name: "Matrix", says: "each use case and quality, with the phases where it applies"}]
		skip:     true
	}]
	"3.2": holds: [{
		in:    "ch3/functional-requirements/"
		items: {prefix: "F", says: "what the system shall do, one idea", labels: [{name: "From", says: "the use case it comes from", short: true}, {name: "Check", says: "how a test shows it, with an example", example: true}]}
		names: [{prefix: "UC", from: "ch2/use-cases/"}, {prefix: "V", from: "ch1/value-propositions/"}]
	}]
	"3.3": holds: [{
		in:    "ch3/quality-requirements/"
		items: {prefix: "Q", says: "one quality with a number", labels: [{name: "Check", says: "how it is measured"}]}
		skip:  true
	}]
	"3.4": holds: [{
		in:    "ch3/assumptions-into-raid/"
		items: {prefix: "A", says: "one thing we take as true", labels: [{name: "If wrong", says: "what breaks, and how we would see it"}]}
		skip:  true
	}]
	"4.1": holds: [{
		in:       "ch4/function-structure/"
		sections: [{name: "Functions", says: "each function with what goes in and what comes out"}, {name: "Stores", says: "what is kept, and who reads it"}]
		names:    [{prefix: "F", from: "ch3/functional-requirements/"}]
		skip:     true
	}]
	"4.2": holds: [{
		in:    "ch4/decision-criteria/"
		items: {prefix: "C", says: "one criterion", labels: [{name: "Weight", says: "its weight and the reason, fixed before the options", short: true}, {name: "Judged by", says: "what we look at to mark an option"}]}
		skip:  true
	}]
	"4.3": holds: [{
		in:    "ch4/option-search/"
		items: {prefix: "O", says: "one option for one function: what it does", labels: [{name: "Source", says: "where it comes from", short: true}]}
		skip:  true
	}]
	"4.4": holds: [{
		in:       "ch4/morphological-box/"
		sections: [{name: "Box", says: "each function with its options"}, {name: "Candidates", says: "each whole solution as one line through the box, with its doubts"}]
		skip:     true
	}]
	"5.1": holds: [{
		in:       "ch5/pugh-matrix/"
		sections: [{name: "Matrix", says: "each candidate against what exists today, per criterion, with reasons"}, {name: "Winner", says: "which candidate wins, and what could change that"}]
	}]
	"5.2": holds: [{
		in:    "ch5/spikes/"
		items: {prefix: "SP", says: "one claim that was tested", labels: [{name: "Prediction", says: "what we expected to see"}, {name: "Result", says: "what we saw, and what it changed"}]}
		skip:  true
	}]
	"5.3": holds: [{
		in:       "ch5/synergies/"
		sections: [{name: "Combinations", says: "each combination that was tried, kept or dropped, with its reason"}]
		skip:     true
	}]
	"5.4": holds: [{
		in:    "ch5/decision-records/"
		items: {prefix: "D", says: "one decision", labels: [{name: "Why", says: "the reason and the requirement behind it"}, {name: "Not", says: "the option that lost, and why"}]}
		skip:  true
	}]
	"5.5": holds: [{
		in:    "ch5/element-structure/"
		items: {prefix: "E", says: "one element: what it does and what it hides", labels: [{name: "Files", says: "where its code is", short: true}]}
		names: [{prefix: "F", from: "ch3/functional-requirements/"}]
	}]
	"5.6": holds: [{
		in:       "ch5/allocation-and-fit/"
		sections: [{name: "Allocation", says: "each element with the requirements it carries"}, {name: "Walk", says: "each quality or failure walked through the elements, with its verdict"}]
		names: [{prefix: "F", from: "ch3/functional-requirements/"}, {prefix: "Q", from: "ch3/quality-requirements/"}, {prefix: "E", from: "ch5/element-structure/"}]
	}]
	"6.1": holds: [{
		in:       "ch6/usage-in-the-stories/"
		sections: [{name: "Usage", says: "each story with the exact command or action and the expected result"}]
		names:    [{prefix: "S", from: "ch2/user-stories/"}]
	}]
	"6.2": holds: [{
		in:       "ch6/consistency-check/"
		sections: [{name: "Findings", says: "what did not fit together, and what was changed"}]
		skip:     true
	}]
	"6.3": tags: interfaces: true // the notes on contracts
	"6.3": holds: [{
		in:       "ch6/contracts-between-elements/"
		sections: [{name: "Contracts", says: "each call between two elements: its input, its output, its errors, with an example"}]
		names:    [{prefix: "E", from: "ch5/element-structure/"}]
		skip:     true
	}]
	"6.4": holds: [{
		in:    "ch6/work-packages/"
		items: {prefix: "W", says: "one package of work", labels: [{name: "Element", says: "the element it builds", short: true}, {name: "Serves", says: "the requirements it makes true", short: true}]}
		names: [{prefix: "F", from: "ch3/functional-requirements/"}, {prefix: "E", from: "ch5/element-structure/"}]
	}]
	"6.5": holds: [{
		in:       "ch6/package-verification/"
		lines:    [{name: "Test command", says: "the one command that runs all tests from the top folder"}]
		sections: [{name: "Checks", says: "each package with the checks it must pass"}]
		names:    [{prefix: "W", from: "ch6/work-packages/"}]
	}]
	"6.6": holds: [{
		in:       "ch6/integration-tests/"
		sections: [{name: "Tests", says: "each test that needs more than one package, and what it shows"}]
		skip:     true
	}]
	"6.7": holds: [{
		in:       "ch6/work-plan/"
		sections: [{name: "Order", says: "the packages in their order, with what each waits for"}]
		names:    [{prefix: "W", from: "ch6/work-packages/"}]
	}]
	"6.8": holds: [{
		in:       "ch6/red-for-the-right-reason/"
		sections: [{name: "Red", says: "each test with the reason why it fails now"}]
	}, {
		in:      "tests/"
		names:   [{prefix: "F", from: "ch3/functional-requirements/"}]
		tests:   "fail"
		command: "ch6/package-verification/"
	}]
	"7.1": holds: [{
		in:       "ch7/design-input/"
		sections: [{name: "Design", says: "each package: how it will work inside, and the traps"}]
		names:    [{prefix: "W", from: "ch6/work-packages/"}]
	}]
	"7.2": holds: [{
		in:       "ch7/build/"
		sections: [{name: "Built", says: "each package with its code and what changed against its design"}]
		names:    [{prefix: "W", from: "ch6/work-packages/"}]
	}, {in: "src/", tests: "pass", command: "ch6/package-verification/"}]
	"7.3": holds: [{
		in:    "ch7/output-and-merge/"
		items: {prefix: "F", says: "the result of its check, on the real program", labels: [{name: "Seen", says: "the command you ran on real input and what came out"}], results: true}
		names: [{prefix: "F", from: "ch3/functional-requirements/"}]
	}, {
		in:    "ch7/output-and-merge/"
		items: {prefix: "Q", says: "the result of its check, on the real program", labels: [{name: "Seen", says: "the number you measured, how, and the number that it asks for"}], results: true}
		names: [{prefix: "Q", from: "ch3/quality-requirements/"}]
		skip: true
	}]
	"7.4": holds: [{
		in:       "ch7/when-stuck/"
		sections: [{name: "Stuck", says: "what did not work, what was tried, and who decides"}]
		skip:     true
	}]
}
