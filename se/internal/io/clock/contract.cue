// The contracts of the names that clock answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "clock/minute": {
	type:      "state"
	holds:     "the time cut to the minute, and a push each minute (quackitect's clock)"
	invariant: #State & {kind: "clock", values: minute: =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}Z$"}
	default:   #Empty // no time
}
