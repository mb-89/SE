// Chapter 3, Requirements: the steps to the third gate (the board, PS1.3).
// Gate preparation 3.5 and gate 3 come with the gate steps (PS5.1).
package model

uses: [=~"^3\\."]: tags: "chapter-3": true

uses: {
	"3.0": #Kickoff & {with: chapter: 3}
	"3.1": #Step & {name: "Applicability matrix", inputs: ["3.0"], owns: ["ch3/applicability-matrix/"]}
	"3.2": #Step & {name: "Functional requirements", inputs: ["3.1"], owns: ["ch3/functional-requirements/"]}
	"3.3": #Step & {name: "Quality requirements", inputs: ["3.2"], owns: ["ch3/quality-requirements/"]}
	"3.4": #Step & {name: "Assumptions into RAID", inputs: ["3.3"], owns: ["ch3/assumptions-into-raid/"]}
}
