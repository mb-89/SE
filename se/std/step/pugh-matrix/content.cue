// The template se-std/step/pugh-matrix (TPL1.20). Step 5.1: concepts against a datum, with no weights.

import "list"

template: {name: "step/pugh-matrix", version: "1.0.0", ancestry: ["se-std/step"]}

// C and a number, such as C1.
#C: =~"^C[0-9]+$"

// K and a number, such as K1.
#K: =~"^K[0-9]+$"

// PughMatrix is the open shape; #PughMatrix is the closed template.
PughMatrix: {
	Step
	step: "5.1"
	criteria!: [_, ...] & [...close({
		id!:        #C
		criterion!: #Text
		// The requirement that it comes from.
		requirement!: #Code
	})]
	// Two or more. A mark is + better than the datum, S the same, - worse. The datum's marks are S.
	concepts!: [_, _, ...] & [...close({
		id!:      #K
		concept!: #Text
		marks!: close({for c in _criteria {(c)!: "+" | "S" | "-"}})
	})]
	// The concept that the others are marked against.
	datum!:  or(_concepts)
	chosen!: or(_concepts)
	// Why, by the criteria that decided it.
	rationale!: #Text
	decided_by!: [_, ...] & [...or(_criteria)]
	// Why the chosen one is not the one with the best net.
	why_not_the_best?: #Text
	_criteria: [for c in criteria {c.id}]
	_concepts: [for k in concepts {k.id}]
	// The net of each concept: its + less its -. It is computed and never written.
	_nets: [for k in concepts {len([for m in k.marks if m == "+" {m}]) - len([for m in k.marks if m == "-" {m}])}]
	_chosen: [for i, k in _concepts if k == chosen {_nets[i]}]
	_rules: {
		"each criterion has an ID of its own": {at: "/criteria", holds: list.UniqueItems(_criteria)}
		"each concept has an ID of its own": {at: "/concepts", holds: list.UniqueItems(_concepts)}
		"the marks of the datum are S": {
			at: "/concepts"
			holds: !list.Contains([for k in concepts if k.id == datum for m in k.marks {m == "S"}], false)
		}
		"a choice without the best net says why": {at: "/why_not_the_best", holds: why_not_the_best != _|_ || _chosen[0] == list.Max(_nets)}
	}
}

#PughMatrix: PughMatrix
