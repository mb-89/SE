// The contracts of the names that settings answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "settings/effective": #Set & {
	type:  "settings"
	key:   "key"
	holds: "every registered parameter with its effective value, its source (default, project, session) and who set it; after them, each chat's own values, with their session"
	invariant: #SettingsSet & {
		// cfg/set: a rule needs --why
		[string]~(K,_): {let R = self, if K =~ "^sentinel\\." && R.source != "default" {why!: #Text}}
	}
	default: #Fixture & {fixture: "settings/all-defaults-from-manifests.yaml"}
}

#requests: "cfg/get": {
	asks:     "request"
	answers:  "settings"
	does:     "shows each setting that differs from its default, with its source, or the ones a query matches"
	assume: args: close({query: #Text})
	guarantee: #SettingsSet
}

#requests: "cfg/set": {
	asks:     "request"
	answers:  "settings"
	does:     "changes a setting for the session, or for the project (a reserved act); a query that matches more than one needs --batch; a rule needs --why"
	reserved: true
	// F64.a: a project setting and a rule override are reserved acts.
	act: matchN(>=1, [{args: scope: "project"}, {args: key: =~"^sentinel\\."}])
	assume: {
		args: close({
			key:    #Text
			value:  _
			scope:  "session" | "project"
			batch?: true
			why?:   #Text
			if key =~ "^sentinel\\." {why!: #Text...} // a rule needs --why
		})
		if args.scope == "session" {session!: #Text} // a session setting needs a chat
	}
	guarantee: #SettingsSet
}

#requests: "cfg/reset": {
	asks:     "request"
	answers:  "settings"
	does:     "takes the value of a setting out of the session, or out of the project (a reserved act), so that the one below it holds again; the rest is as in cfg/set"
	reserved: true
	act: matchN(>=1, [{args: scope: "project"}, {args: key: =~"^sentinel\\."}]) // F64.a
	assume: {
		args: close({
			key:    #Text
			scope:  "session" | "project"
			batch?: true
			why?:   #Text
			if key =~ "^sentinel\\." {why!: #Text...}
		})
		if args.scope == "session" {session!: #Text}
	}
	guarantee: #SettingsSet
}

#requests: "cfg/renew": #Question & {
	does:     "writes each old key of se.yaml as SE names it now, with its value and its reason; a key that SE cannot name stays, and the answer names it"
	reserved: true
	act: args: scope: "project" // F64.a
	assume: args: close({scope: "project"})
	guarantee: {text: =~"^renewed "}
}
