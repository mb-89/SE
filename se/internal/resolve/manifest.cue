// The schema of a module's declaration, module.yaml (MSG1.5, DEC-U57): #Module. The refusals of a declaration that breaks
// a rule come from here (module.go). The remedy of a rule is the attribute @remedy on its field; a refusal takes the remedy
// of the nearest field on its path that has one. module.go gives #MessageType, the message types of the catalog. That the
// schema of a parameter is a CUE expression with a default is a rule of schema.go. testdata/example.yaml shows every field.
package resolve

import (
	"list"
	"strings"
	"struct"
)

// The forms of the names a declaration uses.
#ID:      =~"^[a-z][a-z0-9-]*$"
#Key:     =~"^[a-z][a-z0-9-]*(\\.[a-z0-9][a-z0-9_-]*)*$"
#Command: =~"^[a-z][a-z0-9-]*( [a-z][a-z0-9-]*)*$"
#Request: =~"^[a-z][a-z0-9-]*/[a-z][a-z0-9-]*$"
#Short:   =~"^[a-z]{2,5}$"
#Text:    string & =~"[^\\s\\p{Z}]" // a no-break space is no text

#Module: {
	template!:   "manifest/1" @remedy("write template: manifest/1")
	element!:    #ID          @remedy("write element as a module's name (a-z, 0-9, -)")
	// The prefix of all that the module registers: chk of chk-048. No other module has it.
	short!:      #Short @remedy("write short as 2 to 5 letters (a-z) that no other module has")
	commands?:   [...#Cmd]
	parameters?: [...#Parameter]
	sentinel?:   [...#Rule]
	// The register of the module: each error that it gives and each rule that it checks. A number that was used is never given
	// again: gone holds the numbers of the entries that went.
	errors?: [...#Error & {id!: =~"^\(short)-" @remedy("write id as <short>-<number>, with the short name of this module")}]
	gone?:   [...int & >=1]
	// The first number of the module, where another module used the ones below it with the same prefix.
	from?: int & >=1 @remedy("give from the first number of the module")
	help?:       [...#Entry]

	// The module's place in the wiring (MOD1.2).
	title?:   string
	note?:    string
	io?: {[string]: #Text} // Go reads the list of a module from before too (Things)
	proof?:   [...string]
	outside?: {[string]: #Outside}
	ports?:   {[#ID]: #Port} @remedy("write each port's local name as a-z, 0-9, -")
	// What the module stores and where it leads (MOD1.5), and its code folders (MOD1.8).
	owns?:      [...#Own]
	code?:      [...string]
	door?:      #Door
	// Its hook duties and agent files (MOD1.7), and whether it has a part (MOD1.9.2).
	hooks?:  [...#Hook]
	agents?: [...string]
	part?:   bool
	// The names of its parts that run in a program of their own each.
	apart?: [...string]
	// The places whose commands it offers, so that it may ask their requests (MOD1.15).
	shows?: [..."shell" | "session" | "tool"]

	// Each command is declared once, each error, and each setting key: a parameter's key or guard. and a rule's name.
	"command names": list.UniqueItems() & [for c in *commands | [] {c.name}]                                                                @remedy("declare each command once")
	"error IDs":     list.UniqueItems() & [for e in *errors | [] {e.id}]                                                                    @remedy("declare each error once")
	"error names":   list.UniqueItems() & [for e in *errors | [] {e.name}]                                                                  @remedy("give each error a name of its own")
	"setting keys":  list.UniqueItems() & list.Concat([[for p in *parameters | [] {p.key}], [for r in *sentinel | [] {"guard.\(r.name)"}]]) @remedy("declare each parameter key and sentinel rule once")
}

#Cmd: {
	name!:    #Command @remedy("write name as the words after se, in lower case")
	purpose!: #Text    @remedy("give purpose a text")
	help?:    string
	places!: struct.MinFields(1) & {
		shell?:   #Text @remedy("say what the command does in the shell")
		session?: #Text @remedy("say what the command does in a session")
		tool?:    #Text @remedy("say what the command does as the agent's tool")
	} @remedy("give at least one place, and only the places shell, session and tool")
	request?:  #Request @remedy("write request as a standard name of contracts.cue, like cfg/set; a session command that runs without the agent gives the request it sends, or sets needs-agent: true when it needs the agent")
	inputs?:   [...#Input]
	words?:    #Text @remedy("give words the usage of the command after its name")
	replaces?: [...string]
	"by-hand"?: close({"refused-by"!: [#Key, ...#Key]}) | close({free!: #Text}) @remedy("give by-hand the sentinel rules that refuse the act (refused-by), or say why none is refused (free)")
	needs?:    [...string]
	// A reserved condition names only inputs the command declares, and at least one.
	reserved?:                   [...struct.MinFields(1) & {for i in *inputs | [] {(i.name)?: string}}] @remedy("name the inputs the command declares and the values that make the command a reserved act")
	"needs-agent"~(needsAgent)?: bool
	"input names":               list.UniqueItems() & [for i in *inputs | [] {i.name}]                  @remedy("declare each input once")

	// A command that reads its words itself (RG1.8) is of the shell alone: no input says what they are, no request takes them.
	if words != _|_ {
		"words alone": 0 & len([if request != _|_ {1}, if inputs != _|_ {1}, if places.session != _|_ {1}, if places.tool != _|_ {1}]) @remedy("give a command with words the place shell only, no inputs and no request")
	}

	// AB6 T1: a command that needs the agent goes through the agent, so it has a session place; a session command
	// that runs without the agent sends a request.
	if places.session == _|_ {
		"needs-agent"?: false @remedy("remove needs-agent, or declare the place session; only a typed /se: command goes through the agent")
	}
	if places.session != _|_ if (*needsAgent | false) == false {
		request!: _
	}
}

#Input: {
	name!:       #ID   @remedy("write name as a flag name (a-z, 0-9, -)")
	help!:       #Text @remedy("give help a text")
	required?:   bool
	positional?: bool
	path?:       bool // the text names a file: a command takes it from the folder where it runs
	type!:    "text" | "bool" | "int" | "number" | "list" | "any" @remedy("give one of text, bool, int, number, list, any")
	values?:  [...string]
	default?: _                                                   @remedy("give a default of the declared type, and one of values where values are given")
	if type == "text" {default?: string}
	if path != _|_ if path {type: "text" @remedy("give an input that names a file the type text")}
	if type == "bool" {default?: bool}
	if type == "int" {default?: int}
	if type == "number" {default?: number}
	if type == "list" {default?: [...]}
	if values != _|_ if len(values) > 0 {
		if type == "text" {default?: or(values)}
		if type != "text" if default != _|_ {
			"default in values": "\(default)" & or(values) @remedy("give a default of the declared type, and one of values where values are given")
		}
	}
}

#Parameter: {
	key!:    #Key & !~"^guard\\." @remedy("write key as words joined by dots, like workers.cap; a guard goes under sentinel, without guard.")
	schema!: string               @remedy("give the schema as one CUE expression with a * default, like int & >=1 & <=120 | *5")
	help!:   #Text                @remedy("give help a text")
	core?:   bool
	// It counts for the project only: a chat cannot set it.
	project?: bool
}

// #Rule is a sentinel rule. A rule without level has block (manifest.go).
#Rule: {
	name!: #Key & !~"^guard\\."      @remedy("write name as words joined by dots, like git.force-push; leave out guard., the setting key adds it")
	help!: #Text                     @remedy("give help a text")
	level?: "block" | "off" | "warn" @remedy("give level off, warn or block, or leave it out for block")
	match?:  [...#Pattern]
	writes?: [...#Pattern]
	// The rule that held the patterns of this one before (PartOf in manifest.go).
	"part-of"?: #Key
	expectation!: #Text @remedy("give expectation a text")
	remedy!:      #Text @remedy("give remedy a text")
	// What the rule has instead in a project that se-flow manages (state.Flow).
	flow?: {
		level?: "block" | "off" | "warn" @remedy("give level off, warn or block, or leave it out for block")
		expectation!: #Text @remedy("give expectation a text")
		remedy!:      #Text @remedy("give remedy a text")
	}
}

// #Error is an entry of the register (ER1.7): an error that stops what was asked, or a rule whose finding stands until
// somebody corrects it. The person sees the id and the text; the code says the name.
#Error: {
	id!:          =~"^[a-z]{2,5}-[0-9]{3}$"            @remedy("write id as <short>-<number>, three digits, the next one that no entry had")
	name!:        =~"^[a-z0-9-]+(\\.[a-z0-9-]+)+$" @remedy("write name as <what>.<which> (a-z, 0-9, -): it is the name of the constant in the code")
	description!: #Text                              @remedy("give description a text")
	remedy!:      #Text                              @remedy("give remedy a text")
	// The level that it has until the person sets rule.<id>.level.
	level!: "info" | "warning" | "error" | "critical" @remedy("write level: info, warning, error or critical")
	// Why nobody can turn it down: what was asked cannot go on. Without it, the person sets the level.
	fixed?: #Text @remedy("say why the level is fixed, or leave fixed out")
	// What a rule expects, in one sentence, for its findings.
	expects?: #Text @remedy("give expects a text")
	// The ID that it had in the settings before. A setting with it is refused, and the refusal names the new one.
	was?: #Text @remedy("give was the old ID")
}

#Pattern: {
	pattern!: #Text @remedy("give pattern a text")
	cause!:   #Text @remedy("give cause a text")
	remedy?:  string
	edits?:   bool
}

// #Entry is a help entry. A command, a parameter and a sentinel rule have their entry already.
#Entry: {
	topic!: #Text                     @remedy("give topic a text")
	kind!:  "term" | "topic" | "rule" @remedy("give kind term, topic or rule; a command, a parameter and a sentinel rule have their entry already")
	text!:  #Text                     @remedy("give text a text")
	see?:   [...string]
}

#Outside: {
	what?:    string
	nodoor?:  string
}

// #Port is a port: out and in on values, answer and call on requests, each type a message type of the catalog. Only
// a reader names the fields it relies on.
#Port: {
	port!:     =~"^\\s*((out|in)\\s+\\S+|(answer|call)\\s+\\S+\\s+\\S+)\\s*$" @remedy("write \"out <type>\", \"in <type>\", \"answer <asks> <answers>\" or \"call <asks> <answers>\"")
	name!:     [...string] & [_, ...]                        @remedy("give the port its standard name of the catalog")
	relies?:   [...string]
	optional?: bool
	if port !~ "^\\s*in\\s" {
		relies?: [] @remedy("only a reader port names the fields it relies on; remove relies")
	}
	"message types": [for i, t in strings.Fields(port) if i > 0 {#MessageType & t}] @remedy("name a message type of contracts.cue")
}

#Own: {
	path?:   string
	format?: string
	local?:  bool
	items?:  bool
	remedy?: string
}

#Door: {
	leads?: [...string]
	git?:   {[string]: string}
}

#Hook: {
	event?:   string
	matcher?: string
	command?: string
	door?:    bool
}
