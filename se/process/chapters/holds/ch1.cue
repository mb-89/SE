// What the output of each step of chapter 1 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

// #Open are the questions that each step of chapters 1 to 3 leaves open.
#Open: ["how this step is done"]

// #OpenFields is #Open for a step whose fields come from one project.
#OpenFields: [#Open[0], "whether every project fills each of these fields; until then each is asked of every project"]

// #Meaning stands before what a field holds for now: it has a name, and the person has not said what it must hold.
#Meaning: "what it must say is open, and until then: "

uses: {
	"1.1": holds: [{
		in: "ch1/vision/"
		sections: [
			{name: "Big idea", says: #Meaning + "the one thought that {project} stands on"},
			{name: "To-be world", says: #Meaning + "how it is for the user once {project} is there"},
			{name: "The bet", says: #Meaning + "what has to come true so that {project} pays off"},
			{name: "Goal system", says: #Meaning + "the goals, where they conflict, and which one wins there"},
		]
		lines: [
			{name: "Kill criterion", says: "in The bet; " + #Meaning + "the result that shows that the bet is lost"},
			{name: "Goals", says: "in Goal system; " + #Meaning + "each goal in a few words"},
			{name: "They conflict", says: "in Goal system; " + #Meaning + "where two goals pull apart, or that none do"},
			{name: "Ruling", says: "in Goal system; " + #Meaning + "which goal wins there"},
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
			{name: "Gap claim", says: #Meaning + "what is missing between today and the to-be world, and that you know nothing that fills it"},
			{name: "Why now", says: #Meaning + "what makes it worth doing now, or that nothing does"},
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
			{name: "Worked", says: "in Our own; " + #Meaning + "what worked in an old system; none where there is no old system", none: true},
			{name: "Unclear", says: "in Our own; " + #Meaning + "what nobody can say of an old system; none where there is no old system", none: true},
			{name: "Failed", says: "in Our own; " + #Meaning + "what failed in an old system; none where there is no old system", none: true},
		]
		open: [#OpenFields[0], #OpenFields[1], "which other steps frame a solution, and so start from a live scan too", "what becomes of the gap of 1.3 when this scan finds that something fills it. Until then change 1.3 to what is true, end it, and go on"]
	}]
	"1.5": holds: [{
		in: "ch1/value-propositions/"
		named: {
			says: "one value proposition"
			labels: [
				{name: "Need", says: "the need it answers"},
				{name: "{project}", says: #Meaning + "what {project} does for this need"},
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
			{name: "Scope", says: #Meaning + "what the first version does"},
			{name: "Non-goals", says: #Meaning + "what it does not do, so that nobody waits for it"},
			{name: "Later, and must slot in", says: #Meaning + "what comes later and must fit in without building anew, or that nothing does"},
			{name: "Business case", says: #Meaning + "what it costs and what it brings"},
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
