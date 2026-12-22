# Contract language: how to write each name's assumptions and guarantees so that every contract test is generated

The person wants the contract test list to be fully mechanical. Every contract test comes from the contracts, and no
test needs judgement to write. Today `contracts63.py` writes one test line per bound port (200 lines in
`contracts.md`). For a request, that line copies the prose of `responder_does` and `errors`. A person must then read
the prose and decide what to test. This note asks which language makes the contracts checkable, and how.

Bottom line: stay with CUE (DEC-8a). Write each name as a CUE assume-guarantee contract with named examples and
named error cases. Generate the tests from fixed rules per port direction. Do not add a second language.

## 1. What is already in the repository

- **DEC-8a** (`ch5/i2/records.md`) chose CUE for templates: "Same language as the process data". JSON Schema lost
  because its `allOf` derivation gave spurious errors in probe P2.
- **MSG1** (`prelim/design-input/MSG1.md`): one CUE schema per message type (D3). It generates the Go checks.
  A Go kit `msgtest` gives `Sends` and `Expects`, run against recorded fixtures per type (D4). Fixtures are YAML files
  beside the schemas. Goals G1 to G3 are already mechanical: round trip, refusal of a newer major version, and
  refusal of a field the type does not have.
- **types.yaml** names the fields of the 15 types as prose strings. No CUE file exists yet. `se/go.mod` has no CUE
  module, and no `msgtest` package exists in `se/`.
- **contracts63.py** already checks the wiring mechanically. It checks one writer, one responder and that types agree.
  It checks that every command and page action of the stories reaches a name, and that every reserved act of F64.a is
  marked `act`. It adds the F64 refusal line for an act.
- **ports.yaml** already gives the frame of each element. An element with no call port to `programs/run` cannot run
  a program. So "runs nothing" in `help/ask` is already true by the wiring, not by a test.
- **quackitect** (`mb-89/quackitect`, read on 2026-12-13): "the fake keeps a contract". One suite of cases runs
  against the fake and against the real side (`src/q/qtest/suite.go`, `spec/design_output/model.md`). Its examples
  carry `# expect:` lines and an `edge:` field (`src/modules/examples/`).
- **kern** (summary in `modularization.md`): a reader states in `expect.toml` the least it relies on of each name.
  Expectations pool by name, never by component pair ("Pact without named pairs"). A completeness check fails on
  `unclaimed`, `claimed twice` and `unmet`. Hot tests record the real answers of an I/O module, and the fakes answer
  from the recordings.
- **patterns.md** row 19 already names `rapid` for random command sequences against a model.
- **se/tests/README.md** has judged tests for results that only judgement can read.

## 2. Candidates

| Candidate | What it can express | Go tooling | Maturity | Fit to SE |
|---|---|---|---|---|
| Assume-guarantee contracts (contract-based design) | A contract is a pair: what the environment assumes, what the component guarantees. Refinement: a new part may assume less and guarantee more. Composition is defined. | None as a library. It is a theory and a method. | Mature theory; the reference monograph is from 2018 [1]. | Good as the shape. It gives the two fields and the compatibility rule. It is not a file format. |
| Design by Contract | Preconditions, postconditions and invariants on one routine or class [2]. | Small libraries: runtime asserts in code, or checks generated from comments [3][4]. | Mature idea; Go libraries are small and not much used. | The words fit (precondition = assume, postcondition = guarantee, invariant = value constraint). The scope does not: it is inside one program, not across a hub. |
| CUE constraints and CUE example data | Types, enums, bounds, regular expressions, required fields, conditional fields, comprehensions across fields. Unification checks data against a constraint. Subsumption checks that one constraint is wider than another. | The Go API (`cue/load`, `Value.Unify`, `Value.Validate`, `Value.Subsume`) embeds in the `se` binary [5][6]. | Pre-1.0 (v0.13 tested here), but in use, and already the SE choice. | Best. It is DEC-8a and MSG1 D3. Examples are plain data checked by the same schema. |
| AsyncAPI | Channels, operations, message payloads (JSON Schema), named message examples. | Code generators exist (for example go-asyncapi, asyncapi-codegen) [7][8]. Test generation from examples is in non-Go tools such as Specmatic and Microcks [9][10]. | AsyncAPI 3.0 is stable; Go tooling is young. | Poor as the source. It describes channels and payloads, not "one responder, refuse an agent". It duplicates CUE and brings JSON Schema back. The good idea to take: a test per named example (Specmatic makes no test without a named example). |
| Pact message pacts | Consumer-driven contracts. A consumer records the message it expects; the provider verifies it [11]. | `pact-go` v2, with message support [11][12]. It loads the Pact core library (a native library), so it is not pure Go. | Mature for HTTP; message support is narrower. | The idea fits, the tool does not. Pact names each consumer and provider pair, and SE names no element (MSG1 D1). kern already took the idea without the pairs. |
| JSON Schema with `examples` | Payload shape. `examples` is an annotation: no validator checks it [13]. | Several Go validators. | Mature. | Rejected by DEC-8a. An example that nothing checks does not help a mechanical test list. |
| Property-based testing (`rapid`, `gopter`) | A property over many generated inputs, with shrinking. `rapid` also does state machine tests against a model [14]. | `pgregory.net/rapid`: pure Go, no dependencies, runs under `go test`. | Mature. | Good as a test kind, not as a contract language. It needs generators; a small generator from a CUE constraint can give them. |
| TLA+ or Quint | Protocols and state machines over time; model checking; trace generation for model-based tests [15]. | No Go test bridge; Quint's model-based test bridge is for Rust. | Mature (TLA+), young (Quint). | Too heavy for 57 names. It could check one protocol later, such as the work package states or the release run. Not for contract tests. |

Nothing better was found for this shape. SE already has the parts of the best pattern. CUE is the schema language. Named examples are data, as in Specmatic,
Microcks and quackitect. One suite runs on both sides (quackitect). Reader expectations pool by name (kern).

## 3. Recommendation

1. Write the contracts in CUE. One package holds the 15 types and the 57 names. It replaces `names.yaml` and
   `types.yaml`. `contracts63.py` reads the output of `cue export`, so its checks stay as they are.
2. Each name has an assume-guarantee pair. For a request: `assume` constrains every ask a caller sends;
   `guarantee` constrains every answer. For a value: `invariant` constrains every message the writer writes.
3. Each name has at least one named example, and each error is a named error case. An example is data. It gives what the
   element reads first (`given`) and the calls it makes, with their scripted answers (`calls`). It also gives what
   the element receives, and a constraint on what it gives.
4. A reserved act is a constraint on the ask (`act`). `act: true` today becomes `act: {}` (every ask is an act).
   `act: per scope` becomes `act: args: scope: "project"`. So F64 is mechanical for any rule of this kind.
5. Every refusal has the Q5 shape: `cause`, `expectation` and `remedy`, each non-empty.
6. The test list follows fixed rules per port direction (section 5). `contracts63.py` writes it.
7. A change of a contract is checked by subsumption. A minor version may widen `assume` and narrow `guarantee`.
   Any other change needs a new major version (MSG1 D2). This is the refinement rule of assume-guarantee contracts.

Why CUE and not a second language: CUE already checks the messages (MSG1 D3), and a contract is mostly constraints on
those messages. One language gives one place for a field's rule. The examples become the fixtures of MSG1 D4.

## 4. The two samples

The samples were checked with `cue vet` and `cue export` (CUE v0.13.2), and again with `cue vet` at CUE v0.18.1 after its `cue fix` (MSG1.7: an embedded definition is opened with `...`). A first part holds the shared definitions.
Only the types the samples use are shown.

```cue
package contracts

// Every message (types.yaml). The hub stamps `at`; fixtures leave it out.
#Stamp: {type: string, v: 1, at?: string, source?: string}

#Request: {
	#Stamp...
	type:     "request"
	kind:     string
	args: {...}
	actor:    "person" | "agent" | "worker"
	proof?:   "page button" | "shell prompt" | "typed command"
	session?: string
}

#Answer: {
	#Stamp...
	type:         "answer"
	text:         string
	needs_person: bool
	link?:        string
	choices?: [...string]
}

#Settings: {
	#Stamp...
	type:   "settings"
	key:    string & !=""
	value:  _
	source: "default" | "project" | "session"
	by:     string & !=""
	why?:   string
}

// Q5: every refusal carries cause, expectation and remedy.
#Refusal: {
	cause:       string & !=""
	expectation: string & !=""
	remedy:      string & !=""
	link?:       string
}

// A fixture file beside the schemas (MSG1 "How").
#Fixture: {fixture: string}

// A call the element makes during an example, with its scripted answer.
#Call: {name: string, ask: _, answer: _}

// A request the test sends to a writer before it reads the value.
#Step: {name: string, ask: _}

#RequestExample: {
	given: [string]: _ // a value for each `in` port it reads, by standard name
	calls: [...#Call]  // every call it makes, in order; [] means none
	ask:    _
	answer: _          // a constraint, not a copy
	writes: [string]: _
}

#ErrorCase: {
	given: [string]: _
	calls: [...#Call]
	ask:     _
	refused: #Refusal
}

#RequestContract: {
	asks:    string
	answers: string
	act?:    _ // an ask that meets this constraint is a reserved act (F64)
	commands?: [...string]
	actions?: [...string]
	does:      string // prose for people (was responder_does)
	assume:    _
	guarantee: _
	examples: [string]: #RequestExample & {ask: assume, answer: guarantee}
	errors: [string]: #ErrorCase
}

#ValueExample: {
	given: [string]: _
	when: [...#Step]
	then: _ // the value holds a message that meets this
}

#ValueContract: {
	type:      string
	holds:     string // prose for people
	default:   _
	invariant: _
	examples: [string]: #ValueExample & {then: invariant}
}

requests: [string]: #RequestContract
values: [string]:   #ValueContract
```

### Request: `help/ask`

```cue
requests: "help/ask": {
	asks:    "request"
	answers: "answer"
	commands: ["help"]
	does: "answers a question about SE from the registered help entries; names the command that does what is asked; runs nothing"
	assume: #Request & {
		kind: "help/ask"
		args: question: string & !=""
	}
	guarantee: #Answer & {needs_person: false}
	examples: "what is a gate": {
		given: "registry/manifests": #Fixture & {fixture: "item/registry-with-gate-entry.yaml"}
		calls: []
		ask: {type: "request", v: 1, kind: "help/ask", args: question: "what is a gate", actor: "agent"}
		answer: {text: =~"gate", link: "se help gate"}
		writes: {}
	}
	errors: "an empty question": {
		given: {}
		calls: []
		ask: {type: "request", v: 1, kind: "help/ask", args: question: "", actor: "agent"}
		refused: {cause: =~"empty", expectation: =~"question", remedy: =~"se help"}
	}
}
```

The example comes from today's string `'/se:help what is a gate -> the gate entry, with se help gate'`. The error
case is an illustration only: `names.yaml` gives `help/ask` no error today. `needs_person: false` is a reading of
"runs nothing"; the person confirms it. "Runs nothing" is also true by the wiring. The help instance has no call port
except `items/query`, and `calls: []` says that this example makes no call.

### Value: `settings/effective`

```cue
values: "settings/effective": {
	type:  "settings"
	holds: "every registered parameter with its effective value, its source (default, project, session) and who set it"
	default: {fixture: "settings/all-defaults-from-manifests.yaml"}
	invariant: #Settings & {
		key:    string
		source: string
		// cfg/set: a guard needs --why
		if key =~ "^guard\\." && source != "default" {why!: string & !=""}
	}
	examples: "a session setting": {
		given: "registry/manifests": #Fixture & {fixture: "item/registry-finding-no-example.yaml"}
		when: [{
			name: "cfg/set"
			ask: {type: "request", v: 1, kind: "cfg/set", args: {key: "finding.no-example", value: "warn", scope: "session"}, actor: "person"}
		}]
		then: {type: "settings", v: 1, key: "finding.no-example", value: "warn", source: "session", by: "person"}
	}
}
```

The example comes from today's string `'/se:cfg set finding.no-example warn: readers get {...}'`. The invariant comes
from the `cfg/set` rule "a guard needs --why". A test message with `key: "guard.force-push"`, `source: "session"` and
no `why` fails `cue export` with "field is required but not present". The same tool refuses an empty question in a
`help/ask` example, because the example's ask must meet `assume`.

The reserved act of `cfg/set` in the same form is one line: `act: args: scope: "project"`.

## 5. The generation rule

The rule reads the contract, `ports.yaml` and `wiring.yaml`. Each line below is one generated test, named after the
name, the port and the example or error case. The kit of MSG1 runs it. The kit's fake hub answers every call from the
example's `calls`, and fails the test on a call that is not in the list.

### Static checks (in `contracts63.py`, before any test)

- Every request has at least one example; every value has at least one example.
- Every example's ask meets `assume`, and its answer constraint is not in conflict with `guarantee`.
- The inputs of each example are concrete: `given`, `ask`, `when` and the scripted answers in `calls`.
- Every name in `given` is a value the element has an `in` port for. Every name in `calls` is a request the element
  has a `call` port for.
- Every error case's ask is outside `assume`, or the case has a `given` or `calls` that differs from every example.
  So the case tests something the examples do not.
- Every name with `act` has at least one caller that is not the agent, and that caller sends `proof`.
- A changed contract: the new `assume` subsumes the old one, and the old `guarantee` subsumes the new one. Else the
  type needs a new major version (MSG1 D2).
- Every field a reader declares that it relies on is in at least one example of the name (kern's `unmet`; MSG1 G3).

### Responder (`answer` port), per request name

| Test | Count | What it does |
|---|---|---|
| Answers, per example | one per example | Seed `given`, script `calls`, send `ask`. The answer meets `guarantee` and the example's `answer`. The calls made are the scripted ones, in order. The values written meet `writes`. |
| Refuses, per error case | one per error | Same set-up. The answer is a refusal that meets `#Refusal` and the case's `refused`. Nothing is written. |
| Refuses an agent (F64) | one per example whose ask meets `act` | The example's ask with `actor: "agent"` and no `proof`. A refusal with Q5; its remedy names a place from `actions` or `commands`. Nothing is written. |
| Refuses a newer major version | one | The first example's ask with `v: 2`. A refusal with Q5 (MSG1 G2). |
| Answers any ask within assume | one (`rapid`) | Generated asks that meet `assume`. Each answer meets `guarantee` or is a Q5 refusal. No crash. |

### Caller (`call` port), per caller instance

| Test | Count | What it does |
|---|---|---|
| Sends within assume | always on | The kit checks every ask the instance sends in any test against `assume`. |
| Sends proof for an act | one, for a caller that is not the agent | The ask that meets `act` carries `proof`. |
| Takes each answer | one per example | The fake responder gives the example's answer. The caller does not fail. |
| Passes on each refusal | one per error case | The fake responder gives the case's refusal. Its cause, expectation and remedy reach the caller's output unchanged (Q5). |

The trigger that makes a caller call is the caller's own business. Where the name has `commands` or `actions`, the
trigger is that command or action from the stories. Else the kit observes the asks in the caller's other tests.

### Writer (`out` port), per value name

| Test | Count | What it does |
|---|---|---|
| Writes, per example | one per example | Seed `given`, send the `when` steps. The value holds a message that meets `then` and `invariant`. |
| Writes the default | one | With only the inputs of `default`, the value equals `default`. |
| Writes within the invariant | always on | The kit checks every message the instance writes in any test against the type and `invariant`. |

### Reader (`in` port), per reader instance

| Test | Count | What it does |
|---|---|---|
| Reads the default | one | No writer answers. The reader gets `default`, marked not provided, and does not fail. |
| Reads, per example | one per example | The reader takes the example's `then` message (MSG1 `Expects`). |
| Refuses a newer major version | one | The example message with `v: 2`. A refusal with Q5. |

### The counts

Today `contracts.md` lists 200 test lines, one per bound port. With one example per name and the errors of today,
the rule gives about 600 tests (a script estimate over `wiring.yaml`). For `help/ask`: 4 responder tests and 3 for
each of its two callers, so 10. For `settings/effective`: 2 writer tests and 3 for each of its 7 readers, so 23. Most
are the same kit function with other data, so the cost is in the examples, not in the test code.

### What stays prose, and why

- `does` (was `responder_does`) and `holds`. People read them, and the help and the cockpit show them. Tests do not
  read them.
- The quality of an answer, for example that `next/get` gives the right next action. Only judgement can read it, so it
  is a judged test (`se/tests/README.md`), not a contract test.
- Effects on outside things, for example that `release/confirm` pushes and tags. The I/O module's own contract test
  against the real Git (quackitect's "the fake keeps a contract"; kern's hot tests) covers it.
- Time words: "returns at once", "in the background". A contract test runs on a fake clock. A budget test checks
  time, if a budget exists.
- Sequences across names, for example that `checks/verdict` reuses a verdict for the same tree. An example with two
  `when` steps can show one case. A full protocol check is a later choice (Quint or a `rapid` state machine).

## 6. The cost

| Part | Size | Who does it |
|---|---|---|
| The 15 types from `types.yaml` to CUE | about 120 lines | Needed anyway for MSG1 D3. A script drafts it from the field strings; a person fixes the enums. |
| The skeleton of the 57 names: `asks`, `answers`, `type`, `commands`, `actions`, `act`, `does`, `holds` | about 400 lines | A script, fully. No judgement. |
| `act` for the 6 reserved acts | 6 lines | A script: 5 become `act: {}`, `cfg/set` becomes `act: args: scope: "project"`. |
| `args` of the 37 requests in `assume` | about 37 small structs | New design work. Today `request.args` has no shape at all. The CLI help (`-h`) and the stories give most of it. |
| `guarantee` of the 37 requests, `invariant` and `default` of the 20 values | about 57 short blocks | Mostly the type alone. A person adds the few real rules. |
| Examples | 57, one per name | 5 values have JSON examples that a script converts. The other 52 are prose (`x -> y`); a script splits them into ask and answer text, and an agent drafts the CUE. A person reviews each. |
| Error cases | 11 in 8 requests | An agent drafts the refusal; a person checks the three parts. |
| Fixtures for `given` | about 30 files | Many names share one: the registry, a settings set, an item. |

So about half of the work is mechanical and a script does it. The other half is the request arguments and the
examples. That part is design work that the prose hides today. It is the price of a mechanical test list.

`contracts63.py` changes as follows. It runs `cue export` on the package and reads the JSON instead of the YAML. It
adds the static checks and writes the test list by the rules of section 5. The Go kit reads the same CUE through the
Go API.

## 7. Open points

1. **The refusal envelope.** `answer`, `settings`, `item` and `note` have no cause, expectation or remedy. Only
   `verdict` has them. Every request can refuse, so the hub reply needs a shared refusal part. Proposal: a
   `#Refusal` field on the reply, outside each type. This changes `types.yaml` and MSG1.
2. **The shape of a value that holds many records.** `settings/effective` holds every parameter, but the `settings`
   type is one record. Is the value a set of records keyed by `key`, or one message per key? The `then` of an
   example depends on it. Several values have the same question (`findings/*`, `work/packages`).
3. **Where the contracts live.** In `ch6/i2/contracts/` as CUE during the concept, and later in
   `se/internal/msg/schema/` (MSG1 "How")? Then `contracts63.py` needs the `cue` binary, or a small Go program
   exports the JSON.
4. **CUE is not 1.0.** The Go API changed between minor versions before. Pin the version in `go.mod`, as for any
   library.
5. **A generator from CUE for `rapid`.** No ready library turns a CUE constraint into a `rapid` generator. A small
   one for the kinds the contracts use (strings, enums, bounds, optional fields) is enough. Until it exists, the
   "any ask within assume" test is left out, and the list is complete without it.
6. **Cross-name invariants.** For example: every `key` in `settings/effective` is a parameter in
   `registry/manifests`. CUE can express it with a comprehension over the example's `given`, but only once the
   manifest's field shape is fixed.
7. **Reader expectations.** Should a reader port name the fields it relies on (kern's `expect.toml`), so the
   `unmet` check runs? Proposal: yes, as an optional list on the port in `ports.yaml`.

## Sources

1. Contracts for System Design. Foundations and Trends in Electronic Design Automation 12(2-3), 2018.
   [publisher page](https://nowpublishers.com/article/Details/EDA-053). Earlier report:
   [arXiv 0706.1456](https://www.arxiv.org/pdf/0706.1456).
2. Design by Contract. [Eiffel Software](https://www.eiffel.com/values/design-by-contract/),
   [overview](https://en.wikipedia.org/wiki/Design_by_contract).
3. gocontracts (checks generated from comments; no invariants). [pkg.go.dev](https://pkg.go.dev/github.com/parquery/gocontracts).
4. gocontract (runtime asserts). [GitHub](https://github.com/klassen-software-solutions/gocontract).
5. CUE and Go. [How CUE works with Go](https://cuelang.org/docs/concept/how-cue-works-with-go),
   [Go API](https://pkg.go.dev/cuelang.org/go/cue). `Value.Subsume`, `Value.Unify` and `Value.Validate` were checked in
   the v0.13.2 source.
6. Incomplete and concrete values in CUE. [cuelang.org](https://cuelang.org/docs/concept/working-with-incomplete-cue/).
7. go-asyncapi. [GitHub](https://github.com/bdragon300/go-asyncapi).
8. asyncapi-codegen. [GitHub](https://github.com/lerenn/asyncapi-codegen).
9. Specmatic, AsyncAPI: tests only from named examples. [docs](https://docs.specmatic.io/supported_protocols/asyncapi/index.html),
   [sample](https://github.com/znsio/specmatic-google-pubsub-sample).
10. Microcks, AsyncAPI examples and conformance. [docs](https://microcks.github.io/documentation/using/asyncapi),
    [tests](https://microcks.github.io/documentation/using/tests).
11. Pact for Go, event-driven systems. [docs](https://docs.pact.io/implementation_guides/go/docs/messages),
    [GitHub](https://www.github.com/pact-foundation/pact-go).
12. pact-go v2 message package. [pkg.go.dev](https://beta.pkg.go.dev/github.com/pact-foundation/pact-go/v2@v2.2.0/message/v4).
13. JSON Schema 2020-12 validation vocabulary. [json-schema.org](https://json-schema.org/draft/2020-12/draft-bhutton-json-schema-validation-00).
14. rapid. [pkg.go.dev](https://pkg.go.dev/pgregory.net/rapid).
15. Quint. [GitHub](https://github.com/informalsystems/quint).
16. In this repository: `ch5/i2/records.md` (DEC-8a), `prelim/design-input/MSG1.md`, `ch6/i2/contracts/`,
    `ch6/i2/contracts63.py`, `modularization.md` (kern), `patterns.md` row 19, `se/tests/README.md`.
17. quackitect: `src/q/qtest/suite.go`, `spec/design_output/model.md` "The fake keeps a contract",
    `src/modules/examples/examples_test.go`.
