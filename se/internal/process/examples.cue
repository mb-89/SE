// The examples, error cases and story lists of the names that process answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "registry/manifests": {
	commands:  ["-h"]
	examples: "se -h": {
		from: {story: "story-03-continue-a-project", line: "se -h"}
		outside: installation: "the installed SE"
		then: [string]: fields: commands: [_, ...]
	}
}

#values: "steps/resolved": {
	examples: "step 6.3 in work": {
		given: "items/changed": #Fixture & {fixture: "item/project-at-step-6.3.yaml"}
		then: "6.3":            {kind: "step", guidance: ["contracts first"], tools: ["contracts63"]}
	}
	examples: "CR-4 at chapter 3": {
		given: "items/changed": #Fixture & {fixture: "item/project-with-cr-4-at-chapter-3.yaml"}
		then: "3.1":            {kind: "step", changes: ["CR-4"]}
	}
}

#values: "steps/gates": {
	actions:   ["open the process view"]
	examples: "gate 6 open": {
		given: "items/changed": #Fixture & {fixture: "item/project-at-gate-6.yaml"}
		then: "gate-6":         {state: "open", open_points: 2}
	}
	examples: "the process view with CR-4": {
		from: {story: "story-03.2-feed-forward-a-late-idea", line: "cockpit: open the process view"}
		given: "items/changed": #Fixture & {fixture: "item/project-with-cr-4-at-chapter-3.yaml"}
		then: [string]:         {kind: "gate"}
	}
	examples: "the process view at gate 6": {
		from: {story: "story-12-run-the-build-in-streams", line: "cockpit: open the process view"}
		given: "items/changed": #Fixture & {fixture: "item/project-at-gate-6.yaml"}
		then: "gate-6":         {state: "open"}
	}
}

#values: "findings/*": {
	examples: "an output of step 6.3 is missing": {
		member: "findings/process"
		given: "items/changed":          #Fixture & {fixture: "item/step-6.3-without-output.yaml"}
		then: "step.output-missing@6.3": #Q5Finding & {severity: "warning", rule: "step.output-missing", step: "6.3"}
	}
}

#requests: "github/calls": {
	commands: ["github"]
	examples: "se github": {
		ask:    {args: {}, actor: "person", proof: "typed command"}
		answer: text: =~"GitHub, last hour"
	}
}

#requests: "guard/check": {
	examples: "a force push by the agent": {
		given: "settings/effective": #Fixture & {fixture: "settings/all-defaults-from-manifests.yaml"}
		ask:    {actor: "agent", via: "hook", tool: "git", args: ["push", "--force", "origin", "main"], paths: []}
		answer: {allow: false, guard: "git.force-push", expectation: =~"se push", remedy: =~"se push"}
	}
	examples: "a bless by the agent": {
		ask:    {actor: "agent", via: "hook", tool: "se", args: ["work", "bless"], paths: [], act: "work/bless"}
		answer: {allow: false, guard: "acts.reserved", expectation: =~"only a person", remedy: =~"press \"Bless\""}
	}
	errors: "an unknown actor or a missing proof": {
		ask:            {actor: "robot", via: "hook", tool: "git", args: ["push"], paths: []}
		outside_assume: true
		reply: refused: {cause: "the actor robot is unknown", expectation: "the actor is a person, an agent or a worker", remedy: "send the action with a known actor"}
	}
	errors: "a missing proof": {
		ask:            {actor: "person", via: "page", tool: "se", args: ["work", "bless"], paths: [], act: "work/bless"}
		outside_assume: false
		reply: refused: {cause: "a reserved act without the proof of a person", expectation: "a reserved act carries a page button, a shell prompt or a typed command", remedy: "press the button on the page, or answer the shell prompt"}
	}
}

#requests: "project/new": {
	commands: ["new"]
	examples: "brake-test-rig": {
		from: {story: "story-02-start-a-project", line: "se new brake-test-rig"}
		given: "install/record": #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
		calls: [{name: "vc/write", ask: {args: op: "init"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {name: "brake-test-rig", kind: "project"}, actor: "agent", session: "s-41"}
	}
	examples: "a module": {
		given: "install/record": #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
		calls: [{name: "vc/write", ask: {args: op: "init"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {name: "demo", kind: "module"}, actor: "person"}
	}
	errors: "the folder is already a Git repository": {
		given: "install/record": #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
		calls:          [{name: "vc/write", ask: {args: op: "init"}, reply: refused: {cause: "a Git repository exists here", expectation: "se new starts in a folder without Git", remedy: "run se new in an empty folder"}}]
		ask:            {args: {name: "brake-test-rig", kind: "project"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "a Git repository exists here", expectation: "se new starts in a folder without Git", remedy: "run se new in an empty folder"}
	}
}

#requests: "gate/verdict": {
	actions:  ["on gate 6, press \"Bless\""]
	examples: "bless gate 6": {
		calls: [{name: "items/query", ask: {args: {}}, reply: answer: {}}]
		ask:   {args: {gate: "gate-6", verdict: "passed"}, actor: "person", proof: "page button"}
		acts:  true
		answer: allow: true
		writes: "steps/gates": "gate-6": state: "passed"
	}
	examples: "gate 6 passed with fixes": {
		ask:  {args: {gate: "gate-6", verdict: "passed with fixes", fixes: ["F12 needs its reason"]}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "steps/gates": "gate-6": {state: "passed", fixes: ["F12 needs its reason"]}
	}
	examples: "gate 6 failed": {
		ask:  {args: {gate: "gate-6", verdict: "failed"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "steps/gates": "gate-6": state: "failed"
	}
	errors: "an item has no answer": {
		from:           {story: "story-12-run-the-build-in-streams", line: "cockpit: on gate 6, press \"Bless\""}
		calls:          [{name: "items/query", ask: {args: {}}, reply: answer: "docs/review/gate-6.md": {template: "review", hash: "f1", fields: {F12: ""}, body: ""}}]
		ask:            {args: {gate: "gate-6", verdict: "passed"}, actor: "person", proof: "page button"}
		outside_assume: false
		reply: refused: {cause: "an item has no answer", expectation: "every item of the review has an answer", remedy: "answer F12 in the review of gate 6, then press Bless"}
	}
}
