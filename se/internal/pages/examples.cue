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

#requests: "pages/snapshot": {
	commands: ["snapshot"]
	examples: "se snapshot cockpit": {
		ask: {args: page: "cockpit", actor: "person", proof: "typed command"}
		answer: link: =~"^review/cockpit-"
	}
	errors: "a page with no rule": {
		ask:            {args: page: "plan", actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "the page plan has no snapshot rule", expectation: "a page gives the rule of what its snapshot holds", remedy: "snapshot another page, or give the page plan a rule in its page package"}
	}
}
