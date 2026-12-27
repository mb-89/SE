// The examples, error cases and story lists of the names that the hub daemon writes (HUB1.9). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "hub/services": {
	commands: ["services"]
	examples: "se services": {
		ask:  {args: {}, actor: "person", proof: "typed command"}
	}
}

#values: "findings/*": {
	examples: "the port of the local door is taken": {
		member: "findings/hub"
		outside: "local-door": {port: 27190, taken: true}
		then: "hub.port.taken": #Q5Finding & {rule: "hub.port.taken", severity: "critical", remedy: "RUNME setup install --new-port"}
	}
}
