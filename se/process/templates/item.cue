// The first item templates (F44.a, DEC-8a). Items stay Markdown with YAML front matter (C10).
// A child names its parent with @extends(Parent) and writes only what it changes. A field the child writes
// replaces the parent's field of the same name (PS2.1).
package templates

// #Item is the base template. Each item a person reviews has these fields.
#Item: {
	// The ID of the item, for example F43 or SP2.
	id!: string & =~"^[A-Z]+[0-9]+(\\.[a-z0-9]+)?$"
	// A short title in sentence case.
	title!: string & !=""
	// Where the item is in its life.
	status: "draft" | "review" | "done" | *"draft"
	// The template of this item: its name ("requirement"), or name@version once work on it started and froze the
	// version (F44.b). SE checks the item against it (PS2.2).
	template?: string
	// Free tags that pick guidance (DEC-6e).
	tags?: [...string]
}

// #Requirement is an item that states what SE must do.
#Requirement: {
	@extends(Item)

	// A requirement ID starts with F, Q, C or IF.
	id: =~"^(F|Q|C|IF)[0-9]+"
	// How the requirement is verified.
	verification!: "test" | "inspection" | "demonstration" | "analysis"
	// Why the requirement exists.
	rationale?: string
	// Requirements are never in draft once they have a verification.
	status: "review" | "done"
}

// #SIPOC is a nested template: it appears inside a step.
#SIPOC: {
	// Who supplies the inputs.
	suppliers: [...string] & [_, ...]
	// What the step takes.
	inputs: [...string]
	// One line on what the step does.
	process: string & !=""
	// What the step makes.
	outputs: [...string] & [_, ...]
	// Who takes the outputs.
	customers: [...string]
}

// #StepItem is an item that describes a step, with a SIPOC nested in it.
#StepItem: {
	@extends(Item)
	id: =~"^S[0-9]+"
	// The SIPOC of the step.
	sipoc!: #SIPOC
	// The owner role of the step.
	role!: "designer" | "builder" | "reviewer"
}
