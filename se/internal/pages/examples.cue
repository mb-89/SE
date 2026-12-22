// The examples, error cases and story lists of the names that pages answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "pages/open": {
	commands: ["cockpit"]
	examples: "se cockpit": {
		from: {story: "story-12-run-the-build-in-streams", line: "se cockpit"}
		ask:  {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "/se:cockpit": {
		from: {story: "story-12-run-the-build-in-streams", line: "/se:cockpit"}
		ask:  {args: {}, actor: "person", proof: "typed command", session: "s-41"}
	}
}

