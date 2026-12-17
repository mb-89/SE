// 6.3 Contracts between elements, as CUE assume-guarantee contracts (contract-language-research.md, DEC-U34).
// This package replaces names.yaml and types.yaml. SE embeds a copy (se/internal/msg/contracts.cue): it generates
// SE's Go types from it (`go generate ./internal/msg`, cue exp gengotypes, steered by the @go attributes) and checks
// every message it receives with it (MSG1.4). No JSON copy is kept; a tool that needs JSON runs `cue export`.
// The source is in definitions (#types, #requests, #values); the regular fields at the end are the concrete
// view that the export writes. `does` and `holds` are text for people; no test reads them.
//
// A name is a hub subject. A value has one writer and any number of readers; a request has any number of
// callers and one responder (DEC-U16). The hub stamps `at` on every message; examples leave it out.
// A request with `reserved: true` is a reserved act (F64) for each ask that meets `act`.
// `commands` lists the story commands (`se <command>`, `/se:<command>`) that reach the name; `actions` lists the
// page actions of the stories that do. contracts63.py checks both against stories/.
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
	act?:   #Text @go(,type=string)
	proof?: "page button" | "shell prompt" | "typed command"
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
	kind:   "status" | "release" | "clock"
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
}

#Step: {
	#Stamp...
	type: "step"
	id:   #Text @go(ID,type=string)
	kind: "step" | "gate"
	// A step carries no state: the Work queue derives it (WQ1.1, DEC-6c) and writes it in work/state. A gate keeps
	// its gate state here until PS5.1. The rule per kind is in #types.
	state?:       "not ready" | "open" | "passed" | "failed"
	inputs?:      [...#Text]        @go(,type=[]string)      // the ids of the steps it reads from
	owns?:        [...#Text]        @go(,type=[]string)      // its owned paths: files, or folders that end in /
	def_hash?:    #Text             @go(DefHash,type=string) // the hash of its expanded definition (PS1.1): out of date follows it (F43)
	guidance:     [...string]
	tools:        [...string]
	parameters:   {...}
	templates:    {[string]: #Text} @go(,type=map[string]string)
	open_points?: int & >=0         @go(OpenPoints,type=*int)
	changes?:     [...#Text]        @go(,type=[]string)      // the change requests placed in this step
	fixes?:       [...#Text]        @go(,type=[]string)      // a gate passed with fixes: the fixes to make after the gate, with no second review
}

#Trace: {
	#Stamp...
	type:     "trace"
	links:    {[string]: [...#Text]} @go(,type=map[string][]string)
	orphans:  [...#Text]             @go(,type=[]string)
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

#Note: {
	#Stamp...
	type:         "note"
	id:           #Text                        @go(ID,type=string)
	session:      #Text                        @go(,type=string)
	step?:        #Text                        @go(,type=string)
	path?:        #Text                        @go(,type=string)
	text?:        string
	disposition?: #Text                        @go(,type=string) // a name of the Learn element's dispositions table (LN1.4)
	op?:          "keep" | "return" | "delete"                   // an ask to a note store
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
	// A step carries no state; a gate carries its state (WQ1.1).
	step: #Step & {
		kind: _
		if kind == "step" {state?: _|_}
		if kind == "gate" {state: "not ready" | "open" | "passed" | "failed"}
	}
	trace:   #Trace
	result:  #Result
	package: #Package
	log:     #Log
	note:    #Note
} @go(-)

// ---------------------------------------------------------------------------------------------------------------
// The hub reply (open point 1): every request can refuse. The refusal sits on the reply, outside each type (Q5).

#Refusal: {
	id?:         #Text @go(ID,type=string) // DEC-U81: a fixed text that a search of the code finds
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

// The story line an example or an error case comes from. contracts63.py checks it against stories/.
#From: {story: =~"^story-", line: #Text}

// ---------------------------------------------------------------------------------------------------------------
// The contract shapes (research section 3).

#RequestContract: {
	#name:    string
	asks:     string
	answers:  string
	commands: *[] | [...string]
	actions:  *[] | [...string]
	does:     string // text for people (was responder_does)
	reserved: *false | true
	act:      _
	if !reserved {act: null}
	if reserved {act: {...}}
	assume: #types[asks]
	if asks == "request" {assume: kind: #name...}
	guarantee: _
	examples: [string]: {
		from: *null | #From
		given: [string]:   _ // a value for each `in` port it reads, by standard name
		outside: [string]: _ // the state of an outside thing the responder owns before the ask
		before: [...{name: string, ask: _}]                // requests to the same responder, sent first
		calls:  [...{name: string, ask: _, reply: #Reply}] // every call it makes, in order, with its scripted reply
		ask:    assume
		acts:   *false | bool                              // true: the ask meets `act`; CUE checks the mark
		answer: guarantee                                  // a constraint, not a copy
		writes: [string]: _ // a constraint on each value it writes
		if !reserved {acts: false}
		if acts {
			// NOTE(cue-fix): the spread operator below may not be needed: it only matters
			// if the value is a closed struct, or closes a nested struct at a path which
			// the enclosing struct also declares.
			ask: (act & {actor: "person", proof: string})...
		}
		if reserved && !acts {ask: matchN(0, [act])}
	}
	errors: [string]: {
		from: *null | #From
		given: [string]:   _
		outside: [string]: _
		before: [...{name: string, ask: _}]
		calls:  [...{name: string, ask: _, reply: #Reply}]
		ask:    {type: asks, v: 1, ...}
		if asks == "request" {ask: kind: #name...}
		outside_assume: bool // true: the ask breaks `assume`; CUE checks the mark
		if outside_assume {ask: matchN(0, [assume])}
		if !outside_assume {
			// NOTE(cue-fix): the spread operator below may not be needed: it only matters
			// if the value is a closed struct, or closes a nested struct at a path which
			// the enclosing struct also declares.
			ask: assume...
		}
		reply: {refused: #Refusal} | {answer: guarantee}
		writes: [string]: _
	}
}

#ValueContract: {
	type:      string
	holds:     string                  // text for people
	many:      *"one" | "set" | "list" // open point 2: a value of many records is a set keyed by its ID field
	key?:      string
	commands:  *[] | [...string]
	actions:   *[] | [...string]
	invariant: _
	default:   #Fixture | #Unknown | *#Empty | invariant // * : an empty set meets #Empty and the invariant alike (CUE v0.18)
	examples: [string]: {
		from: *null | #From
		given: [string]:   _
		outside: [string]: _ // the state or event of an outside thing the writer owns or reads
		when:  [...{name: string, ask: _}]                // requests to the writer, sent in order
		calls: [...{name: string, ask: _, reply: #Reply}] // every call it makes, in order, with its scripted reply
		then:  invariant                                  // the value holds a message that meets this
	}
}

// Cross-name rules: a step or a call meets the assume of its name; a scripted answer meets its guarantee; a
// given or written value meets the invariant of its name.
#requests: [string]~(N,_): #RequestContract & {
	#name: N
	examples: [string]: {
		given: [string]~(V,_): #Fixture | #values[V].invariant
		before: [...{name: string, ask: #requests[name].assume}]
		calls:  [...{name: string, ask: #requests[name].assume, reply: {answer: #requests[name].guarantee} | {refused: #Refusal}}]
		writes: [string]~(V,_): #values[V].invariant
	}
	errors: [string]: {
		given: [string]~(V,_): #Fixture | #values[V].invariant
		before: [...{name: string, ask: #requests[name].assume}]
		calls:  [...{name: string, ask: #requests[name].assume, reply: {answer: #requests[name].guarantee} | {refused: #Refusal}}]
		writes: [string]~(V,_): #values[V].invariant
	}
}
#values: [string]: #ValueContract

// The inputs and calls of a value example meet the contracts of their names. This sits outside the pattern of
// #values: inside it, CUE v0.13.2 reports false conflicts.
#valueChecks: {for n, v in #values for en, e in v.examples {
	"\(n) \(en)": {
		given: {for g, d in e.given {(g): d... & (#Fixture | #values[g].invariant)}}
		when: [for w in e.when {w... & {ask: w.ask... & #requests[w.name].assume}}]
		calls: [for c in e.calls {
			name:  c.name
			ask:   c.ask... & #requests[c.name].assume
			reply: c.reply... & ({answer: #requests[c.name].guarantee} | {refused: #Refusal})
		}]
	}
}}

// Sets keyed by their ID field (open point 2).
#Sessions:    {[string]~(K,_): #Session & {session: K}}
#Items:       {[string]~(K,_): #Item & {path: K}}
#SettingsSet: {[string]~(K,_): #Settings & {key: K}}
#Steps:       {[string]~(K,_): #Step & {id: K}}
#Results:     {[string]~(K,_): #Result & {test: K}}
#Packages:    {[string]~(K,_): #Package & {id: K}}
#Notes:       {[string]~(K,_): #Note & {id: K}}

// ---------------------------------------------------------------------------------------------------------------
// Values (21)

#values: "session/events": {
	type:      "session"
	many:      "set"
	key:       "session"
	holds:     "start, resume, compaction and end of each agent session, with its id, role (main or worker) and package"
	invariant: #Sessions
	default:   #Empty // no session
	examples: "a compaction": {
		outside: harness: {session: "s-41", event: "compaction"}
		then: "s-41":     {event: "compaction", role: "main", harness: "claude-code"}
	}
}

#values: "items/changed": {
	type:      "item"
	many:      "set"
	key:       "path"
	holds:     "each item that changed on disk or whose shown values changed, with its path, template version and hash"
	invariant: #Items
	default:   #Empty // no change
	examples: "a hand edit of F12": {
		outside: "project-files":         {"docs/requirements/F12.md": "edited by hand"}
		then: "docs/requirements/F12.md": {template: "requirement/3", hash: =~"^9c1e"}
	}
}

#values: "settings/effective": {
	type:  "settings"
	many:  "set"
	key:   "key"
	holds: "every registered parameter with its effective value, its source (default, project, session) and who set it"
	invariant: #SettingsSet & {
		// cfg/set: a guard needs --why
		[string]~(K,_): {let R = self, if K =~ "^guard\\." && R.source != "default" {why!: #Text}}
	}
	default: #Fixture & {fixture: "settings/all-defaults-from-manifests.yaml"}
	examples: "a session setting": {
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		when: [{name: "cfg/set", ask: {args: {key: "finding.no-example", value: "warn", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}}]
		then: "finding.no-example": {value: "warn", source: "session", by: "person"}
	}
}

#values: "registry/manifests": {
	type:      "item"
	many:      "set"
	key:       "path"
	holds:     "the element manifests of the installed SE and its components; each declares its commands with their places, its help entries and its parameters (DEC-U21)"
	commands:  ["-h"]
	invariant: #Items & {[string]: fields: {commands: [...{...}], help: [...{...}], parameters: [...{...}]}}
	default:   #Fixture & {fixture: "item/manifests-built-into-se.yaml"}
	examples: "se -h": {
		from: {story: "story-03-continue-a-project", line: "se -h"}
		outside: installation: "the installed SE"
		then: [string]: fields: commands: [_, ...]
	}
}

#values: "steps/resolved": {
	type:      "step"
	many:      "set"
	key:       "id"
	holds:     "each step of the process as it is defined: guidance, tools, parameters, template versions, inputs, owned paths and definition hash; no state (WQ1.1)"
	invariant: #Steps
	default:   #Empty // no step in work
	examples: "step 6.3 in work": {
		given: "items/changed": #Fixture & {fixture: "item/project-at-step-6.3.yaml"}
		then: "6.3":            {kind: "step", guidance: ["contracts first"], tools: ["contracts63"]}
	}
	examples: "CR-4 at chapter 3": {
		given: "items/changed": #Fixture & {fixture: "item/project-with-cr-4-at-chapter-3.yaml"}
		then: "3.1":            {kind: "step", changes: ["CR-4"]}
	}
}

#values: "steps/gates": {
	type:      "step"
	many:      "set"
	key:       "id"
	holds:     "each gate with its state (not ready, open, passed, failed) and its open points"
	actions:   ["open the process view"]
	invariant: #Steps & {[string]: {kind: "gate", state: "not ready" | "open" | "passed" | "failed"}}
	default:   #Fixture & {fixture: "step/every-gate-not-ready.yaml"}
	examples: "gate 6 open": {
		given: "items/changed": #Fixture & {fixture: "item/project-at-gate-6.yaml"}
		then: "gate-6":         {state: "open", open_points: 2}
	}
	examples: "the process view with CR-4": {
		from: {story: "story-03.2-feed-forward-a-late-idea", line: "cockpit: open the process view"}
		given: "items/changed": #Fixture & {fixture: "item/project-with-cr-4-at-chapter-3.yaml"}
		then: [string]:         {kind: "gate"}
	}
	examples: "the process view at gate 6": {
		from: {story: "story-12-run-the-build-in-streams", line: "cockpit: open the process view"}
		given: "items/changed": #Fixture & {fixture: "item/project-at-gate-6.yaml"}
		then: "gate-6":         {state: "open"}
	}
}

#Q5Finding: {rule: _, severity: _, cause: _, expectation: _, remedy: _, link: _, ...}
#Findings:  {[string]~(K,_): #Finding & {id: K}}

#values: "findings/checks": {
	type:      "finding"
	many:      "set"
	key:       "id"
	holds:     "the open findings of the monitors, the prose check and the tests"
	invariant: #Findings
	default:   #Unknown // shown as "?", never as no findings
	examples: "a link that names no item": {
		given: "items/changed":                #Fixture & {fixture: "item/plan-links-f99.yaml"}
		then: "links.missing@docs/plan.md:14": {rule: "links.missing", severity: "error", path: "docs/plan.md", line: 14, cause: "link [[F99]] names no item", expectation: "every link names an existing item", remedy: "fix the link or add F99", link: "se help links.missing"}
	}
}

#values: "findings/items": {
	type:      "finding"
	many:      "set"
	key:       "id"
	holds:     "the items that cannot be read (bad YAML, unknown template)"
	invariant: #Findings
	default:   #Unknown
	examples: "bad YAML in F12": {
		outside: "project-files":                          {"docs/requirements/F12.md": "bad YAML"}
		then: "items.unreadable@docs/requirements/F12.md": #Q5Finding & {severity: "error", rule: "items.unreadable", path: "docs/requirements/F12.md"}
	}
}

#values: "findings/process": {
	type:      "finding"
	many:      "set"
	key:       "id"
	holds:     "findings of the process: a step output missing, a template version out of date"
	invariant: #Findings
	default:   #Unknown
	examples: "an output of step 6.3 is missing": {
		given: "items/changed":          #Fixture & {fixture: "item/step-6.3-without-output.yaml"}
		then: "step.output-missing@6.3": #Q5Finding & {severity: "warning", rule: "step.output-missing", step: "6.3"}
	}
}

#values: "findings/install": {
	type:      "finding"
	many:      "set"
	key:       "id"
	holds:     "findings of the installation: the project needs another SE version, an installed file differs"
	invariant: #Findings
	default:   #Unknown
	examples: "the project needs SE 0.10": {
		outside: installation:           {version: "0.9", project_needs: "0.10"}
		then: "install.version@se.yaml": #Q5Finding & {rule: "install.version", severity: "error", cause: "this project needs SE 0.10; you have 0.9", remedy: "run se/RUNME setup upgrade"}
	}
}

#values: "findings/hub": {
	type:      "finding"
	many:      "set"
	key:       "id"
	holds:     "the findings of the machine that the hub daemon runs on with, such as a taken port of the local door (HUB1.9)"
	invariant: #Findings
	default:   #Unknown
	examples: "the port of the local door is taken": {
		outside: "local-door": {port: 27190, taken: true}
		then: "hub.port.taken": #Q5Finding & {rule: "hub.port.taken", severity: "critical", remedy: "RUNME setup install --new-port"}
	}
}

#values: "trace/current": {
	type:      "trace"
	holds:     "the trace derived from what exists: links, orphans, suspects, clipped branches, per requirement"
	actions:   ["open the trace"]
	invariant: #Trace
	default:   #Unknown
	examples: "F12 has 2 suspects": {
		given: "items/changed": #Fixture & {fixture: "item/f12-with-two-suspects.yaml"}
		then: suspects: F12: [_, _]
	}
	examples: "the trace after CR-4": {
		from: {story: "story-03.2-feed-forward-a-late-idea", line: "cockpit: open the trace, filter \"iteration: 2 and downstream: CR-4\""}
		given: "items/changed": #Fixture & {fixture: "item/project-with-cr-4-at-chapter-3.yaml"}
		then: links: "CR-4": [_, ...]
	}
}

#values: "results/tests": {
	type:      "result"
	many:      "set"
	key:       "test"
	holds:     "each test result for its inputs' hash, with the green points it serves"
	invariant: #Results
	default:   #Empty // no result: every test counts as not run
	examples: "row 4 of story 3 passes": {
		given: "items/changed": #Fixture & {fixture: "item/story-03-row-4-inputs.yaml"}
		then: "story-03/row-4": {inputs: =~"^5d2a", pass: true}
	}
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
	examples: "a failing release": {
		given: "items/changed": #Fixture & {fixture: "item/project-with-an-open-warning.yaml"}
		when: [{name: "release/start", ask: {args: {}, actor: "person", proof: "typed command"}}]
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "programs/run", ask: {args: program: "go"}, reply: answer: {text: "FAIL", needs_person: false}},
		]
		then: values: fails: [_, ...]
	}
}

#values: "work/packages": {
	type:      "package"
	many:      "set"
	key:       "id"
	holds:     "each work package with its state (planned, ready, input waiting, input blessed, taken, output waiting, sent back, merged, backlogged), its age in its state, its taker and its issue"
	actions:   ["open the queue", "in the queue, open"]
	invariant: #Packages
	default:   #Empty // no package
	examples: "WP-12 output waiting": {
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12.yaml"}
		then: "WP-12":           {state: "output waiting", since: _}
	}
	examples: "the queue": {
		from: {story: "story-10-bless-a-work-item", line: "cockpit: open the queue"}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12.yaml"}
		then: "WP-12":           {state: "input waiting"}
	}
}

#values: "plan/schedule": {
	type:      "package"
	many:      "set"
	key:       "id"
	holds:     "the plan: each package with its stream, reviewer, start and end, the sync points and green points, and the projection against the deadline (F58.b, PL1)"
	actions:   ["open the progress map"]
	invariant: #Packages
	default:   #Empty // no plan
	examples: "the progress map": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: open the progress map"}
		given: "steps/resolved": #Fixture & {fixture: "step/blessed-plan-two-fronts.yaml"}
		then: [string]:          {stream: _, reviewer: _, green_points: _}
	}
	examples: "the progress map of the streams": {
		from: {story: "story-12-run-the-build-in-streams", line: "cockpit: open the progress map"}
		given: "steps/resolved": #Fixture & {fixture: "step/blessed-plan-two-streams.yaml"}
		then: [string]:          {stream: _, reviewer: _, green_points: _}
	}
}

#values: "work/state": {
	type:     "state"
	holds:    "the status summary (DEC-U17), one producer for every surface: Q (items waiting for the person), N (open notes), S (specification issues: trace errors, suspects, unneeded items), I W E C (open findings by severity), the step in work or a foreign project, the out-of-date steps, and the state of each step (WQ1.1: the Work queue owns the step states)"
	commands: ["status"]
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
		foreign?:                                  #Text
		out_of_date?:                              [...#Text]
		steps?:                                    {[string]: "green" | "unknown" | "out of date"} // each step's state (WQ1.1)
	}}
	default: {type: "state", v: 1, kind: "status", values: {Q: "?", N: "?", S: "?", I: "?", W: "?", E: "?", C: "?"}}
	examples: "se status": {
		from: {story: "story-03-continue-a-project", line: "se status"}
		given: {
			"steps/resolved":  #Fixture & {fixture: "step/brake-test-rig-iteration-2-step-3.2.yaml"}
			"findings/checks": #Fixture & {fixture: "finding/i2-w1.yaml"}
			"notes/open":      #Fixture & {fixture: "note/two-open.yaml"}
			"trace/current":   #Fixture & {fixture: "trace/four-issues.yaml"}
			"work/packages":   #Fixture & {fixture: "package/three-waiting.yaml"}
		}
		then: values: {Q: 3, N: 2, S: 4, I: 2, W: 1, E: 0, C: 0, project: "brake-test-rig", step: "3.2"}
	}
}

#values: "notes/open": {
	type:      "note"
	many:      "set"
	key:       "id"
	holds:     "the open notes the collectors can reach, with their count; never the text outside the private store"
	invariant: #Notes & {[string]: {text?: _|_, op?: _|_, disposition?: _|_}} // never the text; an open note has no disposition
	default:   #Unknown                                                       // shown as "N?"
	examples: "two open notes": {
		when: [
			{name: "notes/add", ask: {args: text: "check whether the cold start test needs a climate chamber", actor: "person", proof: "typed command", session: "s-41"}},
			{name: "notes/add", ask: {args: text: "writing the examples took longer than the requirement", actor: "person", proof: "typed command", session: "s-41"}},
		]
		calls: [
			{name: "notes/artifact", ask: {op: "keep", session: "s-41"}, reply: answer: {id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}},
			{name: "notes/artifact", ask: {op: "keep", session: "s-41"}, reply: answer: {id: "n-2", session: "s-41", text: "writing the examples took longer than the requirement"}},
		]
		then: {"n-1": {session: "s-41"}, "n-2": {session: "s-41"}}
	}
}

#values: "benchmark/advice": {
	type:      "answer"
	holds:     "the benchmark's recommendation at a release or before an overhaul: run or skip, with its reasons; only where the benchmark component is installed"
	invariant: #Answer
	default:   #Empty // no advice: the benchmark is not installed
	examples: "advice at the release of 0.4.0": {
		given: "release/status": {type: "state", v: 1, kind: "release", values: {phase: "waiting for the person", passes: ["suite"], fails: []}}
		// BM1.2: the earlier runs; with none of this model the advice is run
		calls: [{name: "items/query", ask: {args: template: "benchmark-run"}, reply: answer: {}}]
		then:  {text: =~"^Run", needs_person: true}
	}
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
	examples: "an update is out": {
		outside: installation: {version: "0.9.1", newest: "0.9.2"}
		then: fields:          {version: =~"^0\\.", update: true}
	}
}

#values: "clock/minute": {
	type:      "state"
	holds:     "the time cut to the minute, and a push each minute (quackitect's clock)"
	invariant: #State & {kind: "clock", values: minute: =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}Z$"}
	default:   #Empty // no time
	examples: "09:12": {
		outside: clock: "2026-12-14T09:12:41Z"
		then: {kind: "clock", values: minute: "2026-12-14T09:12Z"}
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Requests (41)

#requests: "guard/check": {
	asks:      "action"
	answers:   "verdict"
	does:      "the guard verdict for any actor: block list, guards as settings (a guard switched off lets its actions through), the F64 rung and its proof for reserved acts"
	assume:    #Action
	guarantee: #Verdict
	examples: "a force push by the agent": {
		given: "settings/effective": #Fixture & {fixture: "settings/all-defaults-from-manifests.yaml"}
		ask:    {actor: "agent", via: "hook", tool: "git", args: ["push", "--force", "origin", "main"], paths: []}
		answer: {allow: false, guard: "git.force-push", expectation: =~"se push", remedy: =~"se push"}
	}
	errors: "an unknown actor or a missing proof": {
		ask:            {actor: "robot", via: "hook", tool: "git", args: ["push"], paths: []}
		outside_assume: true
		reply: refused: {cause: "the actor robot is unknown", expectation: "the actor is a person, an agent or a worker", remedy: "send the action with a known actor"}
	}
	errors: "a missing proof": {
		ask:            {actor: "person", via: "page", tool: "se", args: ["work", "bless"], paths: [], act: "bless"}
		outside_assume: false
		reply: refused: {cause: "a reserved act without the proof of a person", expectation: "a reserved act carries a page button, a shell prompt or a typed command", remedy: "press the button on the page, or answer the shell prompt"}
	}
}

#requests: "next/get": {
	asks:     "request"
	answers:  "answer"
	commands: ["next"]
	does:     "the next action toward the goal for this role, computed, nothing written"
	assume: args: close({})
	guarantee: #Answer & {text: #Text}
	examples: "/se:next in story 3": {
		from: {story: "story-03-continue-a-project", line: "/se:next"}
		given: "steps/resolved": #Fixture & {fixture: "step/brake-test-rig-iteration-2-step-3.2.yaml"}
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
	}
	examples: "se next": {
		from: {story: "story-03-continue-a-project", line: "se next"}
		given: "steps/resolved": #Fixture & {fixture: "step/brake-test-rig-iteration-2-step-3.2.yaml"}
		ask: {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "/se:next with CR-4": {
		from: {story: "story-03.2-feed-forward-a-late-idea", line: "/se:next"}
		given: {
			"steps/resolved": #Fixture & {fixture: "step/cr-4-at-chapter-3.yaml"}
			"trace/current":  #Fixture & {fixture: "trace/cr-4-suspects.yaml"}
		}
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
	}
}

#requests: "cfg/get": {
	asks:     "request"
	answers:  "settings"
	commands: ["cfg get"]
	does:     "shows each setting that differs from its default, with its source, or the ones a query matches"
	assume: args: close({query: #Text})
	guarantee: #SettingsSet
	examples: "one key": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg get finding.no-example"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		before: [{name: "cfg/set", ask: {args: {key: "finding.no-example", value: "warn", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}}]
		ask:    {args: query: "finding.no-example", actor: "person", proof: "typed command", session: "s-41"}
		answer: "finding.no-example": {value: "warn", source: "session", by: "person"}
	}
	examples: "every key": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg get *"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		ask: {args: query: "*", actor: "person", proof: "typed command", session: "s-41"}
	}
}

#requests: "cfg/set": {
	asks:     "request"
	answers:  "settings"
	commands: ["cfg set"]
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
	examples: "a chat setting": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set finding.no-example warn"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "finding.no-example", value: "warn", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}
		answer: "finding.no-example": {value: "warn", was: "error", source: "session", by: "person"}
		writes: "settings/effective": "finding.no-example": {value: "warn", source: "session"}
	}
	examples: "twelve chat settings in a batch": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set finding.* warn --batch"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-12-finding-parameters.yaml"}
		calls: [{name: "log/append", ask: {kind: "operation"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "finding.*", value: "warn", scope: "session", batch: true}, actor: "person", proof: "typed command", session: "s-41"}
		answer: [=~"^finding\\."]: {value: "warn", source: "session"}
		writes: "settings/effective": [=~"^finding\\."]: {value: "warn", source: "session"}
	}
	examples: "a project setting from the shell": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set finding.no-example warn --project --why \"the old requirements have no examples yet\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		ask:  {args: {key: "finding.no-example", value: "warn", scope: "project", why: "the old requirements have no examples yet"}, actor: "person", proof: "typed command"}
		acts: true
		answer: "finding.no-example": {value: "warn", source: "project", by: "person", why: "the old requirements have no examples yet"}
		writes: "settings/effective": "finding.no-example": {value: "warn", source: "project", why: "the old requirements have no examples yet"}
	}
	examples: "every guard off for the chat": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set guard.* off --batch --why \"spike, thrown away tomorrow\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-guards.yaml"}
		calls: [{name: "log/append", ask: {kind: "override"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "guard.*", value: "off", scope: "session", batch: true, why: "spike, thrown away tomorrow"}, actor: "person", proof: "typed command", session: "s-41"}
		acts:  true
		answer: [=~"^guard\\."]: {value: "off", source: "session", by: "person", why: "spike, thrown away tomorrow"}
		writes: "settings/effective": [=~"^guard\\."]: {value: "off", source: "session"}
	}
	examples: "a guard off for the project": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set guard.no-example off --project --why \"the old requirements have no examples yet\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-guards.yaml"}
		calls: [{name: "log/append", ask: {kind: "override"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: {key: "guard.no-example", value: "off", scope: "project", why: "the old requirements have no examples yet"}, actor: "person", proof: "typed command"}
		acts:  true
		answer: "guard.no-example": {value: "off", source: "project", by: "person", why: "the old requirements have no examples yet"}
		writes: "settings/effective": "guard.no-example": {value: "off", source: "project"}
	}
	examples: "a component off for the project": {
		from: {story: "story-03.1-change-how-se-behaves", line: "se cfg set component.release-notes off --project --why \"we release no notes\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-component-release-notes.yaml"}
		ask:  {args: {key: "component.release-notes", value: "off", scope: "project", why: "we release no notes"}, actor: "person", proof: "typed command"}
		acts: true
		answer: "component.release-notes": {value: "off", source: "project"}
		writes: "settings/effective": "component.release-notes": {value: "off", source: "project"}
	}
	examples: "the deadline": {
		from: {story: "story-12-run-the-build-in-streams", line: "se cfg set plan.deadline 2027-03-01 --project --why \"first customer delivery\""}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-plan-deadline.yaml"}
		ask:  {args: {key: "plan.deadline", value: "2027-03-01", scope: "project", why: "first customer delivery"}, actor: "person", proof: "typed command"}
		acts: true
		answer: "plan.deadline": {value: "2027-03-01", source: "project", why: "first customer delivery"}
		writes: "settings/effective": "plan.deadline": {value: "2027-03-01", source: "project"}
	}
	errors: "project scope from an agent": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set finding.no-example warn --project"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		ask:            {args: {key: "finding.no-example", value: "warn", scope: "project"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "a project setting is set in the shell or on the cockpit's settings view", expectation: "the person sets a project setting", remedy: "type se cfg set ... --project in the shell, or use the cockpit's settings view"}
	}
	errors: "two matches without --batch": {
		from: {story: "story-03.1-change-how-se-behaves", line: "/se:cfg set finding.* warn"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-12-finding-parameters.yaml"}
		ask:            {args: {key: "finding.*", value: "warn", scope: "session"}, actor: "person", proof: "typed command", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "the key matches 12 settings and a batch write needs --batch", expectation: "a key that matches more than one setting comes with --batch", remedy: "give --batch, or a key that matches one setting"}
	}
	errors: "a chat setting from the shell": {
		from:           {story: "story-03.1-change-how-se-behaves", line: "se cfg set finding.no-example warn"}
		ask:            {args: {key: "finding.no-example", value: "warn", scope: "session"}, actor: "person", proof: "typed command"}
		outside_assume: true
		reply: refused: {cause: "the shell has no chat; give --project", expectation: "a chat setting comes from a chat", remedy: "give --project, or type the command in the chat"}
	}
}

#requests: "help/ask": {
	asks:     "request"
	answers:  "answer"
	commands: ["help"]
	does:     "answers a question about SE from the registered help entries; names the command that does what is asked; runs nothing"
	assume: args: close({question?: string}) // no question: the general help, as -h gives for every command
	guarantee: #Answer & {text: #Text}
	examples: "the general help": {
		from: {story: "story-03-continue-a-project", line: "se help"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "how does a step work": {
		from: {story: "story-02-start-a-project", line: "/se:help how does a step work?"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "how does a step work?", actor: "person", proof: "typed command", session: "s-41"}
	}
	examples: "what is DSM, in the chat": {
		from: {story: "story-03-continue-a-project", line: "/se:help what is DSM?"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "what is DSM?", actor: "person", proof: "typed command", session: "s-41"}
		answer: link: #Text
	}
	examples: "what is DSM, in the shell": {
		from: {story: "story-03-continue-a-project", line: "se help DSM"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "DSM", actor: "person", proof: "typed command"}
		answer: link: #Text
	}
	examples: "gate has no exact entry": {
		from: {story: "story-03-continue-a-project", line: "se help gate"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "gate", actor: "person", proof: "typed command"}
		answer: lines: [_, ...]
	}
	examples: "what do we do next": {
		from: {story: "story-03-continue-a-project", line: "/se:help what do we do next?"}
		given: "registry/manifests": #Fixture & {fixture: "item/registry-help-entries.yaml"}
		ask: {args: question: "what do we do next?", actor: "person", proof: "typed command", session: "s-41"}
		answer: text: =~"se next"
	}
}

#DocPath: =~"\\.md$"

#requests: "doc/create": {
	asks:     "request"
	answers:  "answer"
	does:     "creates an SE document from a template through the write gate: its Markdown home and its first snapshot; a wrong value is refused with the values the template allows there (SET1.1)"
	assume: args: close({template: #Text, path: #DocPath, state?: "draft" | "complete", instance: {...} | string})
	guarantee: #Answer & {text: =~"^created ", lines: [string]}
	commands: ["doc create"]
	examples: "an agent creates the transport matrix": {
		outside: "se-documents": {}
		ask: {args: {template: "pugh", path: "docs/transport.md", state: "complete", instance: "{\"title\":\"How the team travels to the test site\",\"criteria\":[{\"key\":\"cost\",\"label\":\"Cost\",\"weight\":3}],\"candidates\":[{\"key\":\"car\",\"label\":\"Car\",\"marks\":{\"cost\":{\"mark\":0}}},{\"key\":\"train\",\"label\":\"Train\",\"marks\":{\"cost\":{\"mark\":1,\"because\":\"cheaper\"}}}],\"datum\":\"car\"}"}, actor: "agent", session: "s-41"}
		answer: text: =~"^created docs/transport.md"
	}
	errors: "a mark the template does not allow": {
		outside: "se-documents": {}
		ask: {args: {template: "pugh", path: "docs/transport.md", state: "complete", instance: "{\"title\":\"T\",\"criteria\":[{\"key\":\"cost\",\"label\":\"Cost\",\"weight\":3}],\"candidates\":[{\"key\":\"car\",\"label\":\"Car\",\"marks\":{\"cost\":{\"mark\":0}}},{\"key\":\"train\",\"label\":\"Train\",\"marks\":{\"cost\":{\"mark\":3}}}],\"datum\":\"car\"}"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {id: "doc.refused", cause: =~"/candidates/1/marks/cost/mark is 3; allowed: -2, -1, 0, 1, 2", expectation: #Text, remedy: #Text}
	}
}

#requests: "doc/patch": {
	asks:     "request"
	answers:  "answer"
	does:     "changes an SE document by a JSON Patch (RFC 6902), all or nothing, through the write gate; a test of /_hash checks the base (SET1.1)"
	assume: args: close({path: #DocPath, patch: [...{...}] | string, state?: "draft" | "complete"})
	guarantee: #Answer & {text: =~"^patched ", lines: [string]}
	commands: ["doc patch"]
	examples: "an agent fixes a mark on its base": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix, hash 9f2c41d07a3b5e18"}
		ask: {args: {path: "docs/transport.md", patch: "[{\"op\":\"test\",\"path\":\"/_hash\",\"value\":\"9f2c41d07a3b5e18\"},{\"op\":\"replace\",\"path\":\"/candidates/1/marks/cost/mark\",\"value\":2}]"}, actor: "agent", session: "s-41"}
		answer: text: =~"^patched docs/transport.md"
	}
	errors: "a stale base": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix, hash 9f2c41d07a3b5e18"}
		ask: {args: {path: "docs/transport.md", patch: "[{\"op\":\"test\",\"path\":\"/_hash\",\"value\":\"0000000000000000\"},{\"op\":\"replace\",\"path\":\"/title\",\"value\":\"New\"}]"}, actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {id: "doc.patch", cause: =~"base hash", expectation: #Text, remedy: #Text}
	}
}

#requests: "doc/get": {
	asks:     "request"
	answers:  "answer"
	does:     "gives an SE document with its hash, read through the write gate; a home that a person broke is refused with the last good snapshot (SET1.1)"
	assume: args: close({path?: #DocPath, from?: =~"\\.(html|md)$"}) // the home, or a page that doc/render wrote
	guarantee: #Answer & {text: =~"^read ", lines: [string]}
	commands: ["doc get"]
	examples: "the agent reads the matrix": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix"}
		ask: {args: path: "docs/transport.md", actor: "agent", session: "s-41"}
		answer: text: "read docs/transport.md"
	}
	errors: "a home a person broke": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix with the mark 5"}
		ask: {args: path: "docs/transport.md", actor: "person", proof: "typed command"}
		outside_assume: false
		reply: refused: {id: "doc.refused", cause: =~"is 5; allowed: -2, -1, 0, 1, 2", expectation: #Text, remedy: =~"last good snapshot"}
	}
}

#requests: "doc/render": {
	asks:     "request"
	answers:  "answer"
	does:     "writes the standalone HTML page of an SE document; the page holds the document in a data block, and the answer lists what the page does not show (SET1.1)"
	assume: args: close({path: #DocPath, out?: =~"\\.(html|md)$", adapter?: "html" | "markdown"})
	guarantee: #Answer & {text: =~"^rendered ", link: =~"\\.(html|md)$"} // lines: the coverage report (SET1.2)
	commands: ["doc render"]
	examples: "the person renders the matrix": {
		outside: "se-documents": {"docs/transport.md": "the transport matrix"}
		ask: {args: path: "docs/transport.md", actor: "person", proof: "typed command"}
		answer: {text: "rendered docs/transport.md to docs/transport.html", link: "docs/transport.html"}
	}
}

#requests: "project/new": {
	asks:     "request"
	answers:  "answer"
	commands: ["new"]
	does:     "makes a new SE project: a Git repository with se.yaml and the process's first items"
	assume: args: close({name: #Text})
	guarantee: #Answer
	examples: "brake-test-rig": {
		from: {story: "story-02-start-a-project", line: "se new brake-test-rig"}
		given: "install/record": #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
		calls: [{name: "vc/write", ask: {args: op: "init"}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: name: "brake-test-rig", actor: "agent", session: "s-41"}
	}
	errors: "the folder is already a Git repository": {
		given: "install/record": #Fixture & {fixture: "item/install-record-of-the-running-binary.yaml"}
		calls:          [{name: "vc/write", ask: {args: op: "init"}, reply: refused: {cause: "a Git repository exists here", expectation: "se new starts in a folder without Git", remedy: "run se new in an empty folder"}}]
		ask:            {args: name: "brake-test-rig", actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "a Git repository exists here", expectation: "se new starts in a folder without Git", remedy: "run se new in an empty folder"}
	}
}

#requests: "notes/add": {
	asks:     "request"
	answers:  "answer"
	commands: ["note"]
	does:     "records a note with its source in the notes store and returns at once"
	assume: args: close({text: #Text})
	guarantee: #Answer
	examples: "a note on the climate chamber": {
		from:  {story: "story-03.2-feed-forward-a-late-idea", line: "/se:note check whether the cold start test needs a climate chamber"}
		calls: [{name: "notes/artifact", ask: {op: "keep", text: "check whether the cold start test needs a climate chamber", session: "s-41"}, reply: answer: {id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}}]
		ask:   {args: text: "check whether the cold start test needs a climate chamber", actor: "person", proof: "typed command", session: "s-41"}
		answer: text: =~"noted"
		writes: "notes/open": "n-1": {session: "s-41"}
	}
	examples: "a note on the examples": {
		from:  {story: "story-07-se-learns-from-its-own-work", line: "/se:note writing the examples took longer than the requirement"}
		calls: [{name: "notes/artifact", ask: {op: "keep", text: "writing the examples took longer than the requirement", session: "s-41"}, reply: answer: {id: "n-2", session: "s-41", text: "writing the examples took longer than the requirement"}}]
		ask:   {args: text: "writing the examples took longer than the requirement", actor: "person", proof: "typed command", session: "s-41"}
		answer: text: =~"noted"
		writes: "notes/open": "n-2": {session: "s-41"}
	}
}

#requests: "notes/list": {
	asks:    "request"
	answers: "note"
	does:    "returns the open notes the person may read, from the private store"
	assume: args: close({})
	guarantee: #Note
	examples: "a click on N": {
		calls:  [{name: "notes/artifact", ask: {op: "return", id: "n-1"}, reply: answer: {id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}}]
		ask:    {args: {}, actor: "person", proof: "page button"}
		answer: {id: "n-1", text: #Text}
	}
}

#requests: "notes/collect": {
	asks:    "request"
	answers: "answer"
	does:    "drafts a report with one entry per open note (for a worker, its field report); asked again, checks the filled report, gives every note its disposition from the Learn element's table and deletes every collected note"
	assume: args: close({package?: #Text, at?: #Text}) // at: the gate's step or the retro, for the report's name
	guarantee: #Answer
	examples: "a worker finishes WP-12": {
		calls: [
			{name: "items/put", ask: {source: "learn", args: {path: "docs/findings/field-report-WP-12.md", template: "finding"}}, reply: answer: {path: "docs/findings/field-report-WP-12.md", template: "finding", hash: "b1", fields: {}, body: ""}},
		]
		ask: {args: package: "WP-12", actor: "worker", session: "w-12"}
		answer: text: =~"to fill"
	}
}

#requests: "retro/run": {
	asks:     "request"
	answers:  "answer"
	commands: ["retro"]
	does:     "runs the overhaul first when one is due, then the retro; writes the retro report page"
	assume: args: close({})
	guarantee: #Answer
	examples: "/se:retro": {
		from: {story: "story-07-se-learns-from-its-own-work", line: "/se:retro"}
		given: "settings/effective": #Fixture & {fixture: "settings/all-defaults-from-manifests.yaml"}
		calls: [
			{name: "log/read", ask: {args: {}}, reply: answer: [{type: "log", v: 1, session: "s-41", kind: "override", text: "guard.no-example off"}]},
			{name: "items/put", ask: {source: "learn", args: {path: "docs/retro/retro-3.md", template: "retro-report"}}, reply: answer: {path: "docs/retro/retro-3.md", template: "retro-report", hash: "b2", fields: {}, body: ""}},
		]
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
		answer: link: #Text
	}
}

#requests: "retro/accept": {
	asks:    "request"
	answers: "answer"
	actions: ["on proposal 2, press \"Accept\""]
	does:    "accepts a retro proposal and builds its tool; not a reserved act (F22.e)"
	assume: args: close({proposal: int & >0})
	guarantee: #Answer
	examples: "accept proposal 2": {
		from:  {story: "story-07-se-learns-from-its-own-work", line: "retro report: on proposal 2, press \"Accept\""}
		calls: [{name: "programs/run", ask: {args: {program: "go", args: ["build", ...]}}, reply: answer: {text: "", needs_person: false}}]
		ask:   {args: proposal: 2, actor: "person", proof: "page button"}
	}
}

#requests: "checks/verdict": {
	asks:    "request"
	answers: "verdict"
	does:    "the verdict for a tree and a target (CK1 D3): dev refuses on any open error or critical finding; release also on a warning; a verdict for the same tree is reused"
	assume: args: close({tree: #Text, target: "dev" | "release"})
	guarantee: #Verdict
	examples: "the merged tree of WP-12": {
		given: "items/changed": #Fixture & {fixture: "item/clean-tree.yaml"}
		ask: {args: {tree: "4f2a1c", target: "dev"}, actor: "agent", session: "w-12"}
		answer: allow: true
	}
	errors: "an open error finding": {
		given: "items/changed": #Fixture & {fixture: "item/plan-links-f99.yaml"}
		ask:            {args: {tree: "4f2a1c", target: "dev"}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: answer: {allow: false, cause: =~"F99"}
	}
}

#requests: "release/start": {
	asks:     "request"
	answers:  "answer"
	commands: ["release"]
	does:     "merges into the release branch, runs the release suite and every monitor at full strictness, in the background; the result comes as release/status"
	assume: args: close({})
	guarantee: #Answer
	examples: "/se:release": {
		from: {story: "story-05-deliver", line: "/se:release"}
		given: "items/changed": #Fixture & {fixture: "item/project-with-an-open-warning.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "programs/run", ask: {args: program: "go"}, reply: answer: {text: "FAIL", needs_person: false}},
		]
		ask: {args: {}, actor: "person", proof: "typed command", session: "s-41"}
		writes: "release/status": values: fails: [_, ...]
	}
	examples: "se release": {
		from: {story: "story-05-deliver", line: "se release"}
		given: "items/changed": #Fixture & {fixture: "item/clean-tree.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "programs/run", ask: {args: program: "go"}, reply: answer: {text: "ok", needs_person: false}},
		]
		ask: {args: {}, actor: "person", proof: "typed command"}
		writes: "release/status": values: {phase: "waiting for the person", fails: []}
	}
	examples: "se release of SE 0.4.0": {
		from: {story: "story-09-develop-and-release-se", line: "se release"}
		given: "items/changed": #Fixture & {fixture: "item/se-0.4.0-clean.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "programs/run", ask: {args: program: "go"}, reply: answer: {text: "ok", needs_person: false}},
		]
		ask: {args: {}, actor: "person", proof: "typed command"}
		writes: "release/status": values: phase: "waiting for the person"
	}
}

#requests: "release/confirm": {
	asks:     "request"
	answers:  "verdict"
	actions:  ["press \"Release"]
	does:     "pushes the release branch and tags it, when no warning, error or critical finding is open"
	reserved: true
	act:      {}
	assume: args: close({version: #Text})
	guarantee: #Verdict
	examples: "press Release 1.2.0": {
		from: {story: "story-05-deliver", line: "release confirmation: press \"Release 1.2.0\""}
		given: "items/changed": #Fixture & {fixture: "item/clean-tree.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "push", branch: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "tag", name: "v1.2.0"}}, reply: answer: {text: "", needs_person: false}},
		]
		ask:  {args: version: "1.2.0", actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "release/status": values: phase: "shipped"
	}
	examples: "y at the shell prompt": {
		given: "items/changed": #Fixture & {fixture: "item/clean-tree.yaml"}
		calls: [
			{name: "vc/write", ask: {args: {op: "push", branch: "release"}}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "tag", name: "v1.2.0"}}, reply: answer: {text: "", needs_person: false}},
		]
		ask:  {args: version: "1.2.0", actor: "person", proof: "shell prompt"}
		acts: true
		answer: allow: true
		writes: "release/status": values: phase: "shipped"
	}
}

#requests: "benchmark/run": {
	asks:     "request"
	answers:  "answer"
	commands: ["benchmark run", "benchmark"]
	does:     "runs the benchmark on the person's yes, in its own sessions; writes each result into the history"
	assume: args: close({no_ask?: true})
	guarantee: #Answer
	examples: "se benchmark run": {
		from: {story: "story-09-develop-and-release-se", line: "se benchmark run"}
		given: "release/status": {type: "state", v: 1, kind: "release", values: {phase: "waiting for the person"}}
		ask:    {args: {}, actor: "person", proof: "typed command"}
		answer: {needs_person: true, text: =~"Run the benchmark on 0\\.4\\.0"}
	}
	examples: "se benchmark run --no-ask": {
		from: {story: "story-09-develop-and-release-se", line: "se benchmark run --no-ask"}
		// BM1.2: the earlier runs of the model, then per task one session with SE and one without, then the record
		calls: [
			{name: "items/query", ask: {args: template: "benchmark-run"}, reply: answer: {}},
			{name: "session/start", ask: {args: {role: "worker", se: "on"}}, reply: answer: {event: "start", session: "b-1", role: "worker", harness: "claude-code"}},
			{name: "session/start", ask: {args: {role: "worker", se: "off"}}, reply: answer: {event: "start", session: "b-2", role: "worker", harness: "claude-code"}},
			{name: "items/put", ask: {source: "benchmark", args: template: "benchmark-run"}, reply: answer: {path: "tools/benchmark/history/0.4.0-opus-4-1a2b3c4d.md", template: "benchmark-run", hash: "b1", fields: {}, body: ""}},
		]
		ask: {args: no_ask: true, actor: "person", proof: "typed command"}
		answer: text: =~"tools/benchmark/history/"
	}
	examples: "/se:benchmark": {
		from: {story: "story-09-develop-and-release-se", line: "/se:benchmark"}
		// BM1.2: the earlier runs of the model, then per task one session with SE and one without, then the record
		calls: [
			{name: "items/query", ask: {args: template: "benchmark-run"}, reply: answer: {}},
			{name: "session/start", ask: {args: {role: "worker", se: "on"}}, reply: answer: {event: "start", session: "b-1", role: "worker", harness: "claude-code"}},
			{name: "session/start", ask: {args: {role: "worker", se: "off"}}, reply: answer: {event: "start", session: "b-2", role: "worker", harness: "claude-code"}},
			{name: "items/put", ask: {source: "benchmark", args: template: "benchmark-run"}, reply: answer: {path: "tools/benchmark/history/0.4.0-opus-4-1a2b3c4d.md", template: "benchmark-run", hash: "b1", fields: {}, body: ""}},
		]
		ask: {args: no_ask: true, actor: "agent", session: "s-41"}
		answer: text: =~"tools/benchmark/history/"
	}
}

#requests: "benchmark/history": {
	asks:     "request"
	answers:  "answer"
	commands: ["benchmark history"]
	does:     "lists and compares the benchmark history; takes the filter language"
	assume: args: close({filter?: #Text, head?: int & >0})
	guarantee: #Answer
	examples: "the history": {
		from:  {story: "story-09-develop-and-release-se", line: "se benchmark history"}
		calls: [{name: "items/query", ask: {args: {}}, reply: answer: {}}]
		ask:   {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "the last three runs": {
		from:  {story: "story-09-develop-and-release-se", line: "se benchmark history --head 3"}
		calls: [{name: "items/query", ask: {args: {}}, reply: answer: {}}]
		ask:   {args: head: 3, actor: "person", proof: "typed command"}
	}
	examples: "a filter": {
		from:  {story: "story-09-develop-and-release-se", line: "se benchmark history status: released and model: opus*"}
		calls: [{name: "items/query", ask: {args: filter: "status: released and model: opus*"}, reply: answer: {}}]
		ask:   {args: filter: "status: released and model: opus*", actor: "person", proof: "typed command"}
	}
}

#requests: "push/package": {
	asks:     "request"
	answers:  "verdict"
	commands: ["push"]
	does:     "the agent's push (DEC-U10): merges onto main, asks checks/verdict for the merged tree, pushes (DEC26, DEC-U24)"
	assume: args: close({})
	guarantee: #Verdict
	examples: "the agent pushes WP-12": {
		from: {story: "story-03-continue-a-project", line: "se push"}
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "main"}}, reply: answer: {text: "4f2a1c", needs_person: false}},
			{name: "checks/verdict", ask: {args: {tree: "4f2a1c", target: "dev"}}, reply: answer: {allow: true, cause: "", expectation: "", remedy: "", reason: "no open error"}},
			{name: "vc/write", ask: {args: {op: "push", branch: "main"}}, reply: answer: {text: "", needs_person: false}},
		]
		ask:    {args: {}, actor: "agent", session: "w-12"}
		answer: {allow: true, reason: =~"merged WP-12 into main at 4f2a1c"}
	}
	errors: "main moved": {
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "main"}}, reply: answer: {text: "4f2a1c", needs_person: false}},
			{name: "checks/verdict", ask: {args: {tree: "4f2a1c", target: "dev"}}, reply: answer: {allow: true, cause: "", expectation: "", remedy: "", reason: "no open error"}},
			{name: "vc/write", ask: {args: {op: "push", branch: "main"}}, reply: refused: {cause: "the remote moved", expectation: "main is where it was", remedy: "fetch, merge, retest", detail: {remote: "origin", branch: "main", now: "7b3e90"}}},
			{name: "vc/write", ask: {args: op: "fetch"}, reply: answer: {text: "", needs_person: false}},
			{name: "vc/write", ask: {args: {op: "merge", into: "main"}}, reply: answer: {text: "5c1d22", needs_person: false}},
			{name: "checks/verdict", ask: {args: {tree: "5c1d22", target: "dev"}}, reply: answer: {allow: true, cause: "", expectation: "", remedy: "", reason: "no open error"}},
			{name: "vc/write", ask: {args: {op: "push", branch: "main"}}, reply: answer: {text: "", needs_person: false}},
		]
		ask:            {args: {}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: answer: allow: true
	}
	errors: "an open error finding": {
		given: "session/events": {"w-12": {event: "start", role: "worker", package: "WP-12", harness: "claude-code"}}
		calls: [
			{name: "vc/write", ask: {args: {op: "merge", into: "main"}}, reply: answer: {text: "4f2a1c", needs_person: false}},
			{name: "checks/verdict", ask: {args: {tree: "4f2a1c", target: "dev"}}, reply: answer: {allow: false, cause: "link [[F99]] names no item", expectation: "every link names an existing item", remedy: "fix the link or add F99", reason: "an open error"}},
		]
		ask:            {args: {}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: answer: {allow: false, cause: =~"F99"}
	}
}

#requests: "work/bless": {
	asks:     "request"
	answers:  "verdict"
	actions:  ["press \"Bless\"", "keep each switch at its proposal", "press \"Bless input\"", "on the architecture, press \"Bless\""]
	does:     "blesses a design input, an output or the architecture, bound to its content hash; the architecture's bless cuts it into packages (F57.a)"
	reserved: true
	act:      {}
	assume: args: close({part: "input" | "output" | "architecture", hashes: {[string]: #Text}})
	guarantee: #Verdict
	examples: "the design input of WP-12": {
		from: {story: "story-10-bless-a-work-item", line: "WP-12: keep each switch at its proposal, then press \"Bless\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12-input-waiting.yaml"}
		ask:  {args: {part: "input", hashes: "WP-12": "c0ffee"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "work/packages": "WP-12": state: "input blessed"
	}
	examples: "the output of WP-12": {
		from: {story: "story-10-bless-a-work-item", line: "WP-12: press \"Bless\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12-output-waiting.yaml"}
		calls: [
			{name: "checks/verdict", ask: {args: target: "dev"}, reply: answer: {allow: true, cause: "", expectation: "", remedy: "", reason: "no open error"}},
			{name: "vc/write", ask: {args: {op: "merge", into: "main"}}, reply: answer: {text: "4f2a1c", needs_person: false}},
		]
		ask:  {args: {part: "output", hashes: "WP-12": "d00d"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "work/packages": "WP-12": state: "merged"
	}
	examples: "the architecture": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: on the architecture, press \"Bless\""}
		given: "steps/resolved": #Fixture & {fixture: "step/architecture-waiting.yaml"}
		ask:  {args: {part: "architecture", hashes: architecture: "a7"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "work/packages": [string]: state: "planned"
	}
	examples: "the inputs of WP-15 to WP-19": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: on WP-15 to WP-19, press \"Bless input\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-15-to-wp-19-input-waiting.yaml"}
		ask:  {args: {part: "input", hashes: {"WP-15": "e1", "WP-16": "e2", "WP-17": "e3", "WP-18": "e4", "WP-19": "e5"}}, actor: "person", proof: "page button"}
		acts: true
		answer: allow:           true
		writes: "work/packages": {"WP-15": state: "input blessed", "WP-19": state: "input blessed"}
	}
}

#requests: "work/send-back": {
	asks:    "request"
	answers: "answer"
	actions: ["press \"Send back\""]
	does:    "sends a design input or an output back with the person's words"
	assume: args: close({package: #Text, part: "input" | "output", note: #Text})
	guarantee: #Answer
	examples: "the cold start case is missing": {
		from: {story: "story-10-bless-a-work-item", line: "WP-12: press \"Send back\", note \"The cold start case is missing\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-with-wp-12-output-waiting.yaml"}
		ask: {args: {package: "WP-12", part: "output", note: "The cold start case is missing"}, actor: "person", proof: "page button"}
		writes: "work/packages": "WP-12": state: "sent back"
	}
}

#requests: "work/backlog": {
	asks:     "request"
	answers:  "verdict"
	actions:  ["press \"Backlog\""]
	does:     "moves an item to the backlog with a reason"
	reserved: true
	act:      {}
	assume: args: close({item: #Text, reason: #Text})
	guarantee: #Verdict
	examples: "backlog F12": {
		from: {story: "story-12-run-the-build-in-streams", line: "cockpit: on F12, press \"Backlog\", reason \"not needed for the first customer\""}
		given: "trace/current": #Fixture & {fixture: "trace/f12-with-its-branch.yaml"}
		ask:  {args: {item: "F12", reason: "not needed for the first customer"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
	}
}

#requests: "work/unbacklog": {
	asks:    "request"
	answers: "answer"
	actions: ["press \"Work on it\""]
	does:    "takes an item out of the backlog into the plan (F53)"
	assume: args: close({item: #Text})
	guarantee: #Answer
	examples: "work on F12": {
		given: "trace/current": #Fixture & {fixture: "trace/f12-backlogged.yaml"}
		ask: {args: item: "F12", actor: "person", proof: "page button"}
	}
}

#requests: "plan/bless": {
	asks:     "request"
	answers:  "verdict"
	actions:  ["on the plan, press \"Bless\""]
	does:     "blesses the plan; the tests start red"
	reserved: true
	act:      {}
	assume: args: close({})
	guarantee: #Verdict
	examples: "bless the plan": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: on the plan, press \"Bless\""}
		given: "steps/resolved": #Fixture & {fixture: "step/plan-two-fronts.yaml"}
		ask:  {args: {}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
	}
}

#requests: "gate/verdict": {
	asks:     "request"
	answers:  "verdict"
	actions:  ["on gate 6, press \"Bless\""]
	does:     "records the person's verdict on a gate: passed; passed once the listed fixes are made, with no second review; or failed, which brings a new gate preparation and a second gate (method, gate review)"
	reserved: true
	act:      {}
	assume: args: close({
		gate:    #Text
		verdict: "passed" | "passed with fixes" | "failed"
		fixes?:  [...#Text]
		if verdict == "passed with fixes" {fixes!: [#Text, ...#Text]}
	})
	guarantee: #Verdict
	examples: "bless gate 6": {
		calls: [{name: "items/query", ask: {args: {}}, reply: answer: {}}]
		ask:   {args: {gate: "gate-6", verdict: "passed"}, actor: "person", proof: "page button"}
		acts:  true
		answer: allow: true
		writes: "steps/gates": "gate-6": state: "passed"
	}
	examples: "gate 6 passed with fixes": {
		ask:  {args: {gate: "gate-6", verdict: "passed with fixes", fixes: ["F12 needs its reason"]}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "steps/gates": "gate-6": {state: "passed", fixes: ["F12 needs its reason"]}
	}
	examples: "gate 6 failed": {
		ask:  {args: {gate: "gate-6", verdict: "failed"}, actor: "person", proof: "page button"}
		acts: true
		answer: allow: true
		writes: "steps/gates": "gate-6": state: "failed"
	}
	errors: "an item has no answer": {
		from:           {story: "story-12-run-the-build-in-streams", line: "cockpit: on gate 6, press \"Bless\""}
		calls:          [{name: "items/query", ask: {args: {}}, reply: answer: "docs/review/gate-6.md": {template: "review", hash: "f1", fields: {F12: ""}, body: ""}}]
		ask:            {args: {gate: "gate-6", verdict: "passed"}, actor: "person", proof: "page button"}
		outside_assume: false
		reply: refused: {cause: "an item has no answer", expectation: "every item of the review has an answer", remedy: "answer F12 in the review of gate 6, then press Bless"}
	}
}

#requests: "session/start": {
	asks:    "request"
	answers: "session"
	does:    "starts an agent session through the best adapter (ACP, headless command line, a ticket for a person)"
	// se: the benchmark's arm (BM1.2): "off" starts a plain agent with SE switched off, the same harness and settings
	assume: args: close({role: "main" | "worker", package?: #Text, se?: "on" | "off"})
	guarantee: #Session & {event: "start"}
	examples: "a worker for WP-12": {
		outside: harness: "ACP"
		ask:    {args: {role: "worker", package: "WP-12"}, actor: "agent", session: "s-41"}
		answer: {role: "worker", package: "WP-12"}
	}
}

#requests: "person/ask": {
	asks:    "request"
	answers: "answer"
	does:    "puts a question to the person in the chat and returns the answer"
	assume: args: close({question: #Text, choices?: [...#Text]})
	guarantee: #Answer
	examples: "the retro asks before it builds a tool": {
		outside: harness: {person_answers: "yes"}
		ask: {args: {question: "Build the tool of proposal 2?", choices: ["yes", "no"]}, actor: "agent", session: "s-41"}
		answer: text: "yes"
	}
}

#requests: "pages/open": {
	asks:     "request"
	answers:  "answer"
	commands: ["cockpit"]
	does:     "gives the link of a page, the cockpit by default, and starts its server if needed"
	assume: args: close({page?: #Text})
	guarantee: #Answer & {link: #Text}
	examples: "se cockpit": {
		from: {story: "story-12-run-the-build-in-streams", line: "se cockpit"}
		ask:  {args: {}, actor: "person", proof: "typed command"}
	}
	examples: "/se:cockpit": {
		from: {story: "story-12-run-the-build-in-streams", line: "/se:cockpit"}
		ask:  {args: {}, actor: "person", proof: "typed command", session: "s-41"}
	}
}

#requests: "pages/snapshot": {
	asks:     "request"
	answers:  "answer"
	commands: ["snapshot"]
	does:     "makes a static snapshot of a page into the review folder; the page's own rule decides what it holds (DEC-U54)"
	assume: args: close({page: #Text, choices?: #Text})
	guarantee: #Answer
	examples: "se snapshot cockpit": {
		ask: {args: page: "cockpit", actor: "person", proof: "typed command"}
		answer: link: =~"^review/cockpit-"
	}
	errors: "a page with no rule": {
		ask:            {args: page: "plan", actor: "agent", session: "s-41"}
		outside_assume: false
		reply: refused: {cause: "the page plan has no snapshot rule", expectation: "a page gives the rule of what its snapshot holds", remedy: "snapshot another page, or give the page plan a rule in its page package"}
	}
}

#requests: "items/get": {
	asks:    "request"
	answers: "item"
	actions: ["read the design input", "open the review", "in the queue, open"]
	does:    "reads one item by path from the warm index"
	assume: args: close({path: #Text})
	guarantee: #Item
	examples: "open WP-12": {
		from: {story: "story-10-bless-a-work-item", line: "cockpit: in the queue, open WP-12"}
		outside: "project-files": "docs/packages/WP-12.md"
		ask: {args: path: "docs/packages/WP-12.md", actor: "person", proof: "page button"}
		answer: path: "docs/packages/WP-12.md"
	}
	examples: "the design input of WP-12": {
		from: {story: "story-10-bless-a-work-item", line: "WP-12: read the design input"}
		outside: "project-files": "docs/packages/WP-12-input.md"
		ask: {args: path: "docs/packages/WP-12-input.md", actor: "person", proof: "page button"}
		answer: path: "docs/packages/WP-12-input.md"
	}
	examples: "open WP-14": {
		from: {story: "story-11-build-your-product-on-two-fronts", line: "cockpit: in the queue, open WP-14"}
		outside: "project-files": "docs/packages/WP-14.md"
		ask: {args: path: "docs/packages/WP-14.md", actor: "person", proof: "page button"}
		answer: path: "docs/packages/WP-14.md"
	}
	examples: "the review of gate 6": {
		from: {story: "story-12-run-the-build-in-streams", line: "cockpit: on gate 6, open the review"}
		outside: "project-files": "docs/review/gate-6.md"
		ask: {args: path: "docs/review/gate-6.md", actor: "person", proof: "page button"}
		answer: path: "docs/review/gate-6.md"
	}
}

#requests: "items/query": {
	asks:    "request"
	answers: "item"
	does:    "the items of a template that a filter matches (the filter language, DEC-U5)"
	assume: args: close({template?: #Text, filter?: #Text})
	guarantee: #Items
	examples: "the interface requirements": {
		outside: "project-files": "docs/requirements/"
		ask: {args: {template: "requirement", filter: "kind: Interface"}, actor: "agent", session: "s-41"}
		answer: [string]: template: =~"^requirement"
	}
}

#requests: "items/put": {
	asks:    "request"
	answers: "item"
	does:    "writes an item in a path the caller owns, or the answer fields of a returned form, checked against the template (PG2)"
	assume: {
		source: "learn" | "pages" | "process" | "benchmark"
		args:   close({path: #Text, template: #Text, fields: {...}, body?: string})
		// the owners of the paths (packages.yaml `where`, LN1, BM1.2, PG2)
		if source == "learn" {args: path: =~"^docs/(findings|retro)/"}
		if source == "benchmark" {args: path: =~"^tools/benchmark/history/"}
		if source == "process" {args: path: =~"^docs/" & !~"^docs/(findings|retro)/"}
		if source == "pages" {args: body?: _|_} // only the answer fields of a returned form
	}
	guarantee: #Item
	examples: "a field report without an issue": {
		ask:    {source: "learn", args: {path: "docs/findings/field-report-WP-12.md", template: "finding", fields: {package: "WP-12"}, body: "the rig needs a second sensor"}, actor: "worker", session: "w-12"}
		answer: {path: "docs/findings/field-report-WP-12.md", template: =~"^finding"}
	}
	errors: "a path the caller does not own": {
		ask:            {source: "learn", args: {path: "docs/requirements/F12.md", template: "requirement", fields: {}}, actor: "worker", session: "w-12"}
		outside_assume: true
		reply: refused: {cause: "learn does not own docs/requirements/F12.md", expectation: "a caller writes only the paths it owns", remedy: "write the field report under docs/findings/"}
	}
	errors: "an answer the template does not allow": {
		ask:            {source: "pages", args: {path: "docs/review/gate-6.md", template: "review", fields: {F12: "maybe"}}, actor: "person", proof: "page button"}
		outside_assume: false
		reply: answer: path: "docs/review/gate-6.md"
		writes: "findings/items": [string]: path: "docs/review/gate-6.md"
	}
}

#requests: "vc/read": {
	asks:    "request"
	answers: "item"
	does:    "log, show, files, changed, remotes (DEC-U11)"
	assume: args: close({op: "log" | "show" | "files" | "changed" | "remotes", ref?: #Text, path?: #Text})
	guarantee: #Item
	examples: "the remotes": {
		outside: vcs: {remotes: {origin: "https://example.org/rig.git"}}
		ask: {args: op: "remotes", actor: "agent", session: "s-41"}
	}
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
	examples: "merge WP-12 onto main": {
		outside: vcs: {branches: ["main", "wp-12"]}
		ask: {args: {op: "merge", branch: "wp-12", into: "main"}, actor: "agent", session: "w-12"}
	}
	errors: "the remote moved": {
		outside: vcs: {remote_main: "7b3e90"}
		ask:            {args: {op: "push", branch: "main", expect: "3a9f01"}, actor: "agent", session: "w-12"}
		outside_assume: false
		reply: refused: {cause: "the remote moved", expectation: "main is at 3a9f01 on origin", remedy: "fetch, merge, retest", detail: {remote: "origin", branch: "main", now: "7b3e90"}}
	}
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
	examples: "the field report on the package issue": {
		outside: forge: {issue: 12}
		ask: {args: {op: "write", number: 12, body: "field report of WP-12"}, actor: "worker", session: "w-12"}
	}
	examples: "the worker sets its state label": {
		outside: forge: {issue: 12, labels: ["se:package", "se:building"]}
		ask:    {args: {op: "label", number: 12, add: ["se:wait-output"], remove: ["se:building"]}, actor: "worker", session: "w-12"}
		answer: {path: "issues/12", fields: labels: ["se:package", "se:wait-output"]}
	}
	examples: "the dispatcher comments": {
		outside: forge: {issue: 12}
		ask:    {args: {op: "comment", number: 12, body: "started in session w-12"}, actor: "agent", session: "s-41"}
		answer: {path: "issues/12"}
	}
	errors: "the body changed since it was read": {
		outside: forge: {issue: 12, body: "the person's edit"}
		ask:            {args: {op: "write", number: 12, body: "field report of WP-12", hash: "a1"}, actor: "worker", session: "w-12"}
		outside_assume: false
		reply: refused: {cause: "acme/app#12 changed since it was read", expectation: "a write replaces the body that was last read", remedy: "read the issue again, merge, write", detail: {number: 12}}
	}
}

#requests: "plan/publish": {
	asks:     "request"
	answers:  "answer"
	commands: ["plan publish"]
	does:     "keeps the package issues of the forge in step with the blessed plan: one issue per package, in plan order, with its blocked-by links (IS1.1); a dry run unless write is true"
	assume: args: close({write?: bool, iter?: #Text, cut?: #Text})
	guarantee: #Answer
	examples: "a dry run": {
		calls: [{name: "host/issues", ask: {args: {op: "read", number: 12}}, reply: answer: {path: "issues/12", template: "", hash: "h12", fields: {state: "open"}, body: "in step with the plan"}}]
		ask:    {args: {}, actor: "agent", session: "s-41"}
		answer: {text: =~"^Dry run, nothing written", needs_person: false}
	}
}

#requests: "log/append": {
	asks:      "log"
	answers:   "answer"
	does:      "appends an operation, finding, override or note to the session's log"
	assume:    #Log
	guarantee: #Answer
	examples: "an operation": {
		ask: {session: "s-41", kind: "operation", text: "cfg set finding.no-example warn"}
	}
}

#requests: "log/read": {
	asks:    "request"
	answers: "log"
	does:    "reads a session's log; takes the filter language"
	assume: args: close({session?: #Text, filter?: #Text})
	guarantee: [...#Log]
	examples: "the overrides since the last retro": {
		outside: "state-folder": {logs: ["s-41"]}
		ask:    {args: filter: "kind: override", actor: "agent", session: "s-41"}
		answer: [...{kind: "override"}]
	}
}

#requests: "notes/artifact": {
	asks:      "note"
	answers:   "note"
	does:      "keeps, returns and deletes private notes in the project's notes artifact, one document per note, through the agent's artifact tools; refuses where the harness has none (DEC-U9). Learn's first adapter"
	assume:    #Note & {op: "keep" | "return" | "delete", if op == "keep" {text!: #Text}}
	guarantee: #Note
	examples: "Learn stores a note": {
		outside: harness: {artifacts: true}
		ask: {op: "keep", id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}
		answer: id: "n-1"
	}
	errors: "the harness has no artifact tools": {
		outside: harness: {artifacts: false}
		ask:            {op: "keep", id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}
		outside_assume: false
		reply: refused: {cause: "no artifacts here", expectation: "the harness has artifact tools", remedy: "keep the note with notes/local"}
	}
}

#requests: "notes/local": {
	asks:      "note"
	answers:   "note"
	does:      "keeps and returns private notes in the local log, outside the repository; Learn's fallback adapter"
	assume:    #Note & {op: "keep" | "return" | "delete", if op == "keep" {text!: #Text}}
	guarantee: #Note
	examples: "a session without artifact tools": {
		outside: "state-folder": {notes: []}
		ask: {op: "keep", id: "n-1", session: "s-41", text: "check whether the cold start test needs a climate chamber"}
		answer: id: "n-1"
	}
}

#requests: "programs/run": {
	asks:    "request"
	answers: "answer"
	does:    "runs an outside program that no other I/O module owns (go, vale, git-cliff, jj) and returns its output"
	assume: args: close({program: "go" | "vale" | "git-cliff" | "jj", args: [...string]})
	guarantee: #Answer
	examples: "vale on the changed prose": {
		outside: vale: "installed"
		ask: {args: {program: "vale", args: ["docs/plan.md"]}, actor: "agent", session: "s-41"}
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Not commands: words of the stories that look like commands and reach no name.

not_commands: {
	check: "the start report and se check stay only if spike SP6 fails (DEC-U4); no request until then"
	tool:  "side tools run standalone, without a session and outside the hub (F62.b); se tool builds and runs them and sends no request"
}

// ---------------------------------------------------------------------------------------------------------------
// Choices between code that the contracts make (DEC-U34: no person reviews them), and the points still open.
// contracts63.py writes both into contracts.md.

choices: [
	"Errors and warnings: the agent writes each refusal in the Q5 form; where a story gives the refusal text, it is the cause.",
	"settings: `was` gives the value before a change (story 3.1, \"was error\").",
	"action: `proof` carries the proof of a person; guard/check refuses a reserved act without it.",
	"note: `op` (keep, return, delete) on an ask to a note store; notes/open never carries `text`.",
	"finding: `id` and `step`; each findings value is a set keyed by `id`.",
	"package: `since` (the age in its state), `stream`, `reviewer`, `sync_points`, `green_points`; no estimate (DEC-U26).",
	"step: `changes` (the change requests placed in it) and `fixes`; a step is not started, in work, green, out of date or unknown; a gate is not ready, open, passed or failed.",
	"answer: `lines` holds a list, one line per entry (se help gate).",
	"Shapes: trace links and suspects per requirement, orphans and clipped as lists; result.duration in seconds; state.values of release (phase, passes, fails) and status (Q N S I W E C, project, step); item.fields of the manifests and the install record.",
	"Request args: as in each `assume`, from the story lines, names.yaml and the command line.",
	"Calls: the order in each example is the contract.",
	"items/put owners: learn writes docs/findings/ and docs/retro/; benchmark writes tools/benchmark/history/; process writes the rest of docs/; pages writes only the answer fields of a returned form.",
	"vc/read gives its result as an item: `fields` hold the log, the files or the remotes.",
	"An error case may end in an answer, not a refusal: main moved (fetch, merge, retest), and a form answer the template does not allow (a finding).",
	"log/append: the fake hub answers it for every caller; a listed log/append call must happen.",
	"A chat setting from the shell is outside assume (a session setting needs a session), so the shell does not send it.",
	"benchmark/run without --no-ask answers with needs_person and the question \"Run the benchmark on 0.4.0?\".",
	"\"Needs you:\" at the end of each answer is the agent's prose, not a contract.",
	"Test data: the session/events example names its harness; fixture files are written by the owning packages.",
]

open: []

// ---------------------------------------------------------------------------------------------------------------
// The concrete view that `cue export` writes to contracts.json. contracts63.py, cut64.py and verify65.py read it.

types: {for t, _ in #types {(t): v: 1}}

requests: {for n, r in #requests {
	(n): {
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		asks: r.asks...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		answers: r.answers...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		commands: r.commands...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		actions: r.actions...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		does: r.does...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		reserved: r.reserved...
		examples: {for en, e in r.examples {
			(en): {
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				from: e.from...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				given: e.given...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				outside: e.outside...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				before: e.before...
				calls:  [for c in e.calls {name: c.name, reply: c.reply}]
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				ask: e.ask...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				acts: e.acts...
				writes: [for w, _ in e.writes {
					// TODO(cue-fix): under the old semantics the embedding below closed the
					// enclosing struct when the comprehension fired; it no longer does.
					w...
				}]
			}
		}}
		errors: {for en, e in r.errors {
			(en): {
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				from: e.from...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				given: e.given...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				outside: e.outside...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				before: e.before...
				calls:  [for c in e.calls {name: c.name, reply: c.reply}]
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				ask: e.ask...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				outside_assume: e.outside_assume...
				refuses: [for k, _ in e.reply {
					// TODO(cue-fix): under the old semantics the embedding below closed the
					// enclosing struct when the comprehension fired; it no longer does.
					k...
				}][0] == "refused"
				writes: [for w, _ in e.writes {
					// TODO(cue-fix): under the old semantics the embedding below closed the
					// enclosing struct when the comprehension fired; it no longer does.
					w...
				}]
			}
		}}
	}
}}

values: {for n, v in #values {
	(n): {
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		type: v.type...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		holds: v.holds...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		many: v.many...
		if v.many == "set" {key: v.key}

		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		commands: v.commands...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		actions: v.actions...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		default: v.default...
		examples: {for en, e in v.examples {
			(en): {
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				from: e.from...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				given: e.given...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				outside: e.outside...
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				when:  e.when...
				calls: [for c in e.calls {name: c.name, reply: c.reply}]
				if v.many == "one" {
					fields: [for f, _ in e.then {
						// TODO(cue-fix): under the old semantics the embedding below closed the
						// enclosing struct when the comprehension fired; it no longer does.
						f...
					}]
				}
				if v.many == "set" {
					fields: [for _, r in e.then for f, _ in r {
						// TODO(cue-fix): under the old semantics the embedding below closed the
						// enclosing struct when the comprehension fired; it no longer does.
						f...
					}]
				}
				if v.many == "list" {
					fields: [for r in e.then for f, _ in r {
						// TODO(cue-fix): under the old semantics the embedding below closed the
						// enclosing struct when the comprehension fired; it no longer does.
						f...
					}]
				}
			}
		}}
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
#Q5Finding:       _ @go(-)
#Findings:        _ @go(-)
