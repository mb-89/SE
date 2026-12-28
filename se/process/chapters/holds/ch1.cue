// What the output of each step of chapter 1 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

// #Open are the questions that each step of chapters 1 to 3 leaves open.
#Open: ["how this step is done"]

// #OpenFields is #Open for a step whose fields come from one project.
#OpenFields: [#Open[0], "whether every project fills each of these fields; until then each is asked of every project"]

// #Meaning stands for a field that has a name, and of which nobody has said what it must hold.
#Meaning: "what it must say is open"

uses: {
	"1.1": holds: [{
		in: "ch1/vision/"
		sections: [
			{name: "Big idea", says: #Meaning},
			{name: "To-be world", says: #Meaning},
			{name: "The bet", says: #Meaning},
			{name: "Goal system", says: #Meaning},
		]
		lines: [
			{name: "Kill criterion", says: "in The bet; " + #Meaning},
			{name: "Goals", says: "in Goal system; " + #Meaning},
			{name: "They conflict", says: "in Goal system; " + #Meaning},
			{name: "Ruling", says: "in Goal system; " + #Meaning},
		]
		open: [#OpenFields[0], #OpenFields[1], "whether the big idea and the to-be world belong to this step", "where the result of the function analysis is written", "what each of these parts must say, beyond what {project} is for and why, not how"]
	}]
	"1.2": holds: [{
		in: "ch1/as-is/"
		sections: [
			{name: "Today", says: "today, without {project}; beside it the problem, named, with evidence"},
		]
		open: [#OpenFields[0], #OpenFields[1], "whether the A3 page of the root cause analysis belongs into the output, or is only a help", "where the result of the function analysis is written"]
	}]
	"1.3": holds: [{
		in: "ch1/delta/"
		sections: [
			{name: "Gap claim", says: #Meaning},
			{name: "Why now", says: #Meaning},
		]
		open: #OpenFields
	}]
	"1.4": holds: [{
		in: "ch1/prior-art/"
		sections: [
			{name: "Our own", says: "our old systems, from a live scan of what exists"},
			{name: "External", says: "what exists outside, from a live scan, to use or learn from"},
		]
		lines: [
			{name: "Worked", says: "in Our own; " + #Meaning + "; none where there is no old system", none: true},
			{name: "Unclear", says: "in Our own; " + #Meaning + "; none where there is no old system", none: true},
			{name: "Failed", says: "in Our own; " + #Meaning + "; none where there is no old system", none: true},
		]
		open: [#OpenFields[0], #OpenFields[1], "which other steps frame a solution, and so start from a live scan too"]
	}]
	"1.5": holds: [{
		in: "ch1/value-propositions/"
		named: {
			says: "one value proposition"
			labels: [
				{name: "Need", says: "the need it answers"},
				{name: "{project}", says: #Meaning},
				{name: "Measure", says: "its success measure, without numbers"},
			]
		}
		open: [#OpenFields[0], #OpenFields[1], "where its class is written down: basic, performance or excitement (Kano)"]
	}]
	"1.6": holds: [{
		in:       "ch1/top-risks/"
		register: [{prefix: "R", says: "each top risk"}]
		open: [#OpenFields[0], "where occurrence, severity and detection of a failure are written down (FMEA)", "whether a risk with an impact of 4 or 5 needs a tripwire, the sign that shows that it comes true"]
	}]
	"1.7": holds: [{
		in: "ch1/scope-and-non-goals/"
		sections: [
			{name: "Scope", says: #Meaning},
			{name: "Non-goals", says: #Meaning},
			{name: "Later, and must slot in", says: #Meaning},
			{name: "Business case", says: #Meaning},
		]
		open: [#OpenFields[0], #OpenFields[1], "whether the business case belongs to this step, to 1.1 or to 1.5; until then it is asked here", "whether what comes later belongs to this step"]
	}]
	"1.8": holds: [{
		in: "ch1/pr-faq-pressure-test/"
		sections: [
			{name: "Press release", says: "a draft of the press release"},
			{name: "Hostile FAQ", says: "the hostile questions, each with its answer"},
		]
		open: #OpenFields
	}]
	"1.9": holds: [{
		in: "ch1/pitch/"
		sections: [{name: "Pitch", says: "the pitch; it survives the hostile FAQ"}]
		open: [#OpenFields[0], #OpenFields[1], "whether the pitch has a form"]
	}]
}
