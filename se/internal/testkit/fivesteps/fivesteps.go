// Package fivesteps holds a small process of a project's own, for tests of what every process has: steps that read
// from each other, a file and a folder as outputs, and a repeatable step. Its outputs hold nothing, so a test may
// write any text.
package fivesteps

// Path is the place of the process in a project (ST1.9).
const Path = "process/steps.cue"

// CUE is the process.
const CUE = `package model

uses: {
	kickoff: #Step & {name: "Kickoff", owns: ["ch6/goals.md"]}
	"6.1":   #Step & {name: "Interfaces", inputs: ["kickoff"], owns: ["ch6/contracts.json"], tags: {"methods": true, "kano": true, "walking-skeleton": true}}
	"6.2":   #Step & {name: "Designs", inputs: ["6.1"], owns: ["ch6/designs/"]}
	"6.3":   #Step & {name: "Design summary", inputs: ["6.2"], owns: ["ch6/chapter6.md"]}
	notes:   #Step & {name: "Notes", owns: ["notes/"], repeatable: true}
}
`
