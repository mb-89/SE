// The template of a step, se-std/item/stepitem (SET1.5), with a SIPOC nested in it. The form of
// the ID of an item stands beside that of a step, for a child only narrows.

template: {name: "item/stepitem", version: "1.0.0", ancestry: ["se-std/item"], uses: ["se-std/item/sipoc"], home: "front-matter"}

// StepItem is an item that describes a step, with a SIPOC nested in it.
StepItem: {
	Item

	// The ID of the step: S and a number.
	id: =~"^S[0-9]+" & string & =~"^[A-Z]+[0-9]+(\\.[a-z0-9]+)?$"
	// The SIPOC of the step.
	sipoc!: #SIPOC
	// The owner role of the step.
	role!: "designer" | "builder" | "reviewer"
}

#StepItem: StepItem
