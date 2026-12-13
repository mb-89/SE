// kind! marks a field the item must write. A derived template that fixes the value writes kind! again: a plain
// "kind: x" in the template satisfies the parent's kind! itself.
// The front matter halves of three quack5 schemas (spec/schemas/design_input, design_output, failure), in CUE.
// The body halves (sections, headings, grammar) have no CUE form; see the note.
package quack5

// #Note is what every quack5 note has.
#Note: {
	// The schema this note is minted from.
	kind!: string @link()
}

// #DesignInput is the design input note.
#DesignInput: {
	#Note
	kind!: "design_input"
}

// #DesignOutput is the design output note.
#DesignOutput: {
	#Note
	kind!: "design_output"
	// The design inputs this note refines, one link per entry.
	refines?: [...string] @link()
}

// #Failure is the failure note.
#Failure: {
	#Note
	kind!: "failure"
	// The level the failure raises at, off the log ladder.
	level: "debug" | "info" | "warn" | "error" | "fatal"
	// One remedy a line, each a thing the reader does next, and one at least.
	remedies: [string, ...string]
	// The verb line the engine runs when the failure fires, after ./RUNME.sh.
	reaction?: string
	// The event the sentinel fires the failure on, its pattern and its quiet span in minutes.
	watch?: {
		pattern: string
		quiet:   int & >=0
	}
}
