// The template se-std/step/integration-tests (TPL1.30). Step 6.6: what the parts do together.

import "list"

template: {name: "step/integration-tests", version: "1.0.0", ancestry: ["se-std/step"]}

// I and a number, such as I1.
#I: =~"^I[0-9]+$"

// T and a number, such as T1.
#T: =~"^T[0-9]+$"

// IntegrationTests is the open shape; #IntegrationTests is the closed template.
IntegrationTests: {
	Step
	step: "6.6"
	serves!: [_, ...] & [...#Code]
	// The element whose parts are joined.
	element!: #Code
	interfaces!: [_, ...] & [...close({
		id!:     #I
		name!:   #Text
		part_a!: #Code
		part_b!: #Code
		// What each side promises.
		contract!: #Text
	})]
	test_cases!: [_, ...] & [...close({
		id!:        #T
		interface!: or(_interfaces)
		// The state before.
		setup!: #Text
		// What the test does.
		stimulus!: #Text
		// What must be seen.
		expected!: #Text
		serves!:   or(_serves)
	})]
	// The builds, stand-ins and data that the tests need, and how to run them.
	environment!: #Text
	_serves: serves
	_interfaces: [for i in interfaces {i.id}]
	_tested: [for t in test_cases {t.interface}]
	_rules: {
		"each interface has an ID of its own": {at: "/interfaces", holds: list.UniqueItems(_interfaces)}
		"each test case has an ID of its own": {at: "/test_cases", holds: list.UniqueItems([for t in test_cases {t.id}])}
		"each interface has a test case": {at: "/test_cases", holds: !list.Contains([for i in _interfaces {list.Contains(_tested, i)}], false)}
	}
}

#IntegrationTests: IntegrationTests
