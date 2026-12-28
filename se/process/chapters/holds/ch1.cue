// What the output of each step of chapter 1 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"1.1": holds: [{
		in:       "ch1/vision/"
		sections: [{name: "Vision", says: "what is different for whom once this exists"}, {name: "Goals", says: "the goals, and which one wins when two conflict"}]
	}]
	"1.2": holds: [{
		in:       "ch1/as-is/"
		sections: [{name: "Today", says: "what people do now without it, and what that costs them"}]
	}]
	"1.3": holds: [{
		in:       "ch1/delta/"
		sections: [{name: "Gap", says: "what is missing between today and the vision"}, {name: "Why now", says: "what makes this the time to do it"}]
	}]
	"1.4": holds: [{
		in:       "ch1/prior-art/"
		sections: [{name: "Found", says: "what exists already, each with its source"}, {name: "Used", says: "what we take over, and what we do in another way"}]
	}]
	"1.5": holds: [{
		in:    "ch1/value-propositions/"
		items: {prefix: "V", says: "one value, for whom", labels: [{name: "Need", says: "the need it answers"}, {name: "Measure", says: "how we will see that it works"}]}
	}]
	"1.6": holds: [{
		in:    "ch1/top-risks/"
		items: {prefix: "K", says: "one risk that can sink the project", labels: [{name: "Sign", says: "what shows that it happens"}, {name: "Answer", says: "what we do about it"}]}
	}]
	"1.7": holds: [{
		in:       "ch1/scope-and-non-goals/"
		sections: [{name: "Scope", says: "what the first release has"}, {name: "Non-goals", says: "what it leaves out, and why"}]
	}]
	"1.8": holds: [{
		in:       "ch1/pr-faq-pressure-test/"
		sections: [{name: "Announcement", says: "the release as its users would read it"}, {name: "Hard questions", says: "the questions of a hostile reader, each with its answer"}]
	}]
	"1.9": holds: [{
		in:       "ch1/pitch/"
		sections: [{name: "Pitch", says: "who needs what, why, and why this way, in one paragraph"}]
	}]
}
