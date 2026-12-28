// What the output of each step of chapter 3 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"3.1": holds: [{
		in:       "ch3/applicability-matrix/"
		sections: [{name: "Matrix", says: "each use case and quality, with the phases where it applies"}]
	}]
	"3.2": holds: [{
		in:    "ch3/functional-requirements/"
		items: {prefix: "F", says: "what the system shall do, one idea", labels: [{name: "From", says: "the use case it comes from", short: true}, {name: "Check", says: "how a test shows it, with an example", example: true}]}
		names: [{prefix: "UC", from: "ch2/use-cases/"}, {prefix: "V", from: "ch1/value-propositions/"}]
	}]
	"3.3": holds: [{
		in:    "ch3/quality-requirements/"
		items: {prefix: "Q", says: "one quality with a number", labels: [{name: "Check", says: "how it is measured"}]}
	}]
	"3.4": holds: [{
		in:    "ch3/assumptions-into-raid/"
		items: {prefix: "A", says: "one thing we take as true", labels: [{name: "If wrong", says: "what breaks, and how we would see it"}]}
	}]
}
