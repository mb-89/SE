// The contracts of the names that sedoc answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#requests: "doc/create": #Question & {
	does:     "creates an SE document from a template through the write gate: its Markdown home and its first snapshot; a wrong value is refused with the values the template allows there (SET1.1)"
	assume: args: close({template: #Text, path: #DocPath, state?: "draft" | "complete", instance: {...} | string})
	guarantee: {text: =~"^created ", lines: [string]}
}

#requests: "doc/move": #Question & {
	does:     "names the documents among the paths that are on another template than SE has, one JSON line each; with write, brings each one that fits to the template of now, and keeps its old text in the history (IN1.6)"
	assume: args: close({paths: [...#DocPath], write?: bool})
	guarantee: {text: =~" documents are on another template than SE has$", lines: [...string]}
}

#requests: "doc/patch": #Question & {
	does:     "changes an SE document by a JSON Patch (RFC 6902), all or nothing, through the write gate; a test of /_hash checks the base (SET1.1)"
	assume: args: close({path: #DocPath, patch: [...{...}] | string, state?: "draft" | "complete"})
	guarantee: {text: =~"^patched ", lines: [string]}
}

#requests: "doc/get": #Question & {
	does:     "gives an SE document with its hash, read through the write gate; a home that a person broke is refused with the last good snapshot (SET1.1)"
	assume: args: close({path?: #DocPath, from?: =~"\\.(html|md)$"}) // the home, or a page that doc/render wrote
	guarantee: {text: =~"^read ", lines: [string]}
}

#requests: "doc/render": #Question & {
	does:     "writes the standalone HTML page of an SE document; the page holds the document in a data block, and the answer lists what the page does not show (SET1.1)"
	assume: args: close({path: #DocPath, out?: =~"\\.(html|md)$", adapter?: "html" | "markdown"})
	guarantee: {text: =~"^rendered ", link: =~"\\.(html|md)$"} // lines: the coverage report (SET1.2)
}

#requests: "doc/trust": #Question & {
	does:     "gives the SHA-256 of a template module's tree at the version se.yaml names, for the person to record as the module's trust; a code part loads only while version and hash match (SET1.3)"
	reserved: true
	act:      {} // M7: only the person trusts code (F64)
	assume: args: close({module: #Text, version?: #Text}) // module may be <module>@<version>
	guarantee: {text: =~"^trust ", lines: [string]}
}
