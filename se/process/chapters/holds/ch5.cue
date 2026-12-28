// What the output of each step of chapter 5 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"5.1": holds: [{
		in:       "ch5/pugh-matrix/"
		sections: [{name: "Matrix", says: "each candidate against what exists today, per criterion, with reasons"}, {name: "Winner", says: "which candidate wins, and what could change that"}]
	}]
	"5.2": holds: [{
		in:    "ch5/spikes/"
		items: {prefix: "SP", says: "one claim that was tested", labels: [{name: "Prediction", says: "what we expected to see"}, {name: "Result", says: "what we saw, and what it changed"}]}
		skip:  ["the choice holds and no candidate that can win is in doubt", "the close call rests only on weights"]
	}]
	"5.3": holds: [{
		in:       "ch5/synergies/"
		sections: [{name: "Combinations", says: "each combination that was tried, kept or dropped, with its reason"}]
	}]
	"5.4": holds: [{
		in:    "ch5/decision-records/"
		items: {prefix: "D", says: "one decision", labels: [{name: "Why", says: "the reason and the requirement behind it"}, {name: "Not", says: "the option that lost, and why"}]}
		skip:  ["no row of the winner's line had more than one option"]
	}]
	"5.5": holds: [{
		in:    "ch5/element-structure/"
		items: {prefix: "E", says: "one element: what it does and what it hides", labels: [{name: "Files", says: "where its code is", short: true}]}
		names: [{prefix: "F", from: "ch3/functional-requirements/"}]
	}]
	"5.6": holds: [{
		in:       "ch5/allocation-and-fit/"
		sections: [{name: "Allocation", says: "each element with the requirements it carries"}, {name: "Walk", says: "each quality or failure walked through the elements, with its verdict"}]
		names:    [{prefix: "F", from: "ch3/functional-requirements/"}, {prefix: "Q", from: "ch3/quality-requirements/"}, {prefix: "E", from: "ch5/element-structure/"}]
	}]
}
