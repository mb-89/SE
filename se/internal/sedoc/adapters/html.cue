// The HTML adapter (SET1.1, SET1.2): one standalone page with the document in a data block, so a pull reads it
// back. It draws the layout vocabulary natively; any other widget becomes the field table.
adapter: #Adapter & {
	name:      "html"
	output:    "html"
	direction: "both"
	tokens: ["color", "fontFamily", "dimension"]
	coverage: [
		{match: "se-std/structure/*", level: "native"},
		{match: "se-std/form", level: "native"},
		{match: "se-std/form/context", level: "native"},
		{match: "se-std/form/applicability-matrix", level: "native"},
		{match: "se-std/form/options", level: "native"},
	]
}
