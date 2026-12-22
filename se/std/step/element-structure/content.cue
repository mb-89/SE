// The template se-std/step/element-structure (TPL1.24). Step 5.5: the parts of an element and what each carries.

import "list"

template: {name: "step/element-structure", version: "1.0.0", ancestry: ["se-std/step"]}

// ElementStructure is the open shape; #ElementStructure is the closed template.
ElementStructure: {
	Step
	step: "5.5"
	// The element that is broken down.
	element!: #Code
	// The element above it. None: it is the top.
	parent?: #Code
	sub_elements!: [_, ...] & [...close({
		id!:             #Code
		name!:           #Text
		responsibility!: #Text
	})]
	interfaces?: [...close({
		id!: #Code
		// The element, or one of its parts.
		from!: or(_ends)
		to!:   or(_ends)
		what!: #Text
	})]
	// The requirements that the element carries.
	carries!: [_, ...] & [...#Code]
	allocation!: [_, ...] & [...close({
		requirement!: or(_carries)
		sub_element!: or(_parts)
	})]
	_parts: [for s in sub_elements {s.id}]
	_ends:    list.Concat([[element], _parts])
	_carries: carries
	_given: [for a in allocation {a.requirement}]
	_interfaces: [if interfaces != _|_ for i in interfaces {i}]
	_rules: {
		"each part has an ID of its own": {at: "/sub_elements", holds: list.UniqueItems(_parts)}
		"each interface has an ID of its own": {at: "/interfaces", holds: list.UniqueItems([for i in _interfaces {i.id}])}
		"an interface has two different ends": {at: "/interfaces", holds: !list.Contains([for i in _interfaces {i.from != i.to}], false)}
		"each requirement that it carries goes to a part": {at: "/allocation", holds: !list.Contains([for r in carries {list.Contains(_given, r)}], false)}
	}
}

#ElementStructure: ElementStructure
