// The examples, error cases and story lists of the names that learn answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "notes/open": {
	examples: "two open notes": {
		when: [
			{name: "notes/add", ask: {args: text: "check whether the cold start test needs a climate chamber", actor: "person", proof: "typed command", session: "s-41"}},
			{name: "notes/add", ask: {args: text: "writing the examples took longer than the requirement", actor: "person", proof: "typed command", session: "s-41"}},
		]
		calls: [
			{name: "notes/artifact", ask: {op: "keep", session: "s-41"}, reply: answer: {id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}},
			{name: "notes/artifact", ask: {op: "keep", session: "s-41"}, reply: answer: {id: "n-2", session: "s-41", text: "writing the examples took longer than the requirement"}},
		]
		then: {"n-1": {session: "s-41"}, "n-2": {session: "s-41"}}
	}
}

#requests: "notes/add": {
	commands: ["note"]
	examples: "a note on the climate chamber": {
		from:  {story: "story-03.2-feed-forward-a-late-idea", line: "/se:note check whether the cold start test needs a climate chamber"}
		calls: [{name: "notes/artifact", ask: {op: "keep", text: "check whether the cold start test needs a climate chamber", session: "s-41"}, reply: answer: {id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}}]
		ask:   {args: text: "check whether the cold start test needs a climate chamber", actor: "person", proof: "typed command", session: "s-41"}
		answer: text: =~"noted"
		writes: "notes/open": "n-1": {session: "s-41"}
	}
	examples: "a note on the examples": {
		from:  {story: "story-07-se-learns-from-its-own-work", line: "/se:note writing the examples took longer than the requirement"}
		calls: [{name: "notes/artifact", ask: {op: "keep", text: "writing the examples took longer than the requirement", session: "s-41"}, reply: answer: {id: "n-2", session: "s-41", text: "writing the examples took longer than the requirement"}}]
		ask:   {args: text: "writing the examples took longer than the requirement", actor: "person", proof: "typed command", session: "s-41"}
		answer: text: =~"noted"
		writes: "notes/open": "n-2": {session: "s-41"}
	}
}

#requests: "notes/list": {
	examples: "a click on N": {
		calls:  [{name: "notes/artifact", ask: {op: "return", id: "n-1"}, reply: answer: {id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}}]
		ask:    {args: {}, actor: "person", proof: "page button"}
		answer: {id: "n-1", text: #Text}
	}
}

#requests: "notes/collect": {
	examples: "a worker finishes WP-12": {
		calls: [
			{name: "items/put", ask: {source: "learn", args: {path: "docs/findings/field-report-WP-12.md", template: "finding"}}, reply: answer: {path: "docs/findings/field-report-WP-12.md", template: "finding", hash: "b1", fields: {}, body: ""}},
		]
		ask: {args: package: "WP-12", actor: "worker", session: "w-12"}
		answer: text: =~"to fill"
	}
}

#requests: "retro/run": {
	commands: ["retro"]
	examples: "/se:retro": {
		from: {story: "story-07-se-learns-from-its-own-work", line: "/se:retro"}
		given: "settings/effective": #Fixture & {fixture: "settings/all-defaults-from-manifests.yaml"}
		calls: [
			{name: "log/read", ask: {args: {}}, reply: answer: [{type: "log", v: 1, session: "s-41", kind: "override", text: "guard.no-example off"}]},
			{name: "items/put", ask: {source: "learn", args: {path: ".se/retros/retro-3.md", template: "retro-report"}}, reply: answer: {path: ".se/retros/retro-3.md", template: "retro-report", hash: "b2", fields: {}, body: ""}},
		]
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
		answer: link: #Text
	}
}

#requests: "retro/decide": {
	actions: ["on decision 2, press \"Bless\", then \"Send\""]
	examples: "bless decision 2": {
		from: {story: "story-07-se-learns-from-its-own-work", line: "retro report: on decision 2, press \"Bless\", then \"Send\""}
		ask: {args: answers: [{decision: "decision-02", version: "1f2e3d4c5b6a7988", act: "bless", text: "with the short name"}], actor: "person", proof: "page button"}
		acts: true
		answer: text: "decision-02: Blessed."
	}
}
