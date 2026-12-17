// The process of the installation (C42): a project with no .cue file in process/ uses it.
package model

uses: {
	kickoff: #Step & {name: "Kickoff", owns: ["ch6/goals.md"]}
	"6.1":   #Step & {name: "Interfaces", inputs: ["kickoff"], owns: ["ch6/contracts.json"], tags: {interfaces: true}}
	"6.2":   #Step & {name: "Designs", inputs: ["6.1"], owns: ["ch6/designs/"]}
	"6.3":   #Step & {name: "Design summary", inputs: ["6.2"], owns: ["ch6/chapter6.md"]}
	notes:   #Step & {name: "Notes", owns: ["notes/"], repeatable: true}
}
