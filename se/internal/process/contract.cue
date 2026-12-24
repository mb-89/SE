// The contracts of the names that process answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "steps/resolved": #Set & {
	type:      "step"
	key:       "id"
	holds:     "each step of the process as it is defined: guidance, tools, parameters, template versions, inputs, owned paths and definition hash; no state (WQ1.1)"
	invariant: #Steps
	default:   #Empty // no step in work
}

#values: "steps/gates": #Set & {
	type:      "step"
	key:       "id"
	holds:     "each gate of steps/resolved as it is defined: what it reads, the folder of its report, and its rounds; its state stands in work/state (PS5.1)"
	invariant: #Steps & {[string]: {kind: "gate"}}
	default:   #Empty // no process in work
}

#requests: "project/new": #Question & {
	does:     "makes a new SE project: a Git repository with se.yaml and the process's first items"
	wait:     60 // Git makes the repository and the first commit
	assume: args: close({name?: #Text, kind?: "project" | "module", yes?: bool}) // no name: the repository of the call becomes an SE project, on the SE that is here
}
