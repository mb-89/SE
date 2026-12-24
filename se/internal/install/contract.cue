// The contracts of the names that install answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "install/record": {
	type:  "item"
	holds: "the installed SE version, whether an update is out, the installed components with their versions, and the editable ones of this clone"
	invariant: #Item & {
		fields: {
			version:    #Text
			update:     bool
			components: {[string]: #Text}
			editable?:  [...#Text]
		}
	}
	default: #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
}
