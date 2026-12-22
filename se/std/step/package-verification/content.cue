// The template se-std/step/package-verification (TPL1.29). Step 6.5: whether a package does what its card asks.

import "list"

template: {name: "step/package-verification", version: "1.0.0", ancestry: ["se-std/step"]}

// C and a number, such as C1.
#C: =~"^C[0-9]+$"

// V and a number, such as V1.
#V: =~"^V[0-9]+$"

// The start of a commit: 7 to 40 characters, 0 to 9 and a to f.
#Commit: =~"^[0-9a-f]{7,40}$"

// PackageVerification is the open shape; #PackageVerification is the closed template.
PackageVerification: {
	Step
	step: "6.5"
	// The card whose package it is.
	card!:   #Code
	commit!: #Commit
	result!: "pass" | "fail"
	checks!: [_, ...] & [...close({
		id!: #C
		// The check, as the card states it.
		check!: #Text
		// Where it comes from: the row of the card, or a requirement.
		source!: #Code
		result!: "pass" | "fail"
		// What was run or read, and what it showed.
		evidence!: #Text
	})]
	// What is wrong, and what the build must change.
	findings?: [...close({
		id!:          #V
		check!:       or(_checks)
		description!: #Text
		remedy!:      #Text
	})]
	_checks: [for c in checks {c.id}]
	_failed: [for c in checks if c.result == "fail" {c.id}]
	_found: [if findings != _|_ for f in findings {f.check}]
	_rules: {
		"each check has an ID of its own": {at: "/checks", holds: list.UniqueItems(_checks)}
		"each finding has an ID of its own": {at: "/findings", holds: list.UniqueItems([if findings != _|_ for f in findings {f.id}])}
		"the result is pass only when every check passes and there is no finding, else it is fail": {
			at: "/result"
			holds: (result == "pass") == (len(_failed)+len(_found) == 0)
		}
		"each failed check has a finding": {at: "/findings", holds: !list.Contains([for c in _failed {list.Contains(_found, c)}], false)}
	}
}

#PackageVerification: PackageVerification
