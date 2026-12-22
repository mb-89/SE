// The examples, error cases and story lists of the names that checks answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "findings/*": {
	examples: "a link that names no item": {
		member: "findings/checks"
		given: "items/changed":                #Fixture & {fixture: "item/plan-links-f99.yaml"}
		then: "links.missing@docs/plan.md:14": {rule: "links.missing", severity: "error", path: "docs/plan.md", line: 14, cause: "link [[F99]] names no item", expectation: "every link names an existing item", remedy: "fix the link or add F99", link: "se help links.missing"}
	}
}

#values: "trace/current": {
	actions:   ["open the trace"]
	examples: "F12 has 2 suspects": {
		given: "items/changed": #Fixture & {fixture: "item/f12-with-two-suspects.yaml"}
		then: suspects: F12: [_, _]
	}
	examples: "the trace after CR-4": {
		from: {story: "story-03.2-feed-forward-a-late-idea", line: "cockpit: open the trace, filter \"iteration: 2 and downstream: CR-4\""}
		given: "items/changed": #Fixture & {fixture: "item/project-with-cr-4-at-chapter-3.yaml"}
		then: links: "CR-4": [_, ...]
	}
}

#values: "results/tests": {
	examples: "row 4 of story 3 passes": {
		given: "items/changed": #Fixture & {fixture: "item/story-03-row-4-inputs.yaml"}
		then: "story-03/row-4": {inputs: =~"^5d2a", pass: true}
	}
}

#values: "release/status": {
	examples: "a failing release": {
		given: "items/changed": #Fixture & {fixture: "item/project-with-an-open-warning.yaml"}
		when: [{name: "release/start", ask: {args: {}, actor: "person", proof: "typed command"}}]
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "programs/run", ask: {args: program: "go"}, reply: answer: {text: "FAIL", needs_person: false}},
		]
		then: values: fails: [_, ...]
	}
}

#requests: "checks/verdict": {
	examples: "the merged tree of WP-12": {
		given: "items/changed": #Fixture & {fixture: "item/clean-tree.yaml"}
		ask: {args: {tree: "4f2a1c", target: "dev"}, actor: "agent", session: "w-12"}
		answer: allow: true
	}
	errors: "an open error finding": {
		given: "items/changed": #Fixture & {fixture: "item/plan-links-f99.yaml"}
		ask:            {args: {tree: "4f2a1c", target: "dev"}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: answer: {allow: false, cause: =~"F99"}
	}
}

#requests: "checks/run": {
	examples: "a link to a file that is not there": {
		outside: "project-files": {"docs/plan.md": "See [the budget](budget.md)."}
		ask: {args: paths: ["docs/plan.md"], actor: "agent", session: "s-41"}
		answer: fields: {read: 1, due: 0, found: [{rule: "doc-001", path: "docs/plan.md", line: 1, ...}]}
	}
	errors: "the item index does not answer": {
		ask:            {args: paths: ["docs/plan.md"], actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "no responder answers files/since", expectation: #Text, remedy: #Text}
	}
}

#requests: "release/start": {
	commands: ["release"]
	examples: "/se:release": {
		from: {story: "story-05-deliver", line: "/se:release"}
		given: "items/changed": #Fixture & {fixture: "item/project-with-an-open-warning.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "programs/run", ask: {args: program: "go"}, reply: answer: {text: "FAIL", needs_person: false}},
		]
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
		writes: "release/status": values: fails: [_, ...]
	}
	examples: "se release": {
		from: {story: "story-05-deliver", line: "se release"}
		given: "items/changed": #Fixture & {fixture: "item/clean-tree.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "programs/run", ask: {args: program: "go"}, reply: answer: {text: "ok", needs_person: false}},
		]
		ask: {args: {}, actor: "person", proof: "typed command"}
		writes: "release/status": values: {phase: "waiting for the person", fails: []}
	}
	examples: "se release of SE 0.4.0": {
		from: {story: "story-09-develop-and-release-se", line: "se release"}
		given: "items/changed": #Fixture & {fixture: "item/se-0.4.0-clean.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "programs/run", ask: {args: program: "go"}, reply: answer: {text: "ok", needs_person: false}},
		]
		ask: {args: {}, actor: "person", proof: "typed command"}
		writes: "release/status": values: phase: "waiting for the person"
	}
}

#requests: "release/confirm": {
	actions:  ["press \"Release"]
	examples: "press Release 1.2.0": {
		from: {story: "story-05-deliver", line: "release confirmation: press \"Release 1.2.0\""}
		given: "items/changed": #Fixture & {fixture: "item/clean-tree.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "push", branch: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "tag", name: "v1.2.0"}}, reply: answer: {text: "", needs_person: false}},
		]
		ask:  {args: version: "1.2.0", actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "release/status": values: phase: "shipped"
	}
	examples: "y at the shell prompt": {
		given: "items/changed": #Fixture & {fixture: "item/clean-tree.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "push", branch: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "tag", name: "v1.2.0"}}, reply: answer: {text: "", needs_person: false}},
		]
		ask:  {args: version: "1.2.0", actor: "person", proof: "shell prompt"}
		acts: true
		answer: allow: true
		writes: "release/status": values: phase: "shipped"
	}
}
