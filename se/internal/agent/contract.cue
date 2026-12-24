// The contracts of the names that agent answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "session/events": #Set & {
	type:      "session"
	key:       "session"
	event:     true
	holds:     "start, resume, compaction and end of each agent session, with its id, role (main or worker) and package"
	invariant: #Sessions
	default:   #Empty // no session
}

#requests: "door/page": #Question & {
	does:     "opens one address on this computer for the browser of the person, with a key of its own as the text; the door asks pages/served what it shows, and forgets the address once the page is closed (DEC-U91)"
	assume: args: close({})
	guarantee: {text: #Text, link: =~"^http://127\\.0\\.0\\.1:[0-9]+/form/"}
}
