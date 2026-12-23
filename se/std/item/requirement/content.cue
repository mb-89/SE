// The requirement template, se-std/item/requirement (PS2.7, SET1.5; F44.d, DEC-U65): one item per requirement, its
// facets inside it. The rules between two facets (the letters follow each other, a lettered facet has a name and a text)
// are in se/internal/items/facets.go.

template: {name: "item/requirement", version: "1.0.0", ancestry: ["se-std/item"], home: "front-matter"}

// Requirement is an item that states what SE must do: one file per requirement (F44.c).
Requirement: {
	Item

	// A requirement ID: F, Q, C or IF and a number. A facet adds its letter (F31.a); the file has no letter.
	id: =~"^(F|Q|C|IF)[0-9]+$" & string & =~"^[A-Z]+[0-9]+(\\.[a-z0-9]+)?$"
	// Requirements are never in draft: they have passed the gate of chapter 3.
	status: "review" | "done"
	// The requirement in one sentence, the lead before its facets: "SE shall check every item against its template".
	statement!: string & !=""
	// The kind of requirement.
	kind!: "functional" | "interface" | "constraint" | "quality"
	// The ISO 25010 qualities it touches, as "characteristic: sub-characteristic", for example
	// "performance: time behaviour".
	qualities?: [...string & !=""]
	// The life cycle phases where it applies (chapter 3.1), each in quotes: "5a", "6".
	phases!: [...#Phase] & [_, ...]
	// The units the trace counts. Each facet has a letter; a requirement with one sentence has one facet without
	// a letter. Letters are unique and in order (a, b, c, ...).
	facets!: [...#Facet] & [_, ...]
	// Why the requirement exists, in one sentence.
	why!: string & !=""
	// What it comes from: the IDs of use cases, stories and entries of the RAID register, and the names of value
	// propositions; the main one first. The word "every" says that it holds for every issue.
	traces!: [...string & !=""] & [_, ...]
	// Set where the requirement waits: nothing serves it until the mark goes.
	state?: "backlogged"
	// What it adds, in a few words.
	adds?: string & !=""
}

#Requirement: Requirement

// #Facet is one unit of a requirement: what it states and how it is verified.
#Facet: {
	// The letter; its unit ID is the requirement's ID, a dot and the letter. No letter on a single facet.
	letter?: string & =~"^[a-z]$"
	// Its short name, for example "Design". Written with a letter.
	name?: string & !=""
	// What the facet states. Written with a letter.
	text?: string & !=""
	// What this facet comes from, where that differs from the requirement.
	traces?: [...string & !=""] & [_, ...]
	// Set where this facet waits, and the others do not.
	state?: "backlogged"
	// How the unit is verified.
	verification!: #Verification
}

// #Verification says how a unit is verified and when it passes.
#Verification: {
	// The methods, one or more.
	methods!: [#Method, ...#Method]
	// When it passes: the sentence of the trace (6.5), for example "Test: a wrong type, an unknown field and a
	// missing required field give three errors".
	pass!: string & !=""
}

// #Method is a verification method.
#Method: "test" | "inspection" | "demonstration" | "analysis"

// #Phase is a life cycle phase of chapter 3.1.
#Phase: "1" | "2" | "3" | "4" | "5a" | "5b" | "6" | "7" | "8"
