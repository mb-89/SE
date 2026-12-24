// The contracts of the names that items answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "items/changed": #Set & {
	type:      "item"
	key:       "path"
	event:     true
	holds:     "each item that changed on disk or whose shown values changed, with its path, template version and hash; and each file of the process that changed or is gone, whatever its kind: the model and the paths that the steps own (a file that is gone has the hash of no bytes)"
	invariant: #Items
	default:   #Empty // no change
}

#values: "files/changed": {
	type:      "state"
	holds:     "the mark of the last change of the project's files that the item index saw; who needs the paths asks files/since"
	invariant: #State & {kind: "files", values: close({mark: #Text})}
	default:   #Empty // the index did not start yet
}

#requests: "items/get": {
	asks:    "request"
	answers: "item"
	does:    "reads one item by path from the warm index"
	assume: args: close({path: #Text})
	guarantee: #Item
}

#requests: "items/query": {
	asks:    "request"
	answers: "item"
	does:    "the items of a template that a filter matches (the filter language, DEC-U5)"
	assume: args: close({template?: #Text, filter?: #Text})
	guarantee: #Items
}

#requests: "items/requirements": #Question & {
	does:    "lists the requirements that a filter matches, one line each with the ID and the title; with json, every field of them as one JSON list"
	assume: args: close({filter?: #Text, json?: bool})
}

#requests: "items/ids": {
	asks:    "request"
	answers: "item"
	does:    "says which of the IDs asked for the project holds, which of them two items name, of which of their letters the project holds an ID (F of F31, DEC of DEC-U81), and how many items there are; with a prefix, also which are in use and how many IDs the prefix has"
	assume: args: close({ids?: [...string], prefix?: #Text})
	guarantee: #Item & {fields: {known: [...string], twice: [string]: [...string], kinds?: [...string], all?: int, used?: [...string], count?: int}}
}

#requests: "files/since": {
	asks:    "request"
	answers: "item"
	does:    "says which files of the project changed after the mark of an earlier answer, and which IDs came or went with them; all stands for more files than it names, and new for a mark that this start of the index did not give; files holds the bytes of these files, as the files door shares them, so that the asker opens none of them again"
	assume: args: close({mark?: string})
	guarantee: #Item & {fields: {mark: #Text, all: bool, new: bool, paths: _, ids: _, twice: _, files?: string}}
}

#requests: "items/put": {
	asks:    "request"
	answers: "item"
	does:    "writes an item in a path the caller owns, or the answer fields of a returned form, checked against the template (PG2)"
	assume: {
		source: "learn" | "pages" | "process" | "benchmark"
		// was: the hash of the file that the caller read, "" for no file; a file that is another one now is refused
		args: close({path: #Text, template: #Text, fields: {...}, body?: string, was?: string})
		// the owners of the paths (packages.yaml `where`, LN1, BM1.2, PG2)
		if source == "learn" {args: path: =~"^(docs/findings|[.]se/retros)/"}
		if source == "benchmark" {args: path: =~"^tools/benchmark/history/"}
		if source == "process" {args: path: =~"^docs/" & !~"^docs/findings/"}
		if source == "pages" {args: {was: string, body?: _|_}} // only the answer fields of a returned form
	}
	guarantee: #Item
}
