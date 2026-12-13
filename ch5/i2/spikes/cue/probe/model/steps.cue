// The process model (F43, DEC-6a, DEC-6b, DEC-6e).
package model

// #StepDef is the shape every step definition has.
#StepDef: {
	// The parameters a use may set. Each step closes them itself.
	#params: {...}
	with:    #params
	kind:    "step" | "gate"
	// Tags pick guidance (DEC-6e). A set, not a list: a nested step adds tags by unification.
	tags: [string]: true
	owns: [...string]
	inputs: [...string]
}

// #Gate is defined once and used in several chapters.
#Gate: #StepDef & {
	#params: close({
		// The chapter the gate closes.
		chapter: string
		// How many reviewers must pass it.
		reviewers: int & >=1 | *1
		// Whether open points block the gate.
		strict: bool | *false
	})
	with: #params // a child names it again: CUE references are lexical
	kind: "gate"
	tags: {gate: true, review: true}
	owns: ["\(with.chapter)/gate.md"]
	inputs: ["\(with.chapter)/summary"]
}

// #Kickoff runs at the start of each chapter.
#Kickoff: #StepDef & {
	#params: close({chapter: string})
	with: #params
	kind: "step"
	tags: {kickoff: true}
	owns: ["\(with.chapter)/goals.md"]
	inputs: []
}

// #DesignReview is nested in a gate: it keeps the gate's tags and adds its own.
#DesignReview: #Gate & {
	tags: {design: true}
}

// The uses. Each use sets only the parameters its step declares.
uses: [string]: #StepDef
uses: {
	"ch5/kickoff": #Kickoff & {with: chapter: "ch5"}
	"ch5/gate":    #Gate & {with: {chapter: "ch5", reviewers: 2}}
	"ch6/kickoff": #Kickoff & {with: chapter: "ch6"}
	"ch6/gate":    #DesignReview & {with: {chapter: "ch6", strict: true}}
}
