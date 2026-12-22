// The template se-std/step/synergies (TPL1.22). Step 5.3: what elements can share.

import "list"

template: {name: "step/synergies", version: "1.0.0", ancestry: ["se-std/step"]}

// S and a number, such as S1.
#S: =~"^S[0-9]+$"

// Synergies is the open shape; #Synergies is the closed template.
Synergies: {
	Step
	step: "5.3"
	// The outputs that it compares.
	inputs!: [_, ...] & [...#Code]
	synergies!: [_, ...] & [...close({
		id!: #S
		// Two or more.
		elements!: [_, _, ...] & [...#Code]
		// The part, interface, function or resource that they share.
		shared!: #Text
		gain!:   #Text
		// What it costs, or what it ties together.
		cost_or_risk!: #Text
		decision!:     "take" | "leave"
	})]
	// What was looked at and shares nothing.
	left_out?: [...close({
		elements!: [_, _, ...] & [...#Code]
		why!: #Text
	})]
	_rules: "each synergy has an ID of its own": {at: "/synergies", holds: list.UniqueItems([for s in synergies {s.id}])}
}

#Synergies: Synergies
