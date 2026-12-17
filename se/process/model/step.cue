// The shape of every step (PS1.1, F43, DEC-6a): a step is defined once and used with parameters.
package model

// #StepDef is the shape every step definition has.
#StepDef: {
	// The parameters a use may set. Each step closes them itself, and names `with: #params` again.
	#params: {...}
	with:    #params
	// A gate closes a chapter; any other step is a step.
	kind: *"step" | "gate"
	// The name a person reads beside the use's id.
	name: string | *""
	// Tags pick guidance (DEC-6e). A set, not a list: a derived step adds tags by unification.
	tags: [string]: true
	// The paths the step owns; a path that ends in "/" is a folder.
	owns: [...string]
	// The uses or paths the step takes.
	inputs: [...string]
	// A repeatable step is never done for good.
	repeatable: bool | *false
	// The old ids of the step (C42).
	renamed_from: [...string]
	// The template of the step's outputs: the name of a template of the project ("requirement"). SE checks
	// that each output item of a finished step has it (PS2.2); "" for no check.
	template: string | *""
	// The step model of the board (PS1.3): how to do the step. Its rows are the use's values, not its definition.
	model?: #StepModel
}

// #StepModel holds a step model's rows, each as its lines. Every row but skip has at least one line.
#StepModel: close({
	suppliers: [string, ...string]
	inputs:    [string, ...string]
	process:   [string, ...string]
	outputs:   [string, ...string]
	customers: [string, ...string]
	enablers:  [string, ...string]
	why:       [string, ...string]
	skip?:     [string, ...string]
})

// #Step is a step with no parameters: a use sets its fields itself.
#Step: #StepDef & {
	#params: close({})
	with:    #params
}

// The uses, keyed by the use's id.
uses: [string]: #StepDef

// Each input names a use, or is a path (it holds a "/"). An unknown input is an undefined field of _useIDs, reported at
// its use (PS1.3 C9).
_useIDs: close({for id, _ in uses {(id): true}})
uses: [string]~(ID,_): _inputs: {for i in uses[ID].inputs if !(i =~ "/") {
	// NOTE(cue-fix): the spread operator below may not be needed: it only matters
	// if the value is a closed struct, or closes a nested struct at a path which
	// the enclosing struct also declares.
	(i): _useIDs[i]...
}}
