// The template se-std/step/red-for-the-right-reason (TPL1.32). Step 6.8: a new test fails because the behaviour is missing.

import "strings"

template: {name: "step/red-for-the-right-reason", version: "1.0.0", ancestry: ["se-std/step"]}

// RedForTheRightReason is the open shape; #RedForTheRightReason is the closed template.
RedForTheRightReason: {
	Step
	step: "6.8"
	card!: #Code
	// The requirements of the card that the test serves.
	serves!: [_, ...] & [...#Code]
	// Its file, two colons and its name.
	test!: #Text & =~"^[^ ]+::[^ ]"
	// The command that ran it.
	command!: #Text
	// What the command gave back: never 0, for the test is red.
	exit_code!: int & !=0
	// What the test shows once it is green.
	shows!: #Text
	// The output from the start of the test to its failure, 40 lines at most.
	run!: string & !=""
	// The line of the output that names the missing behaviour.
	assertion!: string & !=""
	questions!: close({
		// Did it fail on the assertion that names the missing behaviour?
		R1!: #Yes
		// Are the wrong reasons ruled out: import, syntax, fixture, time and the choice of tests?
		R2!: #Yes
		// Does the failure go away only when the behaviour is built?
		R3!: #Yes
	})
	_rules: {
		"the output has 40 lines at most": {at: "/run", holds: strings.Count(run, "\n") < 40}
		"the output holds the assertion": {at: "/assertion", holds: strings.Contains(run, assertion)}
	}
}

// An answer that must be yes before the build goes on.
#Yes: close({
	met!:      "yes"
	evidence!: #Text
})

#RedForTheRightReason: RedForTheRightReason
