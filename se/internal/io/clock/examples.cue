// The examples, error cases and story lists of the names that clock answers or writes (MOD1.4).
// Their meaning and types are in contract.cue beside this file; se/internal/msg/examples.cue holds the shape.
package msg

#values: "clock/minute": {
	examples: "09:12": {
		outside: clock: "2026-12-14T09:12:41Z"
		then: {kind: "clock", values: minute: "2026-12-14T09:12Z"}
	}
}
