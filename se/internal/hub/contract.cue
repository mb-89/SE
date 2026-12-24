// The contracts of the names that hub answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#requests: "hub/services": #Question & {
	does:     "lists each module that answers in the workspace, its requests, how often each was asked since the hub started, how long an answer took and how many were refused"
	assume: args: close({})
	guarantee: {text: #Text}
}
