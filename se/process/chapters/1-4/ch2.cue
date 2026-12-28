// Chapter 2, Function and usage: the steps to the second gate (the board, PS1.3).
// Gate preparation 2.4 and gate 2 come with the gate steps (PS5.1).
// How to do each step (model) is in the words of the board: its method page and the page of the chapter. A line that the board
// does not have says so. Suppliers and customers are worked out from the steps that name them.
package model

uses: [=~"^2\\."]: tags: "chapter-2": true

// What the gate of the chapter passes on, line by line from the board. Gate preparation and the gate ask for each.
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
		tags: {"methods": true, "story-shape": true}
		model: {
			suppliers: [
				"2.0: the goals of the chapter",
				"Chapter 1: values, scope, the people",
				"The person: how they would use it",
			]
			inputs: [
				"Value propositions",
				"Scope and non-goals",
				"The people of the vision",
			]
			process: [
				"1. One story is one sitting, start to end. Write the want: as a who, I want what, so that why.",
				"2. Write the steps the person takes, and beside each step what the system does in answer.",
				"3. Write below what the story assumes. Put each assumption into the RAID register.",
				"4. Give each value a story step that delivers it, and name the value there.",
				"5. Write use, not design: nothing about how it works inside.",
				"6. Write the failures that the person will meet too, not only the steps that work.", // not on the board
			]
			outputs: [
				"Stories S1, S2 and on: who does what, step by step, and what they get",
				"For each value the step that delivers it",
			]
			customers: [
				"2.2 Context: who and what a story touches",
				"2.3 Use cases: the general form",
				"6.1 Usage in the stories: the exact commands and screens",
				"Each gate: a value is met by a story step",
			]
			enablers: [
				"Method card: Story shape (Cockburn's usage narrative)",
				"The person: their own day",
			]
			why: [
				"Each value shows up in a story step.",
			]
		}
	}
	"2.2": #Step & {
		name:   "Context"
		inputs: ["2.1"]
		owns:   ["ch2/context/"]
		model: {
			suppliers: [
				"2.1: the stories, and what they touch",
			]
			inputs: [
				"Every person, program, file and machine that a story names",
			]
			process: [
				"1. Draw the system as one box. Put each person and each thing outside it around it.",
				"2. Write on each line what crosses the border and which way.",
				"3. Name the story that each outside box comes from.",
				"4. Take out a box that no story names, or write the story that is missing.", // not on the board
				"5. Do not open the box: nothing about the inside.",
			]
			outputs: [
				"Outside: each person, program and file",
				"Flows: what crosses the border, and which way",
			]
			customers: [
				"2.3 Use cases: what each one touches",
				"3.2 Functional requirements: one interface requirement for each outside box",
				"4.1 Function structure: the boundary flows",
			]
			enablers: [
				"Two short tables: Outside (box, story) and Flows (what crosses, and which way)", // not on the board
			]
			why: [
				"The context shows who and what the system touches. Chapter 3 writes one interface requirement for each box outside.",
			]
		}
	}
	"2.3": #Step & {
		name:   "Use cases"
		inputs: ["2.2"]
		owns:   ["ch2/use-cases/"]
		tags: {"methods": true, "use-case-shape": true}
		model: {
			suppliers: [
				"2.2: the context",
				"Step 2.1: the stories",
			]
			inputs: [
				"Story steps",
				"Outside boxes",
			]
			process: [
				"1. A use case is a goal reached in one sitting, written once. Take the goal from the stories, and leave out their names and details.",
				"2. Write the main path: the steps that work.",
				"3. Write the variations, and what can go wrong and what then happens.",
				"4. Name the stories it comes from, the outside boxes it touches and the assumptions it relies on, by their IDs in the RAID register.",
				"5. Check both ways: each story step is in a use case, and each outside box is touched by one.",
			]
			outputs: [
				"Use cases UC1, UC2 and on: each with Main path and Failures, its variations, stories and touched boxes",
			]
			customers: [
				"3.1 Applicability matrix: the rows",
				"3.2 Functional requirements: the source of each",
				"4.1 Function structure: the order of the flows",
			]
			enablers: [
				"Method card: Use case shape (Cockburn)",
				"A check by hand: list the story steps and tick each one off", // not on the board
			]
			why: [
				"The same thing told in three stories becomes one use case, so it gets its requirements once.", // not on the board
			]
		}
	}
}
