// The form se-std/form/walk (TPL1.25): each quality and each failure, walked through the modules. Which module carries which
// requirement stands in the form of the modules.

import "list"

template: {name: "form/walk", version: "1.0.0", ancestry: ["se-std/form"], steps: ["5.6"]}

Walk: {
	Form
	walk!: [_, ...] & [...close({
		// Which quality or failure?
		what!: #Text
		// How does it go through the modules?
		way!:     #Text
		verdict!: "fits" | "at risk" | "fails"
		// Which risk of the register holds it?
		risk?: #Ref
	})]
	_rules: "a way at risk names its risk": {at: "/walk", holds: !list.Contains([for w in walk if w.verdict == "at risk" {w.risk != _|_}], false)}
}

#Walk: Walk
