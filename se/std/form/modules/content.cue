// The form se-std/form/modules (TPL1.24): the parts of the product. Step 5.6 walks through them in a form of its own.

import "list"

template: {name: "form/modules", version: "2.0.0", ancestry: ["se-std/form"], steps: ["5.5"]}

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
	_rules: {
		"each module has an ID of its own": {at: "/modules", holds: list.UniqueItems([for m in modules {m.id}])}
		"a module uses modules that stand here": {
			at: "/modules"
			holds: !list.Contains([for m in modules for u in m.uses if u != "nothing" {list.Contains([for o in modules {o.id}], u)}], false)
		}
	}
}

#Modules: Modules
