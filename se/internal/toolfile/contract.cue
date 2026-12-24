// The contracts of the names that toolfile answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "registry/manifests": #Set & {
	type:      "item"
	key:       "path"
	holds:     "the element manifests of the installed SE and its components; each declares its commands with their places, its help entries and its parameters (DEC-U21)"
	invariant: #Items & {[string]: fields: {commands: [...{...}], help: [...{...}], parameters: [...{...}]}}
	default:   #Fixture & {fixture: "item/manifests-built-into-se.yaml"}
}

#requests: "tool/run": #Question & {
	does:     "runs a command of a tool file of the project (se help tool file) for the agent, in a process of the agent's session, and gives what the tool answers; a command that is only the person's is refused"
	wait:     600 // a round of a tool may take minutes; the module ends it before
	each:     true
	assume: args: close({tool: #Text, command: #Text, args?: [...string], stdin?: string})
}
