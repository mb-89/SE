// The form se-std/form/combinations (TPL1.22): the options that were tried together, and the winner. The marks of a combination
// stand in the Pugh matrix.

import "list"

template: {name: "form/combinations", version: "1.0.0", ancestry: ["se-std/form"], steps: ["5.3"]}

Combinations: {
	Form
	// Which options did we try together? The list may be empty.
	combinations!: [...close({
		options!: [_, _, ...] & [...#Text]
		// What do they give together that they do not give apart?
		gives!:   #Text
		verdict!: "kept" | "dropped" | "for the person"
		because!: #Text
	})]
	// Which candidate wins?
	winner!: close({
		candidate!: #Text
		because!:   #Text
		// What could change the choice?
		changes_if!: #Text
	})
	_rules: "options are tried together once": {at: "/combinations", holds: list.UniqueItems([for c in combinations {list.SortStrings(c.options)}])}
}

#Combinations: Combinations
