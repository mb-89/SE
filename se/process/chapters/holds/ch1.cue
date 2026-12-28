// What the output of each step of chapter 1 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

// #Open are the questions that each step of chapters 1 to 3 leaves open.
#Open: ["how this step is done"]

// #OpenFields is #Open for a step whose fields come from one project.
#OpenFields: [#Open[0], "whether every project fills each of these fields"]

uses: {
	"1.1": holds: [{
		in: "ch1/vision/"
		sections: [
			{name: "Big idea", says: "what SE is for and why, not how"},
			{name: "To-be world", says: "the world as it is to be"},
			{name: "The bet", says: "what the work bets on, where it pays off, and where SE does not win"},
			{name: "Goal system", says: "the goals, where they conflict, and the ruling"},
		]
		lines: [
			{name: "Kill criterion", says: "the result with which the bet has failed"},
			{name: "Goals", says: "the goals"},
			{name: "They conflict", says: "where the goals conflict"},
			{name: "Ruling", says: "which goal wins where they conflict, and what more of the other may cost"},
		]
		open: [#OpenFields[0], #OpenFields[1], "whether the big idea and the to-be world belong to this step"]
	}]
	"1.2": holds: [{
		in: "ch1/as-is/"
		sections: [
			{name: "Today", says: "how it is today, without SE"},
			{name: "Problem", says: "the problem, named, with evidence; the problem is agreed, and may stay unsolved here"},
		]
		open: [#OpenFields[0], #OpenFields[1], "whether the A3 page of the root cause analysis belongs into the output, or is only a help"]
	}]
	"1.3": holds: [{
		in: "ch1/delta/"
		sections: [
			{name: "Gap claim", says: "what exists, and what none of it combines"},
			{name: "Why now", says: "since when it can be done, and why not before"},
		]
		open: #OpenFields
	}]
	"1.4": holds: [{
		in: "ch1/prior-art/"
		sections: [
			{name: "Our own", says: "our old systems: what worked, what is unclear, what failed"},
			{name: "External", says: "what exists outside, from a live scan, to use or learn from"},
		]
		lines: [
			{name: "Worked", says: "what worked in our old systems"},
			{name: "Unclear", says: "what is unclear about them"},
			{name: "Failed", says: "what failed, and how"},
		]
		open: [#OpenFields[0], #OpenFields[1], "whether other steps too start from a live scan, and weigh what exists outside against building our own"]
	}]
	"1.5": holds: [{
		in: "ch1/value-propositions/"
		items: {
			prefix: "V"
			says:   "one value proposition, with its name"
			labels: [
				{name: "Need", says: "the need it answers"},
				{name: "Answer", says: "what SE does about it"},
				{name: "Measure", says: "its success measure, without numbers"},
			]
		}
		open: [#OpenFields[0], #OpenFields[1], "whether a value proposition has an ID beside its name", "where its class is written down: basic, performance or excitement (Kano)"]
	}]
	"1.6": holds: [{
		in:       "ch1/top-risks/"
		register: [{prefix: "R", says: "each top risk"}]
		open: [#OpenFields[0], "where occurrence, severity and detection of a failure are written down (FMEA)", "whether a risk with an impact of 4 or 5 needs a tripwire: the command se raid add asks for one"]
	}]
	"1.7": holds: [{
		in: "ch1/scope-and-non-goals/"
		sections: [
			{name: "Scope", says: "what SE covers, for which work, and what it delivers"},
			{name: "Non-goals", says: "what is no goal"},
			{name: "Later, and must slot in", says: "what comes later, and must slot in"},
			{name: "Business case", says: "what SE is for the business, and whether it is a product"},
		]
		open: [#OpenFields[0], #OpenFields[1], "whether the business case belongs to this step or to 1.1"]
	}]
	"1.8": holds: [{
		in: "ch1/pr-faq-pressure-test/"
		sections: [
			{name: "Press release", says: "a draft of the press release"},
			{name: "Hostile FAQ", says: "the questions of a hostile reader, each with its answer"},
		]
		open: #OpenFields
	}]
	"1.9": holds: [{
		in: "ch1/pitch/"
		sections: [{name: "Pitch", says: "for whom it is, what it is and what it gives them, and what sets it apart; it survives the hostile FAQ"}]
		open: [#OpenFields[0], #OpenFields[1], "whether the pitch has a form"]
	}]
}
