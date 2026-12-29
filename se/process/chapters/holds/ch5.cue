// What the output of each step of chapter 5 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"5.1": holds: [{
		in: "ch5/pugh-matrix/"
		sections: [
			{name: "Facet matrices", says: "every option of every facet marked against the datum's option, with reasons: (a facet is a row of the box)"},
			{name: "The optimal line", says: "the best option per facet that fits, with its close facets, ties and conflicts"},
			{name: "Decision note", says: "the line-level matrix, verdict, sensitivity, weak spots, checklist answers: (current situation); (the problem); (what others do); (the totals and the Pareto front); (each veto, with the reason); (each criterion on which no option differs); (when the person prefers another option: the weight changes that option needs)"},
			{name: "Checklist answers", says: "the nine items, each with its answer: (Class or case); (Is the problem real); (Keep what we have); (A named loser); (Fair criteria); (Right before cheap); (What if); (Undo cost); (Consistency)"},
			{name: "Losing options", says: "Each losing option with its reason", none: true, none_if: {prefix: "O", from: "ch4/option-search/", per: "Cluster"}},
			{name: "For the spikes", says: "Close calls and feasibility doubts for 5.2: (a close call that rests only on weights is named as one, for no spike tests it: the yes to this step decides it)", none: true},
			{name: "Marked by", says: "the fresh agents that marked the facets, one per module: each had the box, the option descriptions and the criteria, not the lines, the composer's reasoning or the person's preferences", fresh: "the box, the option descriptions and the criteria"},
			{name: "Lines marked by", says: "the fresh agent that marked the optimal line, the datum and the lines of 4.4 as wholes: it had these lines, not the composer's reasoning or the person's preferences", fresh: "the optimal line, the datum, the lines of 4.4, the option descriptions and the criteria"},
		]
		names: [{prefix: "CD", from: "ch4/morphological-box/"}]
		titles: [{by: "Definition", from: "ch4/decision-criteria/"}]
		person: [
			"each conflict and each close facet, with its options",
			"each close call that rests only on weights: a weight is a value, and your yes here decides it",
			"the result of the matrix, or another option that you prefer",
		]
		open: [
			"when the person says their yes: the last line of the step has it after the spikes of 5.2, and 5.2 starts only when this step has ended. Until then this step ends with their yes to the matrix as it stands. A close call that a spike can test then goes through 5.2, and they are asked again at each end of this step whose text has changed since",
			"what a module is, for each of which one fresh agent marks. Until then a cluster of 4.1",
			"which decision skill, matrix engine and facet engine a project has. Until then se doc create pugh makes the matrix and computes its totals; the best option of each facet, the vetoes, the Pareto front and the sensitivity are worked out by hand",
		]
	}]
	"5.2": holds: [{
		in: "ch5/spikes/"
		items: {
			prefix: "SP"
			says:   "One record per spike: claim, prediction, refutation, budget, result, the mark or veto it changed"
			labels: [
				{name: "Claim", says: "a mark, or \"this can be built and does X\""},
				{name: "Prediction", says: "what we observe if it is true, with a number where possible"},
				{name: "Refutation", says: "the result that refutes the claim"},
				{name: "Budget", says: "the most tokens and time it may cost", short: true},
				{name: "Result", says: "survived, refuted, or no answer within the budget", short: true, one_of: ["survived", "refuted", "no answer"]},
				{name: "Changed", says: "the mark or veto it changed", short: true, none: true},
			]
		}
		sections: [
			{name: "Matrix", says: "Changed marks and vetoes in the 5.1 matrix", none: true},
			{name: "Assumptions", says: "RAID assumptions confirmed or refuted", short: true, none: true},
			{name: "Learned", says: "What the spike taught about the technology"},
		]
		person: [
			"a call that rests on a weight and came up only with the spikes, so that your yes to 5.1 did not decide it: a weight is a value, and no spike tests it",
			"what the spikes cost, beside the budget that each wrote down first",
			"a choice that is still close with nothing cheap left to test: you decide, with a tripwire",
		]
		open: ["what the card for spike and tracer bullet says: the step names it, and nobody has given it. Until then its own lines are all there is",
			"when the person decides a close call that rests only on weights, where this step is left out for it. Until then in 5.1, which names the call before their yes",
			"when the person gives the budget of a spike: the step takes it from them before the run, and this step asks them only at its end, when the results stand here. Until then the agent writes the budget down before the run and keeps to it, and it asks the person before it starts a spike that costs money or takes more than a day. Their yes at the end is on what was spent"]
		skip: ["Skip when the choice holds and no candidate that can win is in doubt, or when the close call rests only on weights. Record why."]
	}]
	"5.3": holds: [{
		in: "ch5/synergies/"
		sections: [
			{name: "The declared winner", says: "its line through the box", short: true},
			{name: "Combinations found", says: "each kept, dropped or flagged, with its reason: (where there is none, what was searched)"},
			{name: "Findings", says: "Findings for chapters 3 and 4: (each flagged to the person); (each recorded in the RAID register, by its ID)", none: true},
			{name: "Marked by", says: "the fresh agent that marked each combination that would change the optimal line; none, when none would", none: true, fresh: "the box, the option descriptions, the criteria and the combination"},
		]
		lines: [{name: "Changed line", says: "the optimal line, where a combination made it another than the one that the person blessed in 5.1; none where it is the same", none: true}]
		person: ["the winner: its line is another than the one that you blessed in 5.1"]
		person_if: "Changed line"
		register: [{prefix: "I", says: "each finding for chapters 3 and 4", optional: true}]
		open: [
			"of which type a finding for chapters 3 and 4 is in the RAID register. Until then an issue",
			"who declares the winner. Until then you, where its line is another than the one that you blessed in 5.1; else nobody is asked",
		]
	}]
	"5.4": holds: [{
		in: "ch5/decision-records/"
		items: {
			prefix: "DEC"
			says:   "Decision entries in the RAID register: choice, rejected options, source requirement, evidence, consequences, back-check, probability and impact, tripwire"
			labels: [
				{name: "Rejected", says: "the rejected options with their reasons"},
				{name: "Source", says: "the requirement or criterion that forced it", short: true},
				{name: "Evidence", says: "the evidence: spikes, prior art"},
				{name: "Consequences", says: "what the choice binds from now on"},
				{name: "Back-check", says: "where the chosen option has a published ancestor: what the original does better, what cost it paid that we have not, what it learned", none: true},
				{name: "Tripwire", says: "for a high one (impact 4 or more, or probability times impact 9 or more), the tripwire and the fallback; none for any other", none: true},
			]
		}
		register: [{prefix: "DEC", says: "each decision", high: true}]
		person: ["the rating of each decision: impact if it proves wrong, and how likely that is"]
		skip: ["When no row of the winner's line had more than one option."]
		open: [
			"where the longer fields of a decision stand: the table of the RAID register has no columns for the rejected options, the evidence, the consequences and the back-check. Until then they stand here, below the ID of the entry",
			"by which tool the records are drafted from the box and the matrix, where the project has none. Until there is one, by hand",
		]
	}]
	"5.5": holds: [{
		in: "ch5/element-structure/"
		items: {
			prefix: "E"
			says:   "Elements with their black boxes and their cases"
			labels: [
				{name: "Does", says: "what it does"},
				{name: "Crossing flows", says: "its crossing flows (the interfaces)", short: true},
				{name: "Make", says: "make, reuse, buy or integrate", short: true, one_of: ["make", "reuse", "buy", "integrate"]},
				{name: "Drivers", says: "its drivers: tested alone, change rate, hides one decision, exchangeable, fits one agent"},
				{name: "Value", says: "its value proposition", short: true},
				{name: "Only it carries", says: "the requirements only it carries", short: true, none: true},
				{name: "Breaks", says: "what breaks without it"},
			]
		}
		sections: [
			{name: "Allocation", says: "The allocation (DMM) and the element DSM, derived", short: true},
			{name: "Interfaces", says: "The interfaces: each element pair that a flow crosses", short: true, none: true, none_if: {prefix: "E", from: "ch5/element-structure/"}},
			{name: "Candidate groupings", says: "flow clusters, the person's axes, and the agent's variants, each with its scores: (M-score); (evenness of element sizes); (their signal); (propagation cost); (every cycle between elements). With one element, \"None, there is one element.\" is enough"},
			{name: "Numbers", says: "The numbers per element, with each move and its driver: (the types crossing its edge); (whether each side runs without the other); (its size against one agent's budget)"},
			{name: "Checked by", says: "the fresh agent that checked the decision DSM", none: true, none_if: {prefix: "DEC", from: "ch5/decision-records/", one: true}, fresh: "the decision records of 5.4 and the decision DSM"},
		]
		names: [{prefix: "FN", from: "ch4/function-structure/"}]
		person: ["the choice among the groupings, and each move that trades one number for another"]
		open: [
			"who says that a change is small, for the rule of this step: \"Never in a new architecture. In a small change, new functions go into the existing elements. Wanting a new element means the architecture moves.\" Until then the step is done in full",
			"what stands for the functions and the clusters where 4.1 was left out by its rule. Until then the requirements do, those of 3.2 and 3.3, which this step then reads too: each is a row of the box, and sits on an element",
			"by which tool the groupings are proposed and scored, where the project has none. Until there is one, by hand",
		]
	}]
	"5.6": holds: [{
		in: "ch5/allocation-and-fit/"
		sections: [
			{name: "The trace", says: "every requirement reached, through functions or design rules", short: true},
			{name: "Budgets", says: "Budgets per element: (each quality with a number, split over the elements on its path); (the parts add up to the requirement); none only where no quality has a number", short: true, none: true},
			{name: "The walk", says: "each scenario with its verdict and its carrying decision: (the worst damage first); (addressed: the path is the evidence, and the decision where one carries it); (at risk: the hinge and the tradeoff, and a RAID risk); (unaddressed: a RAID issue); (the numbers from 5.5 beside it, with the target: no loops, no untyped crossing flow, no decision shared by two elements)"},
			{name: "Risks and issues", says: "RAID risks and issues", none: true},
			{name: "Fitness tests", says: "Fitness test candidates", none: true},
			{name: "Walked by", says: "the fresh agent that walked the scenarios and did not build the structure", fresh: "the quality scenarios of 3.3, the elements of 5.5 and the decision records of 5.4"},
		]
		names: [
			{prefix: "F", from:  "ch3/functional-requirements/"},
			{prefix: "IF", from: "ch3/functional-requirements/"},
			{prefix: "C", from:  "ch3/functional-requirements/"},
			{prefix: "Q", from:  "ch3/quality-requirements/"},
		]
		through: {
			section: "The trace"
			by: [{prefix: "FN", from: "ch4/function-structure/"}, {prefix: "DR", from: "ch4/function-structure/"}]
			not: {prefix: "E", from: "ch5/element-structure/"}
		}
		register: [{prefix: "R", says: "each scenario at risk", optional: true}, {prefix: "I", says: "each scenario that nothing addresses", optional: true}]
		lines: [{name: "Failures", says: "each unaddressed scenario of a quality that is rated high, and where it sends the work back to; none where there is none", none: true}]
		person: ["what becomes of each failure"]
		person_if: "Failures"
		open: [
			"who says that a change is small, for the rule of this step: \"Never in a new architecture. In a small change: only the new requirements, and the qualities whose path changed.\" Until then the step is done in full",
			"what a failure is, and who sends the work back. Until then an unaddressed scenario of a quality that is rated high is one, and you decide on it",
			"what a requirement reaches the structure through where 4.1 was left out by its rule, and there are no functions. Until then the trace names the element for each requirement",
		]
	}]
}
