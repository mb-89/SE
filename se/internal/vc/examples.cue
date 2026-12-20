// The examples, error cases and story lists of the names that vc answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "vc/read": {
	examples: "the remotes": {
		outside: vcs: {remotes: {origin: "https://example.org/rig.git"}}
		ask: {args: op: "remotes", actor: "agent", session: "s-41"}
	}
	examples: "the newest commit": {
		outside: vcs: {head: "7b3e90", commits: 10000}
		ask:    {args: {op: "head", ref: "main"}, actor: "agent", session: "s-41"}
		answer: fields: head: {id: "7b3e90", date: #Text, author: #Text, message: #Text}
	}
	errors: "a ref with no commit": {
		outside: vcs: {branches: ["main"]}
		ask:            {args: {op: "head", ref: "nowhere"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {id: "vc.ref.unknown", cause: "nowhere has no commit", expectation: #Text, remedy: #Text}
	}
}

#requests: "vc/write": {
	examples: "merge WP-12 onto main": {
		outside: vcs: {branches: ["main", "wp-12"]}
		ask: {args: {op: "merge", branch: "wp-12", into: "main"}, actor: "agent", session: "w-12"}
	}
	examples: "a new sandbox project": {
		outside: {vcs: {branches: []}, forge: {user: "acme", token: true}}
		ask:    {args: {op: "init", name: "sandbox"}, actor: "agent", session: "s-41"}
		answer: {text: =~"^acme/sandbox at ", needs_person: false}
	}
	errors: "a Git repository exists here": {
		outside: vcs: {branches: ["main"]}
		ask:            {args: {op: "init", name: "sandbox"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {id: "vc.create.exists", cause: "a Git repository exists here", expectation: "se new starts in a folder without Git", remedy: "run se new in an empty folder"}
	}
	errors: "no GitHub token": {
		outside: {vcs: {branches: []}, forge: token: false}
		ask:            {args: {op: "init", name: "sandbox"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {id: "vc.create.no-token", cause: #Text, expectation: #Text, remedy: #Text}
	}
	errors: "the repository name is taken": {
		outside: {vcs: {branches: []}, forge: {user: "acme", token: true, taken: ["sandbox"]}}
		ask:            {args: {op: "init", name: "sandbox"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {id: "vc.create.name-taken", cause: #Text, expectation: #Text, remedy: #Text}
	}
	errors: "the remote moved": {
		outside: vcs: {remote_main: "7b3e90"}
		ask:            {args: {op: "push", branch: "main", expect: "3a9f01"}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: refused: {cause: "the remote moved", expectation: "main is at 3a9f01 on origin", remedy: "fetch, merge, retest", detail: {remote: "origin", branch: "main", now: "7b3e90"}}
	}
}

#requests: "host/issues": {
	examples: "the field report on the package issue": {
		outside: forge: {issue: 12}
		ask: {args: {op: "write", number: 12, body: "field report of WP-12"}, actor: "worker", session: "w-12"}
	}
	examples: "the worker sets its state label": {
		outside: forge: {issue: 12, labels: ["se:package", "se:building"]}
		ask:    {args: {op: "label", number: 12, add: ["se:wait-output"], remove: ["se:building"]}, actor: "worker", session: "w-12"}
		answer: {path: "issues/12", fields: labels: ["se:package", "se:wait-output"]}
	}
	examples: "the dispatcher comments": {
		outside: forge: {issue: 12}
		ask:    {args: {op: "comment", number: 12, body: "started in session w-12"}, actor: "agent", session: "s-41"}
		answer: {path: "issues/12"}
	}
	errors: "the body changed since it was read": {
		outside: forge: {issue: 12, body: "the person's edit"}
		ask:            {args: {op: "write", number: 12, body: "field report of WP-12", hash: "a1"}, actor: "worker", session: "w-12"}
		outside_assume: false
		reply: refused: {cause: "acme/app#12 changed since it was read", expectation: "a write replaces the body that was last read", remedy: "read the issue again, merge, write", detail: {number: 12}}
	}
}

#requests: "ids/take": {
	commands: ["id"]
	examples: "two requirement IDs": {
		outside: vcs: {ids: ["REQ-7K3MQ"]}
		ask:    {args: {prefix: "REQ", n: 2}, actor: "agent", session: "s-41"}
		answer: lines: [=~"^REQ-[0-9A-Z]{5}$", =~"^REQ-[0-9A-Z]{5}$"]
	}
	errors: "an unknown prefix with no description": {
		outside: vcs: {ids: []}
		ask:            {args: {prefix: "XYZ"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "the prefix XYZ is not known", expectation: #Text, remedy: #Text}
	}
}
