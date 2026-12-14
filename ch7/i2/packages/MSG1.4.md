---
id: MSG1.4
title: Contracts checked by CUE
group: MSG1
serves: [DEC-U57, Q11.c]
in: [MSG1.3, PS1.1]
where: [se/internal/msg/]
estimate_min: 300
---
# MSG1.4 Contracts checked by CUE

Outcome: a change to a message type or rule in `contracts.cue` holds for SE at once: SE's Go types come from
it and SE checks messages with it, so nobody writes a type or rule twice.

## For the person

- **Answer to your note:** CUE does the work wherever it can. The Go types are generated from `contracts.cue`
  by `cue exp gengotypes`; the hand-written `types.go`, its rules (`check.go`) and the field test go.
- **Contract change (DEC-U75, approved by the integrator):** `contracts.cue` gets `@go` attributes (Go names
  such as `ID`, Go types such as `*int`, and `-` on the definitions that are not message types). The two
  conditional rules (a refusing verdict needs a cause; a step's state fits its kind) move from the type into
  `#types`, so the generator sees plain types. The meaning of the contract does not change.
- **Every process that has CUE checks each message it receives with CUE.** The `se` daemon and the modules
  receive every message the hook sends, so hook messages are checked too. Each bad message of today's tests gets
  the same refusal, word for word.
- **se-hook stays free of CUE** (about 40 ms per tool call); a test fails if it ever imports CUE.
- **contracts.json stays, as the plain `cue export`.** The generator makes types only, not data. The hook still
  needs the names and defaults without CUE, so SE keeps one `contracts.json`, written by `cue export`. A test
  fails when it is not the export of `contracts.cue` (the known gap). The copy in `ch6/i2/contracts/` goes.
- **Risk taken:** the `cue` program becomes a Go tool dependency of SE (`tool` in `se/go.mod`), used to
  generate, never linked into `se`.

## Versions

| Version | Event | What changed |
|---|---|---|
| 1 | Initial version | Hand-written Go types kept; question to the person on generation. |
| 2 | Changed after the person's note | Go types generated from CUE with `@go` attributes; receivers check with CUE; `contracts.json` kept only as the hook's `cue export`. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Generate the Go types | a person or an agent after a change of `contracts.cue` | `go generate ./internal/msg` in `se/`, which runs `go tool cue exp gengotypes` | the copy `se/internal/msg/contracts.cue` | `se/internal/msg/cue_types_gen.go`: the 15 types and `Stamp` |
| Write the JSON export | the same, in the same step | `go generate ./internal/msg`, which runs `go tool cue export` | the same copy | `se/internal/hub/contracts/contracts.json` |
| Build the checker | the `se` daemon and each module process at start; the test kit; the fake hub | Go call `contract.New() (*contract.Checker, error)` in `se/internal/msg/contract` | none: the `contracts.cue` that `msg` embeds | a checker with the compiled CUE value |
| Check a received message | the bus of a process that has a checker, on each message it decodes (ask, answer, value read) | Go call `(*Checker).Check(data []byte) error`, given to the bus as `hub.Options.Check` | one encoded message (JSON): `type`, `v` and the fields of its type | `nil`, or `*msg.Refusal` with `cause`, `expectation`, `remedy`, `link` |
| Read the names | the hub's `load` in every process, the hook included | file `se/internal/hub/contracts/contracts.json` (embedded) | | as today: `names`, `values` with `default`, `requests` |

No NATS subject, MCP tool, CLI command of `se` or HTTP route is added. All 15 message types of MSG1.1 pass
through `Check`.

## What the package does

It makes `contracts.cue` the one source of SE's message types and rules. A copy of the file sits in
`se/internal/msg`. `cue exp gengotypes` writes the Go types from it, and `cue export` writes the hook's JSON. A
new package `se/internal/msg/contract` compiles the copy once per process and checks each received message by
unifying it with `#types[type]`. It turns the first CUE error into today's refusal. `msg.Encode` and
`msg.Decode` keep only the structure (type, version, unknown field, lists not null). Then `types.go`,
`check.go`, the `Check` methods and the field tests go (DEC-U52).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | The CUE package of `contracts.cue` is renamed `msg`. Its copy and the generated file live in `se/internal/msg`, so the types stay `msg.Finding` and so on. `se/cue.mod/module.cue` is added, which the generator needs. | The generator writes the CUE package's name as the Go package. No alias layer. | A separate Go package `contracts` with 15 aliases in `msg`: a layer for nothing; methods cannot go on aliases. |
| C2 | `@go` attributes in `contracts.cue`: Go names (`ID`, `OpenPoints`, `NeedsPerson`, `GreenPoints`, ...), Go types where the default is wrong (`v` as `int`, `*int` for an optional count, `string` for a `#Text` field), and `@go(-)` on every definition that is not a message type. | Probed with v0.15.4: without them, `Id`, `Open_points`, `int64`, 6,700 lines. A type set on `#Text` itself does not reach its uses (probe), so each `#Text` field carries `type=string`. | A Go type `Text`: a conversion at every call site that passes a string variable. |
| C3 | The rules of `#Verdict` (a disjunction) and `#Step` (two `if`s) move into `#types`: `verdict: #Verdict & ({allow: true} \| {allow: false, ...})`. | The probe: a disjunction gives an empty Go struct, an `if` gives `any`. Split, both generate. The check unifies with `#types`, so the rules hold as before. | Keep them in the types: no usable Go type. |
| C4 | The generated types have no embedded `Stamp`: the generator flattens it. `msg.Message` becomes an interface with one unexported marker method, written once per type in a small hand file; `msg.StampOf` and `msg.SetStamp` read and write the four stamp fields. The 24 literals `Stamp: msg.Stamp{...}` and 8 uses of `Stamped()` are ported. `Settings.Origin` becomes `Settings.Source` (one field in CUE). | The generator's output. Compile-time safety of `Message` stays. | `Message` as `any`: a wrong value is found only at run time. |
| C5 | Generation: `go tool cue` (the `tool` directive in `se/go.mod`, CUE v0.15.4), run by `//go:generate` lines in `se/internal/msg`. A test runs the same two commands through the programs door into a temporary folder and fails when the committed files differ. | The cue program is CUE's own; nothing of ours generates. The test catches a forgotten `go generate`. | Install `cue` by hand (not reproducible); no test (stale types). |
| C6 | Package `se/internal/msg/contract`: `New`, `Checker.Check`. It compiles the copy that `msg` embeds as bytes; `msg` itself never imports CUE. The checker is a value its owner holds (`TestNoGlobalState`). | `se-hook` imports `msg`; embedding bytes links no CUE. | CUE in `msg`; a global `sync.Once`. |
| C7 | Receivers check. `hub.Options.Check` is set by the `se` daemon and by modules; the bus calls it on each message it decodes. `se-hook` leaves it nil. A test walks the imports of `cmd/se-hook` and fails on `cuelang.org/`. | The integrator's step 2. The daemon receives what the hook sends. A compile costs about 40 ms per tool call. | Check on send as well: twice the work for the same guarantee. |
| C8 | `Check` maps the first CUE error, in field order, to today's text: text empty or missing, value not in an enum, entry empty, list or map null or missing, number under its bound. The wanted value comes from the schema at the error's path. | The card: the same refusal as today. | CUE's own error text: not Q5 (PS1.1 M4). |
| C9 | Port first: a golden table of each seeded bad message and today's refusal is written from `check.go` before it goes. The CUE check must give the same table. | DEC-U52. | Compare by eye. |
| C10 | `contracts.json` stays only at `se/internal/hub/contracts/contracts.json`. `ch6/i2/contracts/contracts.json` goes, with the export step of `contracts63.py`; `tests/contracts` and the chapter 6 scripts read the hub's copy. | The hook needs names and defaults without CUE; the generator makes no data. DEC-U57: one copy. | Generate the names as Go data: a generator of our own for what `cue export` gives. |
| C11 | `checks.Publish` and `clock.Check` stop calling `Check`; their receivers check. The kit (`msg/kit`) and the fake hub build a checker, so every contract test checks the rules in CUE. | One place for a rule. Q11.c keeps its teeth. | |
| C12 | The cost of a check is counted in instructions (DEC-U38), the compile apart. | No wall clock in a normal test. | |

## Ports and message types

No hub port is called. All 15 message types pass through `Check`. `Options.Check` is a field of the bus, not a
port.

## Tests

`se/internal/msg/contract/contract_test.go` (in memory):

- K-1 `TestSameRefusalAsToday` (the card): each seeded bad message of the golden table gives the same `Refusal`.
- K-2 `TestGoodMessagesPass`: every kit fixture and sample passes; an allowing verdict needs no cause.
- K-3 `TestUnknownFieldRefused`: a field the type lacks is refused with the field's name.
- K-4 `TestCheckCost`: the instruction count of one check stays under its budget; the compile is counted apart.

`se/internal/msg/gen_test.go`:

- K-5 `TestGeneratedFilesAreCurrent`: `go tool cue exp gengotypes` and `go tool cue export` on the copy give the
  committed `cue_types_gen.go` and `contracts.json`, byte for byte (closes the known gap).
- K-6 `TestCopyIsTheSource`: `se/internal/msg/contracts.cue` equals `ch6/i2/contracts/contracts.cue`.

`se/cmd/se-hook/nocue_test.go`:

- K-7 `TestHookDoesNotLoadCUE` (the card): no package that `cmd/se-hook` imports, directly or through others, is
  under `cuelang.org/`.

`se/internal/hub/route_test.go`:

- K-8 `TestReceiverRefusesABadMessage`: a bus with a checker refuses an ask and an answer that break a rule; a bus
  without one passes them (the hook's case).

Removed with their code (DEC-U52): `TestCheckRules`, `TestEncodeChecks`, `TestFieldsMatchContracts` and
`TestVersionsMatchContracts` in `msg_test.go`; K-1 and K-5 carry their cases. `TestRoundTrip` and the version
refusal tests stay, on the generated types.
