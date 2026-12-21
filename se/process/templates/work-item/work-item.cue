// The shapes of a work item (PS2.6, F56.b, F56.c): the plan card, the design input and the design output. The
// file names no path and refers only to #Item, so it can move to the generic template set unchanged (DEC-U78).
package templates

// #Card is a work package as the plan cuts it, with its group's values filled in.
#Card: {
	@extends(Item)

	// The kind of work.
	kind!: "spike" | "enabler" | "feature" | "port" | "tool" | "page" | "content"
	// The requirement facets and decisions it delivers.
	serves!: [...string] & [_, ...]
	// The work packages whose output it uses.
	in!: [...string]
	// One process sentence, about 10 words.
	do!: string & !=""
	// What it delivers, in a few words.
	out!: string & !=""
	// The files or folders it owns.
	where!: [...string] & [_, ...]
	// The checks that show it, as short phrases.
	test!: string & !=""
	// The standard names it writes or answers.
	names?: [...string]
	// A source and what to look for in it.
	refs?: [...string]
	// Inherited open points.
	open?: [...string]
	// Boilerplate that merges under the plan bless (F56.g).
	trivial?: bool
	// The element, from the group unless the card sets it.
	element?: string
	// Who reviews it, from the group unless the card sets it.
	review?: "person" | "agent"
	// The phase, from the group unless the card sets it.
	phase?: string
	// The agent's own guess of the build minutes (DEC-U50). A card without it is an error (DEC-U68).
	estimate_min!: int & >0
}

// #Part is a piece of a Markdown body: the text before its first heading, its headings in order, and one part per
// heading. The parts of a body are its "## " headings; the parts of a "## " part are its "### " headings.
#Part: {
	// The text before the first heading of this level.
	lead: string
	// The headings of this level, one per line, in order.
	outline: string
	// One part per heading, by its heading text.
	sections: {...}
}

// #DesignInput is the design input of a work package, with its design output once it is built.
#DesignInput: {
	@extends(Item)

	// The group of the package.
	group?: string
	// The requirement facets and decisions it delivers.
	serves!: [...string] & [_, ...]
	// The work packages whose output it uses.
	in!: [...string]
	// The files or folders it owns.
	where!: [...string] & [_, ...]
	// The agent's own guess of the build minutes (DEC-U50, DEC-U68).
	estimate_min!: int & >0
	// The Markdown body.
	body!: {
		// The title and the line "Outcome:" (DEC-U53).
		lead: string & =~"(?m)^Outcome: \\S"
		// "For the person" comes first; only the version list may stand before it (DEC-U51).
		outline: string & =~"^(Versions\n)?For the person(\n|$)"
		// One part per "## " heading.
		sections: {
			// The version list.
			Versions?: #Part
			// The executive summary the person blesses.
			"For the person"!: #Part & {lead: !=""}
			// The decisions, with reasons and what was rejected.
			Decisions!: #Part
			// Each way in and out: who calls, through what, which messages.
			Interfaces!: #Part
			// The tests the package writes.
			Tests!: #Part
			// The failure line of each test before the build.
			Red?: #Part
			// Questions for the person.
			Open?: #Part
			// The design output, written after the build (DEC-U80).
			"Design output"?: #DesignOutput
			...
		}
	}
}

// #DesignOutput is the design output part of a work package, written after the build.
#DesignOutput: {
	// The line "Outcome:" again, and whether it was reached (DEC-U53).
	lead: string & =~"(?m)^Outcome: \\S"
	// "For the person" first and "Time" last (DEC-U71).
	outline: string & =~"^For the person(\n|$)" & =~"(^|\n)Time$"
	// One part per "### " heading.
	sections: {
		// The executive summary the person blesses.
		"For the person"!: #Part & {lead: !=""}
		// The session's minutes: work, overhead and lost (DEC-U71).
		Time!: #Part & {lead: =~"\\*\\*Work:\\*\\*" & =~"\\*\\*Overhead:\\*\\*" & =~"\\*\\*Lost:\\*\\*"}
		...
	}
}

// The work item issue template (PS2.10): one issue body with four chapters of rows, plus the Bottom line chapter the
// cockpit generates. The cockpit carries the export of workItem (D4) in <script id="work-item-template"> of
// tools/cockpit/cockpit.html and checks each body with it; a Go test keeps the two equal.

// #Met is the answer of a question row. Every answer but yes needs an explanation in the evidence.
#Met: "yes" | "partly" | "no" | "n/a"

// #Need is what an open point needs from outside the card (PS2.11): the person's decision, a mechanism outside the
// module (such as a collector that reads what the module states about itself), access the run did not have, or a
// change of a design that is wrong. A bug of the card's own work is none of these: the worker fixes it.
#Need: "decision" | "mechanism" | "access" | "design"

// #Criticality is the weight of a point in the table of template version 1. Kept until PS2.12 converts the cards of
// iteration 2; then it goes.
#Criticality: "to do" | "risk" | "breaking"

// #Question is one question row the template asks.
#Question: {
	// The stable ID of the row, such as O1 or D2. An answer of the person names it (D3).
	id!: string & =~"^[A-Z][0-9]+$"
	// The question, as the row shows it.
	question!: string & !=""
	// The evidence the answer gives.
	evidence!: string & !=""
	// Only for these kinds of work, such as page. Absent: for every kind.
	kinds?: [...string]
	// A fact of the plan, not a quality (20 Dec): Met is yes or no, the line is grey and counts no colour.
	fact?: bool
	// The run flag of the front matter the answer must equal: yes is true, no is false.
	flag?: string & =~"^[a-z_]+$"
}

// #PointList is a table of open points or deviations in a chapter (PS2.11). Deviations are the worker's record:
// | ID | Deviation | Why |, never coloured. Open points are what the outside must address: | ID | Point | Problem |
// Needs | Why not you | Proposal | Disposition |: what it is, why it is a problem, what it needs, why the worker
// cannot do it itself, and what is done when the person blesses it. Every open point is a failure (20 Dec): what
// the worker can do, it does and reports in the Field report. The worker leaves the disposition empty; the
// integrator writes an issue, or person.
#PointList: {
	// The heading of the list in its chapter.
	name!: string & !=""
	// The prefix of its row IDs: OP or DV, then a number.
	prefix!: string & =~"^[A-Z]+$"
	// The shape of its table.
	shape!: "deviations" | "open points"
}

// #Chapter is one chapter of a work item.
#Chapter: {
	// The heading of the chapter, "## " and this name.
	name!: string & !=""
	// Who writes it.
	writer!: "planner" | "worker"
	// The review whose Bottom line lists its rows: design or implementation.
	review!: "design" | "implementation"
	// The state labels in which the chapter must be in the body.
	due!: [...string]
	// The shape of its question table: a checklist (ID, Question, Met, !, Evidence) or a field report (ID, Question,
	// !, Answer).
	shape!: "checklist" | "field report"
	// Its questions, in order.
	questions!: [...#Question] & [_, ...]
	// Its point lists, in order.
	points?: [...#PointList]
}

// #Field is one metadata field of the Overview, a key of the front matter.
#Field: {
	// The key in the front matter.
	key!: string & =~"^[a-z_]+$"
	// The label the cockpit shows.
	label!: string & !=""
	// A body without it is refused.
	required: bool | *false
}

// #WorkItemTemplate is the whole definition the cockpit carries.
#WorkItemTemplate: {
	// The value of `template:` in the front matter of a work item.
	name!: "work-item"
	// The version of the template; it grows with each change of the rows.
	version!: int & >0
	// The answers of a question row.
	met!: [...#Met] & [_, ...]
	// What an open point can need.
	needs!: [...#Need] & [_, ...]
	// The two parts the evidence of a row answered partly names, in this order, each with its items separated by
	// semicolons: what is met and what is missing (20 Dec). Version 2 cards only, until PS2.12.
	partly!: [...string]
	// When a phase is trivial (20 Dec): the rule the check applies to the run flag `*_trivial: true`.
	trivial!: string & !=""
	// What the "Why not you" of an open point names, per need (20 Dec). The check applies each.
	why_not!: {[#Need]: string & !=""}
	// The table of version 1 (| ID | Point | Criticality | Disposition |), accepted on a card whose front matter
	// declares `template_version: 1` until PS2.12 removes it before iteration 3. A missing version is the latest (TR1).
	legacy?: {
		criticality!: [...#Criticality] & [_, ...]
		until!: string
	}
	// The Overview's metadata, in the order the cockpit shows it.
	metadata!: [...#Field] & [_, ...]
	// The chapters, in order. The Bottom line chapter is not here: the cockpit generates it.
	chapters!: [...#Chapter] & [_, ...]
	// Sections a body may have besides the chapters: the version list the runner writes (DEC-U51).
	other!: [...string]
}

// workItem is the template itself. Change a row here, then let the Go test write it into the cockpit.
workItem: #WorkItemTemplate & {
	name:    "work-item"
	version: 2
	met: ["yes", "partly", "no", "n/a"]
	needs: ["decision", "mechanism", "access", "design"]
	partly: ["Met:", "Missing:"]
	trivial: "nothing is left open, no new interface or contract, no spike; changed texts, new files and new dependencies the design names are trivial"
	why_not: {
		decision: "the options the person chooses from, as \"<a> or <b>\""
		mechanism: "the path outside `where` that must change, in backticks"
		access:    "what the run was refused, quoted; a tool you can install, you install"
		design:    "the row of this card that is wrong, such as D3, or the issue"
	}
	legacy: {criticality: ["to do", "risk", "breaking"], until: "PS2.12"}
	metadata: [
		{key: "kind", label: "Kind", required: true},
		{key: "element", label: "Element", required: true},
		{key: "serves", label: "Serves", required: true},
		{key: "blocked_by", label: "Blocked by"},
		{key: "where", label: "Where", required: true},
		{key: "refs", label: "References"},
		{key: "inherited", label: "Inherited open points"},
		{key: "guidance", label: "Guidance", required: true},
		{key: "design_api", label: "Design: can it run in an API session?", required: true},
		{key: "design_trivial", label: "Design: is it trivial?", required: true},
		{key: "implementation_api", label: "Implementation: can it run in an API session?", required: true},
		{key: "implementation_trivial", label: "Implementation: is it trivial?", required: true},
		{key: "design_model", label: "Design: model tier"},
		{key: "implementation_model", label: "Implementation: model tier"},
		{key: "estimate_min", label: "Estimate (minutes)", required: true},
		{key: "template_version", label: "Template version"},
	]
	chapters: [
		{
			name:   "Overview"
			writer: "planner"
			review: "design"
			due: ["se:design", "se:wait-input", "se:input-blessed", "se:build", "se:wait-output", "se:sent-back", "se:output-blessed"]
			shape: "checklist"
			questions: [
				{id: "O1", question: "Is it one thing?", evidence: "one sentence of about 10 words, with no \"and\""},
				{id: "O2", question: "Which checks show it is done?", evidence: "test phrases, each with the unit of a 6.5 verification sentence of a facet in `serves` (such as F56.c)"},
				{id: "O3", question: "Do the run flags follow the criteria?", evidence: "the criterion behind each flag"},
			]
		},
		{
			name:   "Design"
			writer: "worker"
			review: "design"
			due: ["se:wait-input", "se:input-blessed", "se:build", "se:wait-output", "se:output-blessed"]
			shape: "checklist"
			questions: [
				{id: "D1", question: "Are all interfaces named?", evidence: "links to the elements, contracts and message types"},
				{id: "D2", question: "Does it change a contract?", evidence: "no, or the contract", fact: true},
				{id: "D3", question: "Which traps could sink the implementation?", evidence: "each trap and how the design avoids it"},
				{id: "D4", question: "Will the implementation be trivial?", evidence: "what is open, new or a spike; or nothing", fact: true, flag: "implementation_trivial"},
				{id: "D5", question: "Can the implementation run in an API session?", evidence: "what it needs from the person, or nothing", fact: true, flag: "implementation_api"},
				{id: "D6", question: "Is there a mockup?", evidence: "the link to the mockup", kinds: ["page"]},
				{id: "D7", question: "Does the module state only things about itself?", evidence: "each statement and what collects it, or the open point for a missing collector"},
			]
			points: [{name: "Open points", prefix: "OP", shape: "open points"}]
		},
		{
			name:   "Implementation"
			writer: "worker"
			review: "implementation"
			due: ["se:wait-output", "se:output-blessed"]
			shape: "checklist"
			questions: [
				{id: "M1", question: "Does a real session reach the new part, not only a test?", evidence: "the command and its output"},
			]
			points: [{name: "Deviations", prefix: "DV", shape: "deviations"}, {name: "Open points", prefix: "OP", shape: "open points"}]
		},
		{
			name:   "Field report"
			writer: "worker"
			review: "implementation"
			due: ["se:wait-output", "se:output-blessed"]
			shape: "field report"
			questions: [
				{id: "F1", question: "Where did your time go?", evidence: "work, overhead and lost minutes, each loss named"},
				{id: "F2", question: "What did you decide without a person, and how sure are you?", evidence: "each decision and high, medium or low"},
				{id: "F3", question: "Was the autonomy right for this package?", evidence: "yes or no, and why"},
				{id: "F4", question: "What went badly, each with its moment in the log?", evidence: "each problem and its moment"},
				{id: "F5", question: "What took the longest, and why?", evidence: "the step and the cause"},
				{id: "F6", question: "Which tool did you wish for, and where does it belong?", evidence: "the tool and its place"},
				{id: "F7", question: "Which rule, prompt or tool made a bad output, and what change stops it?", evidence: "the cause and the change"},
				{id: "F8", question: "Start, stop, keep, more, less.", evidence: "one line each, or none"},
				{id: "F9", question: "Anything else?", evidence: "free text, or none"},
			]
		},
	]
	other: ["Versions"]
}
