// The examples, error cases and story lists of the names that work answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "work/packages": {
	actions:   ["open the queue", "in the queue, open"]
	examples: "WP-12 output waiting": {
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12.yaml"}
		then: "WP-12":           {state: "output waiting", since: _}
	}
	examples: "the queue": {
		from: {story: "story-10-bless-a-work-item", line: "cockpit: open the queue"}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12.yaml"}
		then: "WP-12":           {state: "input waiting"}
	}
}

#values: "findings/*": {
	examples: "a waiting item with two state labels": {
		member: "findings/work"
		then: "work.item.problem@WP-12": #Q5Finding & {rule: "work.item.problem", severity: "warning", remedy: "keep one state label on acme/app#12"}
	}
}

#values: "plan/schedule": {
	actions:   ["open the progress map"]
	examples: "the progress map": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: open the progress map"}
		given: "steps/resolved": #Fixture & {fixture: "step/blessed-plan-two-fronts.yaml"}
		then: [string]:          {stream: _, reviewer: _, green_points: _}
	}
	examples: "the progress map of the streams": {
		from: {story: "story-12-run-the-build-in-streams", line: "cockpit: open the progress map"}
		given: "steps/resolved": #Fixture & {fixture: "step/blessed-plan-two-streams.yaml"}
		then: [string]:          {stream: _, reviewer: _, green_points: _}
	}
}

#values: "work/state": {
	commands: ["status"]
	examples: "se status": {
		from: {story: "story-03-continue-a-project", line: "se status"}
		given: {
			"steps/resolved":  #Fixture & {fixture: "step/brake-test-rig-iteration-2-step-3.2.yaml"}
			"findings/checks": #Fixture & {fixture: "finding/i2-w1.yaml"}
			"notes/open":      #Fixture & {fixture: "note/two-open.yaml"}
			"trace/current":   #Fixture & {fixture: "trace/four-issues.yaml"}
			"work/packages":   #Fixture & {fixture: "package/three-waiting.yaml"}
		}
		then: values: {Q: 3, N: 2, S: 4, I: 2, W: 1, E: 0, C: 0, project: "brake-test-rig", step: "3.2"}
	}
}

#requests: "next/get": {
	commands: ["next"]
	examples: "/se:next in story 3": {
		from: {story: "story-03-continue-a-project", line: "/se:next"}
		given: "steps/resolved": #Fixture & {fixture: "step/brake-test-rig-iteration-2-step-3.2.yaml"}
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
	}
	examples: "se next": {
		from: {story: "story-03-continue-a-project", line: "se next"}
		given: "steps/resolved": #Fixture & {fixture: "step/brake-test-rig-iteration-2-step-3.2.yaml"}
		ask: {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "/se:next with CR-4": {
		from: {story: "story-03.2-feed-forward-a-late-idea", line: "/se:next"}
		given: {
			"steps/resolved": #Fixture & {fixture: "step/cr-4-at-chapter-3.yaml"}
			"trace/current":  #Fixture & {fixture: "trace/cr-4-suspects.yaml"}
		}
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
	}
}

// The replies of vc/read in the examples of push/package: a commit with its id (WQ4.2).
_pushHead: {path: "git:head", template: "vc/head", hash: "a1b2c3d4e5f6", body: "", fields: head: {id: string, date: "2026-12-20T10:00:00Z", author: "worker", message: "work"}}
_pushLog: {path: "git:log HEAD", template: "vc/log", hash: "a1b2c3d4e5f6", body: "", fields: log: [...{id: string, date: "2026-12-20T10:00:00Z", author: "worker", message: "work", files: []}]}
_pushOK: {allow: true, cause: "", expectation: "", remedy: "", reason: "no open error"}

#requests: "push/package": {
	commands: ["push"]
	examples: "the agent pushes WP-12": {
		from: {story: "story-03-continue-a-project", line: "se push"}
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		calls: [
			// on the package branch: HEAD is the tip of work/WP-12
			{name: "vc/read", ask: {args: {op: "head", ref: "work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/read", ask: {args: {op: "head", ref: "HEAD"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/write", ask: {args: {op: "fetch", branch: "main"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "fetch", branch: "work/WP-12"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			// the package branch of the remote is in HEAD already; the base is not
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/read", ask: {args: {op: "log", ref: "HEAD"}}, reply: answer: _pushLog & {fields: log: [{id: "c0aa11"}]}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/main"}}, reply: answer: _pushHead & {fields: head: id: "b1b1b1"}},
			{name: "vc/read", ask: {args: {op: "log", ref: "HEAD"}}, reply: answer: _pushLog & {fields: log: [{id: "c0aa11"}]}},
			{name: "vc/write", ask: {args: {op: "merge", branch: "refs/remotes/origin/main", into: "work/WP-12"}}, reply: answer: {text: "4f2a1c", needs_person: false}},
			{name: "vc/read", ask: {args: {op: "head", ref: "HEAD"}}, reply: answer: _pushHead & {fields: head: id: "4f2a1c"}},
			{name: "checks/verdict", ask: {args: {tree: "4f2a1c", target: "dev"}}, reply: answer: _pushOK},
			{name: "vc/write", ask: {args: {op: "push", branch: "work/WP-12", expect: "c0aa11"}}, reply: answer: {text: "", needs_person: false}},
		]
		ask:    {args: {}, actor: "agent", session: "w-12"}
		answer: {allow: true, reason: =~"pushed WP-12 to work/WP-12 at 4f2a1c"}
	}
	errors: "the package branch moved": {
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		calls: [
			{name: "vc/read", ask: {args: {op: "head", ref: "work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/read", ask: {args: {op: "head", ref: "HEAD"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			// first try: the base is merged; the push finds the remote moved
			{name: "vc/write", ask: {args: {op: "fetch", branch: "main"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "fetch", branch: "work/WP-12"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/read", ask: {args: {op: "log", ref: "HEAD"}}, reply: answer: _pushLog & {fields: log: [{id: "c0aa11"}]}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/main"}}, reply: answer: _pushHead & {fields: head: id: "b1b1b1"}},
			{name: "vc/read", ask: {args: {op: "log", ref: "HEAD"}}, reply: answer: _pushLog & {fields: log: [{id: "c0aa11"}]}},
			{name: "vc/write", ask: {args: {op: "merge", branch: "refs/remotes/origin/main", into: "work/WP-12"}}, reply: answer: {text: "4f2a1c", needs_person: false}},
			{name: "vc/read", ask: {args: {op: "head", ref: "HEAD"}}, reply: answer: _pushHead & {fields: head: id: "4f2a1c"}},
			{name: "checks/verdict", ask: {args: {tree: "4f2a1c", target: "dev"}}, reply: answer: _pushOK},
			{name: "vc/write", ask: {args: {op: "push", branch: "work/WP-12", expect: "c0aa11"}}, reply: refused: {cause: "the remote moved", expectation: "work/WP-12 is at c0aa11 on origin", remedy: "fetch, merge, retest", detail: {remote: "origin", branch: "work/WP-12", now: "7b3e90"}}},
			// second try: another worker's commit is merged, the tree is checked again, the push has the new lease
			{name: "vc/write", ask: {args: {op: "fetch", branch: "main"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "fetch", branch: "work/WP-12"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "7b3e90"}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "7b3e90"}},
			{name: "vc/read", ask: {args: {op: "log", ref: "HEAD"}}, reply: answer: _pushLog & {fields: log: [{id: "4f2a1c"}, {id: "c0aa11"}]}},
			{name: "vc/write", ask: {args: {op: "merge", branch: "refs/remotes/origin/work/WP-12", into: "work/WP-12"}}, reply: answer: {text: "5c1d22", needs_person: false}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/main"}}, reply: answer: _pushHead & {fields: head: id: "b1b1b1"}},
			{name: "vc/read", ask: {args: {op: "log", ref: "HEAD"}}, reply: answer: _pushLog & {fields: log: [{id: "5c1d22"}, {id: "b1b1b1"}]}},
			{name: "vc/read", ask: {args: {op: "head", ref: "HEAD"}}, reply: answer: _pushHead & {fields: head: id: "5c1d22"}},
			{name: "checks/verdict", ask: {args: {tree: "5c1d22", target: "dev"}}, reply: answer: _pushOK},
			{name: "vc/write", ask: {args: {op: "push", branch: "work/WP-12", expect: "7b3e90"}}, reply: answer: {text: "", needs_person: false}},
		]
		ask:            {args: {}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: answer: allow: true
	}
	errors: "an open error finding": {
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		calls: [
			{name: "vc/read", ask: {args: {op: "head", ref: "work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/read", ask: {args: {op: "head", ref: "HEAD"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/write", ask: {args: {op: "fetch", branch: "main"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "fetch", branch: "work/WP-12"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/work/WP-12"}}, reply: answer: _pushHead & {fields: head: id: "c0aa11"}},
			{name: "vc/read", ask: {args: {op: "log", ref: "HEAD"}}, reply: answer: _pushLog & {fields: log: [{id: "c0aa11"}]}},
			{name: "vc/read", ask: {args: {op: "head", ref: "refs/remotes/origin/main"}}, reply: answer: _pushHead & {fields: head: id: "b1b1b1"}},
			{name: "vc/read", ask: {args: {op: "log", ref: "HEAD"}}, reply: answer: _pushLog & {fields: log: [{id: "c0aa11"}]}},
			{name: "vc/write", ask: {args: {op: "merge", branch: "refs/remotes/origin/main", into: "work/WP-12"}}, reply: answer: {text: "4f2a1c", needs_person: false}},
			{name: "vc/read", ask: {args: {op: "head", ref: "HEAD"}}, reply: answer: _pushHead & {fields: head: id: "4f2a1c"}},
			{name: "checks/verdict", ask: {args: {tree: "4f2a1c", target: "dev"}}, reply: answer: {allow: false, cause: "link [[F99]] names no item", expectation: "every link names an existing item", remedy: "fix the link or add F99", reason: "an open error"}},
		]
		ask:            {args: {}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: answer: {allow: false, cause: =~"F99"}
	}
}

#requests: "work/bless": {
	actions:  ["press \"Bless\"", "keep each switch at its proposal", "press \"Bless input\"", "on the architecture, press \"Bless\""]
	examples: "the design input of WP-12": {
		from: {story: "story-10-bless-a-work-item", line: "WP-12: keep each switch at its proposal, then press \"Bless\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12-input-waiting.yaml"}
		ask:  {args: {part: "input", hashes: "WP-12": "c0ffee"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "work/packages": "WP-12": state: "input blessed"
	}
	examples: "the output of WP-12": {
		from: {story: "story-10-bless-a-work-item", line: "WP-12: press \"Bless\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12-output-waiting.yaml"}
		calls: [
			{name: "checks/verdict", ask: {args: target: "dev"}, reply: answer: {allow: true, cause: "", expectation: "", remedy: "", reason: "no open error"}},
			{name: "vc/write", ask: {args: {op: "merge", into: "main"}}, reply: answer: {text: "4f2a1c", needs_person: false}},
		]
		ask:  {args: {part: "output", hashes: "WP-12": "d00d"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "work/packages": "WP-12": state: "merged"
	}
	examples: "the architecture": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: on the architecture, press \"Bless\""}
		given: "steps/resolved": #Fixture & {fixture: "step/architecture-waiting.yaml"}
		ask:  {args: {part: "architecture", hashes: architecture: "a7"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "work/packages": [string]: state: "planned"
	}
	examples: "the inputs of WP-15 to WP-19": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: on WP-15 to WP-19, press \"Bless input\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-15-to-wp-19-input-waiting.yaml"}
		ask:  {args: {part: "input", hashes: {"WP-15": "e1", "WP-16": "e2", "WP-17": "e3", "WP-18": "e4", "WP-19": "e5"}}, actor: "person", proof: "page button"}
		acts: true
		answer: allow:           true
		writes: "work/packages": {"WP-15": state: "input blessed", "WP-19": state: "input blessed"}
	}
}

#requests: "work/send-back": {
	actions: ["press \"Send back\""]
	examples: "the cold start case is missing": {
		from: {story: "story-10-bless-a-work-item", line: "WP-12: press \"Send back\", note \"The cold start case is missing\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12-output-waiting.yaml"}
		ask: {args: {package: "WP-12", part: "output", note: "The cold start case is missing"}, actor: "person", proof: "page button"}
		writes: "work/packages": "WP-12": state: "sent back"
	}
}

#requests: "work/backlog": {
	actions:  ["press \"Backlog\""]
	examples: "backlog F12": {
		from: {story: "story-12-run-the-build-in-streams", line: "cockpit: on F12, press \"Backlog\", reason \"not needed for the first customer\""}
		given: "trace/current": #Fixture & {fixture: "trace/f12-with-its-branch.yaml"}
		ask:  {args: {item: "F12", reason: "not needed for the first customer"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
	}
}

#requests: "work/unbacklog": {
	actions: ["press \"Work on it\""]
	examples: "work on F12": {
		given: "trace/current": #Fixture & {fixture: "trace/f12-backlogged.yaml"}
		ask: {args: item: "F12", actor: "person", proof: "page button"}
	}
}

#requests: "plan/bless": {
	actions:  ["on the plan, press \"Bless\""]
	examples: "bless the plan": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: on the plan, press \"Bless\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-two-fronts.yaml"}
		ask:  {args: {}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
	}
}

#requests: "plan/publish": {
	commands: ["plan publish"]
	examples: "a dry run": {
		calls: [{name: "host/issues", ask: {args: {op: "read", number: 12}}, reply: answer: {path: "issues/12", template: "", hash: "h12", fields: {state: "open"}, body: "in step with the plan"}}]
		ask:    {args: {}, actor: "agent", session: "s-41"}
		answer: {text: =~"^Dry run, nothing written", needs_person: false}
	}
}
