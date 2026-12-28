// Chapter 3, Requirements: the steps to the third gate (PS1.3).
// Gate preparation 3.5 and gate 3 come with the gate steps (PS5.1).
// What the output of each step must say, and what is open, stands in chapters/holds/.
package model

uses: [=~"^3\\."]: tags: "chapter-3": true

// What the gate of the chapter passes on, line by line. Gate preparation and the gate ask for each.
passes: "3": [
	"every step above has its outputs",
	"each use case's main path, variations and failures have requirements",
	"each value proposition and goal is delivered by named requirements",
	"each requirement follows the template, with its record fields",
	"each marked matrix cell has a requirement, and each requirement's cell is marked",
	"each assumption is in the RAID register",
]

uses: {
	"3.0": #Kickoff & {with: chapter: 3}
	"3.1": #Step & {
		name:   "Applicability matrix"
		inputs: ["3.0"]
		owns:   ["ch3/applicability-matrix/"]
	}
	"3.2": #Step & {
		name:   "Functional requirements"
		inputs: ["3.1"]
		owns:   ["ch3/functional-requirements/"]
	}
	"3.3": #Step & {
		name:   "Quality requirements"
		inputs: ["3.2"]
		owns:   ["ch3/quality-requirements/"]
	}
	"3.4": #Step & {
		name:   "Assumptions into RAID"
		inputs: ["3.3"]
		owns:   ["ch3/assumptions-into-raid/"]
	}
}
