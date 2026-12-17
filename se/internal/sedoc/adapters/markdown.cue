// The Markdown adapter (SET1.2, A7): it writes the document as the home writes it, the whole instance as data, so
// it covers every template natively. Its output is an export: a pull reads the home, never this file.
adapter: #Adapter & {
	name:      "markdown"
	output:    "markdown"
	direction: "push"
	tokens: []
	coverage: [
		{match: "*", level: "native"},
	]
}
