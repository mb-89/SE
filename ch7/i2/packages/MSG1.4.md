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
| 4 | Design implemented | Built as blessed: Go types generated, every program and the hook check with CUE, no `contracts.json` left; the hook measures 15 to 19 times its old cost. |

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

## Red

Each test was run against the state before its code and failed for its reason:

- K-1, first run of the CUE check against the golden table: `106 of 400 differ` (a missing list read as empty,
  the verdict's fields hidden by its disjunction); then `48 of 400 differ`, then the 41 rows that CUE decides
  otherwise (see the output).
- K-5, with a stale generated file: `gen_test.go:54: se/internal/msg/cue_types_gen.go is not what contracts.cue
  gives: run go generate ./internal/msg in se/`
- K-6, with a changed copy: `gen_test.go:19: se/internal/msg/contracts.cue differs from
  ch6/i2/contracts/contracts.cue: copy it again and run go generate ./internal/msg in se/`
- K-8, with the bus check switched off: `route_test.go:558: an answer with an empty cause: <nil>`
- R1, the hook's budget: `cost.go:212: 640,962,068 instructions; want at most 471,745,791 (50ms on the reference
  machine)`. It stays red (C13).

## Design output

Outcome: a change to a message type or rule in `contracts.cue` holds for SE at once: SE's Go types come from
it, and every SE program, the hook included, reads the full contracts through CUE, so nobody writes a type, rule
or copy twice. **Reached.** The price is the hook's time: see the first point.

### For the person

- **The hook is too slow with CUE in it: about 125 ms per tool call, against 20 ms before and a budget of 50 ms.**
  Wall time, median of 5, scaled to the reference machine (`SE_OVERHAUL=1`). In instructions (R1, `SE_REAL=1`):
  0.64 to 0.82 billion per PreToolUse in four runs, against 43.5 million before (three runs), so 15 to 19 times.
  Three more runs gave 4.4, 10.4 and 22 billion: the larger heap of CUE seems to make the Go runtime spin under
  Valgrind. Nearly all of it is the compile of `contracts.cue` (678 million instructions, about 72 ms); one
  check costs 0.9 million (0.1 ms).
- **Your choice now:** keep CUE in the hook and raise its budget to about 150 ms, or take the fallback that you
  saw as version 2: the hook reads a `cue export` and the daemon checks what the hook sends. R1 and the overhaul
  test stay red until you choose; I did not change the budget.
- **Done as blessed:** SE's 15 message types are generated from `contracts.cue` by `cue exp gengotypes`.
  `types.go`, `check.go`, the field tests and both `contracts.json` copies are gone. Every bus checks each message
  it receives with CUE, and the hook's bus does too. Names and defaults come from the compiled CUE.
- **Same refusals:** 136 of the 139 refusals of today's Go rules come back word for word from CUE. Three change
  words: `line` is `>0` in the contract (the Go rule said at least 0), and `templates` gets the general words for
  a map of texts. 38 messages that the Go rules let pass are now refused: an empty optional text, a null optional
  list, a missing regular field. Every refusal has an ID (DEC-U81), such as `msg.rule.text`.
- **Decided alone:** a value is checked by its writer too, not only by its readers. A bad value would otherwise stay
  on the hub and fail every read. This keeps `checks.Publish` as strict as before (DEC-U63).

### What was built

- `ch6/i2/contracts/contracts.cue`: `@go` attributes, package `msg`, the rules of `#Verdict` and `#Step` in
  `#types`, `id?` on `#Refusal` (DEC-U81), and a short list that keeps the other definitions out of Go. `cue export`
  gives the same JSON as before.
- `se/internal/msg`: `contracts.cue` (the copy, embedded as `msg.ContractsCUE`), `cue_types_gen.go` (generated),
  `message.go` (the marker interface `Message`, `StampOf`, `SetStamp`, `Reply`). `Encode` and `Decode` keep the
  frame: type, version, unknown field, lists not null.
- `se/internal/msg/contract`: `New`, `Compile`, `Check`, `Names`, `Defaults`, `Export`, and the rule IDs.
- `se/internal/hub`: `Contracts{Checker, Ports, Wiring}`; `Embedded()` compiles and can fail; the bus checks each
  ask, answer and read it decodes, and each value it writes. `fakehub.Contracts` and `fakehub.ContractsJSON` for
  tests. `kit.Check` and `kit.Checker` replace the old `m.Check()` in tests; `kit.Sends` checks with CUE.
- `se/go.mod`: `tool cuelang.org/go/cmd/cue`; `se/cue.mod/module.cue`. Generation: `go generate ./internal/msg`.
- `tests/contracts`: reads `contracts.cue` and compiles it. `contracts63.py` no longer writes JSON; `cut64.py`,
  `plan67.py` and `verify65.py` run `cue export` themselves.
- Tests: K-1 to K-8 as planned (K-1 holds 400 rows, 177 of them refusals), the real wiring test moved to
  `msg/contract`. `go test ./...`, `go vet ./...` and `gofmt -l .` in `se/` pass after the merge of the base.

### Differences from the design input

- **The writer of a value checks it too** (see "Decided alone"). Asks and answers are checked only by their
  receiver.
- **41 golden rows changed**, each with its reason in `testdata/refusals.json` (field `changed`). The design said
  "word for word"; CUE is the rule now, so where it differs, CUE wins (DEC-U52).
- **`Defaults` and `Export`** were added to the checker: the hub needs all defaults at once, and the contract
  tests need the concrete view as JSON.
- **The definitions that are not types** are kept out of Go by one line each at the end of `contracts.cue`
  (`#Fixture: _ @go(-)`), not by an attribute in each of them.

### Findings for later packages

- **Test time:** each fake hub and each `kit.Sends` compiles the contracts (about 70 ms). The full suite takes
  about 3 minutes here. A later package could pass one checker per test package.
- **WE1.2's readiness check** (`vc/worktree/ready.go`) built findings and checked them with `m.Check()`. It now
  relies on the bus to check them when they are published; a finding it returns directly is not checked.
- **DEC-U57 dependency check:** the `cue` tool brings 14 indirect modules into `se/go.mod` (cobra, wazero and
  others). They are used by generation only; the check must count a `tool` as a use.
- **The hub-off suite under `SE_REAL=1`** fails on this machine because `obs-document` is not installed
  (`pages/review`); not from this package.
- **`cut64.py` and `plan67.py`** fail with `KeyError: 'SB1'` before and after this package; they are stale
  chapter 6 scripts.

### Merge port onto night (HUB1.5, CK1.5, HUB1.7)

- Night's bucket design (HUB1.5) is kept. The bus checks each message it reads from the bucket, watches or gets as
  an answer, and a writer checks each value before it puts it into the bucket.
- Night's new step rule (a step carries no state; a gate does, WQ1.1) is written in `#types`, like the other rules
  of a kind. The checker learned two cases for it: a field that a rule of `#types` makes regular (a gate's state)
  and a field that a rule forbids (`msg.rule.absent`).
- The step rows of the golden table were written again from night's `check.go` before it went: 57 rows, 5 of them
  stricter in CUE and 3 with other words for the expectation ("absent" without the Go rule's reason).
- `contracts.json` stays removed, as accepted: night's code reads only through the ported paths.
- Deviation: HUB1.5's test "a changed contract resets the values" changed the default of `work/state` to `"!"`,
  which the contract's own invariant refuses; CUE now compiles the defaults too. The test uses `0`.
- Second merge port (IT3.2, IS1.1, PG1.5, PG1.3, IN1.1, CK4.1, PS1.2): night's `#Item` (the template may be empty)
  and `#Note` (a disposition is any name of Learn's table) are taken. Their golden rows were written again from
  night's `check.go` before it went; a missing `template` is refused by CUE (a regular field), where the Go rule let
  it pass. `verify65.py` keeps night's rewrite and runs `cue export`.

### Time

- Work: 95 min (design versions 1 to 3 with the generator probes, the golden tables, the checker, the port across
  about 40 files, tests, this write-up).
- Overhead: 30 min (reading in, two merges of the base, waiting for test runs, reports).
- Lost: 20 min (two passes of the error mapping before the field-by-field method held; the nil checker of the
  bus of OpenSE; the generator's need of a module root for its drift test; noisy hook counts measured again).
