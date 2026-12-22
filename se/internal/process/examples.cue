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

#values: "findings/*": {
	examples: "an output of step 6.3 is missing": {
		member: "findings/process"
		given: "items/changed":          #Fixture & {fixture: "item/step-6.3-without-output.yaml"}
		then: "step.output-missing@6.3": #Q5Finding & {severity: "warning", rule: "step.output-missing", step: "6.3"}
	}
}

#requests: "guard/check": {
	examples: "a force push by the agent": {
		given: "settings/effective": #Fixture & {fixture: "settings/all-defaults-from-manifests.yaml"}
		ask:    {actor: "agent", via: "hook", tool: "git", args: ["push", "--force", "origin", "main"], paths: []}
		answer: {allow: false, guard: "git.force-push", expectation: =~"se push", remedy: =~"se push"}
	}
	errors: "an unknown actor or a missing proof": {
		ask:            {actor: "robot", via: "hook", tool: "git", args: ["push"], paths: []}
		outside_assume: true
		reply: refused: {cause: "the actor robot is unknown", expectation: "the actor is a person, an agent or a worker", remedy: "send the action with a known actor"}
	}
	errors: "a missing proof": {
		ask:            {actor: "person", via: "page", tool: "se", args: ["work", "bless"], paths: [], act: "bless"}
		outside_assume: false
		reply: refused: {cause: "a reserved act without the proof of a person", expectation: "a reserved act carries a page button, a shell prompt or a typed command", remedy: "press the button on the page, or answer the shell prompt"}
	}
}

#requests: "project/new": {
	commands: ["new"]
	examples: "brake-test-rig": {
		from: {story: "story-02-start-a-project", line: "se new brake-test-rig"}
		given: "install/record": #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
		ask:   {args: name: "brake-test-rig", actor: "agent", session: "s-41"}
	}
	errors: "the folder is already a Git repository": {
		given: "install/record": #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
		ask:            {args: name: "brake-test-rig", actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "a Git repository exists here", expectation: "se new starts in a folder without Git", remedy: "run se new in an empty folder"}
	}
}

