// The form se-std/form/modules (TPL1.24, with TPL1.25): the parts of the product, and each quality walked through them.

import "list"

template: {name: "form/modules", version: "1.1.0", ancestry: ["se-std/form"], steps: ["5.5", "5.6"]}

Modules: {
	Form
	modules!: [_, ...] & [...close({
		id!:   =~"^E[0-9]+$"
		name!: #Text
		does!: #Text
		// What does no other module know?
		hides!: #Text
		// Where is its code?
		files!: #Texts
		// Which other modules may it use? Their IDs, or nothing.
		uses!: [_, ...] & [...=~"^(E[0-9]+|nothing)$"]
		// Which requirements does it carry?
		carries!: #Refs
	})]
	walk!: [_, ...] & [...close({
		// Which quality or failure?
		what!: #Text
		// How does it go through the modules?
		way!:     #Text
		verdict!: "fits" | "at risk" | "fails"
		// Which risk of the register holds it?
		risk?: #Ref
	})]
	_rules: {
		"each module has an ID of its own": {at: "/modules", holds: list.UniqueItems([for m in modules {m.id}])}
		"a way at risk names its risk": {at: "/walk", holds: !list.Contains([for w in walk if w.verdict == "at risk" {w.risk != _|_}], false)}
	}
}

#Modules: Modules
