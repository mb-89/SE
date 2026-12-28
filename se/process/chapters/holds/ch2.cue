// What the output of each step of chapter 2 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"2.1": holds: [{
		in: "ch2/user-stories/"
		named: {
			says:   "one story: one sitting, start to end; use, not design"
			number: "Story"
			labels: [
				{name: "Want", says: "one want, as \"As a ___, I want ___, so that ___\""},
				{name: "Steps", says: "the steps the user takes, each with what {project} does in response; each value proposition has a story step that delivers it: here each is named, and the gate judges by which step it is met, for a mention does not count", table: true},
				{name: "Assumes", says: "what it assumes; each assumption goes into the RAID register", short: true, none: true},
			]
		}
		titles: [{by: "Need", from: "ch1/value-propositions/"}]
		open: #Open
	}]
	"2.2": holds: [{
		in: "ch2/context/"
		sections: [
			{name: "Context diagram", says: "who and what {project} touches: a box for each, with its stories, and what crosses between it and {project}, each way; stakeholders are part of the context"},
		]
		lines: [
			{name: "People", says: "each person that {project} touches, with the stories"},
			{name: "Outside interfaces (technical)", says: "each technical thing outside that {project} touches, with the stories"},
		]
		open: [#Open[0], "whether the context diagram must be a drawing"]
	}]
	"2.3": holds: [{
		in: "ch2/use-cases/"
		items: {
			prefix: "UC"
			says:   "one goal reached in one sitting, written once, in general form; use, not design"
			labels: [
				{name: "Main path", says: "the main path"},
				{name: "Variations", says: "its variations"},
				{name: "Failures", says: "its failures"},
				{name: "From", says: "the stories it comes from, each step by its number, such as \"story 7, step 3\"; each story step is in a use case", short: true},
				{name: "Relies on", says: "the assumptions it relies on, each by its ID in the RAID register", short: true, register: true, none: true},
				{name: "Touches", says: "the context boxes it uses; each box is touched by a use case, and each touch has a box", short: true},
			]
		}
		titles: [{by: "Want", from: "ch2/user-stories/"}]
		open: #Open
	}]
}
