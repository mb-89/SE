// The contracts of the names that sentinel answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples of the sentinel are in se/internal/process/examples.cue.
package msg

#requests: "sentinel/check": {
	asks:      "action"
	answers:   "verdict"
	does:      "the sentinel verdict for any actor: block list, rules as settings (a rule switched off lets its actions through), the F64 rung and its proof for reserved acts"
	stuck:     3 // a tool call waits 2 s for it (AB1.5 H14)
	guarantee: #Verdict
}
