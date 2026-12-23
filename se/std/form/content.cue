// The base of the forms, se-std/form (TPL1): the output of a step, one template for each. The comment of a field is the
// question that it answers. The gate keeps the name, the version and the history of a document, so no field repeats them.
//
// A rule across rows or fields stands in the hidden field _rules, by its text: at is the place that it is about, and
// holds says whether it holds. The gate judges the rules of a complete document.

template: {name: "form", version: "1.0.0", ancestry: []}

// A text that is not empty and holds no <placeholder> of a draft.
#Text: string & !="" & !~"<[a-z][^<>]*>"

#Texts: [_, ...] & [...#Text]

// The ID of an item, such as V1 or F43.a.
#Ref: =~"^[A-Z]+[0-9]+(\\.[a-z0-9]+)?$"

#Refs: [_, ...] & [...#Ref]

// Form is the open shape that a child embeds; #Form is the closed template.
Form: {
	// What is it about?
	title!: #Text
	_rules: {...}
}

#Form: Form
