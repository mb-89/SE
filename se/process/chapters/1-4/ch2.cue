// Chapter 2, Function and usage: the steps to the second gate (PS1.3).
// Gate preparation 2.4 and gate 2 come with the gate steps (PS5.1).
// What the output of each step must say, and what is open, stands in chapters/holds/.
package model

uses: [=~"^2\\."]: tags: "chapter-2": true

// What the gate of the chapter passes on, line by line. Gate preparation and the gate ask for each.
passes: "2": [
	"every step above has its outputs",
	"the stories, context and use cases describe use, not design",
	"each value proposition has a story step",
	"each story step is in a use case, in general form",
	"each use case names its stories, and has a main path, variations and failures",
	"each assumption is in the RAID register, and each use case names the assumptions it relies on",
]

uses: {
	"2.0": #Kickoff & {with: chapter: 2}
	"2.1": #Step & {
		name:   "User stories"
		inputs: ["2.0"]
		owns:   ["ch2/user-stories/"]
	}
	"2.2": #Step & {
		name:   "Context"
		inputs: ["2.1"]
		owns:   ["ch2/context/"]
	}
	"2.3": #Step & {
		name:   "Use cases"
		inputs: ["2.2"]
		owns:   ["ch2/use-cases/"]
	}
}
