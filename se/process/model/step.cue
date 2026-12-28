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
	// The paths the step owns; a path that ends in "/" is a folder, and "*.<ext>" each file with that ending at the top.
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
	// What the outputs must say. The step is green only when they say it; else a finding names what is missing.
	// "{}" and "x" say nothing.
	holds: [...#Hold]
	// The step model of the board (PS1.3): how to do the step. Its rows are the use's values, not its definition.
	model?: #StepModel
}

// #Hold is one thing that the output of a step must say (the type Hold of contracts.cue).
#Hold: close({
	// An owned file, or an owned folder: every text file in it counts.
	in!: string & !=""
	// The headings, of any level, each with what stands below it.
	sections?: [...#Named]
	// The lines "<name>: <value>".
	lines?: [...#Named]
	// The items the output defines, such as R1 and R2: each starts a line and has each label ("Check: ...") with
	// words after it. results: each item has "Result: pass"; "Result: fail" stops the step; "Result: open" is a check that
	// only the person can do.
	items?: close({prefix!: =~"^[A-Z]+$", says!: string & !="", labels?: [...#Named], results?: bool})
	// The items of another file or folder that this output names, each at least once: the trace.
	names?: [...close({prefix!: =~"^[A-Z]+$", from!: string & !=""})]
	// The step may be left out: a line "Skipped: <why>" stands for the output (the skip row of the step model). A hold whose
	// items answer those of names may be left out only where there is none to answer; then it needs no line.
	skip?: bool
	// The line "Verdict: passed", with who gave it; "Verdict: failed" stops the step.
	verdict?: bool
	// The test command of the project must fail (red) or pass (green) when the step ends; command is the file that
	// names it, in a line "Test command: ...".
	tests?:   "fail" | "pass"
	command?: string & !=""
})

// #Named is a part with a name. short: an id, a name or a number is enough for its value.
#Named: close({name!: string & !="", says!: string & !="", short?: bool, example?: bool})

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

// The Passes-when list of each chapter, keyed by its number: what its gate asks for. It stands beside the steps of the chapter.
passes: [=~"^[0-9]+$"]: [string & !="", ...string & !=""]

// The uses, keyed by the use's id.
uses: [string]: #StepDef

// The form that a step makes its file from, by the use's id: the name of a template of se-std ("form/modules"). A complete
// form says what the holds of its step ask in headings and items. A step with a file from before the forms goes on with it.
forms: [string]: string & !=""

// Each input names a use, or is a path (it holds a "/"). An unknown input is an undefined field of _useIDs, reported at
// its use (PS1.3 C9).
_useIDs: close({for id, _ in uses {(id): true}})
uses: [string]~(ID,_): _inputs: {for i in uses[ID].inputs if !(i =~ "/") {
	(i): _useIDs[i]
}}

// #Code are the paths of a project's code: src/, the files that tools and people look for at the top, and a program at the
// top (*.py is each such file there, not below). A data file at the top is no code: it may be the person's own.
#Code: ["src/", "README.md", "LICENSE", "Makefile", "go.mod", "go.sum", "package.json", "package-lock.json",
	"tsconfig.json", "pyproject.toml", "requirements.txt", "Cargo.toml", "Cargo.lock",
	"*.py", "*.js", "*.mjs", "*.ts", "*.go", "*.rs", "*.rb", "*.sh", "*.ps1", "*.html", "*.css"]
