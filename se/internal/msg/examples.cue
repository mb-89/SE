// The shape of the examples, error cases and story lists of the names (MOD1.4, MOD1 D1). The catalog
// contracts.cue holds each name's meaning and types; the module that answers or writes a name holds its examples
// in examples.cue in its own folder. SE does not embed them: the tests join the catalog, this file and every
// module's examples.cue into one CUE source (se/tests/contracts, fakehub.ContractsJSON).
// `commands` lists the story commands (`se <command>`, `/se:<command>`) that reach the name; `actions` lists the
// page actions of the stories that do. contracts63.py checks both against stories/ on the chapter 6 record.
package msg

// The shape of each name's examples. A reference to the name's own contract goes through #requests[N] or
// #values[N]: the contract is declared in the catalog, another file.
#requests: [string]~(N,_): {
	commands: *[] | [...string]
	actions:  *[] | [...string]
	examples: [string]: {
		from: *null | #From
		given: [string]:   _ // a value for each `in` port it reads, by standard name
		outside: [string]: _ // the state of an outside thing the responder owns before the ask
		before: [...{name: string, ask: _}]                // requests to the same responder, sent first
		calls:  [...{name: string, ask: _, reply: #Reply}] // every call it makes, in order, with its scripted reply
		ask:    #requests[N].assume
		acts:   *false | bool                              // true: the ask meets `act`; CUE checks the mark
		answer: #requests[N].guarantee                                  // a constraint, not a copy
		writes: [string]: _ // a constraint on each value it writes
		if !#requests[N].reserved {acts: false}
		if acts {
			// NOTE(cue-fix): the spread operator below may not be needed: it only matters
			// if the value is a closed struct, or closes a nested struct at a path which
			// the enclosing struct also declares.
			ask: (#requests[N].act & {actor: "person", proof: string})...
		}
		if #requests[N].reserved && !acts {ask: matchN(0, [#requests[N].act])}
	}
	errors: [string]: {
		from: *null | #From
		given: [string]:   _
		outside: [string]: _
		before: [...{name: string, ask: _}]
		calls:  [...{name: string, ask: _, reply: #Reply}]
		ask:    {type: #requests[N].asks, v: 1, ...}
		if #requests[N].asks == "request" {ask: kind: N...}
		outside_assume: bool // true: the ask breaks `assume`; CUE checks the mark
		if outside_assume {ask: matchN(0, [#requests[N].assume])}
		if !outside_assume {
			// NOTE(cue-fix): the spread operator below may not be needed: it only matters
			// if the value is a closed struct, or closes a nested struct at a path which
			// the enclosing struct also declares.
			ask: #requests[N].assume...
		}
		reply: close({refused: #Refusal}) | close({answer: #requests[N].guarantee}) // closed: this literal is not in #RequestContract
		writes: [string]: _
	}
}

#values: [string]~(N,_): {
	commands:  *[] | [...string]
	actions:   *[] | [...string]
	examples: [string]: {
		from: *null | #From
		given: [string]:   _
		outside: [string]: _ // the state or event of an outside thing the writer owns or reads
		member: *"" | string // a family's example: the member its writer writes (MOD1 D13); the tests check it
		when:  [...{name: string, ask: _}]                // requests to the writer, sent in order
		calls: [...{name: string, ask: _, reply: #Reply}] // every call it makes, in order, with its scripted reply
		then:  #values[N].invariant                                  // the value holds a message that meets this
	}
}

// Cross-name rules: a step or a call meets the assume of its name; a scripted answer meets its guarantee; a
// given or written value meets the invariant of its name.
#requests: [string]~(N,_): {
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

// The view that the tests read: the examples, error cases and story lists of each name.

requests: {for n, r in #requests {
	(n): {
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		commands: r.commands...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		actions: r.actions...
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
		commands: v.commands...
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		actions: v.actions...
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
				if e.member != "" {member: e.member}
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
