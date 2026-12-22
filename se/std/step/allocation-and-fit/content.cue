// The template se-std/step/allocation-and-fit (TPL1.25). Step 5.6: who carries what, and whether it fits.

import (
	"list"
	"math"
)

template: {name: "step/allocation-and-fit", version: "1.0.0", ancestry: ["se-std/step"]}

// AllocationAndFit is the open shape; #AllocationAndFit is the closed template.
AllocationAndFit: {
	Step
	step: "5.6"
	serves!: [_, ...] & [...#Code]
	// The element whose parts get the items.
	element!: #Code
	// The requirements and functions to give away.
	scope!: [_, ...] & [...#Code]
	allocation!: [_, ...] & [...close({
		item!: or(_scope)
		part!: #Code
		// In percent. The shares of one item add up to 100.
		share!:    number & >0 & <=100
		evidence!: #Text
	})]
	// Each budget of each part. What is left is computed.
	fit!: [_, ...] & [...close({
		part!: or(_parts)
		// What is limited, such as time or mass.
		budget!:   #Text
		unit!:     #Text
		limit!:    number
		used!:     number
		evidence!: #Text
		// What to do about a part over its budget.
		open_point?: #OpenPoint
	})]
	_scope: scope
	_parts: [for a in allocation {a.part}]
	_fitted: [for f in fit {f.part}]
	_rules: {
		"the shares of each item add up to 100": {
			at: "/allocation"
			holds: !list.Contains([for s in scope {math.Abs(list.Sum([for a in allocation if a.item == s {a.share}])-100) <= 0.5}], false)
		}
		"each part that gets an item has a row in the fit": {at: "/fit", holds: !list.Contains([for p in _parts {list.Contains(_fitted, p)}], false)}
		"one budget of one part has one unit": {
			at: "/fit"
			holds: !list.Contains([for f in fit for g in fit if f.part == g.part && f.budget == g.budget {f.unit == g.unit}], false)
		}
		"a part over its budget has an open point": {at: "/fit", holds: !list.Contains([for f in fit {f.used <= f.limit || f.open_point != _|_}], false)}
	}
}

#AllocationAndFit: AllocationAndFit
