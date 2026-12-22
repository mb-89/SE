// The template se-std/step/decision-criteria (TPL1.17). Step 4.2: what a decision is judged by.

import "list"

template: {name: "step/decision-criteria", version: "1.0.0", ancestry: ["se-std/step"]}

// M and a number, such as M1.
#M: =~"^M[0-9]+$"

// W and a number, such as W1.
#W: =~"^W[0-9]+$"

// DecisionCriteria is the open shape; #DecisionCriteria is the closed template.
DecisionCriteria: {
	Step
	step: "4.2"
	// The decision that they serve.
	decision!: #Code
	serves!: [_, ...] & [...#Code]
	// Pass or fail: an option that fails one is out.
	must?: [...close({
		id!:        #M
		criterion!: #Text
		// How pass or fail is seen.
		test!:   #Text
		source!: or(_serves)
		why!:    #Text
	})]
	// Scored for each option. The weights add up to 100.
	weighted?: [...close({
		id!:        #W
		criterion!: #Text
		measure!:   #Text
		// The scale, with what its ends mean.
		scale!:  #Text
		weight!: int & >0
		source!: or(_serves)
		why!:    #Text
	})]
	_serves: serves
	_must: [if must != _|_ for m in must {m.id}]
	_weighted: [if weighted != _|_ for w in weighted {w.id}]
	_rules: {
		"each must criterion has an ID of its own": {at: "/must", holds: list.UniqueItems(_must)}
		"each weighted criterion has an ID of its own": {at: "/weighted", holds: list.UniqueItems(_weighted)}
		"the weights add up to 100": {at: "/weighted", holds: len(_weighted) == 0 || list.Sum([for w in weighted {w.weight}]) == 100}
		"there are two criteria or more": {at: "/weighted", holds: len(_must)+len(_weighted) >= 2}
	}
}

#DecisionCriteria: DecisionCriteria
