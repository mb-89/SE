// The template se-std/step/top-risks (TPL1.7). Step 1.6: the risks that matter most, the highest first.

import "list"

template: {name: "step/top-risks", version: "1.0.0", ancestry: ["se-std/step"]}

// R and a number, such as R1.
#R: =~"^R[0-9]+$"

// TopRisks is the open shape; #TopRisks is the closed template.
TopRisks: {
	Step
	step: "1.6"
	// At most ten, the highest rating first: likelihood times impact, with low 1, medium 2 and high 3.
	risks!: [_, ...] & [...close({
		id!: #R
		// What may happen.
		risk!:       #Text
		cause!:      #Text
		likelihood!: "low" | "medium" | "high"
		impact!:     "low" | "medium" | "high"
		response!:   "avoid" | "reduce" | "transfer" | "accept"
		// What is done about it. For accept: why that is enough.
		action!: #Text
	})]
	_level: {low: 1, medium: 2, high: 3}
	_ratings: [for r in risks {_level[r.likelihood] * _level[r.impact]}]
	_rules: {
		"each risk has an ID of its own": {at: "/risks", holds: list.UniqueItems([for r in risks {r.id}])}
		"there are ten risks at most": {at: "/risks", holds: len(risks) <= 10}
		"the risk with the highest rating comes first": {
			at: "/risks"
			holds: !list.Contains([for i, r in _ratings if i > 0 {_ratings[i-1] >= r}], false)
		}
	}
}

#TopRisks: TopRisks
