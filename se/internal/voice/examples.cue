// The examples, error cases and story lists of the names that voice answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "voice/check": {
	examples: "a word of the list": {
		ask: {args: text: "The page utilizes a cache.", actor: "agent", session: "s-41"}
		answer: [...{rule: "chk-011", severity: "warning"}]
	}
	examples: "a claim with no look": {
		ask: {args: {text: "Done. The page is live.", looked: false}, actor: "agent", session: "s-41"}
		answer: [...{rule: "vce-001", severity: "warning"}]
	}
	examples: "a message that breaks nothing": {
		ask: {args: {text: "The page has a cache now.", known: ["#12"]}, actor: "agent", session: "s-41"}
	}
}
