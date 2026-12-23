// The form se-std/form/tests (TPL1.30, with TPL1.32): the tests that need more than one module. Step 6.8 adds why each one
// fails now.

import "list"

template: {name: "form/tests", version: "1.1.0", ancestry: ["se-std/form"], steps: ["6.6", "6.8"]}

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
		// Why does it fail now?
		red_because?: #Text
	})]
	_rules: {
		"each test has an ID of its own": {at: "/tests", holds: list.UniqueItems([for t in tests {t.id}])}
		"each test says why it is red, or none does yet": {
			at: "/tests"
			holds: list.Contains([0, len(tests)], len([for t in tests if t.red_because != _|_ {t}]))
		}
	}
}

#Tests: Tests
