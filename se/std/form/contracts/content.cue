// The form se-std/form/contracts (TPL1.28): what one module promises another. A contract that the code holds has its place.

import "list"

template: {name: "form/contracts", version: "1.1.0", ancestry: ["se-std/form"], steps: ["6.3"]}

// The ID and the name of a module, such as E1 Sensor.
#Module: #Text & =~"^E[0-9]+ \\S"

Contracts: {
	Form
	contracts!: [_, ...] & [...close({
		from!: #Module
		to!:   #Module
		// What passes?
		passes?:  #Text
		example?: #Text
		// What happens when it fails?
		when_it_fails?: #Text
		// Where does the code hold it?
		in_code?: #Text
	})]
	// Which modules promise nothing to another, and need nothing from one?
	alone?: [_, ...] & [...close({
		module!:  #Module
		because!: #Text
	})]
	_rules: "each contract is written here, or names its place in the code, and never both": {
		at: "/contracts"
		holds: !list.Contains([for c in contracts {
			len([if c.passes != _|_ {1}, if c.example != _|_ {1}, if c.when_it_fails != _|_ {1}]) == [if c.in_code != _|_ {0}, 3][0]
		}], false)
	}
}

#Contracts: Contracts
