// The template se-std/step/spike-note (TPL1.21). Step 5.2: one question, a short trial and its answer.

import "list"

template: {name: "step/spike-note", version: "1.0.0", ancestry: ["se-std/step"]}

// S and a number, such as S1.
#S: =~"^S[0-9]+$"

// C and a number, such as C1.
#C: =~"^C[0-9]+$"

// SpikeNote is the open shape; #SpikeNote is the closed template.
SpikeNote: {
	Step
	step: "5.2"
	// What waits for the answer.
	serves!: [_, ...] & [...#Code]
	result!: "answered" | "partly" | "open"
	// One question, with its question mark.
	question!: #Text & =~"[?]$"
	// The decision or work that waits for the answer.
	why_it_matters!: #Text
	// What must be seen to call it answered.
	answered_when!: #Text
	// What ends the trial, even with no answer.
	limit!: #Text
	// What was built or run, so that another person can repeat it.
	trial!: #Text
	// What was left out, or "nothing".
	not_tried!: #Text
	findings!: [_, ...] & [...close({
		id!:   #S
		seen!: #Text
		// A link, a file, an output or a measurement.
		evidence!: #Text
	})]
	answer!: #Text
	// The findings that the answer rests on.
	rests_on!: [_, ...] & [...or(_findings)]
	// What the trial did not settle, or "nothing".
	still_open!: #Text
	consequences!: [_, ...] & [...close({
		id!:      #C
		follows!: #Text
		// The card, requirement or document that takes it up.
		goes_to!: #Text
	})]
	// Deleted, or where it is kept. It is no code of the product.
	trial_code!: #Text
	_findings: [for f in findings {f.id}]
	_rules: {
		"each finding has an ID of its own": {at: "/findings", holds: list.UniqueItems(_findings)}
		"each consequence has an ID of its own": {at: "/consequences", holds: list.UniqueItems([for c in consequences {c.id}])}
	}
}

#SpikeNote: SpikeNote
