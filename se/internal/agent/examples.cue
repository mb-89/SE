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

#requests: "notes/artifact": {
	examples: "Learn asks for a refresh of the mirror": {
		outside: harness: {artifacts: true}
		ask: {op: "refresh"}
	}
	examples: "Learn stores a note": {
		outside: harness: {artifacts: true}
		ask: {op: "keep", id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}
		answer: id: "n-1"
	}
	errors: "the harness has no artifact tools": {
		outside: harness: {artifacts: false}
		ask:            {op: "keep", id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}
		outside_assume: false
		reply: refused: {cause: "no artifacts here", expectation: "the harness has artifact tools", remedy: "keep the note with notes/local"}
	}
}

#values: "notes/mirror": {
	examples: "two notes in the artifact": {
		then: {"n-1": {session: "s-41"}, "n-2": {session: "s-42"}}
	}
}
