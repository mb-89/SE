// The template se-std/step/scope-and-non-goals (TPL1.8). Step 1.7: what the work covers and what it leaves out.

import "list"

template: {name: "step/scope-and-non-goals", version: "1.0.0", ancestry: ["se-std/step"]}

// S and a number, such as S1.
#S: =~"^S[0-9]+$"

// N and a number, such as N1.
#N: =~"^N[0-9]+$"

// B and a number, such as B1.
#B: =~"^B[0-9]+$"

// ScopeAndNonGoals is the open shape; #ScopeAndNonGoals is the closed template.
ScopeAndNonGoals: {
	Step
	step: "1.7"
	// The outputs of the steps before that it builds on.
	sources!: [_, ...] & [...#Code]
	scope!: [_, ...] & [...close({
		id!:   #S
		what!: #Text
		// The need that it meets.
		why!:      #Text
		evidence!: #Text
	})]
	non_goals!: [_, ...] & [...close({
		id!:      #N
		what!:    #Text
		why_not!: #Text
		// What would bring it back, or "never".
		revisit_when!: #Text
	})]
	// Where the scope meets the work of others.
	boundaries?: [...close({
		id!:       #B
		edge!:     #Text
		owned_by!: #Text
		evidence!: #Text
	})]
	open_points?: [...#OpenPoint]
	_out: [for n in non_goals {n.what}]
	_rules: {
		"each row of the scope has an ID of its own": {at: "/scope", holds: list.UniqueItems([for s in scope {s.id}])}
		"each non-goal has an ID of its own": {at: "/non_goals", holds: list.UniqueItems([for n in non_goals {n.id}])}
		"nothing is both in the scope and a non-goal": {
			at: "/non_goals"
			holds: !list.Contains([for s in scope {list.Contains(_out, s.what)}], true)
		}
	}
}

#ScopeAndNonGoals: ScopeAndNonGoals
