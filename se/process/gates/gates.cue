// The gate steps (PS5.1): each chapter ends with a gate preparation and a gate. The preparation is the last step that
// changes the chapter. The gate changes nothing: it only writes its report.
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

// #GatePrep is the last step before every gate.
#GatePrep: #StepDef & {
	#params: close({chapter: int & >=1})
	with:    #params
	name:    "Gate preparation"
	owns:    ["ch\(with.chapter)/gate-prep/"]
	tags:    {gates: true, "gate-prep": true, "chapter-\(with.chapter)": true}
	model: {
		suppliers: [
			"The chapter's steps: their outputs",
			"The kickoff: the chapter's goals",
			"The gate: its Passes when and its review rounds",
		]
		inputs: [
			"The chapter's outputs",
			"Passes when",
			"The review rounds the gate runs",
		]
		process: [
			"1. Check each Passes-when item against the outputs; fill the gaps.",
			"2. Run the gate's review rounds on the own work, and fix each finding.",
			"3. Prune: remove what no consumer needs, and each repeated fact. No drafts stay.",
			"4. Check the handover: a fresh agent can go on from the written outputs alone. Nothing lives only in the context.",
			"5. List each Passes-when item with a link to its evidence.",
			"Then the gate starts outside reviewers, each with a fresh context.",
		]
		outputs: [
			"The chapter's outputs, cleaned",
			"Passes when, each item with a link to its evidence",
		]
		customers: [
			"The gate's reviewers: outside agents with a fresh context",
			"The next chapter's fresh agent",
			"The person, for the verdict",
		]
		enablers: [
			"Gate review method",
			"Validators: form, links, traces",
			"Prose review rules",
			"The usefulness test of the step model",
		]
		why: [
			"The gate aims to pass without findings. A finding the author fixes costs less than one an outside reviewer must load the whole chapter to find. Pruning also keeps the next agent's reading short.",
		]
		skip: ["No skip. For a small chapter it is a short pass."]
	}
	holds: [{
		in: "ch\(with.chapter)/gate-prep/"
		sections: [
			{name: "Passes when", says: (#Asked & {chapter: with.chapter, lead: "each item with a link to its evidence", none: "each item of the chapter's list, with a link to its evidence"}).says},
		]
		lines: [{name: "The chapter's outputs, cleaned", says: "what you pruned in them, or that nothing had to go"}]
		open: [
			"what the chapter's level of the trace is, above all in chapters 1 and 2, which have no requirements yet. Until then the end of this step runs SE's checks on every file of the chapter, its links and traces too, and an error stops it",
			"what the reviewer of round 4 may read: the earlier chapters, or only a list of what counts from them. Until then list below the heading \"For round 4\" the goals of the kickoff, the value propositions and what the earlier chapters ask of this one, each in its words and with its place",
			"which words say the state of an old point. Until then any words do, and SE asks again for a point that is neither done nor dropped",
		]
	}]
}

// #Gate reviews the chapter in rounds. The verdict is the person's.
#Gate: #StepDef & {
	#params: close({
		chapter: int & >=1
		// The rounds of the method, with the list of this chapter; a project can set its own.
		rounds: [...#Named] | *[for r in #Rounds {
			name: r.name
			says: [if r.name == "Verify: built it right" {(#Asked & {"chapter": chapter, lead: "one line per criterion, with its verdict, for each of these", none: r.says}).says}, r.says][0]
		}]
	})
	with:  #params
	kind:  "gate"
	name:  "Gate \(with.chapter)"
	owns:  ["ch\(with.chapter)/gate/"]
	tags:  {gates: true, review: true, "architecture-review": true, "chapter-\(with.chapter)": true}
	holds: [{
		in:       "ch\(with.chapter)/gate/"
		sections: with.rounds
		verdict:  true
		open: [
			"how many reviewers a gate has: one for round 1 and one for the rounds after it, or one for each round. Until then it is the first",
			"whether your yes stands after a review of a change that finds nothing. Until then you are asked again",
			"who sees that the listed fixes were made. Until then SE names each fix until its place in the chapter has changed",
			"who writes the short text that you read. Until then a reviewer writes its first sentence, and SE the rest",
			"whether a missing output fails the gate at once, or goes to you. Until then the report says that the gate fails, and you say the word",
		]
	}]
}

// #Rounds are the rounds of the review, each with what it fills in. The eighth is the verdict of the person.
#Rounds: [
	{name: "Understandable and in form", says: "the explanation, and each finding with where"},
	{name: "Verify: built it right", says: "one line per criterion, with its verdict"},
	{name: "Validate: built the right thing", says: "what is missing, wrong or out of scope; assumptions to log"},
	{name: "Goals and traces", says: "one row per value proposition or goal: met by which step; cross-cutting; or not met, which fails the gate"},
	{name: "Red team", says: "one finding per line, and the kill criterion"},
	{name: "Steelman the opposite", says: "the case, in its best form"},
	{name: "Rate every finding", says: "each finding from 1 to 6 with its impact and difficulty, and a proposed fix with its place"},
]

uses: {
	"1.10":   #GatePrep & {with: chapter: 1, inputs: ["1.0", "1.1", "1.2", "1.3", "1.4", "1.5", "1.6", "1.7", "1.8", "1.9"]}
	"gate-1": #Gate & {with: chapter: 1, inputs: ["1.10"]}
	"2.4":    #GatePrep & {with: chapter: 2, inputs: ["2.0", "2.1", "2.2", "2.3"]}
	"gate-2": #Gate & {with: chapter: 2, inputs: ["2.4"]}
	"3.5":    #GatePrep & {with: chapter: 3, inputs: ["3.0", "3.1", "3.2", "3.3", "3.4"]}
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
