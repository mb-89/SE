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

#values: "work/state": {
	commands: ["status"]
	examples: "se status": {
		from: {story: "story-03-continue-a-project", line: "se status"}
		given: {
			"steps/resolved":  #Fixture & {fixture: "step/brake-test-rig-iteration-2-step-3.2.yaml"}
			"findings/checks": #Fixture & {fixture: "finding/i2-w1.yaml"}
			"notes/open":      #Fixture & {fixture: "note/two-open.yaml"}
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
		}
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
	}
}

#requests: "push/package": {
	commands: ["push"]
	examples: "the agent pushes WP-12": {
		from: {story: "story-03-continue-a-project", line: "se push"}
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		ask:    {args: {}, actor: "agent", session: "w-12"}
		answer: {allow: true, reason: =~"merged WP-12 into main at 4f2a1c"}
	}
	errors: "main moved": {
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		ask:            {args: {}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: answer: allow: true
	}
	errors: "an open error finding": {
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		ask:            {args: {}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: answer: {allow: false, cause: =~"F99"}
	}
}

