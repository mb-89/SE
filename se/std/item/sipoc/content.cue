// The SIPOC template, se-std/item/sipoc (SET1.5): it appears inside a step.

template: {name: "item/sipoc", version: "1.0.0", ancestry: [], home: "front-matter"}

// SIPOC is a nested template: it appears inside a step.
SIPOC: {
	// Who supplies the inputs.
	suppliers!: [...string] & [_, ...]
	// What the step takes.
	inputs: [...string]
	// One line on what the step does.
	process!: string & !=""
	// What the step makes.
	outputs!: [...string] & [_, ...]
	// Who takes the outputs.
	customers: [...string]
}

#SIPOC: SIPOC
