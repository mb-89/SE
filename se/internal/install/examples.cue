// The examples, error cases and story lists of the names that install answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#values: "findings/*": {
	examples: "the project needs SE 0.10": {
		member: "findings/install"
		outside: installation:           {version: "0.9", project_needs: "0.10"}
		then: "install.version@se.yaml": #Q5Finding & {rule: "install.version", severity: "error", cause: "this project needs SE 0.10; you have 0.9", remedy: "run se/RUNME setup upgrade"}
	}
}

#values: "install/record": {
	examples: "an update is out": {
		outside: installation: {version: "0.9.1", newest: "0.9.2"}
		then: fields:          {version: =~"^0\\.", update: true}
	}
}
