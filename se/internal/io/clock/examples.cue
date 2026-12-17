// The examples, error cases and story lists of the names that clock answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "clock/minute": {
	examples: "09:12": {
		outside: clock: "2026-12-14T09:12:41Z"
		then: {kind: "clock", values: minute: "2026-12-14T09:12Z"}
	}
}
