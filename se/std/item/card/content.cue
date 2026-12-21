// The card template, se-std/item/card (SET1.4, W1, W3): a work package as the plan cuts it, with its group's values
// filled in. It specializes se-std/item: it adds fields and only narrows the fields of its parent.

template: {name: "item/card", version: "1.0.0", ancestry: ["se-std/item"], home: "front-matter"}

// Card is the open shape that a child embeds; #Card is the closed template.
Card: {
	Item

	// The kind of work.
	kind!: "spike" | "enabler" | "feature" | "port" | "tool" | "page" | "content"
	// The requirement facets and decisions it delivers.
	serves!: [...string] & [_, ...]
	// The work packages whose output it uses.
	in!: [...string]
	// One process sentence, about 10 words.
	do!: string & !=""
	// What it delivers, in a few words.
	out!: string & !=""
	// The files or folders it owns.
	where!: [...string] & [_, ...]
	// The checks that show it, as short phrases.
	test!: string & !=""
	// The standard names it writes or answers.
	names?: [...string]
	// A source and what to look for in it.
	refs?: [...string]
	// Inherited open points.
	open?: [...string]
	// Boilerplate that merges under the plan bless (F56.g).
	trivial?: bool
	// The element, from the group unless the card sets it.
	element?: string
	// Who reviews it, from the group unless the card sets it.
	review?: "person" | "agent"
	// The phase, from the group unless the card sets it.
	phase?: string
	// The agent's own guess of the build minutes (DEC-U50). A card without it is an error (DEC-U68).
	estimate_min!: int & >0
}

#Card: Card
