// The form se-std/form/tests (TPL1.30): the tests that need more than one module.

import "list"

template: {name: "form/tests", version: "2.0.0", ancestry: ["se-std/form"], steps: ["6.6"]}

Tests: {
	Form
	tests!: [_, ...] & [...close({
		id!: =~"^IT[0-9]+$"
		// What does it show?
		shows!: #Refs
		// Which test is it: <file>::<test>?
		test!: #Text
		// Which packages of work does it need?
		needs!: #Refs
		given!: #Text
		when!:  #Text
		then!:  #Text
	})]
	_rules: "each test has an ID of its own": {at: "/tests", holds: list.UniqueItems([for t in tests {t.id}])}
}

#Tests: Tests
