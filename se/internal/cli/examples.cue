// The examples, error cases and story lists of the names that shell answers or writes (MOD1.4). The catalog
// se/internal/msg/contracts.cue holds their meaning and types; se/internal/msg/examples.cue their shape.
package msg

#requests: "shell/run": {
	examples: "a command that prints a line": {
		ask: {args: {words: ["version"], dir: "/w/brake-rig", env: {}, terminal: false}, actor: "person"}
		answer: {run: #Text}
	}
	errors: "SE started again while the command ran": {
		ask: {args: run: "r-1", actor: "person"}
		outside_assume: false
		reply: refused: {id: "cli.run.gone", cause: "no command r-1 runs here", expectation: #Text, remedy: #Text}
	}
}
