// The examples of the names that the module of the tool files answers and writes (TF2). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "tool/run": {
	examples: "a tool of the project, run by an agent": {
		ask:  {args: {tool: "flow", command: "waiting", args: []}, actor: "agent", session: "s-41"}
	}
}

#values: "findings/*": {
	examples: "a tool file with another hash": {
		member: "findings/toolfile"
		outside: "project-files": {"tools/greeter.html": "not the file of the hash in se.yaml"}
		then: "tlf-001@greeter": #Q5Finding & {rule: "tlf-001", severity: "warning", path: "tools/greeter.html"}
	}
}

#values: "registry/manifests": {
	commands:  ["-h"]
	examples: "se -h": {
		from: {story: "story-03-continue-a-project", line: "se -h"}
		outside: installation: "the installed SE"
		then: [string]: fields: commands: [_, ...]
	}
}
