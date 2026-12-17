// The manifest of an adapter (SET1.2, A1): what it writes, which way it goes, the token types it reads, and what
// it covers. match is a template ID, or a pattern that ends in /* for every template below it. level: native (the
// adapter draws it), fallback (it draws the field table) or none (not applicable: the next entry decides).

#Adapter: close({
	name:      =~"^[a-z][a-z0-9-]*$"
	output:    "html" | "markdown"
	direction: "push" | "pull" | "both"
	tokens: [...string]
	coverage: [...close({
		match: string & !=""
		level: "native" | "fallback" | "none"
	})]
})
