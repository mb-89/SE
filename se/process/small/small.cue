// The small process: ask first, then the need, the tests red, and the build. One document, with a line per
// requirement. It is the process of a new project. The setting process.size takes a project to the full process.
// The guidance of the agent (agents/se.md) holds the round of questions before the need: SE cannot check a question.
package model

uses: {
	need: #Step & {
		name: "Need"
		owns: ["docs/need.md"]
		renamed_from: ["kickoff", "shape", "acceptance"]
		holds: [{
			in: "docs/need.md"
			items: {
				prefix: "R", says: "one thing that must hold, in one line"
				labels: [{name: "example", says: "an input and what must come out, such as `2,50 + 1,20 -> 3,70`", short: true}]
			}
			lines: [{name: "Test command", says: "the one command that runs all tests from the top folder"}]
		}]
	}
	red: #Step & {
		name:   "Tests, red first"
		inputs: ["need"]
		owns: ["tests/"]
		holds: [{
			in: "tests/"
			names: [{prefix: "R", from: "docs/need.md"}]
			tests:   "fail"
			command: "docs/need.md"
		}]
	}
	build: #Step & {
		name:   "Build"
		inputs: ["need", "red"]
		owns:   #Code
		holds: [{in: "src/", tests: "pass", command: "docs/need.md"}]
	}
}
