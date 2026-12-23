// The form se-std/form/red (TPL1.32): why each test of the chapter fails now, before the product is built.

import "list"

template: {name: "form/red", version: "1.0.0", ancestry: ["se-std/form"], steps: ["6.8"]}

Red: {
	Form
	red!: [_, ...] & [...close({
		// Why do these tests fail now?
		because!: #Text
		// Which tests? Their IDs, or their names in the code.
		tests!: #Texts
	})]
	_rules: "each test stands here once": {at: "/red", holds: list.UniqueItems([for r in red for t in r.tests {t}])}
}

#Red: Red
