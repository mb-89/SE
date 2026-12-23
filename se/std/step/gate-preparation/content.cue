// The template se-std/step/gate-preparation (TPL1.34). The last step of a chapter: is it ready for its gate. Its fields are the
// sections that the step asks for (#GatePrep in se/process/gates/gates.cue).

template: {name: "step/gate-preparation", version: "1.0.0", home: "front-matter", ancestry: ["se-std/step"]}

// GatePreparation is the open shape; #GatePreparation is the closed template.
GatePreparation: {
	Step
	// The preparation of one of the seven gates.
	step!: "1.10" | "2.4" | "3.5" | "4.5" | "5.7" | "6.9" | "7.5"
	// Each item of the list of the chapter. The preparation fills the gaps, so each one has its output.
	passes_when!: [_, ...] & [...close({
		item!: #Text
		// A link to the output that shows it.
		output!: #Text
	})]
	// What we lose without each item of the chapter, and what went or was folded for want of an answer.
	pruning!: [_, ...] & [...close({
		item!:    #Text
		without!: #Text
		done!:    "stays" | "folded" | "removed"
	})]
	// Each point of an earlier gate for this chapter. None: there was none.
	points_from_earlier_chapters?: [...close({
		// The gate and the point, such as gate-4 OP2.
		point!: =~"^gate-[1-7] OP[0-9]+$"
		state!: "done" | "dropped" | "open"
		// Where one sees it.
		seen!: #Text
	})]
	// What the fresh reviewer needs.
	handover!: close({
		// Where the reviewer starts to read.
		start!: #Text
		// The open questions for the reviewer, each with the name of its note.
		stays_open?: [...#Text]
	})
}

#GatePreparation: GatePreparation
