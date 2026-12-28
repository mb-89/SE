// Package ownsteps holds a process of a project's own with five steps, from the need to the acceptance, for tests of what the end of
// a step checks: the parts of an output, items and their trace, tests that must be red and then green, results.
package ownsteps

// Path is the place of the process in a project (ST1.9).
const Path = "process/steps.cue"

// CUE is the process.
const CUE = `package model

uses: {
	need: #Step & {
		name:         "Need and checks"
		owns:         ["docs/need.md"]
		holds: [{
			in: "docs/need.md"
			sections: [
				{name: "Who and why", says: "who needs it, what they do today, and what gets better"},
				{name: "Not in it", says: "what the first version leaves out"},
			]
			items: {
				prefix: "R"
				says:   "one thing that it must do"
				labels: [{name: "Check", says: "what you do and what you must then see, with an example", example: true}]
			}
		}]
	}
	shape: #Step & {
		name:   "Shape and parts"
		inputs: ["need"]
		owns:   ["docs/shape.md"]
		holds: [{
			in: "docs/shape.md"
			sections: [
				{name: "Shape", says: "how a person uses it (the command, its inputs, its output), the main idea, and why not another way"},
				{name: "Parts", says: "each part with its file (the code in src/, the tests in tests/), what it does, and the R numbers it serves"},
			]
			lines: [{name: "Test command", says: "the one command that runs all tests from the top folder"}]
			names: [{prefix: "R", from: "docs/need.md"}]
		}]
	}
	red: #Step & {
		name:   "Tests, red first"
		inputs: ["need", "shape"]
		owns:   ["tests/"]
		holds: [{
			in:      "tests/"
			names:   [{prefix: "R", from: "docs/need.md"}]
			tests:   "fail"
			command: "docs/shape.md"
		}]
	}
	build: #Step & {
		name:   "Build"
		inputs: ["shape", "red"]
		owns:   #Code
		holds:  [{in: "src/", tests: "pass", command: "docs/shape.md"}]
	}
	acceptance: #Step & {
		name:   "Acceptance"
		inputs: ["need", "build"]
		owns:   ["docs/acceptance.md"]
		holds: [{
			in: "docs/acceptance.md"
			items: {
				prefix:  "R"
				says:    "the result of its check, on the real program"
				results: true
				labels:  [{name: "Seen", says: "the command you ran on real input and what came out"}]
			}
			names: [{prefix: "R", from: "docs/need.md"}]
		}]
	}
}
`
