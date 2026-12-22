// The template se-std/step/applicability-matrix (TPL1.14). Step 3.1: which requirement applies to which element.

import "list"

template: {name: "step/applicability-matrix", version: "1.0.0", ancestry: ["se-std/step"]}

// R and a number, such as R1.
#R: =~"^R[0-9]+$"

// ApplicabilityMatrix is the open shape; #ApplicabilityMatrix is the closed template.
ApplicabilityMatrix: {
	Step
	step: "3.1"
	// The requirement sets and standards that the rows come from.
	sources!: [_, ...] & [...#Code]
	// The elements that are judged.
	elements!: [_, ...] & [...#Code]
	matrix!: [_, ...] & [...close({
		id!:     #R
		source!: or(_sources)
		// The clause or requirement.
		item!: #Text
		// For each element: A applies, N does not, P applies in part.
		applies!: close({for e in _elements {(e)!: "A" | "N" | "P"}})
		// Why, for each N or P.
		rationale?: #Text
	})]
	_sources:  sources
	_elements: elements
	_rules: {
		"each row has an ID of its own": {at: "/matrix", holds: list.UniqueItems([for r in matrix {r.id}])}
		"a row with an N or a P says why": {
			at: "/matrix"
			holds: !list.Contains([for r in matrix {r.rationale != _|_ || !list.Contains([for a in r.applies {a == "A"}], false)}], false)
		}
	}
}

#ApplicabilityMatrix: ApplicabilityMatrix
