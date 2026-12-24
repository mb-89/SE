// The contracts of the names that learn answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "notes/open": #Set & {
	type:      "note"
	key:       "id"
	holds:     "the open notes the collectors can reach, with their count; never the text outside the private store"
	invariant: #Notes & {[string]: {text?: _|_, op?: _|_, disposition?: _|_}} // never the text; an open note has no disposition
	default:   #Unknown                                                       // shown as "N?"
}

#requests: "notes/add": #Question & {
	does:     "records a note with its source in the notes store and returns at once"
	assume: args: close({text: #Text, path?: #Text}) // path: the file that the note is on, such as the document of a review
}

#requests: "notes/list": {
	asks:    "request"
	answers: "note"
	does:    "returns the open notes the person may read, from the private store"
	assume: args: close({})
	guarantee: #Note
}

#requests: "notes/done": #Question & {
	does:    "closes the open notes that ids names, with what became of them; with one wrong number it closes none"
	assume: args: close({ids: #Text, why: #Text})
}

#requests: "notes/collect": #Question & {
	does:    "drafts a report with one entry per open note (for a worker, its field report); asked again, checks the filled report, gives every note its disposition from the Learn element's table and deletes every collected note"
	assume: args: close({package?: #Text, at?: #Text}) // at: the gate's step or the retro, for the report's name
}

#requests: "retro/run": #Question & {
	does:     "runs the overhaul first when one is due or asked for, then the retro; writes the retro report as a vault in the local store"
	wait:     600 // the overhaul lists the packages with the Go tool and builds the page
	assume: args: close({overhaul?: bool, findings?: #Text})
}

#requests: "retro/decide": #Question & {
	does:    "writes the person's answers to the decisions of the newest retro into its document: it reads them from the issue, and an answer that an agent wrote is none; without se-flow the words come from the chat (F22.e)"
	wait:    600 // it builds the page again
	assume: args: close({issue: int & >0} | {words: #Text})
}
