// The template se-std/step/pr-faq-pressure-test (TPL1.9). Step 1.8: hard questions to one PR-FAQ, and a verdict.

template: {name: "step/pr-faq-pressure-test", version: "1.0.0", ancestry: ["se-std/step"]}

// PrFaqPressureTest is the open shape; #PrFaqPressureTest is the closed template.
PrFaqPressureTest: {
	Step
	step: "1.8"
	// The PR-FAQ that it tests, by its ID.
	tests!: #Code
	// The version of the PR-FAQ.
	tests_version!: #Text
	verdict!:       "go" | "revise" | "stop"
	questions!: close({
		// Who is the customer, by name or role?
		P1!: #Answer
		// What problem does the customer have, and what shows that it is real?
		P2!: #Answer
		// What does the customer do today instead?
		P3!: #Answer
		// Why now?
		P4!: #Answer
		// What is the riskiest assumption, and how is it tested?
		P5!: #Answer
		// What does it cost to build and to run?
		P6!: #Answer
		// Which answer of the FAQ is the weakest, and why?
		P7!: #Answer
		// What result would make us stop?
		P8!: #Answer
	})
	// What the PR-FAQ has to change, and the question that asks for it.
	changes?: [...close({
		question!: "P1" | "P2" | "P3" | "P4" | "P5" | "P6" | "P7" | "P8"
		change!:   #Text
	})]
	open_points?: [...#OpenPoint]
	_blocks: [for q in questions if q.blocks != _|_ if q.blocks {true}]
	_changes: [if changes != _|_ for c in changes {c.change}]
	_rules: {
		"no answer blocks the verdict go": {at: "/verdict", holds: verdict != "go" || len(_blocks) == 0}
		"the verdict revise or stop names a change": {at: "/changes", holds: verdict == "go" || len(_changes) > 0}
	}
}

#PrFaqPressureTest: PrFaqPressureTest
