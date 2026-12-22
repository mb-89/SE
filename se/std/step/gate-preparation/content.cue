// The template se-std/step/gate-preparation (TPL1.34). The last step of a chapter: is it ready for its gate.

import "list"

template: {name: "step/gate-preparation", version: "1.0.0", ancestry: ["se-std/step"]}

// GatePreparation is the open shape; #GatePreparation is the closed template.
GatePreparation: {
	Step
	// The preparation of one of the seven gates.
	step!: "1.10" | "2.4" | "3.5" | "4.5" | "5.7" | "6.9" | "7.5"
	// Each item of the list "Passes when" of the chapter.
	passes_when!: [_, ...] & [...close({
		item!: #Text
		met!:  "yes" | "no"
		// The output that shows it.
		output?: #Text
		// What is missing, for an item that is not met.
		missing?: #Text
	})]
	// Where a fresh reviewer starts to read.
	start_reading!: #Text
	stays_open?: [...#OpenPoint]
	_rules: "a met item names its output, and one that is not met what is missing": {
		at: "/passes_when"
		holds: !list.Contains([for p in passes_when {[if p.met == "yes" {p.output != _|_}, p.missing != _|_][0]}], false)
	}
}

#GatePreparation: GatePreparation
