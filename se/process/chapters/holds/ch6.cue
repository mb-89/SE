// What the output of each step of chapter 6 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"6.1": holds: [{
		in:       "ch6/usage-in-the-stories/"
		sections: [{name: "Usage", says: "each story with the exact command or action and the expected result"}]
		names:    [{prefix: "S", from: "ch2/user-stories/"}]
	}]
	"6.2": holds: [{
		in:       "ch6/consistency-check/"
		sections: [{name: "Findings", says: "what did not fit together, and what was changed"}]
	}]
	"6.3": tags: interfaces: true // the notes on contracts
	"6.3": holds: [{
		in:       "ch6/contracts-between-elements/"
		sections: [{name: "Contracts", says: "each call between two elements: its input, its output, its errors, with an example"}]
		names:    [{prefix: "E", from: "ch5/element-structure/"}]
		skip:     ["a change adds no crossing flow, no store and no message type"]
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
		skip:     ["every sentence sits with a package or a story acceptance test"]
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
}
