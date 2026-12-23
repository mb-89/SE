// A piece of a Markdown body, se-std/item/part (SET1.5): it appears inside a design input and a design output.

template: {name: "item/part", version: "1.0.0", ancestry: [], home: "front-matter"}

// Part is a piece of a Markdown body: the text before its first heading, its headings in order, and one part per
// heading. The parts of a body are its "## " headings; the parts of a "## " part are its "### " headings.
Part: {
	// The text before the first heading of this level.
	lead: string
	// The headings of this level, one per line, in order.
	outline: string
	// One part per heading, by its heading text.
	sections: {...}
}

#Part: Part
