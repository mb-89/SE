// The form se-std/form/pr-faq (TPL1.9): the release as its users would read it, and the hard questions.

template: {name: "form/pr-faq", version: "1.0.0", ancestry: ["se-std/form"], steps: ["1.8"]}

PrFaq: {
	Form
	// What would its users read on the day it comes out?
	announcement!: #Text
	// What would a hostile reader ask?
	hard_questions!: [_, ...] & [...close({
		question!: #Text
		answer!:   #Text
	})]
}

#PrFaq: PrFaq
