// The gate steps (PS5.1): each chapter ends with a gate preparation and a gate. The preparation is the last step that
// changes the chapter. The gate is a review by a fresh reviewer: it writes its report and changes nothing.
package model

// #Asked gives the words that ask for the Passes-when list of a chapter, all its lines in one; none, where the process has no
// list for it.
#Asked: {
	chapter: int
	lead:    string
	none:    string
	let list = [if passes["\(chapter)"] != _|_ {passes["\(chapter)"]}, []][0]
	_upTo: {for i, line in list {
		"\(i)": [if i > 0 {"\(_upTo["\(i-1)"]); (\(line))"}, "\(lead): (\(line))"][0]
	}}
	says: [if len(list) > 0 {_upTo["\(len(list)-1)"]}, none][0]
}

// #GatePrep checks the chapter against its Passes-when list, cleans it and hands it over.
#GatePrep: #StepDef & {
	#params: close({chapter: int & >=1})
	with:    #params
	name:    "Gate preparation"
	owns:    ["ch\(with.chapter)/gate-prep/"]
	tags:    {gates: true, "gate-prep": true, "chapter-\(with.chapter)": true}
	holds: [{
		in: "ch\(with.chapter)/gate-prep/"
		sections: [
			{name: "Passes when", says: (#Asked & {chapter: with.chapter, lead: "each of these, with a link to the output that shows it", none: "each item of the chapter's list, with a link to the output that shows it"}).says},
			{name: "Pruning", says: "what we lose without each item of the chapter, and what went or was folded for want of an answer"},
			{name: "Handover", says: "where a fresh reviewer starts to read, and what stays open"},
		]
	}]
}

// #Gate reviews the chapter in rounds and gives a verdict.
#Gate: #StepDef & {
	#params: close({
		chapter: int & >=1
		// The rounds of the method, with the list of this chapter; a project can set its own.
		rounds: [...#Named] | *[for r in #Rounds {
			name: r.name
			says: [if r.name == "Verify" {(#Asked & {"chapter": chapter, lead: "one line with its verdict for each of these", none: r.says}).says}, r.says][0]
		}]
	})
	with:  #params
	kind:  "gate"
	name:  "Gate \(with.chapter)"
	owns:  ["ch\(with.chapter)/gate/"]
	tags:  {gates: true, review: true, "chapter-\(with.chapter)": true}
	holds: [{in: "ch\(with.chapter)/gate/", sections: with.rounds, verdict: true}]
}

// #Rounds are the review rounds of the method. The verdict is the last round: the line "Verdict:".
#Rounds: [
	{name: "Understand", says: "the chapter in your own words, and what is not clear from the text alone"},
	{name: "Verify", says: "one line per item of the Passes-when list, with its verdict"},
	{name: "Validate", says: "what is missing, wrong or out of scope for this chapter's question"},
	{name: "Goals and traces", says: "each goal of the kickoff and each value: met by which output, or not met"},
	{name: "Red team", says: "where the work breaks, one finding per line, and what would kill it"},
	{name: "Steelman", says: "the best case for the opposite choice"},
	{name: "Rating", says: "each finding with its impact, its difficulty and a proposed repair"},
]

uses: {
	"1.10":   #GatePrep & {with: chapter: 1, inputs: ["1.0", "1.1", "1.2", "1.3", "1.4", "1.5", "1.6", "1.7", "1.8", "1.9"]}
	"gate-1": #Gate & {with: chapter: 1, inputs: ["1.10"]}
	"2.4":    #GatePrep & {with: chapter: 2, inputs: ["2.0", "2.1", "2.2", "2.3"]}
	"gate-2": #Gate & {with: chapter: 2, inputs: ["2.4"]}
	"3.5":    #GatePrep & {with: chapter: 3, inputs: ["3.0", "3.1", "3.2", "3.3", "3.4"]} & {tags: {"methods": true, "ieee-29148": true}} // the checklist of the method page: "Use: 3.2, 3.5."
	"gate-3": #Gate & {with: chapter: 3, inputs: ["3.5"]}
	"4.5":    #GatePrep & {with: chapter: 4, inputs: ["4.0", "4.1", "4.2", "4.3", "4.4"]}
	"gate-4": #Gate & {with: chapter: 4, inputs: ["4.5"]}
	"5.7":    #GatePrep & {with: chapter: 5, inputs: ["5.0", "5.1", "5.2", "5.3", "5.4", "5.5", "5.6"]}
	"gate-5": #Gate & {with: chapter: 5, inputs: ["5.7"]}
	"6.9":    #GatePrep & {with: chapter: 6, inputs: ["6.0", "6.1", "6.2", "6.3", "6.4", "6.5", "6.6", "6.7", "6.8"]}
	"gate-6": #Gate & {with: chapter: 6, inputs: ["6.9"]}
	"prose-7": #ProseReview & {with: {chapter: 7, reads: ["7.2", "7.3"]}}
	"7.5":    #GatePrep & {with: chapter: 7, inputs: ["7.0", "7.1", "7.2", "7.3", "7.4", "prose-7"]}
	"gate-7": #Gate & {with: chapter: 7, inputs: ["7.5"]}

	// Each chapter starts from the gate before it. While that gate waits for the person the chapter goes on, and SE says that it stands
	// on a provisional gate (F61.d).
	"2.0": inputs: ["gate-1"]
	"3.0": inputs: ["gate-2"]
	"4.0": inputs: ["gate-3"]
	"5.0": inputs: ["gate-4"]
	"6.0": inputs: ["gate-5"]
	"7.0": inputs: ["gate-6"]
}
