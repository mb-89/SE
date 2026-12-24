// The examples, error cases and story lists of the names that agent answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "session/events": {
	examples: "a compaction": {
		outside: harness: {session: "s-41", event: "compaction"}
		then: "s-41":     {event: "compaction", role: "main", harness: "claude-code"}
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

#requests: "door/page": {
	examples: "an address for a form": {
		ask: {args: {}, actor: "agent"}
		answer: {text: "a1b2", link: "http://127.0.0.1:27190/form/a1b2", needs_person: false}
	}
	errors: "no local port": {
		ask:            {args: {}, actor: "agent", session: "s-42"}
		outside_assume: false
		reply: refused: {cause: "no local port of SE is open", expectation: "SE listens on this computer for the hooks and for the forms", remedy: "run RUNME setup install, which opens it"}
	}
}
