// The form se-std/form/function-structure (TPL1.16): what goes in, what comes out and what is kept. It names no technology.

import "list"

template: {name: "form/function-structure", version: "1.0.0", ancestry: ["se-std/form"], steps: ["4.1"]}

FunctionStructure: {
	Form
	functions!: [_, ...] & [...close({
		name!: #Text
		// What goes in?
		in!: #Text
		// What comes out?
		out!: #Text
		// Which requirements does it serve?
		serves!: #Refs
	})]
	// What is kept? An empty list says nothing.
	stores!: [...close({
		name!:  #Text
		holds!: #Text
		// Which functions read it?
		read_by!: [_, ...] & [...or(_names)]
	})]
	_names: [for f in functions {f.name}]
	_rules: "each function stands there once": {at: "/functions", holds: list.UniqueItems(_names)}
}

#FunctionStructure: FunctionStructure
