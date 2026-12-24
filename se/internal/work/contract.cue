// The contracts of the names that work answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "work/packages": #Set & {
	type:      "package"
	key:       "id"
	holds:     "the work packages that wait for the person, each with its state (input waiting, output waiting) and its issue, as se-flow read them last"
	invariant: #Packages
	default:   #Empty // no package
}

#values: "plan/schedule": #Set & {
	type:      "package"
	key:       "id"
	holds:     "the plan: each package with its stream, reviewer, start and end, the sync points and green points, and the projection against the deadline (F58.b, PL1)"
	invariant: #Packages
	default:   #Empty // no plan
}

#values: "work/state": {
	type:     "state"
	holds:    "the status summary (DEC-U17), one producer for every surface: Q (items waiting for the person), N (open notes), S (specification issues: trace errors, suspects, unneeded items), I W E C (open findings by severity), the step in work or a foreign project, the out-of-date steps, and the state of each step (WQ1.1: the Work queue owns the step states)"
	invariant: #State & {kind: "status", values: {
		["Q" | "N" | "S" | "I" | "W" | "E" | "C"]: int & >=0 | "?"
		Q:                                         _
		N:                                         _
		S:                                         _
		I:                                         _
		W:                                         _
		E:                                         _
		C:                                         _
		project?:                                  #Text                                           // no iteration: SE names versions (WQ1.8)
		step?:                                     #Text
		queued?:                                   #Text                                           // when se-flow read the queue behind Q from GitHub
		part?:                                     #Text                                           // why I W E C are not those of the whole tree with every rule
		foreign?:                                  #Text
		out_of_date?:                              [...#Text]
		steps?:                                    {[string]: "green" | "unknown" | "out of date"} // each step's state (WQ1.1)
		gates?:                                    {[string]: "not ready" | "open" | "passed"} // each gate's state (PS5.1, PS5.2)
	}}
	default: {type: "state", v: 1, kind: "status", values: {Q: "?", N: "?", S: "?", I: "?", W: "?", E: "?", C: "?"}}
}

#requests: "next/get": #Question & {
	does:     "the next action toward the goal for this role, computed, nothing written"
	wait:     30 // it reads the history and compares the tree with the checkpoint of each step
	assume: args: close({})
	guarantee: {text: #Text}
}

#requests: "push/package": {
	asks:     "request"
	answers:  "verdict"
	does:     "the agent's push (DEC-U10): in a project that se-flow manages, checks the card's branch work/<id> merged with the remote's default branch, pushes work/<id> as it is, never the default branch, and names the hand-in (DEC26, DEC-U24, DEC-U75); in any other project, pushes the checked work to the default branch; bump raises the project's version first"
	wait:     600 // the affected tests run before the push
	assume: args: close({bump?: "patch" | "minor" | "major"})
	guarantee: #Verdict
}

#requests: "work/bless": {
	asks:     "request"
	answers:  "verdict"
	does:     "blesses a design input, an output or the architecture, bound to its content hash; the architecture's bless cuts it into packages (F57.a)"
	reserved: true
	act:      {}
	assume: args: close({part: "input" | "output" | "architecture", hashes: {[string]: #Text}})
	guarantee: #Verdict
}
