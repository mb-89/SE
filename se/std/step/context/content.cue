// The template se-std/step/context (TPL1.12). Step 2.2: the boundary, the neighbours and what crosses.

import "list"

template: {name: "step/context", version: "1.0.0", ancestry: ["se-std/step"]}

// N and a number, such as N1.
#N: =~"^N[0-9]+$"

// X and a number, such as X1.
#X: =~"^X[0-9]+$"

// K and a number, such as K1.
#K: =~"^K[0-9]+$"

// Context is the open shape; #Context is the closed template.
Context: {
	Step
	step: "2.2"
	serves!: [_, ...] & [...#Code]
	// The element that the context belongs to.
	element!: #Code
	// The parts inside the boundary.
	inside!: [_, ...] & [...#Text]
	// What stands outside, and could be taken for a part.
	outside!: [_, ...] & [...#Text]
	neighbours!: [_, ...] & [...close({
		id!:   #N
		name!: #Text
		kind!: "person" | "system" | "environment"
		// What it is to the system.
		role!: #Text
	})]
	// Everything that crosses the boundary.
	interfaces!: [_, ...] & [...close({
		id!:        #X
		neighbour!: or(_neighbours)
		direction!: "in" | "out" | "both"
		what!:      #Text
	})]
	// What the context asks of the system.
	constraints?: [...close({
		id!:         #K
		constraint!: #Text
		// The neighbour, law, environment or given system that it comes from.
		source!: #Text
	})]
	open_points?: [...#OpenPoint]
	_neighbours: [for n in neighbours {n.id}]
	_met: [for x in interfaces {x.neighbour}]
	_rules: {
		"nothing is both inside and outside": {at: "/outside", holds: !list.Contains([for i in inside {list.Contains(outside, i)}], true)}
		"each neighbour has an ID of its own": {at: "/neighbours", holds: list.UniqueItems(_neighbours)}
		"each interface has an ID of its own": {at: "/interfaces", holds: list.UniqueItems([for x in interfaces {x.id}])}
		"each neighbour has an interface": {at: "/interfaces", holds: !list.Contains([for n in _neighbours {list.Contains(_met, n)}], false)}
	}
}

#Context: Context
