// What the output of each step of chapter 2 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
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
		items: {prefix: "UC", says: "one goal reached in one sitting", labels: [{name: "Main path", says: "the steps that work"}, {name: "Failures", says: "what can go wrong, and what then happens"}]}
		names: [{prefix: "S", from: "ch2/user-stories/"}]
	}]
}
