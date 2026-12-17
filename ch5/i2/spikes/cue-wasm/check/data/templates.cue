// Templates for items (F44.a, DEC-8a). Items stay Markdown with YAML front matter (C10).
package model

// #Item is the base template. Each item a person reviews has these fields.
#Item: {
	// The ID of the item, for example F43 or SP2.
	id: string & =~"^[A-Z]+[0-9]+(\\.[a-z0-9]+)?$"
	// A short title in sentence case.
	title: string & !=""
	// Where the item is in its life.
	status: "draft" | "review" | "done" | *"draft"
	// The template version this item was frozen on (F44.b).
	template?: string
	// Free tags that pick guidance (DEC-6e).
	tags?: [...string]
}

// #Requirement derives from #Item and states only its differences. It embeds #Item: "#Item & {...}"
// with a new field fails, since #Item is closed.
#Requirement: {
	#Item
	// A requirement ID starts with F, Q, C or IF.
	id: =~"^(F|Q|C|IF)[0-9]+"
	// How the requirement is verified.
	verification: "test" | "inspection" | "demonstration" | "analysis"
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
	#Item
	id: =~"^S[0-9]+"
	// The SIPOC of the step.
	sipoc: #SIPOC
	// The owner role of the step.
	role: "designer" | "builder" | "reviewer"
}
