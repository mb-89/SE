// The examples, error cases and story lists of the names that agent answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "session/events": {
	examples: "a compaction": {
		outside: harness: {session: "s-41", event: "compaction"}
		then: "s-41":     {event: "compaction", role: "main", harness: "claude-code"}
	}
}

#requests: "session/start": {
	examples: "a worker for WP-12": {
		outside: harness: "ACP"
		ask:    {args: {role: "worker", package: "WP-12"}, actor: "agent", session: "s-41"}
		answer: {role: "worker", package: "WP-12"}
	}
}

#requests: "person/ask": {
	examples: "the retro asks before it builds a tool": {
		outside: harness: {person_answers: "yes"}
		ask: {args: {question: "Build the tool of proposal 2?", choices: ["yes", "no"]}, actor: "agent", session: "s-41"}
		answer: text: "yes"
	}
}

