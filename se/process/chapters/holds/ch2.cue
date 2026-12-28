// What the output of each step of chapter 2 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"2.1": holds: [{
		in: "ch2/user-stories/"
		items: {
			prefix: "S"
			says:   "one story: one sitting, start to end; use, not design"
			labels: [
				{name: "Want", says: "one want, as \"As a ___, I want ___, so that ___\""},
				{name: "Steps", says: "the steps the user takes, each with what SE does in response"},
				{name: "Assumes", says: "what it assumes"},
			]
		}
		sections: [{name: "Value propositions", says: "each value proposition with the step that delivers it, cited by its place (story 7, step 3); a mention does not count"}]
		names: [{prefix: "V", from: "ch1/value-propositions/"}]
		open: #Open
	}]
	"2.2": holds: [{
		in: "ch2/context/"
		sections: [
			{name: "People", says: "each person that SE touches, stakeholders too, as a box of the context diagram, with the stories they stand in"},
			{name: "Outside interfaces", says: "each technical thing outside that SE touches, as a box of the context diagram, with its stories"},
			{name: "What crosses", says: "between SE and each box, what crosses, each way"},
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
				{name: "From", says: "the stories it comes from; each story step is in a use case", short: true},
				{name: "Relies on", says: "the assumptions it relies on, each by its ID in the RAID register", short: true},
				{name: "Touches", says: "the context boxes it uses; each box is touched by a use case, and each touch has a box", short: true},
			]
		}
		names: [{prefix: "S", from: "ch2/user-stories/"}]
		open: [#Open[0], "whether a use case names the steps of its stories, or only the stories"]
	}]
}
