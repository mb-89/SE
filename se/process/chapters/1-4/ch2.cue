// Chapter 2, Function and usage: the steps to the second gate (the board, PS1.3).
// Gate preparation 2.4 and gate 2 come with the gate steps (PS5.1).
package model

uses: [=~"^2\\."]: tags: "chapter-2": true

uses: {
	"2.0": #Kickoff & {with: chapter: 2}
	"2.1": #Step & {name: "User stories", inputs: ["2.0"], owns: ["ch2/user-stories/"]}
	"2.2": #Step & {name: "Context", inputs: ["2.1"], owns: ["ch2/context/"]}
	"2.3": #Step & {name: "Use cases", inputs: ["2.2"], owns: ["ch2/use-cases/"]}
}
