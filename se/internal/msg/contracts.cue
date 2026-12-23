// 6.3 Contracts between elements, as CUE assume-guarantee contracts (contract-language-research.md, DEC-U34).
// This package replaces names.yaml and types.yaml. It is the one source (MSG2): SE embeds this file, generates
// its Go types from it (`go generate ./internal/msg`, cue exp gengotypes, steered by the @go attributes) and checks
// every message it receives with it (MSG1.4). No JSON copy is kept; a script that needs JSON runs
// `go run ./tests/contracts/write -view` in se/.
// The source is in definitions (#types, #requests, #values); the regular fields at the end are the concrete
// view that the export writes. `does` and `holds` are text for people; no test reads them.
//
// A name is a hub subject. A value has one writer and any number of readers; a request has any number of
// callers and one responder (DEC-U16). The hub stamps `at` on every message; examples leave it out.
// A request with `reserved: true` is a reserved act (F64) for each ask that meets `act`.
// This file is the catalog (MOD1.4): each name's meaning and types. The examples, error cases and story lists of
// a name are in examples.cue in the folder of the module that answers or writes it; examples.cue here holds their
// shape. The page of chapter 6, ch6/i2/contracts.md, is written from them (go run ./tests/contracts/write).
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
	guard?:      #Text @go(,type=string)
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
	kind:   "status" | "release" | "clock" | "files" | "joins"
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
	fixes?:       [...#Text]        @go(,type=[]string)      // a gate passed with fixes: the fixes to make after the gate, with no second review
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
}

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

// A recorded fixture file beside the schemas (MSG1 D4). Its content is test data, not a rule.
#Fixture: {fixture: =~"^[a-z]+/[a-z0-9.-]+\\.yaml$"}

// A value that no writer can know yet: readers show "?" (never "none").
#Unknown: {unknown: true}

// A value with no record in it.
#Empty: close({})

// The story line an example or an error case comes from. tests/contracts checks it against stories/.
#From: {story: =~"^story-", line: #Text}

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
}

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
}

// Each name meets its shape. The examples of a name are in the examples.cue of its module (MOD1.4).
#requests: [string]~(N,_): #RequestContract & {#name: N}
#values: [string]: #ValueContract

// Sets keyed by their ID field (open point 2).
#Sessions:    {[string]~(K,_): #Session & {session: K}}
#Items:       {[string]~(K,_): #Item & {path: K}}
#SettingsSet: {[string]~(K,_): #Settings & {key: K}}
#Steps:       {[string]~(K,_): #Step & {id: K}}
#Results:     {[string]~(K,_): #Result & {test: K}}
#Packages:    {[string]~(K,_): #Package & {id: K}}
#Notes:       {[string]~(K,_): #Note & {id: K}}
#NoteAsk:     #Note & {op: "keep" | "return" | "delete", if op == "keep" {text!: #Text}}

// ---------------------------------------------------------------------------------------------------------------
// Values (17: one of them the family findings/*)

#values: "session/events": {
	type:      "session"
	many:      "set"
	key:       "session"
	event:     true
	holds:     "start, resume, compaction and end of each agent session, with its id, role (main or worker) and package"
	invariant: #Sessions
	default:   #Empty // no session
}

#values: "items/changed": {
	type:      "item"
	many:      "set"
	key:       "path"
	event:     true
	holds:     "each item that changed on disk or whose shown values changed, with its path, template version and hash; and each file of the process that changed or is gone, whatever its kind: the model and the paths that the steps own (a file that is gone has the hash of no bytes)"
	invariant: #Items
	default:   #Empty // no change
}

#values: "files/changed": {
	type:      "state"
	holds:     "the mark of the last change of the project's files that the item index saw; who needs the paths asks files/since"
	invariant: #State & {kind: "files", values: close({mark: #Text})}
	default:   #Empty // the index did not start yet
}

#values: "settings/effective": {
	type:  "settings"
	many:  "set"
	key:   "key"
	holds: "every registered parameter with its effective value, its source (default, project, session) and who set it; after them, each chat's own values, with their session"
	invariant: #SettingsSet & {
		// cfg/set: a guard needs --why
		[string]~(K,_): {let R = self, if K =~ "^guard\\." && R.source != "default" {why!: #Text}}
	}
	default: #Fixture & {fixture: "settings/all-defaults-from-manifests.yaml"}
}

#values: "registry/manifests": {
	type:      "item"
	many:      "set"
	key:       "path"
	holds:     "the element manifests of the installed SE and its components; each declares its commands with their places, its help entries and its parameters (DEC-U21)"
	invariant: #Items & {[string]: fields: {commands: [...{...}], help: [...{...}], parameters: [...{...}]}}
	default:   #Fixture & {fixture: "item/manifests-built-into-se.yaml"}
}

#values: "steps/resolved": {
	type:      "step"
	many:      "set"
	key:       "id"
	holds:     "each step of the process as it is defined: guidance, tools, parameters, template versions, inputs, owned paths and definition hash; no state (WQ1.1)"
	invariant: #Steps
	default:   #Empty // no step in work
}

#values: "steps/gates": {
	type:      "step"
	many:      "set"
	key:       "id"
	holds:     "each gate of steps/resolved as it is defined: what it reads, the folder of its report, and its rounds; its state stands in work/state (PS5.1)"
	invariant: #Steps & {[string]: {kind: "gate"}}
	default:   #Empty // no process in work
}

#Q5Finding: {rule: _, severity: _, cause: _, expectation: _, remedy: _, link: _, ...}
#Findings:  {[string]~(K,_): #Finding & {id: K}}

// A family (MOD1 D13): each writer writes the member findings/<its module>; a reader of findings/* gets every
// member that is present. Each member's example is in its writer's examples.cue and names the member.
#values: "findings/*": {
	type:      "finding"
	many:      "set"
	key:       "id"
	group:     "path"
	count:     "severity"
	holds:     "the open findings of one module: of the monitors, the prose check and the tests (checks); the items that cannot be read (items); of the process (process); of the installation (install); of the machine that the hub daemon runs on with (hub); the tool files that SE does not take (toolfile)"
	invariant: #Findings
	default:   #Unknown // shown as "?", never as no findings
}

#values: "trace/current": {
	type:      "trace"
	holds:     "the trace derived from what exists: links, orphans, files that trace to nothing, suspects, clipped branches, per requirement"
	invariant: #Trace
	default:   #Unknown
}

#values: "results/tests": {
	type:      "result"
	many:      "set"
	key:       "test"
	holds:     "each test result for its inputs' hash, with the green points it serves"
	invariant: #Results
	default:   #Empty // no result: every test counts as not run
}

#values: "release/status": {
	type:  "state"
	holds: "the state of a release run: merged, suite running, what passes and what fails, waiting for the person, shipped"
	invariant: #State & {kind: "release", values: {
		phase?:  "merged" | "suite running" | "waiting for the person" | "shipped"
		passes?: [...#Text]
		fails?:  [...#Text]
	}}
	default: {type: "state", v: 1, kind: "release", values: {}} // no release in work
}

#values: "joins/compared": {
	type:  "state"
	holds: "the joins that a push of this machine compared with what they join and found whole, the newest last, and the version of SE that did it"
	invariant: #State & {kind: "joins", values: {
		by?:    #Text
		whole?: [...#Text]
	}}
	default: {type: "state", v: 1, kind: "joins", values: {}} // none: each join of a push is compared
}

#values: "work/packages": {
	type:      "package"
	many:      "set"
	key:       "id"
	holds:     "the work packages that wait for the person, each with its state (input waiting, output waiting) and its issue, as se-flow read them last"
	invariant: #Packages
	default:   #Empty // no package
}

#values: "plan/schedule": {
	type:      "package"
	many:      "set"
	key:       "id"
	holds:     "the plan: each package with its stream, reviewer, start and end, the sync points and green points, and the projection against the deadline (F58.b, PL1)"
	invariant: #Packages
	default:   #Empty // no plan
}

#values: "work/state": {
	type:     "state"
	holds:    "the status summary (DEC-U17), one producer for every surface: Q (items waiting for the person), N (open notes), S (specification issues: trace errors, suspects, unneeded items), I W E C (open findings by severity), the step in work or a foreign project, the out-of-date steps, and the state of each step (WQ1.1: the Work queue owns the step states)"
	invariant: #State & {kind: "status", values: {
		["Q" | "N" | "S" | "I" | "W" | "E" | "C"]: int & >=0 | "?"
		Q:                                         _
		N:                                         _
		S:                                         _
		I:                                         _
		W:                                         _
		E:                                         _
		C:                                         _
		project?:                                  #Text                                           // no iteration: SE names versions (WQ1.8)
		step?:                                     #Text
		queued?:                                   #Text                                           // when se-flow read the queue behind Q from GitHub
		part?:                                     #Text                                           // why I W E C are not those of the whole tree with every rule
		foreign?:                                  #Text
		out_of_date?:                              [...#Text]
		steps?:                                    {[string]: "green" | "unknown" | "out of date"} // each step's state (WQ1.1)
		gates?:                                    {[string]: "not ready" | "open" | "passed"} // each gate's state (PS5.1, PS5.2)
	}}
	default: {type: "state", v: 1, kind: "status", values: {Q: "?", N: "?", S: "?", I: "?", W: "?", E: "?", C: "?"}}
}

#values: "notes/open": {
	type:      "note"
	many:      "set"
	key:       "id"
	holds:     "the open notes the collectors can reach, with their count; never the text outside the private store"
	invariant: #Notes & {[string]: {text?: _|_, op?: _|_, disposition?: _|_}} // never the text; an open note has no disposition
	default:   #Unknown                                                       // shown as "N?"
}

#values: "notes/mirror": {
	type:      "note"
	many:      "set"
	key:       "id"
	holds:     "the notes the agent binding saw in the project's notes artifact, with their sessions; never the text (LN1.6)"
	invariant: #Notes & {[string]: {text?: _|_, op?: _|_, disposition?: _|_}}
	default:   #Unknown // shown as unknown until the binding has read the artifact
}

#values: "benchmark/advice": {
	type:      "answer"
	holds:     "the benchmark's recommendation at a release or before an overhaul: run or skip, with its reasons; only where the benchmark component is installed"
	invariant: #Answer
	default:   #Empty // no advice: the benchmark is not installed
}

#values: "install/record": {
	type:  "item"
	holds: "the installed SE version, whether an update is out, the installed components with their versions, and the editable ones of this clone"
	invariant: #Item & {
		fields: {
			version:    #Text
			update:     bool
			components: {[string]: #Text}
			editable?:  [...#Text]
		}
	}
	default: #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
}

#values: "clock/minute": {
	type:      "state"
	holds:     "the time cut to the minute, and a push each minute (quackitect's clock)"
	invariant: #State & {kind: "clock", values: minute: =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}Z$"}
	default:   #Empty // no time
}

// ---------------------------------------------------------------------------------------------------------------
// Requests (42)

#requests: "guard/check": {
	asks:      "action"
	answers:   "verdict"
	does:      "the guard verdict for any actor: block list, guards as settings (a guard switched off lets its actions through), the F64 rung and its proof for reserved acts"
	stuck:     3 // a tool call waits 2 s for it (AB1.5 H14)
	assume:    #Action
	guarantee: #Verdict
}

#requests: "next/get": {
	asks:     "request"
	answers:  "answer"
	does:     "the next action toward the goal for this role, computed, nothing written"
	wait:     30 // it reads the history and compares the tree with the checkpoint of each step
	assume: args: close({})
	guarantee: #Answer & {text: #Text}
}

#requests: "cfg/get": {
	asks:     "request"
	answers:  "settings"
	does:     "shows each setting that differs from its default, with its source, or the ones a query matches"
	assume: args: close({query: #Text})
	guarantee: #SettingsSet
}

#requests: "cfg/set": {
	asks:     "request"
	answers:  "settings"
	does:     "changes a setting for the session, or for the project (a reserved act); a query that matches more than one needs --batch; a guard needs --why"
	reserved: true
	// F64.a: a project setting and a guard override are reserved acts.
	act: matchN(>=1, [{args: scope: "project"}, {args: key: =~"^guard\\."}])
	assume: {
		args: close({
			key:    #Text
			value:  _
			scope:  "session" | "project"
			batch?: true
			why?:   #Text
			if key =~ "^guard\\." {why!: #Text...} // a guard needs --why
		})
		if args.scope == "session" {session!: #Text} // a session setting needs a chat
	}
	guarantee: #SettingsSet
}

#requests: "cfg/reset": {
	asks:     "request"
	answers:  "settings"
	does:     "takes the value of a setting out of the session, or out of the project (a reserved act), so that the one below it holds again; the rest is as in cfg/set"
	reserved: true
	act: matchN(>=1, [{args: scope: "project"}, {args: key: =~"^guard\\."}]) // F64.a
	assume: {
		args: close({
			key:    #Text
			scope:  "session" | "project"
			batch?: true
			why?:   #Text
			if key =~ "^guard\\." {why!: #Text...}
		})
		if args.scope == "session" {session!: #Text}
	}
	guarantee: #SettingsSet
}

#requests: "cfg/renew": {
	asks:     "request"
	answers:  "answer"
	does:     "writes each old key of se.yaml as SE names it now, with its value and its reason; a key that SE cannot name stays, and the answer names it"
	reserved: true
	act: args: scope: "project" // F64.a
	assume: args: close({scope: "project"})
	guarantee: #Answer & {text: =~"^renewed "}
}

#requests: "help/ask": {
	asks:     "request"
	answers:  "answer"
	does:     "answers a question about SE from the registered help entries; names the command that does what is asked; runs nothing"
	assume: args: close({question?: string}) // no question: the general help, as -h gives for every command
	guarantee: #Answer & {text: #Text}
}

#DocPath: =~"\\.md$"

#requests: "doc/create": {
	asks:     "request"
	answers:  "answer"
	does:     "creates an SE document from a template through the write gate: its Markdown home and its first snapshot; a wrong value is refused with the values the template allows there (SET1.1)"
	assume: args: close({template: #Text, path: #DocPath, state?: "draft" | "complete", instance: {...} | string})
	guarantee: #Answer & {text: =~"^created ", lines: [string]}
}

#requests: "doc/move": {
	asks:     "request"
	answers:  "answer"
	does:     "names the documents among the paths that are on another template than SE has, one JSON line each; with write, brings each one that fits to the template of now, and keeps its old text in the history (IN1.6)"
	assume: args: close({paths: [...#DocPath], write?: bool})
	guarantee: #Answer & {text: =~" documents are on another template than SE has$", lines: [...string]}
}

#requests: "doc/patch": {
	asks:     "request"
	answers:  "answer"
	does:     "changes an SE document by a JSON Patch (RFC 6902), all or nothing, through the write gate; a test of /_hash checks the base (SET1.1)"
	assume: args: close({path: #DocPath, patch: [...{...}] | string, state?: "draft" | "complete"})
	guarantee: #Answer & {text: =~"^patched ", lines: [string]}
}

#requests: "doc/get": {
	asks:     "request"
	answers:  "answer"
	does:     "gives an SE document with its hash, read through the write gate; a home that a person broke is refused with the last good snapshot (SET1.1)"
	assume: args: close({path?: #DocPath, from?: =~"\\.(html|md)$"}) // the home, or a page that doc/render wrote
	guarantee: #Answer & {text: =~"^read ", lines: [string]}
}

#requests: "doc/render": {
	asks:     "request"
	answers:  "answer"
	does:     "writes the standalone HTML page of an SE document; the page holds the document in a data block, and the answer lists what the page does not show (SET1.1)"
	assume: args: close({path: #DocPath, out?: =~"\\.(html|md)$", adapter?: "html" | "markdown"})
	guarantee: #Answer & {text: =~"^rendered ", link: =~"\\.(html|md)$"} // lines: the coverage report (SET1.2)
}

#requests: "doc/trust": {
	asks:     "request"
	answers:  "answer"
	does:     "gives the SHA-256 of a template module's tree at the version se.yaml names, for the person to record as the module's trust; a code part loads only while version and hash match (SET1.3)"
	reserved: true
	act:      {} // M7: only the person trusts code (F64)
	assume: args: close({module: #Text, version?: #Text}) // module may be <module>@<version>
	guarantee: #Answer & {text: =~"^trust ", lines: [string]}
}

#requests: "ids/take": {
	asks:     "request"
	answers:  "answer"
	does:     "gives 1 to 100 new IDs of a prefix, unique on this machine and its branches, with no network (VC2.5, VC2.6); a new prefix needs for, what it names"
	assume: args: close({prefix: #Text, n?: int & >=1 & <=100, for?: #Text})
	guarantee: #Answer & {lines: [_, ...]}
}

#requests: "project/new": {
	asks:     "request"
	answers:  "answer"
	does:     "makes a new SE project: a Git repository with se.yaml and the process's first items"
	wait:     60 // Git makes the repository and the first commit
	assume: args: close({name?: #Text, kind?: "project" | "module", yes?: bool}) // no name: the repository of the call becomes an SE project, on the SE that is here
	guarantee: #Answer
}

#requests: "notes/add": {
	asks:     "request"
	answers:  "answer"
	does:     "records a note with its source in the notes store and returns at once"
	assume: args: close({text: #Text})
	guarantee: #Answer
}

#requests: "notes/list": {
	asks:    "request"
	answers: "note"
	does:    "returns the open notes the person may read, from the private store"
	assume: args: close({})
	guarantee: #Note
}

#requests: "notes/collect": {
	asks:    "request"
	answers: "answer"
	does:    "drafts a report with one entry per open note (for a worker, its field report); asked again, checks the filled report, gives every note its disposition from the Learn element's table and deletes every collected note"
	assume: args: close({package?: #Text, at?: #Text}) // at: the gate's step or the retro, for the report's name
	guarantee: #Answer
}

#requests: "retro/run": {
	asks:     "request"
	answers:  "answer"
	does:     "runs the overhaul first when one is due or asked for, then the retro; writes the retro report as a vault in the local store"
	wait:     600 // the overhaul lists the packages with the Go tool and builds the page
	assume: args: close({overhaul?: bool, findings?: #Text})
	guarantee: #Answer
}

#requests: "retro/decide": {
	asks:    "request"
	answers: "answer"
	does:    "writes the person's answers to the decisions of the newest retro into its document: it reads them from the issue, and an answer that an agent wrote is none; without se-flow the words come from the chat (F22.e)"
	wait:    600 // it builds the page again
	assume: args: close({issue: int & >0} | {words: #Text})
	guarantee: #Answer
}

#requests: "checks/run": {
	asks:     "request"
	answers:  "item"
	does:     "gives the findings of the named files, or with all of every file of the project, as the files are now; the owner of the workspace's findings checks only what changed since it last checked. With all, due counts the files that it did not check yet: ask again. With trace, nodes holds what each file gives to the trace instead. With kept, a process that checked the files itself says that it kept their findings: the owner checks them again, soon, and the answer has none. The session is the chat whose rule levels count"
	assume: args: close({paths: [#Text, ...#Text], kept?: true} | {all: true} | {trace: true})
	guarantee: #Item & {fields: {read: int, due: int, found: _, missed: _, nodes?: _}}
}

#requests: "checks/call": {
	asks:     "request"
	answers:  "item"
	does:     "tells the guard what the checks know of a tool call that it judges. commit: what the commit that takes adds and updates may not take, as entries with their rule. document: whether se doc patch can change the data of that file, of the project at top when it names one. match: why the test command goes by hand here. words: the line of se test that does the same in the folder. flow: whether se-flow manages the project"
	each:     true
	assume: args: close({commit: true, adds: [...string], updates: [...string]} | {document: #Text, top?: #Text} | {match: #Text} | {words: [#Text, ...string], folder: string} | {flow: true})
	guarantee: #Item & {fields: {entries?: [...{rule: #Text, cause: #Text, remedy: string}], patched?: bool, why?: string, line?: string, flow?: bool}}
}

#requests: "release/start": {
	asks:     "request"
	answers:  "answer"
	does:     "merges into the release branch, runs the release suite and every monitor at full strictness, in the background; the result comes as release/status"
	assume: args: close({})
	guarantee: #Answer
}

#requests: "release/confirm": {
	asks:     "request"
	answers:  "verdict"
	does:     "pushes the release branch and tags it, when no warning, error or critical finding is open"
	reserved: true
	act:      {}
	assume: args: close({version: #Text})
	guarantee: #Verdict
}

#requests: "benchmark/run": {
	asks:     "request"
	answers:  "answer"
	does:     "runs the benchmark on the person's yes, in its own sessions; writes each result into the history"
	assume: args: close({no_ask?: true})
	guarantee: #Answer
}

#requests: "benchmark/history": {
	asks:     "request"
	answers:  "answer"
	does:     "lists and compares the benchmark history; takes the filter language"
	assume: args: close({filter?: #Text, head?: int & >0})
	guarantee: #Answer
}

#requests: "push/package": {
	asks:     "request"
	answers:  "verdict"
	does:     "the agent's push (DEC-U10): in a project that se-flow manages, checks the card's branch work/<id> merged with the remote's default branch, pushes work/<id> as it is, never the default branch, and names the hand-in (DEC26, DEC-U24, DEC-U75); in any other project, pushes the checked work to the default branch; bump raises the project's version first"
	wait:     600 // the affected tests run before the push
	assume: args: close({bump?: "patch" | "minor" | "major"})
	guarantee: #Verdict
}

#requests: "work/bless": {
	asks:     "request"
	answers:  "verdict"
	does:     "blesses a design input, an output or the architecture, bound to its content hash; the architecture's bless cuts it into packages (F57.a)"
	reserved: true
	act:      {}
	assume: args: close({part: "input" | "output" | "architecture", hashes: {[string]: #Text}})
	guarantee: #Verdict
}

#requests: "work/send-back": {
	asks:    "request"
	answers: "answer"
	does:    "sends a design input or an output back with the person's words"
	assume: args: close({package: #Text, part: "input" | "output", note: #Text})
	guarantee: #Answer
}

#requests: "plan/bless": {
	asks:     "request"
	answers:  "verdict"
	does:     "blesses the plan; the tests start red"
	reserved: true
	act:      {}
	assume: args: close({})
	guarantee: #Verdict
}

#requests: "session/start": {
	asks:    "request"
	answers: "session"
	does:    "starts an agent session through the best adapter (ACP, headless command line, a ticket for a person)"
	assume: args: close({role: "main" | "worker", package?: #Text})
	guarantee: #Session & {event: "start"}
}

#requests: "person/ask": {
	asks:    "request"
	answers: "answer"
	does:    "puts a question to the person in the chat and returns the answer"
	assume: args: close({question: #Text, choices?: [...#Text]})
	guarantee: #Answer
}

#requests: "hub/services": {
	asks:     "request"
	answers:  "answer"
	does:     "lists each module that answers in the workspace, its requests, how often each was asked since the hub started, how long an answer took and how many were refused"
	assume: args: close({})
	guarantee: #Answer & {text: #Text}
}

#requests: "tool/run": {
	asks:     "request"
	answers:  "answer"
	does:     "runs a command of a tool file of the project (se help tool file) for the agent, in a process of the agent's session, and gives what the tool answers; a command that is only the person's is refused"
	wait:     600 // a round of a tool may take minutes; the module ends it before
	each:     true
	assume: args: close({tool: #Text, command: #Text, args?: [...string], stdin?: string})
	guarantee: #Answer
}

#requests: "pages/open": {
	asks:     "request"
	answers:  "answer"
	does:     "gives the link of the cockpit, se-flow's page; SE serves no page of its own, so another page is refused"
	assume: args: close({page?: #Text})
	guarantee: #Answer & {link: #Text}
}

#requests: "pages/snapshot": {
	asks:     "request"
	answers:  "answer"
	does:     "makes a page as one file in the review folder, such as the form of a template; the page's own rule decides what it holds (DEC-U54)"
	assume: args: close({page: #Text, choices?: #Text})
	guarantee: #Answer
}

#requests: "pages/form": {
	asks:     "request"
	answers:  "answer"
	does:     "takes the answers of a returned form page: each good one goes into the document or item, and each bad one is named with what is allowed there; a file that somebody else changed since the form went out is refused (PG2.2)"
	assume: args: close({file: #Text, to?: #DocPath})
	guarantee: #Answer & {text: =~"^Saved "}
}

#requests: "pages/import": {
	asks:     "request"
	answers:  "answer"
	does:     "brings the comments of saved copies of one page back onto today's page: split by author, merged by id, each placed at its node, by its quoted text, or at the nearest place left (PG3.3)"
	assume: args: close({page?: #Text, files: #Text})
	guarantee: #Answer
}

#requests: "items/get": {
	asks:    "request"
	answers: "item"
	does:    "reads one item by path from the warm index"
	assume: args: close({path: #Text})
	guarantee: #Item
}

#requests: "items/query": {
	asks:    "request"
	answers: "item"
	does:    "the items of a template that a filter matches (the filter language, DEC-U5)"
	assume: args: close({template?: #Text, filter?: #Text})
	guarantee: #Items
}
#requests: "items/requirements": {
	asks:    "request"
	answers: "answer"
	does:    "lists the requirements that a filter matches, one line each with the ID and the title; with json, every field of them as one JSON list"
	assume: args: close({filter?: #Text, json?: bool})
	guarantee: #Answer
}
#requests: "items/ids": {
	asks:    "request"
	answers: "item"
	does:    "says which of the IDs asked for the project holds, which of them two items name, of which of their letters the project holds an ID (F of F31, DEC of DEC-U81), and how many items there are; with a prefix, also which are in use and how many IDs the prefix has"
	assume: args: close({ids?: [...string], prefix?: #Text})
	guarantee: #Item & {fields: {known: [...string], twice: [string]: [...string], kinds?: [...string], all?: int, used?: [...string], count?: int}}
}

#requests: "files/since": {
	asks:    "request"
	answers: "item"
	does:    "says which files of the project changed after the mark of an earlier answer, and which IDs came or went with them; all stands for more files than it names, and new for a mark that this start of the index did not give; files holds the bytes of these files, as the files door shares them, so that the asker opens none of them again"
	assume: args: close({mark?: string})
	guarantee: #Item & {fields: {mark: #Text, all: bool, new: bool, paths: _, ids: _, twice: _, files?: string}}
}

#requests: "items/put": {
	asks:    "request"
	answers: "item"
	does:    "writes an item in a path the caller owns, or the answer fields of a returned form, checked against the template (PG2)"
	assume: {
		source: "learn" | "pages" | "process" | "benchmark"
		// was: the hash of the file that the caller read, "" for no file; a file that is another one now is refused
		args: close({path: #Text, template: #Text, fields: {...}, body?: string, was?: string})
		// the owners of the paths (packages.yaml `where`, LN1, BM1.2, PG2)
		if source == "learn" {args: path: =~"^(docs/findings|[.]se/retros)/"}
		if source == "benchmark" {args: path: =~"^tools/benchmark/history/"}
		if source == "process" {args: path: =~"^docs/" & !~"^docs/findings/"}
		if source == "pages" {args: {was: string, body?: _|_}} // only the answer fields of a returned form
	}
	guarantee: #Item
}

#requests: "vc/read": {
	asks:    "request"
	answers: "item"
	does:    "log, trailed (the commits with an SE-Step trailer, without their files), show, files, changed, unmerged (the files of a merge with a conflict), remotes (DEC-U11)"
	wait:    10 // git reads each file of a big or cold tree
	assume: args: close({op: "log" | "head" | "trailed" | "show" | "files" | "changed" | "unmerged" | "remotes", ref?: #Text, path?: #Text})
	guarantee: #Item
}

#requests: "vc/write": {
	asks:    "request"
	answers: "answer"
	does:    "init, commit, branch, merge, fetch, push with the expected remote id, tag (VC1 D1)"
	assume: args: close({
		op:       "init" | "commit" | "branch" | "merge" | "fetch" | "push" | "tag"
		branch?:  #Text
		into?:    #Text
		name?:    #Text
		message?: #Text
		expect?:  #Text
		if op == "push" {expect!: #Text...} // push with the expected remote id
	})
	guarantee: #Answer
}

#requests: "host/issues": {
	asks:    "request"
	answers: "item"
	does:    "reads and writes the host's issues and pull requests, with conditional requests (IF6); a write with hash is refused when the body changed since the caller read it; label adds and removes labels; comment adds a comment"
	assume: args: close({
		op:      "read" | "write" | "label" | "comment"
		number?: int & >0
		body?:   string
		hash?:   #Text      // write: the hash of the body the caller read (the item's hash)
		add?:    [...#Text] // label: the labels to add
		remove?: [...#Text] // label: the labels to remove
	})
	guarantee: #Item
}

#requests: "log/append": {
	asks:      "log"
	answers:   "answer"
	does:      "appends an operation, finding, override or note to the session's log"
	assume:    #Log
	guarantee: #Answer
}

#requests: "log/read": {
	asks:    "request"
	answers: "log"
	does:    "reads a session's log; takes the filter language"
	assume: args: close({session?: #Text, filter?: #Text})
	guarantee: [...#Log]
}

#requests: "notes/artifact": {
	asks:      "note"
	answers:   "note"
	does:      "keeps, returns and deletes private notes in the project's notes artifact, one document per note, through the agent's artifact tools; refuses where the harness has none (DEC-U9). Learn's first adapter. refresh queues a read of the project's notes in the agent's next hint and answers nothing; the binding writes what it reads to the value notes/mirror"
	assume:    #NoteAsk | #NoteQuery & {op: "refresh"}
	guarantee: #Note
}

#requests: "notes/local": {
	asks:      "note"
	answers:   "note"
	does:      "keeps, returns, deletes and lists private notes in the store of the hub on this machine, outside the repository; a list gives one note per kept note, never its text (LN1.6)"
	assume:    #Note & {op: "keep" | "return" | "delete" | "list", if op == "keep" {text!: #Text}} // a list names no note: its id and session are "*"
	guarantee: #Note
}

#requests: "programs/run": {
	asks:    "request"
	answers: "answer"
	does:    "runs an outside program that no other I/O module owns (go, vale, jj) and returns its output"
	assume: args: close({program: "go" | "vale" | "jj", args: [...string]})
	guarantee: #Answer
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
// tests/contracts/write writes both into ch6/i2/contracts.md.

choices: [
	"Errors and warnings: the agent writes each refusal in the Q5 form; where a story gives the refusal text, it is the cause.",
	"settings: `was` gives the value before a change (story 3.1, \"was error\").",
	"action: `proof` carries the proof of a person; guard/check refuses a reserved act without it.",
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
// for the tests. cut64.py and verify65.py of chapter 6 read it (tests/contracts/write -view).

types: {for t, _ in #types {(t): v: 1}}

// The stamp fields a type keeps when the hub stamps it (MOD1.10). always: on every send; answer: in an answer, when
// both fields are set (a log line read back keeps the time and source it was written with, LOG1.2 R3).
keeps: {
	settings: always: ["source"] // a settings message keeps its origin in source (MSG1.1 open 1)
	log: answer: ["at", "source"]
}

requests: {for n, r in #requests {
	(n): {
		asks: r.asks
		answers: r.answers
		does: r.does
		reserved: r.reserved
		if r.wait != _|_ {wait: r.wait}
		if r.stuck != _|_ {stuck: r.stuck}
		if r.each != _|_ {each: r.each}
	}
}}

values: {for n, v in #values {
	(n): {
		type: v.type
		holds: v.holds
		many: v.many
		if v.many == "set" {key: v.key}
		if v.group != _|_ {group: v.group}
		if v.count != _|_ {count: v.count}
		if v.event != _|_ {event: v.event}

		default: v.default
	}
}}

// The definitions above are no message types: cue exp gengotypes makes no Go type of them (MSG1.4).
#Fixture:         _ @go(-)
#Unknown:         _ @go(-)
#Empty:           _ @go(-)
#From:            _ @go(-)
#RequestContract: _ @go(-)
#ValueContract:   _ @go(-)
#requests:        _ @go(-)
#values:          _ @go(-)
#valueChecks:     _ @go(-)
#Sessions:        _ @go(-)
#Items:           _ @go(-)
#SettingsSet:     _ @go(-)
#Steps:           _ @go(-)
#Results:         _ @go(-)
#Packages:        _ @go(-)
#Notes:           _ @go(-)
#NoteAsk:         _ @go(-)
#NoteQuery:       _ @go(-)
#Q5Finding:       _ @go(-)
#Findings:        _ @go(-)
