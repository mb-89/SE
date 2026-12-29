// The examples, error cases and story lists of the names that help answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "help/ask": {
	commands: ["help"]
	examples: "the general help": {
		from: {story: "story-03-continue-a-project", line: "se help"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "how does a step work": {
		from: {story: "story-02-start-a-project", line: "/se:help how does a step work?"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "how does a step work?", actor: "person", proof: "typed command", session: "s-41"}
	}
	examples: "what is DSM, in the chat": {
		from: {story: "story-03-continue-a-project", line: "/se:help what is DSM?"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "what is DSM?", actor: "person", proof: "typed command", session: "s-41"}
		answer: link: #Text
	}
	examples: "what is DSM, in the shell": {
		from: {story: "story-03-continue-a-project", line: "se help DSM"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "DSM", actor: "person", proof: "typed command"}
		answer: link: #Text
	}
	examples: "what Claude Code itself stops": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se help auto mode"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "auto mode", actor: "person", proof: "typed command"}
	}
	examples: "review has no exact entry": {
		from: {story: "story-03-continue-a-project", line: "se help review"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "review", actor: "person", proof: "typed command"}
		answer: lines: [_, ...]
	}
	examples: "what do we do next": {
		from: {story: "story-03-continue-a-project", line: "/se:help what do we do next?"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "what do we do next?", actor: "person", proof: "typed command", session: "s-41"}
		answer: text: =~"se next"
	}
}
