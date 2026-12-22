// The template se-std/step/gate-preparation (TPL1.34). The last step of a chapter: is it ready for its gate.

template: {name: "step/gate-preparation", version: "1.0.0", ancestry: ["se-std/step"]}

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
	// Each point of an earlier gate for this chapter. None: there was none.
	points_from_earlier_chapters?: [...close({
		point!: #Text
		// The gate that made it, such as gate-4.
		from!:  =~"^gate-[1-7]$"
		state!: "done" | "dropped" | "open"
	})]
	// Where a fresh reviewer starts to read.
	start_reading!: #Text
	// The open questions for the reviewer, each with the name of its note.
	stays_open?: [...#Text]
}

#GatePreparation: GatePreparation
