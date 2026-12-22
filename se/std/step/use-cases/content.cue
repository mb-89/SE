// The template se-std/step/use-cases (TPL1.13). Step 2.3: what each actor does with the system.

import "list"

template: {name: "step/use-cases", version: "1.0.0", ancestry: ["se-std/step"]}

// A and a number, such as A1.
#A: =~"^A[0-9]+$"

// UC and a number, such as UC1.
#UC: =~"^UC[0-9]+$"

// UseCases is the open shape; #UseCases is the closed template.
UseCases: {
	Step
	step: "2.3"
	serves!: [_, ...] & [...#Code]
	actors!: [_, ...] & [...close({
		id!:    #A
		actor!: #Text
		role!:  #Text
	})]
	use_cases!: [_, ...] & [...close({
		id!:   #UC
		name!: #Text
		actors!: [_, ...] & [...or(_actors)]
		// What the actor wants.
		goal!:         #Text
		precondition!: #Text
		// The steps, in their order.
		main_flow!: [_, ...] & [...#Text]
		alternate_flows?: [...#Text]
		// What holds after it.
		outcome!: #Text
		serves!: [_, ...] & [...or(_serves)]
	})]
	_actors: [for a in actors {a.id}]
	_serves: serves
	_covered: [for u in use_cases for s in u.serves {s}]
	_rules: {
		"each actor has an ID of its own": {at: "/actors", holds: list.UniqueItems(_actors)}
		"each use case has an ID of its own": {at: "/use_cases", holds: list.UniqueItems([for u in use_cases {u.id}])}
		"each ID that it serves has a use case": {at: "/use_cases", holds: !list.Contains([for s in serves {list.Contains(_covered, s)}], false)}
	}
}

#UseCases: UseCases
