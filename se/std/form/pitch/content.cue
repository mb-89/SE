// The form se-std/form/pitch (TPL1.10, with TPL1.9): why this, for a reader who knows nothing of it.

template: {name: "form/pitch", version: "1.0.0", ancestry: ["se-std/form"], steps: ["1.8", "1.9"]}

Pitch: {
	Form
	// Who needs what, why, and why this way?
	pitch!: #Text
	// What would its users read on the day it comes out?
	announcement?: #Text
	// What would a hostile reader ask?
	hard_questions?: [_, ...] & [...close({
		question!: #Text
		answer!:   #Text
	})]
}

#Pitch: Pitch
