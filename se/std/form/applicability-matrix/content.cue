// The form se-std/form/applicability-matrix (TPL1.14): in which phases of its life each use case and quality matters.

import "list"

template: {name: "form/applicability-matrix", version: "1.1.0", ancestry: ["se-std/form"], steps: ["3.1"]}

ApplicabilityMatrix: {
	Form
	matrix!: [_, ...] & [...close({
		// Which use case or quality?
		what!: #Text
		// In which phases does it matter? 1 engineering, 2 manufacture, 3 delivery, 4 commissioning, 5a operation, 5b misuse, 6 maintenance,
		// 7 refurbishment, 8 disposal.
		phases!: [_, ...] & [...or(_phases)]
	})]
	// Which phases does the product not have?
	left_out?: [_, ...] & [...or(_phases)]
	// The phases of a life; the page names them.
	_names: {
		"1":  "engineering"
		"2":  "manufacture"
		"3":  "delivery"
		"4":  "commissioning"
		"5a": "operation"
		"5b": "misuse"
		"6":  "maintenance"
		"7":  "refurbishment"
		"8":  "disposal"
	}
	_phases: [for p, _ in _names {p}]
	_rules: {
		"each use case and quality has one row": {at: "/matrix", holds: list.UniqueItems([for m in matrix {m.what}])}
		"nothing matters in a phase that is left out": {
			at: "/left_out"
			holds: !list.Contains([if left_out != _|_ for l in left_out for m in matrix {list.Contains(m.phases, l)}], true)
		}
	}
}

#ApplicabilityMatrix: ApplicabilityMatrix
