// Chapter 3, Requirements: the steps to the third gate (the board, PS1.3).
// Gate preparation 3.5 and gate 3 come with the gate steps (PS5.1).
// How to do each step (model) is in the words of the board: its method page and the page of the chapter. A line that the board
// does not have says so. Suppliers and customers are worked out from the steps that name them.
package model

uses: [=~"^3\\."]: tags: "chapter-3": true

// What the gate of the chapter passes on, line by line from the board. Gate preparation and the gate ask for each.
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
		tags: {"methods": true, "matrix": true, "qualities": true, "fmea": true}
		model: {
			suppliers: [
				"3.0: the goals of the chapter",
				"Chapter 2: use cases",
			]
			inputs: [
				"Use cases",
				"The qualities of ISO/IEC 25010: functional suitability, performance, compatibility, interaction, reliability, security, maintainability, flexibility, safety",
				"The lifecycle phases: engineering, manufacture, delivery, commissioning, operation, misuse, maintenance, refurbishment, disposal",
			]
			process: [
				"1. Rows: the use cases, then the qualities. Columns: the phases.",
				"2. Mark each cell that applies.",
				"3. Settle a whole row or column with one sentence where it never applies, such as manufacture for software.",
				"4. Think of misuse: who could use it wrongly, and what then happens.",
				"5. Keep the marks for 3.2 and 3.3: a marked cell with no requirement is a gap.",
			]
			outputs: [
				"Matrix: each use case and quality with the phases where it applies",
				"What never applies, each with its reason",
			]
			customers: [
				"3.2 Functional requirements",
				"3.3 Quality requirements",
				"Gate 3: each marked cell has a requirement, and each requirement's cell is marked",
			]
			enablers: [
				"Method card: Applicability matrix",
				"The list of qualities (ISO/IEC 25010)",
				"Method card: FMEA, for misuse",
			]
			why: [
				"Each phase and each quality is checked for gaps. A marked cell with no requirement is one.",
			]
			skip: [
				"Skip it for a small tool with one use case, with that as the reason. Then ask the same question in 3.3: which quality matters here?", // not on the board
			]
		}
	}
	"3.2": #Step & {
		name:   "Functional requirements"
		inputs: ["3.1"]
		owns:   ["ch3/functional-requirements/"]
		tags: {"methods": true, "requirement": true, "interface-requirement": true, "pyramid": true, "ieee-29148": true, "prioritization": true}
		model: {
			suppliers: [
				"3.1: the marked cells",
				"Chapter 2: use cases and context",
				"Chapter 1: value propositions",
			]
			inputs: [
				"Main paths, variations and failures of the use cases",
				"Outside boxes: one interface requirement for each",
				"The marks of the matrix",
			]
			process: [
				"1. Take each use case step by step: main path, variations, failures. Write what the system shall do there.",
				"2. Use the form: [condition,] the system shall do what, to what. A condition begins with When (an event), While (a state), If ... then (something unwanted) or Where (a feature is there). One idea for each requirement.",
				"3. Shall binds, should is a wish. Each number has a unit and a source, or is marked as a guess.",
				"4. Say what, never how. No vague words such as fast or easy, and no way out such as \"if possible\".",
				"5. Give each its From, the use case or value it comes from, and its Check: the test that shows it.",
				"6. The Check has an example: the input, and the output you expect. Name each UC and each V at least once: the program looks for them.", // not on the board
				"7. Write also why it is there, and in which phase it applies: 3.1 marks the phases.",
				"8. For each outside box write what crosses, which way, and which fixed standard holds.",
				"   It is an item F like the others: the program knows no other letter for it.", // not on the board
				"9. Before you add one, try to sharpen one that is there. A requirement that says nothing its source does not say is a tag.",
				"10. Check both ways: each path, failure and value has a requirement, and each requirement has a source. IDs stay: never use one again.",
			]
			outputs: [
				"Requirements F1, F2 and on: each with From and Check",
				"The gaps, sent back to chapter 2",
			]
			customers: [
				"4.1 Function structure: what the functions must do",
				"5.6 Allocation and fit: each requirement has its place",
				"6.5 Package verification: the check becomes a test",
				"7.3 Output and merge: the result of each",
			]
			enablers: [
				"Requirement template: EARS, SOPHIST MASTeR, INCOSE",
				"Checklist of IEEE 29148: necessary, unambiguous, singular, feasible, verifiable, traceable",
				"The person: one example for each requirement",
			]
			why: [
				"Each requirement says what, not how, and can be verified.",
			]
		}
	}
	"3.3": #Step & {
		name:   "Quality requirements"
		inputs: ["3.2"]
		owns:   ["ch3/quality-requirements/"]
		tags: {"methods": true, "requirement": true, "qualities": true, "scenario": true, "utility-tree": true, "planguage": true, "timing": true}
		model: {
			suppliers: [
				"3.2: the functions",
				"Step 3.1: the qualities that apply",
				"The person: what is good enough",
			]
			inputs: [
				"Marked qualities",
				"Values with their measures",
			]
			process: [
				"1. For each marked quality write a scenario: who or what does something, in which state, and what the system does, by how much.",
				"2. Give it a number and a unit. Say where the number comes from, or mark it as a guess.",
				"3. Write what is counted, how it is measured, and the least that is good enough.",
				"4. Rate each for importance and risk. Those high on both drive the architecture.",
				"5. Write the Check of each: how a person measures it on their own machine.", // not on the board
			]
			outputs: [
				"Qualities Q1, Q2 and on: each with a number, and Check: how it is measured",
			]
			customers: [
				"4.2 Decision criteria",
				"5.6 Allocation and fit: a number budget is split over the elements",
				"6.5 Package verification: the scenario becomes a test",
			]
			enablers: [
				"Method card: Quality-attribute scenario",
				"Method card: Utility tree",
				"Method card: Planguage",
			]
			why: [
				"A scenario is testable where a bare quality is not.",
			]
			skip: [
				"Skip it when no quality matters beyond \"it works\", with that as the reason.", // not on the board
			]
		}
	}
	"3.4": #Step & {
		name:   "Assumptions into RAID"
		inputs: ["3.3"]
		owns:   ["ch3/assumptions-into-raid/"]
		tags: {"methods": true, "raid": true}
		model: {
			suppliers: [
				"3.3: the numbers that are guesses",
				"Chapters 1 to 3: what they take as true",
			]
			inputs: [
				"What each use case assumes",
				"Guessed numbers",
				"Things outside that must hold",
			]
			process: [
				"1. Go through the use cases and the requirements. Write down each thing you take as true and did not check.", // not on the board
				"2. Write If wrong: what breaks, and how one would see it.", // not on the board
				"3. Put it into the RAID register, with an impact from 1 to 5 and the probability that it is wrong.",
				"4. The command is se raid add assumption. Use the ID that the register gives here too.", // not on the board
				"5. Test only what can change a decision. Name the cheapest try that could prove it wrong.",
			]
			outputs: [
				"Assumptions A1, A2 and on: each with If wrong",
				"The entries of the RAID register",
			]
			customers: [
				"4.1 Function structure",
				"5.2 Spikes (optional): the assumptions to try",
				"The retro: the ones that came true or broke",
			]
			enablers: [
				"The RAID register, with its own scales",
				"Method card: Experiment (claim, prediction, refutation, budget)",
				"The person: what they know to be true",
			]
			why: [
				"An assumption that stands nowhere is found when it breaks.", // not on the board
				"Each assumption is in the register, and each use case names those it relies on.",
			]
			skip: [
				"Skip it when nothing is taken as true unchecked, with that as the reason. This is rare.", // not on the board
			]
		}
	}
}
