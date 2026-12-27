// The form se-std/form/gate-preparation (TPL1.34): the last step of a chapter, is it ready for its gate.

template: {name: "form/gate-preparation", version: "1.0.0", ancestry: ["se-std/form"], steps: ["1.10", "2.4", "3.5", "4.5", "5.7", "6.9", "7.5"]}

GatePreparation: {
	Form
	// Which output shows each item of the list of the chapter?
	passes_when!: [_, ...] & [...close({
		item!: #Text
		// A link to the output that shows it.
		output!: #Text
	})]
	// What do we lose without each item of the chapter?
	pruning!: [_, ...] & [...close({
		item!:    #Text
		without!: #Text
		done!:    "stays" | "folded" | "removed"
	})]
	// What became of each point of an earlier gate for this chapter?
	points_from_earlier_chapters?: [...close({
		// The gate and the point, such as gate-4 OP2.
		point!: =~"^gate-[1-7] OP[0-9]+$"
		state!: "done" | "dropped" | "open"
		// Where one sees it.
		seen!: #Text
	})]
	// What does the fresh reviewer need? The reviewer opens no other chapter, so what comes from there stands here.
	handover!: close({
		// Where the reviewer starts to read.
		start!: #Text
		// The goals and the value propositions that the chapter serves.
		goals!: #Texts
		// What earlier chapters ask of this one. None in chapter 1.
		asked?: #Texts
		// The open points of the last review, each with its state. Only after a review.
		last_review?: [_, ...] & [...close({
			point!: #Text
			state!: "done" | "dropped" | "open"
		})]
		// The open questions for the reviewer, each with the name of its note.
		stays_open?: [...#Text]
	})
}

#GatePreparation: GatePreparation
