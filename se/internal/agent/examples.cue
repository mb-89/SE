// The examples, error cases and story lists of the names that agent answers or writes (MOD1.4).
// Their meaning and types are in contract.cue beside this file; se/internal/msg/examples.cue holds the shape.
package msg

#values: "session/events": {
	examples: "a compaction": {
		outside: harness: {session: "s-41", event: "compaction"}
		then: "s-41":     {event: "compaction", role: "main", harness: "claude-code"}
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
