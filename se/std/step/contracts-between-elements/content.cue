// The template se-std/step/contracts-between-elements (TPL1.28). Step 6.3: what one element promises another.

import "list"

template: {name: "step/contracts-between-elements", version: "1.0.0", ancestry: ["se-std/step"]}

// C and a number, such as C1.
#C: =~"^C[0-9]+$"

// ContractsBetweenElements is the open shape; #ContractsBetweenElements is the closed template.
ContractsBetweenElements: {
	Step
	step: "6.3"
	// The system that the elements make.
	system!: #Text
	// Two or more, as the step that lists them has them.
	elements!: [_, _, ...] & [...#Code]
	contracts!: [_, ...] & [...close({
		id!:   #C
		from!: or(_elements)
		to!:   or(_elements)
		// The data, call or event.
		passes!: #Text
		// The format, protocol or signature.
		form!: #Text
		// What From guarantees to To.
		promise!: #Text
		// What From does when it breaks the promise, and what To may expect.
		on_failure!: #Text
		// The test or review that shows the promise.
		check!: #Text
	})]
	// The elements with no contract, and why.
	alone?: [...close({
		element!: or(_elements)
		why!:     #Text
	})]
	questions!: close({
		// Is each promise stated once, so that no two rows promise different things?
		K1!: #Answer
	})
	_elements: elements
	_met: list.Concat([[for c in contracts {c.from}], [for c in contracts {c.to}], [if alone != _|_ for a in alone {a.element}]])
	_rules: {
		"each contract has an ID of its own": {at: "/contracts", holds: list.UniqueItems([for c in contracts {c.id}])}
		"each element has a contract, or stands alone with a reason": {at: "/contracts", holds: !list.Contains([for e in elements {list.Contains(_met, e)}], false)}
	}
}

#ContractsBetweenElements: ContractsBetweenElements
