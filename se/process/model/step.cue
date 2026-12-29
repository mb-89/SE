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
	// The step model (PS1.3): how to do the step. Its rows are the use's values, not its definition.
	model?: #StepModel
}

// #Hold is one thing that the output of a step must say (the type Hold of contracts.cue). "{project}" in a text of a hold is the name
// of the project.
#Hold: close({
	// An owned file, or an owned folder: every text file in it counts.
	in!: string & !=""
	// The headings, of any level, each with what stands below it.
	sections?: [...#Named]
	// The lines "<name>: <value>".
	lines?: [...#Named]
	// The items the output defines, such as R1 and R2: each starts a line and has each label ("Check: ...") with
	// words after it. results: each item has "Result: pass"; "Result: fail" stops the step; "Result: open" is a check that
	// only the person can do. one_of: each item has one of these words. optional: there may be no such item.
	// saved: an item that lacks one of these is an error as soon as it is saved, and not only at the end of the step.
	items?: close({prefix!: =~"^[A-Z]+$", says!: string & !="", labels?: [...#Named], results?: bool, one_of?: [string & !="", ...string & !=""], optional?: bool, saved?: bool})
	// The items that have a file each in this folder, such as W3.md. An item is there when its file is, whatever a text says. parts: the headings of
	// each file. of: the folder whose files say which items there are. after: only those with a file there are due. done: those with a file there are
	// finished; one: beside them only one more is due. later: the items in the backlog, on lines "W3: <why>" below the heading after "#". order: the text
	// that names the items in their order. last: those
	// named below the heading after "#" are due when no other is left. bare: an item whose file in of says none below each of these headings has no
	// code: "none" is an answer for its parts with bare, and while no other is built the tests of the code are not asked for.
	files?: close({prefix!: =~"^[A-Z]+$", says!: string & !="", parts!: [...#Named], of?: string & !="", after?: string & !="", done?: string & !="", one?: bool, later?: string & !="", order?: string & !="", last?: string & !="", bare?: [string & !="", ...string & !=""]})
	// The items of another file or folder that this output names, each at least once: the trace. One that the output also names counts too. files: each has a file of its
	// own in the folder from. below: the heading below which it is named; later: the one below which
	// a line "W3: <why>" puts it into the backlog instead.
	names?: [...close({prefix!: =~"^[A-Z]+$", from!: string & !="", also?: string & !="", files?: bool, below?: string & !="", later?: string & !=""})]
	// Items that are known by their names, not by an ID: each a heading or a list item with a name, and each of the labels below it.
	// number is the word that stands with a number before the name of each, as in "Story 7".
	named?: close({says!: string & !="", number?: string & !="", labels!: [#Named, ...#Named]})
	// The items of another output that are known by their names, each named here at least once; by is the first label of such an item.
	titles?: [...close({by!: string & !="", from!: string & !="", also?: string & !=""})]
	// A Markdown table with these rows and columns, by the start of their names, and with a mark in one of its cells.
	table?: close({says!: string & !="", rows!: [string & !="", ...string & !=""], columns!: [string & !="", ...string & !=""], settled?: string & !=""})
	// The entries of the RAID register, docs/raid.md, that the output names by their IDs: at least one for each prefix that is not optional. Each entry
	// that it names stands there with a probability, an impact and where it comes from.
	register?: [...close({prefix!: =~"^[A-Z]+$", says!: string & !="", optional?: bool, high?: bool, none?: bool})]
	// The rules that let the output go, each as the condition that must hold. A line "Skipped: ..." stands for the output only
	// when it holds the words of one of them, and why it holds here. No rule: the output cannot be left out.
	skip?: [string & !="", ...string & !=""]
	// The rules that let a part of the output go: a line "Skipped: ..." in that part, in the same form. The rest is asked for.
	skip_part?: [...close({part!: string & !="", rule!: string & !="", sections?: [string & !="", ...string & !=""]})]
	// Each item of names stands on a line of the section with an item of by. A line that has an item of not instead jumps over them, and
	// is refused.
	through?: close({section!: string & !="", by!: [...close({prefix!: =~"^[A-Z]+$", from!: string & !=""})], not!: close({prefix!: =~"^[A-Z]+$", from!: string & !=""})})
	// The items answer those of names: where there is none to answer, nothing is asked.
	if_any?: bool
	// What the person decides in this step.
	person?: [string & !="", ...string & !=""]
	// The line of the output that says whether the person is asked: "none" there asks nobody.
	person_if?: string & !=""
	// A question on the process itself that the person has not answered: SE shows it and asks for nothing.
	open?: [string & !="", ...string & !=""]
	// A report of findings, with its listed fixes and its open points. The person gives the verdict on it.
	verdict?: bool
	// The test command of the project must fail (red) or pass (green) when the step ends; command is the file that
	// names it, in a line "Test command: ...".
	tests?:   "fail" | "pass"
	command?: string & !=""
	// Where an item of the folder of is in the backlog, on a line "W3: <why>" below the heading after "#" of later, the test command of the file
	// command counts in place of the other one: when the line names there says which such items' tests it leaves out. With every item there nothing is run.
	but?: close({prefix!: =~"^[A-Z]+$", of!: string & !="", later!: string & !="", command!: string & !="", names!: string & !=""})
})

// #Named is a part with a name. short: an id, a name or a number is enough for its value. facets: it names each facet a, b, c that
// its item has. register: each ID in it stands in the RAID register, whole. table: in an
// item known by its name, a table with two columns stands for it. one_of: it has one of these words, or one that begins so. none: "none"
// is an answer.
#Named: close({name!: string & !="", says!: string & !="", short?: bool, example?: bool, facets?: bool, register?: bool, table?: bool,
	one_of?: [string & !="", ...string & !=""], none?: bool, commit?: bool, two?: bool, bare?: bool,
	// none_if: none is an answer only while the output from defines less than two items of the prefix; with per, less than two that have the same
	// value of that label; with one, no item at all.
	none_if?: close({prefix!: =~"^[A-Z]+$", from!: string & !="", per?: string & !="", one?: bool}),
	// fresh: somebody with a fresh context did it, and this is all that they get. A line "Fresh context: yes, ..." below the heading says so.
	// Where nobody could be started, "Fresh context: no, <why>" ends the step, and the gate of its chapter tells the person.
	fresh?: string & !=""})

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
