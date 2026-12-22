// The template se-std/step/work-plan (TPL1.31). Step 6.7: the steps of a piece of work.

import "list"

template: {name: "step/work-plan", version: "1.0.0", ancestry: ["se-std/step"]}

// S and a number, such as S1.
#S: =~"^S[0-9]+$"

// R and a number, such as R1.
#R: =~"^R[0-9]+$"

// WorkPlan is the open shape; #WorkPlan is the closed template.
WorkPlan: {
	Step
	step: "6.7"
	// The card that the plan belongs to.
	card!: #Code
	// In the order of the work.
	steps!: [_, ...] & [...close({
		id!:       #S
		step!:     #Text
		delivers!: #Text
		// How the step is shown done.
		check!: #Text
	})]
	risks?: [...close({
		id!:     #R
		risk!:   #Text
		answer!: #Text
	})]
	_rules: {
		"each step has an ID of its own": {at: "/steps", holds: list.UniqueItems([for s in steps {s.id}])}
		"each risk has an ID of its own": {at: "/risks", holds: list.UniqueItems([if risks != _|_ for r in risks {r.id}])}
	}
}

#WorkPlan: WorkPlan
