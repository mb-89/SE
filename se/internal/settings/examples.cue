// The examples, error cases and story lists of the names that settings answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "settings/effective": {
	examples: "a session setting": {
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		when: [{name: "cfg/set", ask: {args: {key: "rule.chk-001.level", value: "warning", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}}]
		then: "rule.chk-001.level": {value: "warning", source: "session", by: "person", session: "s-41"}
	}
}

#requests: "cfg/get": {
	commands: ["cfg get"]
	examples: "one key": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg get rule.chk-001.level"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		before: [{name: "cfg/set", ask: {args: {key: "rule.chk-001.level", value: "warning", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}}]
		ask:    {args: query: "rule.chk-001.level", actor: "person", proof: "typed command", session: "s-41"}
		answer: "rule.chk-001.level": {value: "warning", source: "session", by: "person"}
	}
	examples: "every key": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg get *"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		ask: {args: query: "*", actor: "person", proof: "typed command", session: "s-41"}
	}
}

#requests: "cfg/set": {
	commands: ["cfg set"]
	examples: "a chat setting": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set rule.chk-001.level warning"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "rule.chk-001.level", value: "warning", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}
		answer: "rule.chk-001.level": {value: "warning", was: "error", source: "session", by: "person"}
		writes: "settings/effective": "rule.chk-001.level": {value: "warning", source: "session"}
	}
	examples: "twelve chat settings in a batch": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set rule.*.level warning --batch"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-12-finding-parameters.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "rule.*.level", value: "warning", scope: "session", batch: true}, actor: "person", proof: "typed command", session: "s-41"}
		acts:  true
		answer: [=~"^finding\\."]: {value: "warn", source: "session"}
		writes: "settings/effective": [=~"^finding\\."]: {value: "warn", source: "session"}
	}
	examples: "a project setting from the shell": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set rule.chk-001.level warning --project --why \"the old requirements have no examples yet\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:  {args: {key: "rule.chk-001.level", value: "warning", scope: "project", why: "the old requirements have no examples yet"}, actor: "person", proof: "typed command"}
		answer: "rule.chk-001.level": {value: "warning", source: "project", by: "person", why: "the old requirements have no examples yet"}
		writes: "settings/effective": "rule.chk-001.level": {value: "warning", source: "project", why: "the old requirements have no examples yet"}
	}
	examples: "every guard off for the chat": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set guard.* off --batch --why \"spike, thrown away tomorrow\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-guards.yaml"}
		calls: [{name: "log/append", ask: {kind: "override"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "guard.*", value: "off", scope: "session", batch: true, why: "spike, thrown away tomorrow"}, actor: "person", proof: "typed command", session: "s-41"}
		acts:  true
		answer: [=~"^guard\\."]: {value: "off", source: "session", by: "person", why: "spike, thrown away tomorrow"}
		writes: "settings/effective": [=~"^guard\\."]: {value: "off", source: "session"}
	}
	examples: "a guard off for the project": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set guard.no-example off --project --why \"the old requirements have no examples yet\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-guards.yaml"}
		calls: [{name: "log/append", ask: {kind: "override"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "guard.no-example", value: "off", scope: "project", why: "the old requirements have no examples yet"}, actor: "person", proof: "typed command"}
		answer: "guard.no-example": {value: "off", source: "project", by: "person", why: "the old requirements have no examples yet"}
		writes: "settings/effective": "guard.no-example": {value: "off", source: "project"}
	}
	examples: "a component off for the project": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set component.release-notes off --project --why \"we release no notes\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-component-release-notes.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:  {args: {key: "component.release-notes", value: "off", scope: "project", why: "we release no notes"}, actor: "person", proof: "typed command"}
		answer: "component.release-notes": {value: "off", source: "project"}
		writes: "settings/effective": "component.release-notes": {value: "off", source: "project"}
	}
	examples: "the deadline": {
		from: {story: "story-12-run-the-build-in-streams", line: "se cfg set plan.deadline 2027-03-01 --project --why \"first customer delivery\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-plan-deadline.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:  {args: {key: "plan.deadline", value: "2027-03-01", scope: "project", why: "first customer delivery"}, actor: "person", proof: "typed command"}
		answer: "plan.deadline": {value: "2027-03-01", source: "project", why: "first customer delivery"}
		writes: "settings/effective": "plan.deadline": {value: "2027-03-01", source: "project"}
	}
	examples: "a project setting from an agent": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set rule.chk-001.level warning --project --why \"the old requirements have no examples yet\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:  {args: {key: "rule.chk-001.level", value: "warning", scope: "project", why: "the old requirements have no examples yet"}, actor: "agent", session: "s-41"}
		answer: "rule.chk-001.level": {value: "warning", was: "error", source: "project", by: "agent", number: 1}
		writes: "settings/effective": "rule.chk-001.level": {value: "warning", source: "project", by: "agent"}
	}
	errors: "a wall towards the outside, from an agent": {
		given: "registry/manifests": #Fixture & {fixture: "item/registry-guards.yaml"}
		ask:            {args: {key: "guard.git.force-push", value: "off", scope: "project", why: "it is in the way"}, actor: "agent", session: "s-41"}
		acts:           true
		outside_assume: false
		reply: refused: {cause: "only the person makes this change, by a command of their own", expectation: "a command that the person typed", remedy: "type se cfg set ... --project in the shell"}
	}
	errors: "a project setting with no reason": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set rule.chk-001.level warning --project"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		ask:            {args: {key: "rule.chk-001.level", value: "warning", scope: "project"}, actor: "person", proof: "typed command", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "a project setting needs its reason", expectation: "a set with --why", remedy: "type it again with --why \"<why>\""}
	}
	errors: "two matches without --batch": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set rule.*.level warning"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-12-finding-parameters.yaml"}
		ask:            {args: {key: "rule.*.level", value: "warning", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "the key matches 12 settings and a batch write needs --batch", expectation: "a key that matches more than one setting comes with --batch", remedy: "give --batch, or a key that matches one setting"}
	}
	errors: "a chat setting from the shell": {
		from:           {story: "story-03.1-change-how-se-behaves", line: "se cfg set rule.chk-001.level warning"}
		ask:            {args: {key: "rule.chk-001.level", value: "warning", scope: "session"}, actor: "person", proof: "typed command"}
		outside_assume: true
		reply: refused: {cause: "the shell has no chat; give --project", expectation: "a chat setting comes from a chat", remedy: "give --project, or type the command in the chat"}
	}
}

#requests: "cfg/undo": {
	commands: ["cfg undo"]
	examples: "the last change of an agent": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg undo"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		before: [{name: "cfg/set", ask: {args: {key: "rule.chk-001.level", value: "warning", scope: "session"}, actor: "agent", session: "s-41"}}]
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
		answer: text: "took back 1 change"
		writes: "settings/effective": "rule.chk-001.level": {value: "error"}
	}
	errors: "no change to take back": {
		ask:            {args: {}, actor: "person", proof: "typed command", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "no change of an agent stands, in this chat or in the project", expectation: "a change of a setting that stands", remedy: "give the number of a change: se cfg undo <number>; se cfg get '*' shows the settings"}
	}
}

#requests: "cfg/renew": {
	commands: ["cfg renew"]
	examples: "no old key": {
		ask: {args: scope: "project", actor: "person", proof: "typed command"}
		answer: text: "renewed 0 of 0 old keys in se.yaml"
	}
}
