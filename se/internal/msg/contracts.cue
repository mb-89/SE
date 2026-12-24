// 6.3 Contracts between elements, as CUE assume-guarantee contracts (contract-language-research.md, DEC-U34).
// This package replaces names.yaml and types.yaml. With the contract.cue of each module it is the one source (MSG2): SE embeds them, generates
// its Go types from it (`go generate ./internal/msg`, cue exp gengotypes, steered by the @go attributes) and checks
// every message it receives with them (MSG1.4). No JSON copy is kept.
// The source is in definitions (#types, #requests, #values); the regular fields at the end are the concrete
// view that the export writes. `does` and `holds` are text for people; no test reads them.
//
// A name is a hub subject. A value has one writer and any number of readers; a request has any number of
// callers and one responder (DEC-U16). The hub stamps `at` on every message; examples leave it out.
// A request with `reserved: true` is a reserved act (F64) for each ask that meets `act`.
// This file holds what the modules share (MOD1.4): the message types and the shapes. The meaning and the types of a name are in contract.cue in
// the folder of the module that answers or writes it, and its examples, error cases and story lists in examples.cue there; examples.cue here
// holds their shape. go run ./tests/contracts/write contracts.md makes a page from them.
package msg

// ---------------------------------------------------------------------------------------------------------------
// The 15 message types (MSG1). Every message carries `type`, `v`, `at` and `source`. A reader refuses a newer
// major version with cause, expectation and remedy (MSG1 D2).

#Stamp: {type: string, v: 1 @go(,type=int), at?: string, source?: string}

#Text: string & !="" @go(-)

#Session: {
	#Stamp...
	type:     "session"
	event:    "start" | "resume" | "compaction" | "end"
	session:  #Text @go(,type=string)
	role:     "main" | "worker"
	package?: #Text @go(,type=string)
	harness:  #Text @go(,type=string)
}

#Action: {
	#Stamp...
	type:   "action"
	actor:  "person" | "agent" | "worker"
	via:    "hook" | "acp" | "shell" | "page" | "typed"
	tool:   #Text @go(,type=string)
	args:   [...string]
	paths:  [...string]
	cwd?:   #Text @go(,type=string) // the folder the tool runs in
	act?:   #Text @go(,type=string)
	proof?: "page button" | "shell prompt" | "typed command"
	session?: #Text @go(,type=string) // the chat the action comes from
	text?:  string @go(,type=string) // the file of paths as an edit will leave it: a rule at block can look before it is written
	words?: bool // an edit that leaves the data of a document as it is, and changes only the words around it
}

#Verdict: {
	#Stamp...
	type:        "verdict"
	allow:       bool
	cause:       string
	expectation: string
	remedy:      string
	reason:      string
	rule?:       #Text @go(,type=string)
	override?:   #Text @go(,type=string)
}

#Request: {
	#Stamp...
	type:     "request"
	kind:     #Text @go(,type=string)
	args:     {...}
	actor:    "person" | "agent" | "worker"
	proof?:   "page button" | "shell prompt" | "typed command"
	session?: #Text @go(,type=string)
}

#Answer: {
	#Stamp...
	type:         "answer"
	text:         string
	needs_person: bool       @go(NeedsPerson)
	link?:        #Text      @go(,type=string)
	choices?:     [...#Text] @go(,type=[]string)
	lines?:       [...#Text] @go(,type=[]string) // a list: one line per entry
}

#Finding: {
	#Stamp...
	type:        "finding"
	id:          #Text    @go(ID,type=string)
	rule:        #Text    @go(,type=string)
	severity:    "info" | "warning" | "error" | "critical"
	path?:       #Text    @go(,type=string)
	line?:       int & >0 @go(,type=int)
	step?:       #Text    @go(,type=string)
	cause:       #Text    @go(,type=string)
	expectation: #Text    @go(,type=string)
	remedy:      #Text    @go(,type=string)
	link:        #Text    @go(,type=string)
}

#Item: {
	#Stamp...
	type: "item"
	path: #Text @go(,type=string)
	// The template version, or "" for a file that names no template: every Markdown file is an item (IT3.2).
	template: string
	hash:     #Text @go(,type=string)
	fields:   {...}
	body:     string
}

#State: {
	#Stamp...
	type:   "state"
	kind:   "status" | "release" | "clock" | "files"
	values: {...}
}

#Settings: {
	#Stamp...
	type:   "settings"
	key:    #Text @go(,type=string)
	value:  _
	source: "default" | "project" | "session"
	by:     #Text @go(,type=string)
	why?:   #Text @go(,type=string)
	was?:   _      // the value before this change
	session?: #Text @go(,type=string) // the chat that a session value of settings/effective belongs to
}

#Step: {
	#Stamp...
	type: "step"
	id:   #Text @go(ID,type=string)
	kind: "step" | "gate"
	name?: #Text @go(,type=string) // what a person calls it, such as "User stories" (PG8)
	// A step carries no state, and SE writes none for a gate: the Work queue derives both (WQ1.1, DEC-6c, PS5.1) and writes
	// them in work/state. The rule per kind is in #types.
	state?:       "not ready" | "open" | "passed"
	inputs?:      [...#Text]        @go(,type=[]string)      // the ids of the steps it reads from
	owns?:        [...#Text]        @go(,type=[]string)      // its owned paths: files, or folders that end in /
	def_hash?:    #Text             @go(DefHash,type=string) // the hash of its expanded definition (PS1.1): out of date follows it (F43)
	repeatable?:   bool              // a repeatable step blocks no reader while it is not green (PS1.5)
	renamed_from?: [...#Text]        @go(RenamedFrom,type=[]string) // the old ids of a renamed step: it keeps their state (PS1.5)
	guidance:     [...string]
	tools:        [...string]
	// model: the step model of the board (PS1.3), each row as its lines; texts: the text of each note, by name (AB1.4)
	model?:       {[string]: [...string]} @go(,type=map[string][]string)
	texts?:       {[string]: #Text}       @go(,type=map[string]string)
	parameters:   {...}
	templates:    {[string]: #Text} @go(,type=map[string]string)
	open_points?: [...#OpenPoint]    @go(OpenPoints,type=[]OpenPoint) // of a gate: what its review left open (PS2.12)
	changes?:     [...#Text]        @go(,type=[]string)      // the change requests placed in this step
	fixes?:       [...#Text]        @go(,type=[]string)      // a gate passed with fixes: what the author repairs and logs; the note "round 8 verdict" says what follows
	holds?:       [...#Hold]        @go(,type=[]Hold)        // what its output must say: a step whose output does not say it is not green
}

// What a piece of work could not settle, in the one shape of the issues, the notes and the gates (PS2.12). Its table is in
// openpoint.go.
#OpenPoint: {
	id:          =~"^OP[0-9]+$" @go(ID,type=string)
	point:       #Text          @go(,type=string) // what it is
	problem:     #Text          @go(,type=string) // why it is a problem, for one who does not know the work
	needs:       "decision" | "mechanism" | "access" | "design" // a choice, a part that is not there, a right, or a right design
	why_not:     #Text                     @go(WhyNot,type=string) // who else must act
	proposal:    #Text                     @go(,type=string)       // what is done on a yes
	criticality: "high" | "medium" | "low"
	// Where it goes: an issue, a later chapter, the backlog, or the person, who still has to say it. None: nowhere yet.
	disposition?: =~"^(#[0-9]+|[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+#[0-9]+|chapter [0-9]+|backlog|person)$" @go(,type=string)
}

// One thing that the output of a step must say. A step whose output lacks it is not green, and a finding names it.
#Hold: {
	in:        #Text         @go(,type=string)      // an owned file, or an owned folder: every text file in it counts
	sections?: [...#Named]   @go(,type=[]Named)     // the headings, each with what stands below it
	lines?:    [...#Named]   @go(,type=[]Named)     // the lines "<name>: <value>"
	items?:    #HoldItems    @go(,type=*HoldItems)  // the items it defines: R1, R2
	names?:    [...#HoldRef] @go(,type=[]HoldRef)   // the items of another file that it names, each at least once
	skip?:     bool                                 // a line "Skipped: <why>" stands for the whole output
	verdict?:  bool                                 // a line "Verdict: passed", "passed with fixes" or "failed": the proposal of the reviewer (PS5.2)
	tests?:    "fail" | "pass"                      // what the project's test command must do at the end of the step
	command?:  #Text         @go(,type=string)      // the file that names the test command, in a line "Test command: ..."
}

#Named: {
	name: #Text @go(,type=string)
	says: #Text @go(,type=string)
	short?: bool // an id, a name or a number is enough
	example?: bool // it must hold a concrete example: an input and the output you expect
}

#HoldItems: {
	prefix:  =~"^[A-Z]+$" @go(,type=string)
	says:    #Text        @go(,type=string)
	labels?: [...#Named]  @go(,type=[]Named) // each item has the words "<name>: ..."
	results?: bool                          // each item has "Result: pass"; "Result: fail" stops the step
}

#HoldRef: {
	prefix: =~"^[A-Z]+$" @go(,type=string)
	from:   #Text        @go(,type=string)
}

#Trace: {
	#Stamp...
	type:     "trace"
	links:    {[string]: [...#Text]} @go(,type=map[string][]string)
	orphans:  [...#Text]             @go(,type=[]string) // what no requirement needs any more
	bare?:    [...#Text]             @go(,type=[]string) // the files that trace to nothing
	suspects: {[string]: [...#Text]} @go(,type=map[string][]string)
	clipped:  [...#Text]             @go(,type=[]string)
}

#Result: {
	#Stamp...
	type:          "result"
	test:          #Text        @go(,type=string)
	inputs:        #Text        @go(,type=string)
	pass:          bool
	duration:      number & >=0 @go(,type=float64)
	green_points?: [...#Text]   @go(GreenPoints,type=[]string)
}

#Package: {
	#Stamp...
	type:          "package"
	id:            #Text      @go(ID,type=string)
	state:         "planned" | "ready" | "input waiting" | "input blessed" | "taken" | "output waiting" | "sent back" | "merged" | "backlogged"
	taker?:        #Text      @go(,type=string)
	issue:         #Text      @go(,type=string)
	branch?:       #Text      @go(,type=string)
	output_hash?:  #Text      @go(OutputHash,type=string)
	since?:        #Text      @go(,type=string) // when it entered its state: its age
	stream?:       #Text      @go(,type=string)
	reviewer?:     #Text      @go(,type=string)
	sync_points?:  [...#Text] @go(SyncPoints,type=[]string)
	green_points?: [...#Text] @go(GreenPoints,type=[]string)
}

#Log: {
	#Stamp...
	type:    "log"
	session: #Text     @go(,type=string)
	kind:    "operation" | "finding" | "override" | "note"
	text:    #Text     @go(,type=string)
	step?:   #Text     @go(,type=string)
	tokens?: int & >=0 @go(,type=*int)
}

// A question to the notes artifact that names no note: refresh asks for a new read of it (LN1.6). Go writes the id and
// the session of such an ask empty.
#NoteQuery: {
	#Stamp...
	type:     "note"
	id?:      ""
	session?: string
	op:       "refresh"
} @go(-)

#Note: {
	#Stamp...
	type:         "note"
	id:           #Text                        @go(ID,type=string)
	session:      #Text                        @go(,type=string)
	step?:        #Text                        @go(,type=string)
	path?:        #Text                        @go(,type=string)
	text?:        string
	disposition?: #Text                        @go(,type=string) // a name of the Learn element's dispositions table (LN1.4)
	op?:          "keep" | "return" | "delete" | "list"          // an ask to a note store
}

// The rules of a type that its Go type cannot hold live here, not in the type: cue exp gengotypes makes a Go
// type of a plain definition only (MSG1.4 C3).
#types: {
	session: #Session
	action:  #Action
	// Q5: a verdict that refuses carries cause, expectation and remedy.
	verdict:  #Verdict & ({allow: true} | {allow: false, cause: #Text, expectation: #Text, remedy: #Text})
	request:  #Request
	answer:   #Answer
	finding:  #Finding
	item:     #Item
	state:    #State
	settings: #Settings
	// A step carries no state; a gate may carry its state (WQ1.1).
	step: #Step & {
		kind: _
		if kind == "step" {state?: _|_}
		if kind == "gate" {state?: "not ready" | "open" | "passed"}
		// A gate that passed has no point without a place to go (PS2.12).
		state?: _
		if state != _|_ if state == "passed" {open_points?: [...{disposition!: !="person"}]}
	}
	trace:   #Trace
	result:  #Result
	package: #Package
	log:     #Log
	note:    #Note | #NoteQuery
} @go(-)

// ---------------------------------------------------------------------------------------------------------------
// The hub reply (open point 1): every request can refuse. The refusal sits on the reply, outside each type (Q5).

#Refusal: {
	id?:         #Text @go(ID,type="se/internal/errid".ID) // the constant of an error that a module registers (ER1.6)
	cause:       #Text @go(,type=string)
	expectation: #Text @go(,type=string)
	remedy:      #Text @go(,type=string)
	link?:       #Text @go(,type=string)
	detail?:     {...}
}

#Reply: {answer: _} | {refused: #Refusal} @go(-)

// @go(-): a definition that is no message type; cue exp gengotypes makes no Go type of it (MSG1.4).

// A recorded fixture file beside the schemas (MSG1 D4). Its content is test data, not a rule.
#Fixture: {fixture: =~"^[a-z]+/[a-z0-9.-]+\\.yaml$"} @go(-)

// A value that no writer can know yet: readers show "?" (never "none").
#Unknown: {unknown: true} @go(-)

// A value with no record in it.
#Empty: close({}) @go(-)

// The story line an example or an error case comes from. tests/contracts checks it against stories/.
#From: {story: =~"^story-", line: #Text} @go(-)

// ---------------------------------------------------------------------------------------------------------------
// The contract shapes (research section 3).

#RequestContract: {
	#name:    string
	asks:     string
	answers:  string
	does:     string // text for people (was responder_does)
	reserved: *false | true
	wait?:    int & >0 // seconds a caller waits for the answer, for a request whose work takes longer than the hub's wait
	each?:    bool // each ask runs beside the others, for a request whose work takes minutes for one caller
	stuck?:   int & >0 // seconds after its wait at which a responder that has not come back is ended and started again; else 30
	act:      _
	if !reserved {act: null}
	if reserved {act: {...}}
	assume: #types[asks]
	if asks == "request" {assume: kind: #name...}
	guarantee: _
	// The examples, error cases and story lists of a name: in its module's examples.cue (MOD1.4), shaped by
	// se/internal/msg/examples.cue.
	commands?: _
	actions?:  _
	examples?: _
	errors?:   _
} @go(-)

#ValueContract: {
	type:      string
	holds:     string                  // text for people
	many:      *"one" | "set" | "list" // open point 2: a value of many records is a set keyed by its ID field
	key?:      string
	group?:    string // the field that groups the members of a set: the hub keeps each group as an entry of its own
	count?:    string // the field whose values the hub counts: who needs the numbers reads no member
	event?:    true   // each write is news: the hub publishes an equal one too
	invariant: _
	default:   #Fixture | #Unknown | *#Empty | invariant // * : an empty set meets #Empty and the invariant alike (CUE v0.18)
	// The examples, error cases and story lists of a name: in its module's examples.cue (MOD1.4), shaped by
	// se/internal/msg/examples.cue.
	commands?: _
	actions?:  _
	examples?: _
} @go(-)

// What most names are: a request that an answer answers, and a set keyed by its ID field. A contract says which it is.
#Question: {asks: "request", answers: "answer", guarantee: #Answer, ...} @go(-)
#Set: {many: "set", key: string, ...} @go(-)

// Each name meets its shape. The examples of a name are in the examples.cue of its module (MOD1.4).
#requests: [string]~(N,_): #RequestContract & {#name: N}
#requests: _ @go(-)
#values: [string]: #ValueContract
#values: _ @go(-)

// Sets keyed by their ID field (open point 2).
#Sessions:    {[string]~(K,_): #Session & {session: K}} @go(-)
#Items:       {[string]~(K,_): #Item & {path: K}} @go(-)
#SettingsSet: {[string]~(K,_): #Settings & {key: K}} @go(-)
#Steps:       {[string]~(K,_): #Step & {id: K}} @go(-)
#Results:     {[string]~(K,_): #Result & {test: K}} @go(-)
#Packages:    {[string]~(K,_): #Package & {id: K}} @go(-)
#Notes:       {[string]~(K,_): #Note & {id: K}} @go(-)
#NoteAsk:     #Note & {op: "keep" | "return" | "delete", if op == "keep" {text!: #Text}} @go(-)

// ---------------------------------------------------------------------------------------------------------------
// What more than one module names: a finding set, the path of a document, and the family of the findings.

#DocPath: =~"\\.md$"

#Q5Finding: {rule: _, severity: _, cause: _, expectation: _, remedy: _, link: _, ...} @go(-)
#Findings:  {[string]~(K,_): #Finding & {id: K}} @go(-)

// A family (MOD1 D13): each writer writes the member findings/<its module>; a reader of findings/* gets every
// member that is present. Each member's example is in its writer's examples.cue and names the member.
#values: "findings/*": #Set & {
	type:      "finding"
	key:       "id"
	group:     "path"
	count:     "severity"
	holds:     "the open findings of one module: of the monitors, the prose check and the tests (checks); the items that cannot be read (items); of the process (process); of the installation (install); of the machine that the hub daemon runs on with (hub); the tool files that SE does not take (toolfile)"
	invariant: #Findings
	default:   #Unknown // shown as "?", never as no findings
}

// ---------------------------------------------------------------------------------------------------------------
// Not commands: words of the stories that look like commands and reach no name.

not_commands: {
	check: "se check runs in the process of the caller: it reads the files of the folder it is called in (RG1.8)"
	tool:  "side tools run standalone, without a session and outside the hub (F62.b); se tool builds and runs them and sends no request"
	update: "se update takes the new version of SE through the RUNME that installed it (story 1); it runs without the hub and sends no request"
}

// ---------------------------------------------------------------------------------------------------------------
// Choices between code that the contracts make (DEC-U34: no person reviews them), and the points still open.
// The page that tests/contracts/write makes has both.

choices: [
	"Errors and warnings: the agent writes each refusal in the Q5 form; where a story gives the refusal text, it is the cause.",
	"settings: `was` gives the value before a change (story 3.1, \"was error\").",
	"action: `proof` carries the proof of a person; sentinel/check refuses a reserved act without it.",
	"note: `op` (keep, return, delete, list, refresh) on an ask to a note store. list has the id and the session \"*\", refresh has none. notes/open and notes/mirror never carry `text`.",
	"finding: `id` and `step`; each findings value is a set keyed by `id`.",
	"package: `since` (the age in its state), `stream`, `reviewer`, `sync_points`, `green_points`; no estimate (DEC-U26).",
	"step: `changes` (the change requests placed in it) and `fixes`. A step is not started, in work, green, out of date or unknown. A gate is not ready, open, passed or failed.",
	"answer: `lines` holds a list, one line per entry (se help gate).",
	"Shapes: trace links and suspects per requirement, orphans and clipped as lists. result.duration is in seconds. state.values of release are phase, passes and fails. state.values of status are Q N S I W E C, project and step. item.fields of the manifests and the install record.",
	"Request args: as in each `assume`, from the story lines, names.yaml and the command line.",
	"Calls: the order in each example is the contract.",
	"items/put owners: learn writes docs/findings/ and .se/retros/. benchmark writes tools/benchmark/history/. process writes the rest of docs/. pages writes only the answer fields of a returned form.",
	"vc/read gives its result as an item: `fields` hold the log, the files or the remotes.",
	"An error case may end in an answer, not a refusal. This holds for main moved (fetch, merge, retest) and for a form answer the template does not allow (a finding).",
	"log/append: the fake hub answers it for every caller; a listed log/append call must happen.",
	"A chat setting from the shell is outside assume (a session setting needs a session), so the shell does not send it.",
	"benchmark/run without --no-ask answers with needs_person and the question \"Run the benchmark on 0.4.0?\".",
	"\"Needs you:\" at the end of each answer is the agent's prose, not a contract.",
	"Test data: the session/events example names its harness; fixture files are written by the owning packages.",
]

open: []

// ---------------------------------------------------------------------------------------------------------------
// The concrete view of the catalog, as `cue export` writes it. internal/msg/examples.cue adds each name's examples to it
// for the tests. The scripts of chapter 6 read it (tests/contracts/write -view).

types: {for t, _ in #types {(t): v: 1}}

// The stamp fields a type keeps when the hub stamps it (MOD1.10). always: on every send; answer: in an answer, when
// both fields are set (a log line read back keeps the time and source it was written with, LOG1.2 R3).
keeps: {
	settings: always: ["source"] // a settings message keeps its origin in source (MSG1.1 open 1)
	log: answer: ["at", "source"]
}

requests: {for n, r in #requests {
	(n): {
		for w in ["asks", "answers", "does", "reserved"] {(w): r[w]}
		for w in ["wait", "stuck", "each"] if r[w] != _|_ {(w): r[w]}
	}
}}

values: {for n, v in #values {
	(n): {
		for w in ["type", "holds", "many", "default"] {(w): v[w]}
		if v.many == "set" {key: v.key}
		for w in ["group", "count", "event"] if v[w] != _|_ {(w): v[w]}
	}
}}
