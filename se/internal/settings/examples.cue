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

#values: "findings/*": {
	examples: "a value that SE cannot use": {
		member: "findings/settings"
		outside: "se-yaml": {"rule.chk-001.level": "loud"}
		then: [string]: {rule: "cfg-001", severity: "warning", path: "se.yaml"}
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
		answer: [=~"^finding\\."]: {value: "warn", source: "session"}
		writes: "settings/effective": [=~"^finding\\."]: {value: "warn", source: "session"}
	}
	examples: "a project setting from the shell": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set rule.chk-001.level warning --project --why \"the old requirements have no examples yet\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:  {args: {key: "rule.chk-001.level", value: "warning", scope: "project", why: "the old requirements have no examples yet"}, actor: "person", proof: "typed command"}
		acts: true
		answer: "rule.chk-001.level": {value: "warning", source: "project", by: "person", why: "the old requirements have no examples yet"}
		writes: "settings/effective": "rule.chk-001.level": {value: "warning", source: "project", why: "the old requirements have no examples yet"}
	}
	examples: "every rule off for the chat": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set sentinel.* off --batch --why \"spike, thrown away tomorrow\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-rules.yaml"}
		calls: [{name: "log/append", ask: {kind: "override"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "sentinel.*", value: "off", scope: "session", batch: true, why: "spike, thrown away tomorrow"}, actor: "person", proof: "typed command", session: "s-41"}
		acts:  true
		answer: [=~"^sentinel\\."]: {value: "off", source: "session", by: "person", why: "spike, thrown away tomorrow"}
		writes: "settings/effective": [=~"^sentinel\\."]: {value: "off", source: "session"}
	}
	examples: "a rule off for the project": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set sentinel.no-example off --project --why \"the old requirements have no examples yet\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-rules.yaml"}
		calls: [{name: "log/append", ask: {kind: "override"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "sentinel.no-example", value: "off", scope: "project", why: "the old requirements have no examples yet"}, actor: "person", proof: "typed command"}
		acts:  true
		answer: "rule.chk-120.level": {value: "off", source: "project", by: "person", why: "the old requirements have no examples yet"}
		writes: "settings/effective": "rule.chk-120.level": {value: "off", source: "project"}
	}
	examples: "a component off for the project": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set component.release-notes off --project --why \"we release no notes\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-component-release-notes.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:  {args: {key: "component.release-notes", value: "off", scope: "project", why: "we release no notes"}, actor: "person", proof: "typed command"}
		acts: true
		answer: "component.release-notes": {value: "off", source: "project"}
		writes: "settings/effective": "component.release-notes": {value: "off", source: "project"}
	}
	examples: "the deadline": {
		from: {story: "story-12-run-the-build-in-streams", line: "se cfg set plan.deadline 2027-03-01 --project --why \"first customer delivery\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-plan-deadline.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:  {args: {key: "plan.deadline", value: "2027-03-01", scope: "project", why: "first customer delivery"}, actor: "person", proof: "typed command"}
		acts: true
		answer: "plan.deadline": {value: "2027-03-01", source: "project", why: "first customer delivery"}
		writes: "settings/effective": "plan.deadline": {value: "2027-03-01", source: "project"}
	}
	errors: "project scope from an agent": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set rule.chk-001.level warning --project"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		ask:            {args: {key: "rule.chk-001.level", value: "warning", scope: "project"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "only the person sets a project setting", expectation: "the person sets a project setting", remedy: "the person sends /se:cfg set <key> <value> --project --why <why> in the chat"}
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

#requests: "cfg/reset": {
	commands: ["cfg reset"]
	examples: "a chat setting taken back": {
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		before: [{name: "cfg/set", ask: {args: {key: "rule.chk-001.level", value: "warning", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}}]
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "rule.chk-001.level", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}
		answer: "rule.chk-001.level": {value: "error", was: "warning", source: "default"}
		writes: "settings/effective": "rule.chk-001.level": {value: "error", source: "default"}
	}
	examples: "a project setting": {
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:  {args: {key: "rule.chk-001.level", scope: "project", why: "the old requirements have their examples"}, actor: "person", proof: "typed command"}
		acts: true
		answer: "rule.chk-001.level": {value: "error", source: "default"}
	}
}

#requests: "cfg/hold": {
	examples: "a command names se.yaml": {
		outside: "se-yaml": {project: name: "x"}
		ask: {source: "sentinel", args: {call: "s-41 python3 set.py se.yaml", paths: ["se.yaml"], head: ""}, actor: "agent", session: "s-41"}
		answer: {text: "SE holds the settings files", needs_person: false}
	}
	errors: "an agent asks": {
		ask:            {source: "agent", args: {call: "s-41 python3 set.py se.yaml", paths: ["se.yaml"], head: ""}, actor: "agent", session: "s-41"}
		outside_assume: true
		reply: refused: {cause: "agent calls cfg/hold, but no port of agent is bound to it", expectation: "an instance calls only the names its ports are bound to in its module.yaml", remedy: "type /se:cfg set in the chat"}
	}
}

#requests: "cfg/put-back": {
	examples: "the command changed se.yaml": {
		outside: "se-yaml": {project: name: "x"}
		before: [{name: "cfg/hold", ask: {source: "sentinel", args: {call: "s-41 python3 set.py se.yaml", paths: ["se.yaml"], head: ""}, actor: "agent", session: "s-41"}}]
		ask: {source: "sentinel", args: {call: "s-41 python3 set.py se.yaml", head: "", seen: "se.yaml": "0f3c9a7be2d14c55"}, actor: "agent", session: "s-41"}
		answer: "se.yaml": fields: {did: "back", kept: ".se/settings/kept/se.yaml.0f3c9a7b"}
	}
	errors: "SE started again while the command ran": {
		ask:            {source: "sentinel", args: {call: "s-41 python3 set.py se.yaml", head: "", seen: {}}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "SE has no text of the settings files from before the call", expectation: "the sentinel tells the start of a call before its end", remedy: "look at the settings files yourself"}
	}
}

#requests: "cfg/renew": {
	commands: ["cfg renew"]
	examples: "no old key": {
		acts: true
		ask: {args: scope: "project", actor: "person", proof: "typed command"}
		answer: text: "renewed 0 of 0 old keys in se.yaml"
	}
}
