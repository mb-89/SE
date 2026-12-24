// The contracts of the names that log answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#requests: "log/append": {
	asks:      "log"
	answers:   "answer"
	does:      "appends an operation, finding, override or note to the session's log"
	guarantee: #Answer
}

#requests: "log/read": {
	asks:    "request"
	answers: "log"
	does:    "reads a session's log; takes the filter language"
	assume: args: close({session?: #Text, filter?: #Text})
	guarantee: [...#Log]
}

#requests: "notes/local": {
	asks:      "note"
	answers:   "note"
	does:      "keeps, returns, deletes and lists private notes in the store of the hub on this machine, outside the repository; a list gives one note per kept note, never its text (LN1.6)"
	assume:    #Note & {op: "keep" | "return" | "delete" | "list", if op == "keep" {text!: #Text}} // a list names no note: its id and session are "*"
	guarantee: #Note
}
