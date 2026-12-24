// The examples, error cases and story lists of the names that agent answers or writes (MOD1.4).
// Their meaning and types are in contract.cue beside this file; se/internal/msg/examples.cue holds the shape.
package msg

#values: "session/events": {
	examples: "a compaction": {
		outside: harness: {session: "s-41", event: "compaction"}
		then: "s-41":     {event: "compaction", role: "main", harness: "claude-code"}
	}
}
