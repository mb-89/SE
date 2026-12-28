// What the output of each step of chapter 4 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"4.1": holds: [{
		in:       "ch4/function-structure/"
		sections: [{name: "Functions", says: "each function with what goes in and what comes out"}, {name: "Stores", says: "what is kept, and who reads it"}]
		names:    [{prefix: "F", from: "ch3/functional-requirements/"}]
		skip:     ["most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element"]
	}]
	"4.2": holds: [{
		in:    "ch4/decision-criteria/"
		items: {prefix: "C", says: "one criterion", labels: [{name: "Weight", says: "its weight and the reason, fixed before the options", short: true}, {name: "Judged by", says: "what we look at to mark an option"}]}
	}]
	"4.3": holds: [{
		in:    "ch4/option-search/"
		items: {prefix: "O", says: "one option for one function: what it does", labels: [{name: "Source", says: "where it comes from", short: true}]}
	}]
	"4.4": holds: [{
		in:       "ch4/morphological-box/"
		sections: [{name: "Box", says: "each function with its options"}, {name: "Candidates", says: "each whole solution as one line through the box, with its doubts"}]
	}]
}
