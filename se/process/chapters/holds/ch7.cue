// What the output of each step of chapter 7 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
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
		in:     "ch7/output-and-merge/"
		items:  {prefix: "Q", says: "the result of its check, on the real program", labels: [{name: "Seen", says: "the number you measured, how, and the number that it asks for"}], results: true}
		names:  [{prefix: "Q", from: "ch3/quality-requirements/"}]
		if_any: true
	}]
	"7.4": holds: [{
		in:       "ch7/when-stuck/"
		sections: [{name: "Stuck", says: "what did not work, what was tried, and who decides"}]
		skip:     ["nothing is stuck"]
	}]
}
