// The examples, error cases and story lists of the names that benchmark answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "benchmark/advice": {
	examples: "advice at the release of 0.4.0": {
		given: "release/status": {type: "state", v: 1, kind: "release", values: {phase: "waiting for the person", passes: ["suite"], fails: []}}
		// BM1.2: the earlier runs; with none of this model the advice is run
		calls: [{name: "items/query", ask: {args: template: "benchmark-run"}, reply: answer: {}}]
		then:  {text: =~"^Run", needs_person: true}
	}
}

#requests: "benchmark/run": {
	commands: ["benchmark run", "benchmark"]
	examples: "se benchmark run": {
		from: {story: "story-09-develop-and-release-se", line: "se benchmark run"}
		given: "release/status": {type: "state", v: 1, kind: "release", values: {phase: "waiting for the person"}}
		ask:    {args: {}, actor: "person", proof: "typed command"}
		answer: {needs_person: true, text: =~"Run the benchmark on 0\\.4\\.0"}
	}
	examples: "se benchmark run --no-ask": {
		from: {story: "story-09-develop-and-release-se", line: "se benchmark run --no-ask"}
		// BM1.2: the earlier runs of the model, then per task one session with SE and one without, then the record
		calls: [
			{name: "items/query", ask: {args: template: "benchmark-run"}, reply: answer: {}},
			{name: "session/start", ask: {args: {role: "worker", se: "on"}}, reply: answer: {event: "start", session: "b-1", role: "worker", harness: "claude-code"}},
			{name: "session/start", ask: {args: {role: "worker", se: "off"}}, reply: answer: {event: "start", session: "b-2", role: "worker", harness: "claude-code"}},
			{name: "items/put", ask: {source: "benchmark", args: template: "benchmark-run"}, reply: answer: {path: "tools/benchmark/history/0.4.0-opus-4-1a2b3c4d.md", template: "benchmark-run", hash: "b1", fields: {}, body: ""}},
		]
		ask: {args: no_ask: true, actor: "person", proof: "typed command"}
		answer: text: =~"tools/benchmark/history/"
	}
	examples: "/se:benchmark": {
		from: {story: "story-09-develop-and-release-se", line: "/se:benchmark"}
		// BM1.2: the earlier runs of the model, then per task one session with SE and one without, then the record
		calls: [
			{name: "items/query", ask: {args: template: "benchmark-run"}, reply: answer: {}},
			{name: "session/start", ask: {args: {role: "worker", se: "on"}}, reply: answer: {event: "start", session: "b-1", role: "worker", harness: "claude-code"}},
			{name: "session/start", ask: {args: {role: "worker", se: "off"}}, reply: answer: {event: "start", session: "b-2", role: "worker", harness: "claude-code"}},
			{name: "items/put", ask: {source: "benchmark", args: template: "benchmark-run"}, reply: answer: {path: "tools/benchmark/history/0.4.0-opus-4-1a2b3c4d.md", template: "benchmark-run", hash: "b1", fields: {}, body: ""}},
		]
		ask: {args: no_ask: true, actor: "agent", session: "s-41"}
		answer: text: =~"tools/benchmark/history/"
	}
}

#requests: "benchmark/history": {
	commands: ["benchmark history"]
	examples: "the history": {
		from:  {story: "story-09-develop-and-release-se", line: "se benchmark history"}
		calls: [{name: "items/query", ask: {args: {}}, reply: answer: {}}]
		ask:   {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "the last three runs": {
		from:  {story: "story-09-develop-and-release-se", line: "se benchmark history --head 3"}
		calls: [{name: "items/query", ask: {args: {}}, reply: answer: {}}]
		ask:   {args: head: 3, actor: "person", proof: "typed command"}
	}
	examples: "a filter": {
		from:  {story: "story-09-develop-and-release-se", line: "se benchmark history status: released and model: opus*"}
		calls: [{name: "items/query", ask: {args: filter: "status: released and model: opus*"}, reply: answer: {}}]
		ask:   {args: filter: "status: released and model: opus*", actor: "person", proof: "typed command"}
	}
}
