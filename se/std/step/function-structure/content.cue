// The template se-std/step/function-structure (TPL1.16). Step 4.1: what the element does, as functions and flows.

import "list"

template: {name: "step/function-structure", version: "1.0.0", ancestry: ["se-std/step"]}

// FN and a number, such as FN1.
#FN: =~"^FN[0-9]+$"

// FL and a number, such as FL1.
#FL: =~"^FL[0-9]+$"

// FunctionStructure is the open shape; #FunctionStructure is the closed template.
FunctionStructure: {
	Step
	step: "4.1"
	serves!: [_, ...] & [...#Code]
	// The element whose functions these are.
	element!: #Code
	// The whole comes first and has no parent. Each other function stands after its parent.
	functions!: [_, ...] & [...close({
		id!: #FN
		// A verb and a noun, such as: convert power.
		function!: #Text & =~"[^ ] +[^ ]"
		parent?:   or(_functions)
		serves!: [_, ...] & [...or(_serves)]
	})]
	flows!: [_, ...] & [...close({
		id!:   #FL
		kind!: "material" | "energy" | "signal"
		// A function, or boundary.
		from!: or(list.Concat([_functions, ["boundary"]]))
		to!:   or(list.Concat([_functions, ["boundary"]]))
		what!: #Text
		// Who is on the other side of the boundary.
		outside_party?: #Text
	})]
	_serves: serves
	_functions: [for f in functions {f.id}]
	_parents: [for f in functions if f.parent != _|_ {f.parent}]
	_from: [for f in flows {f.from}]
	_to: [for f in flows {f.to}]
	_served: [for f in functions for s in f.serves {s}]
	_rules: {
		"each function has an ID of its own": {at: "/functions", holds: list.UniqueItems(_functions)}
		"each flow has an ID of its own": {at: "/flows", holds: list.UniqueItems([for f in flows {f.id}])}
		"only the first function has no parent, and each other stands after its parent": {
			at: "/functions"
			holds: !list.Contains([for i, f in functions {
				if f.parent == _|_ {i == 0}
				if f.parent != _|_ {list.Contains(list.Slice(_functions, 0, i), f.parent)}
			}], false)
		}
		"each function with no parts has a flow in and a flow out": {
			at: "/flows"
			holds: !list.Contains([for f in _functions if !list.Contains(_parents, f) {list.Contains(_from, f) && list.Contains(_to, f)}], false)
		}
		"a flow over the boundary names the outside party, and no other flow does": {
			at: "/flows"
			holds: !list.Contains([for f in flows {(f.from == "boundary" || f.to == "boundary") == (f.outside_party != _|_)}], false)
		}
		"each ID that it serves has a function": {at: "/functions", holds: !list.Contains([for s in serves {list.Contains(_served, s)}], false)}
	}
}

#FunctionStructure: FunctionStructure
