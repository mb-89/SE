// Chapter 1, Vision and value propositions: the steps to the first gate (PS1.3).
// Gate preparation 1.10 and gate 1 come with the gate steps (PS5.1).
// What the output of each step must say, and what is open, stands in chapters/holds/.
package model

uses: [=~"^1\\."]: tags: "chapter-1": true

// What the gate of the chapter passes on, line by line. Gate preparation and the gate ask for each.
passes: "1": [
	"every step above has its outputs",
	"the problem is agreed; it may stay unsolved here",
	"each value proposition has a success measure, without numbers",
	"each risk is in the RAID register",
]

uses: {
	"1.0": #Kickoff & {with: chapter: 1}
	"1.1": #Step & {
		name:   "Vision"
		inputs: ["1.0"]
		owns:   ["ch1/vision/"]
	}
	"1.2": #Step & {
		name:   "As-is"
		inputs: ["1.1"]
		owns:   ["ch1/as-is/"]
	}
	"1.3": #Step & {
		name:   "Delta"
		inputs: ["1.2"]
		owns:   ["ch1/delta/"]
	}
	"1.4": #Step & {
		name:   "Prior art"
		inputs: ["1.3"]
		owns:   ["ch1/prior-art/"]
	}
	"1.5": #Step & {
		name:   "Value propositions"
		inputs: ["1.4"]
		owns:   ["ch1/value-propositions/"]
	}
	"1.6": #Step & {
		name:   "Top risks"
		inputs: ["1.5"]
		owns:   ["ch1/top-risks/"]
	}
	"1.7": #Step & {
		name:   "Scope and non-goals"
		inputs: ["1.6"]
		owns:   ["ch1/scope-and-non-goals/"]
	}
	"1.8": #Step & {
		name:   "PR-FAQ pressure test"
		inputs: ["1.7"]
		owns:   ["ch1/pr-faq-pressure-test/"]
	}
	"1.9": #Step & {
		name:   "Pitch"
		inputs: ["1.8"]
		owns:   ["ch1/pitch/"]
	}
}
