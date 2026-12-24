// The contracts of the names that help answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#requests: "help/ask": #Question & {
	does:     "answers a question about SE from the registered help entries; names the command that does what is asked; runs nothing"
	assume: args: close({question?: string}) // no question: the general help, as -h gives for every command
	guarantee: {text: #Text}
}
