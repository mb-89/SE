// The examples, error cases and story lists of the names that log answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "log/append": {
	examples: "an operation": {
		ask: {session: "s-41", kind: "operation", text: "cfg set rule.chk-001.level warn"}
	}
}

#requests: "log/read": {
	examples: "the overrides since the last retro": {
		outside: "state-folder": {logs: ["s-41"]}
		ask:    {args: filter: "kind: override", actor: "agent", session: "s-41"}
		answer: [...{kind: "override"}]
	}
}

#requests: "notes/local": {
	examples: "a list of the kept notes": {
		outside: "state-folder": {notes: []}
		ask: {op: "list", id: "*", session: "*"}
		answer: {id: "n-1", session: "s-41"}
	}
	examples: "a session without artifact tools": {
		outside: "state-folder": {notes: []}
		ask: {op: "keep", id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}
		answer: id: "n-1"
	}
}
