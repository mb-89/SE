---
id: MSG1.4
title: Contracts checked by CUE
group: MSG1
serves: [DEC-U57, Q11.c]
in: [MSG1.3, PS1.1]
where: [se/internal/msg/]
estimate_min: 330
---
# MSG1.4 Contracts checked by CUE

Outcome: a change to a message type or rule in `contracts.cue` holds for SE at once: SE's Go types come from
it, and every SE program, the hook included, reads the full contracts through CUE, so nobody writes a type, rule
or copy twice.

## For the person

- **Answer to your note:** the full contracts go into se-hook. Every SE program, the hook included, compiles
  `contracts.cue` with CUE and checks each message it receives. No `contracts.json` copy is left: names and
  defaults are read from the compiled CUE.
- **Measurement first, and it is a risk:** one compile of the full `contracts.cue` costs about 735 million
  instructions (60 to 75 ms on this machine). AB4.3 measured a whole PreToolUse start of se-hook at 43 to 58
  million. So the hook will very likely break its 50 ms budget, by about 13 times. The build measures it in
  the hook's own budget test (`SE_REAL=1`) and reports the number.
- **Fallback if it is too slow:** the hook reads a `cue export` of the contracts (version 2 of this design), and
  the daemon checks what the hook sends. You choose after the number: keep CUE in the hook with a larger budget,
  or take the fallback.
- **Go types generated from CUE** by `cue exp gengotypes`; the hand-written `types.go`, its rules (`check.go`) and
  the field tests go. `contracts.cue` gets `@go` attributes, its CUE package is renamed `msg`, and the two
  conditional rules move into `#types` (DEC-U75, approved by the integrator). The meaning does not change.
- Each bad message of today's tests gets the same refusal, word for word.
- **Risk taken:** the `cue` program becomes a Go tool dependency (`tool` in `se/go.mod`), used to generate, never
  linked into `se`.

## Versions

| Version | Event | What changed |
|---|---|---|
| 1 | Initial version | Hand-written Go types kept; question to the person on generation. |
| 2 | Changed after the person's note | Go types generated from CUE with `@go` attributes; receivers check with CUE; `contracts.json` kept only as the hook's `cue export`. |
| 3 | Changed after the person's note | se-hook loads the full contracts through CUE like every program; every `contracts.json` goes; the hook's start cost is measured, with version 2 as the named fallback. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Generate the Go types | a person or an agent after a change of `contracts.cue` | `go generate ./internal/msg` in `se/`, which runs `go tool cue exp gengotypes` | the copy `se/internal/msg/contracts.cue` | `se/internal/msg/cue_types_gen.go`: the 15 types and `Stamp` |
| Build the checker | every SE program at start: the `se` daemon, each module process, se-hook; the test kit; the fake hub | Go call `contract.New() (*contract.Checker, error)` in `se/internal/msg/contract` | none: the `contracts.cue` that `msg` embeds | a checker with the compiled CUE value; `Names()` and `Default(name)` read from it |
| Check a received message | the bus of every process, on each message it decodes (ask, answer, value read) | Go call `(*Checker).Check(data []byte) error`; the bus holds the checker | one encoded message (JSON): `type`, `v` and the fields of its type | `nil`, or `*msg.Refusal` with `cause`, `expectation`, `remedy`, `link` |
| Read the names | the hub's `load` in every process, the hook included | Go calls `(*Checker).Names() msg.Names` and `(*Checker).Default(name) []byte` | a name | the names with kind, type and answer type, as `msg.ParseNames` gives today; a value's default as JSON |

No NATS subject, MCP tool, CLI command of `se` or HTTP route is added. All 15 message types of MSG1.1 pass
through `Check`.

## What the package does

It makes `contracts.cue` the one source of SE's message types and rules. A copy of the file sits in
`se/internal/msg`. `cue exp gengotypes` writes the Go types from it. A new package `se/internal/msg/contract`
compiles the copy once per process, in every program, and gives the hub its names and defaults. It checks each
received message by unifying it with `#types[type]`. It turns the first CUE error into today's refusal. `msg.Encode` and
`msg.Decode` keep only the structure (type, version, unknown field, lists not null). Then `types.go`,
`check.go`, the `Check` methods, the field tests and every `contracts.json` go (DEC-U52).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | The CUE package of `contracts.cue` is renamed `msg`. Its copy and the generated file live in `se/internal/msg`, so the types stay `msg.Finding` and so on. `se/cue.mod/module.cue` is added, which the generator needs. | The generator writes the CUE package's name as the Go package. No alias layer. | A separate Go package `contracts` with 15 aliases in `msg`: a layer for nothing; methods cannot go on aliases. |
| C2 | `@go` attributes in `contracts.cue`: Go names (`ID`, `OpenPoints`, `NeedsPerson`, `GreenPoints`, ...), Go types where the default is wrong (`v` as `int`, `*int` for an optional count, `string` for a `#Text` field), and `@go(-)` on every definition that is not a message type. | Probed with v0.15.4: without them, `Id`, `Open_points`, `int64`, 6,700 lines. A type set on `#Text` itself does not reach its uses (probe), so each `#Text` field carries `type=string`. | A Go type `Text`: a conversion at every call site that passes a string variable. |
| C3 | The rules of `#Verdict` (a disjunction) and `#Step` (two `if`s) move into `#types`: `verdict: #Verdict & ({allow: true} \| {allow: false, ...})`. | The probe: a disjunction gives an empty Go struct, an `if` gives `any`. Split, both generate. The check unifies with `#types`, so the rules hold as before. | Keep them in the types: no usable Go type. |
| C4 | The generated types have no embedded `Stamp`: the generator flattens it. `msg.Message` becomes an interface with one unexported marker method, written once per type in a small hand file; `msg.StampOf` and `msg.SetStamp` read and write the four stamp fields. The 24 literals `Stamp: msg.Stamp{...}` and 8 uses of `Stamped()` are ported. `Settings.Origin` becomes `Settings.Source` (one field in CUE). | The generator's output. Compile-time safety of `Message` stays. | `Message` as `any`: a wrong value is found only at run time. |
| C5 | Generation: `go tool cue` (the `tool` directive in `se/go.mod`, CUE v0.15.4), run by a `//go:generate` line in `se/internal/msg`. A test runs the same command through the programs door into a temporary folder and fails when the committed file differs. | The cue program is CUE's own; nothing of ours generates. The test catches a forgotten `go generate`. | Install `cue` by hand (not reproducible); no test (stale types). |
| C6 | Package `se/internal/msg/contract`: `New`, `Checker.Check`, `Checker.Names`, `Checker.Default`. It compiles the copy that `msg` embeds as bytes. The checker is a value its owner holds (`TestNoGlobalState`). | `msg` stays a package of types; the bus owns the one checker of its process. | A global `sync.Once`. |
| C7 | Every program loads the full contracts through CUE, se-hook included. The hub's `Open` builds the checker; the bus reads its names and defaults from it and checks each message it decodes. | The person: the full contract in the hook, no copy or projection. | The hook without CUE (version 2): now the fallback, if C13 says so. Check on send as well: twice the work for the same guarantee. |
| C8 | `Check` maps the first CUE error, in field order, to today's text: text empty or missing, value not in an enum, entry empty, list or map null or missing, number under its bound. The wanted value comes from the schema at the error's path. | The card: the same refusal as today. | CUE's own error text: not Q5 (PS1.1 M4). |
| C9 | Port first: a golden table of each seeded bad message and today's refusal is written from `check.go` before it goes. The CUE check must give the same table. | DEC-U52. | Compare by eye. |
| C10 | Every `contracts.json` goes: the hub's embedded copy and `ch6/i2/contracts/contracts.json`. `msg.ParseNames` on JSON goes; `tests/contracts` reads the compiled CUE through the checker. `contracts63.py`, `cut64.py` and `plan67.py` (chapter 6 scripts) read `cue export` output on the fly, as `contracts63.py` already runs it. | One source, no copy (DEC-U57); the known gap closes because no copy is left. | Keep a JSON for the hook: version 2, now the fallback. |
| C11 | `checks.Publish` and `clock.Check` stop calling `Check`; their receivers check. The kit (`msg/kit`) and the fake hub build a checker, so every contract test checks the rules in CUE. | One place for a rule. Q11.c keeps its teeth. | |
| C12 | The cost of a check is counted in instructions (DEC-U38), the compile apart. | No wall clock in a normal test. | |
| C13 | The hook's start is measured with the full contracts: the existing se-hook budget test (`cmd/se-hook/real_test.go`, R1, `SE_REAL=1`, 50 ms in instructions under Cachegrind) runs unchanged. If it fails, the Output gives the count, the test stays red, and the person chooses: a larger budget, or the fallback (version 2: the hook reads a `cue export`, the daemon checks what the hook sends). | The person: "try putting it in, measure it, use it a bit. If it's too slow, we remove it." Measured for this design: one compile is about 735 million instructions, against 43 to 58 million for today's whole start (AB4.3). | Weaken the budget test quietly; take the fallback before the measure. |

## Ports and message types

No hub port is called. All 15 message types pass through `Check`. The checker is held by the bus, not a
port.

## Tests

`se/internal/msg/contract/contract_test.go` (in memory):

- K-1 `TestSameRefusalAsToday` (the card): each seeded bad message of the golden table gives the same `Refusal`.
- K-2 `TestGoodMessagesPass`: every kit fixture and sample passes; an allowing verdict needs no cause.
- K-3 `TestUnknownFieldRefused`: a field the type lacks is refused with the field's name.
- K-4 `TestCheckCost`: the instruction count of one check stays under its budget; the compile is counted apart.

`se/internal/msg/gen_test.go`:

- K-5 `TestGeneratedTypesAreCurrent`: `go tool cue exp gengotypes` on the copy gives the committed
  `cue_types_gen.go`, byte for byte.
- K-6 `TestCopyIsTheSource`: `se/internal/msg/contracts.cue` equals `ch6/i2/contracts/contracts.cue`.

`se/internal/msg/contract/contract_test.go`, more:

- K-7 `TestNamesFromCUE`: `Names()` and `Default()` give the names, kinds, types and defaults that today's
  `contracts.json` gives (a golden table written from it before it goes).

`se/cmd/se-hook/real_test.go` (`SE_REAL=1`), unchanged:

- R1, the hook's budget: one PreToolUse through a real hub, se-hook's start with the full contracts included, at
  most 50 ms in instructions (C13). The card's "a hook process does not load CUE" is turned around by the person:
  the hook loads CUE, and this test measures the cost.

`se/internal/hub/route_test.go`:

- K-8 `TestReceiverRefusesABadMessage`: a bus refuses an ask and an answer that break a rule.

Removed with their code (DEC-U52): `TestCheckRules`, `TestEncodeChecks`, `TestFieldsMatchContracts` and
`TestVersionsMatchContracts` in `msg_test.go`; K-1 and K-5 carry their cases. `TestRoundTrip` and the version
refusal tests stay, on the generated types.
