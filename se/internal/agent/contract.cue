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

#values: "notes/mirror": #Set & {
	type:      "note"
	key:       "id"
	holds:     "the notes the agent binding saw in the project's notes artifact, with their sessions; never the text (LN1.6)"
	invariant: #Notes & {[string]: {text?: _|_, op?: _|_, disposition?: _|_}}
	default:   #Unknown // shown as unknown until the binding has read the artifact
}

#requests: "door/page": #Question & {
	does:     "opens one address on this computer for the browser of the person, with a key of its own as the text; the door asks pages/served what it shows, and forgets the address once the page is closed (DEC-U91)"
	assume: args: close({})
	guarantee: {text: #Text, link: =~"^http://127\\.0\\.0\\.1:[0-9]+/form/"}
}

#requests: "notes/artifact": {
	asks:      "note"
	answers:   "note"
	does:      "keeps, returns and deletes private notes in the project's notes artifact, one document per note, through the agent's artifact tools; refuses where the harness has none (DEC-U9). Learn's first adapter. refresh queues a read of the project's notes in the agent's next hint and answers nothing; the binding writes what it reads to the value notes/mirror"
	assume:    #NoteAsk | #NoteQuery & {op: "refresh"}
	guarantee: #Note
}
