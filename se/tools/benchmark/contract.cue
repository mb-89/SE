// The contracts of the names that benchmark answers: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#requests: "benchmark/run": #Question & {
	does:     "runs the benchmark on the person's yes, in its own sessions; writes each result into the history"
	assume: args: close({no_ask?: true})
}

#requests: "benchmark/history": #Question & {
	does:     "lists and compares the benchmark history; takes the filter language"
	assume: args: close({filter?: #Text, head?: int & >0})
}
