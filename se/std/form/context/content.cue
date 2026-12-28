// The form se-std/form/context (TPL1.12): who and what the product touches. SE draws the picture from it.

import "list"

template: {name: "form/context", version: "1.1.0", ancestry: ["se-std/form"], steps: ["2.2"]}

Context: {
	Form
	// What do we build?
	system!: #Text
	// Who and what is outside of it?
	outside!: [_, ...] & [...close({
		name!: #Text
		// Which stories does it stand in?
		stories!: #Refs
	})]
	// What crosses the border?
	flows!: [_, ...] & [...close({
		outside!: or(_names)
		// Does it go into the product, or out of it?
		way!:  "in" | "out"
		// The thing that crosses: a text, a file, a signal.
		what!: #Text
	})]
	_names: [for o in outside {o.name}]
	_rules: {
		"each name outside stands there once": {at: "/outside", holds: list.UniqueItems(_names)}
		"something flows to or from each name outside": {
			at: "/flows"
			holds: list.MinItems(outside, 1) && !list.Contains([for n in _names {list.Contains([for f in flows {f.outside}], n)}], false)
		}
	}
}

#Context: Context
