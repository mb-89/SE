---
id: IT2.3
title: Derivations
group: IT2
serves: [C11.a, C11.b, C11.c, C11.d]
in: [IT2.1]
where: [se/internal/items/values/derive.go]
estimate_min: 180
---
# IT2.3 Derivations

Outcome: a person or an agent can write a value as a calculation over other named values, and every use shows the
computed result with its unit; SE refuses a calculation with a condition or with units that do not fit.

Bottom line: a named value can be `{derive: "[[#max-load]] * [[#safety-factor]]"}`. CUE computes it, in exact
decimals. SE allows only arithmetic, checks the units, and never writes the result into a file.

## For the person

- A derived value is written once, as a calculation over named values: `design-load: {derive: "[[#max-load]] *
  [[#safety-factor]]"}`. The inputs are value links, so Obsidian sees them as links. `[[#name]]` is a value of the
  same item.
- Every use shows the result like any value: `[[F12#design-load]]` shows `1800 kg`. The file keeps the calculation,
  never the result (C11.b).
- Only calculation is allowed (C11.c): numbers, value links, `+ - * /`, brackets, and `math.Sqrt`, `math.Pow`,
  `math.Abs`, `math.Pi`. A condition, a comparison, a choice (`|`), a loop, a text or any other function is refused
  as an error finding that names the construct. Texts and dates cannot be derived.
- Units are checked, without a unit table. A unit is a product of symbols (`N/m^2` is the same as `m^-2 N`).
  `+` and `-` need the same unit; `*` and `/` combine them. `mm + m` is refused, not converted. A conversion is a
  named value too, for example `pa-per-bar: 100000 Pa/bar`. Rejected for now: a built-in SI table that knows
  `bar` is `10^5 Pa` and `N` is `kg m/s^2`. It is more code and a table to keep; it can come later.
- A result from a guess is a guess: it shows `(guess)` wherever it is used.
- The cache (C11.d): SE keeps computed results in memory only, each with the input values it was computed from. A
  changed input makes the kept result out of date, and the next read computes it again. Rejected: a `cached:` key in
  the item (a stored result, a golden copy) and a cache file (no derivation is expensive yet).
- The value shape (number, `300 bar`, date, `{value, unit, guess}`, `{derive, unit}`) becomes a CUE definition that
  CUE checks. IT2.1's hand-written checks in Go go (IT2.2 finding, the rule "where CUE gives the logic, use CUE").

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Define a derived value | person, agent | the item's file: front matter `values` (IT2.1) | `values: {<name>: {derive: <calculation>, unit?: <unit text>}}`; a value link in the calculation is `[[<item>#<name>]]`, or `[[#<name>]]` for the same item | none; the index reads it |
| Use a derived value | person, agent | a wiki link `[[<item>#<name>]]` in a body or a field (IT2.1) | the link text | none; the index reads it |
| Read an item | pages, agents, other modules, through the hub | NATS request `items/get` (IT1.3) | `msg.Request{kind: items/get, args: {path}}` | `msg.Item{path, template, hash, fields, body}`; `fields.se.values` and `fields.se.shown` (IT2.1) now carry derived values too; new `fields.se.derived` on the defining item |
| Findings | the status bar, the cockpit, the check | hub value `findings/items` (IT1.5) | none | `[]msg.Finding{id, rule, severity, path, line, cause, expectation, remedy, link}`; new rules `values.flow` and `values.derive`, both errors |
| Check the value shape | the values package | Go call `values.Parse(fields)`, which unifies each value with the CUE definition `#Value` (embedded `values.cue`) | the front matter as the index keeps it | `map[string]Value` and a `Fault` per bad value |
| Compile and compute | the items module | Go calls `values.Compile(calc) (*Derivation, error)`, `(*Derivation).Inputs() []string`, `(*Derivation).Eval(map[string]Value) (Value, error)` | the calculation text; then the value of each input link | the inputs as written; then the result with its unit and guess mark, or the refusal |

`se.derived` is a list, absent when the item has no derived value (DEC-U62). Each entry has `name`, `derive` (the
calculation as written), `value` (the number), `unit`, `guess` and `shown` (for example `1800 kg`). A derived value
that fails has no entry; its finding says why. A use of a derived value in `se.values` adds `derive`.

## What the package does

It closes C11 for named values. A value that can be derived is stored as its derivation (C11.b). A derivation only
calculates (C11.c). A kept result names its inputs and goes out of date when one changes (C11.d). It also moves the
value shape of IT2.1 into CUE.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | A derivation is a value of the form `{derive: <calculation>, unit?: <unit>}` under `values`. The inputs are value links inside the calculation. SE replaces each link with a CUE identifier before CUE parses it. | One home for values (IT2.1). Links keep the inputs visible to Obsidian and to the link index, so IT2.1's `values.missing` covers a broken input. | Bare names (`max-load * safety-factor`): CUE reads `-` as minus. A separate `from:` map of inputs: two places to read one calculation. |
| D2 | CUE computes the result. SE builds `out: <calculation>` with each input as a decimal literal and lets CUE evaluate it. | The person's rule: CUE gives the arithmetic. CUE computes in exact decimals, so `0.1 + 0.2` is `0.3`. CUE always ends. | An own expression parser in Go: the logic CUE already has. A new expression library: a second job for a dependency (DEC-U57). |
| D3 | Calculation only (C11.c): SE walks the syntax tree that CUE's own parser gives and allows only number literals, input identifiers, `+ - * /`, unary `-`, brackets, and the calls `math.Sqrt`, `math.Pow`, `math.Abs` and the constant `math.Pi`. Anything else is a finding `values.flow` that names the construct. | CUE allows `if`, `for`, `|`, `&&`, comparisons, texts and references. C11.c refuses them. CUE has no mode that refuses them itself, so the check is a short allow-list on CUE's tree. | A deny-list: a construct CUE adds later would pass. Let CUE evaluate anything: conditions would live in data (C11.c). |
| D4 | Units are products of symbols with whole-number powers, read from the unit text (`kg m/s^2`, `N/m^2`, `m^-2 N`, `*` and `·` allowed). `+` and `-` need equal units. `*` and `/` add and subtract powers. `math.Sqrt` halves even powers; `math.Pow` takes a plain number as power. A declared `unit` must equal the computed unit; else the declared text is shown. No conversions. | The card: units are checked. Refusing a mixed sum is safe; a silent wrong conversion is not. A conversion factor is a named value, so it is visible and checked too. | A built-in SI table with prefixes and conversions: more code and a table to keep; later, if the person wants it. Ignore units: `mm + m` would pass. |
| D5 | Numbers only. A text or a date as input, or a calculation that gives no number, is a finding `values.derive`. | C11 is about computed values. Text joins need string functions, which D3 refuses. | Allow text interpolation: a second language in the data. |
| D6 | A derived value may use another derived value. SE follows the chain and refuses a cycle as `values.derive` ("design-load uses itself through …"). | Engineering values build on each other. A cycle never ends, and C11.c requires an end. | Forbid chains: the person would copy a calculation into a second place. |
| D7 | A result is a guess when one of its inputs is a guess. | F63.d: every use shows the mark. A result from a guess is no surer than the guess. | Never a guess: it would hide the uncertainty. |
| D8 | The cache (C11.d): the index keeps each computed result in memory as `values.Cached{Derive, Inputs, Result}`. `Inputs` holds each input link with the shown value it had. `Stale(now)` names each input whose value changed; the next read then computes again. Nothing is written to a file. | C11.d: a kept result names its derivation and goes out of date when an input changes. CUE's compile is the costly step, so keeping the result is worth it. | A `cached:` key in the item: a stored result (C11.b). A cache file in `.se/`: no derivation is expensive yet, and DEC-6c's input hashes belong to steps. |
| D9 | The value shape becomes the CUE definition `#Value` in `se/internal/items/values/values.cue`, embedded. `Parse` unifies each value with it, one by one, so one bad value does not hide the others (IT2.1 N7). Only the split of `300 bar` into number and unit stays in Go. IT2.1's hand checks of names, keys, units, guess and dates go (DEC-U52). | The person's rule and the IT2.2 finding. CUE gives the checks; Go keeps only the reading of a checked value. | The template set (`se/process/templates/`): a project could overlay it (DEC-U78), but SE's code reads this shape. Also, the schema walker refuses a choice of structs, so `#Item` would lose its JSON Schema. |
| D10 | The pure part lives in `values`: `derive.go` (Compile, Eval, units, Cached) and `values.cue`. The join with the index stays in `se/internal/items/values.go`: it resolves the inputs, follows chains, keeps the cache, and gives the findings. | The card's `where`. `values` must not import `items` (IT2.1 output). | All in `items`: the pure parts would need the index to test. |

## Ports and message types

- Answers `items/get` (derived values in `se.values` and `se.shown`; new `se.derived`).
- Writes `findings/items` (new rules `values.flow` and `values.derive`).
- Types: `msg.Item`, `msg.Finding`, `msg.Request`. No new port and no contract row (the verification row has none).
- New CUE file `se/internal/items/values/values.cue`; no new Go dependency (CUE is in `go.mod`).

## Tests

`se/internal/items/values/derive_test.go` and `name_test.go` (pure) and cases in `se/internal/items/values_test.go`
(index and hub in memory):

- D-1 `TestDerivedValueShowsAtItsUse`: F12 names `max-load: 1200 kg`, `safety-factor: 1.5` and `design-load` as
  their product. A uses `[[F12#design-load]]`; `items/get` of A shows `1800 kg`; F12 has `se.derived`.
- D-2 `TestConditionIsRefused` (the card, C11.c): `if`, `for`, `|`, `&&`, `<`, a text, a reference to another field
  and an unknown function each give one `values.flow` that names the construct. No result is shown.
- D-3 `TestChangedInputMarksCacheOutOfDate` (the card, C11.d): after a read, `max-load` changes to 1300 kg.
  The kept result's `Stale` names `[[#max-load]]`; the next read shows `1950 kg`.
- D-4 `TestUnitsAreChecked` (the card): `kg + m` and a declared unit that does not fit are `values.derive`;
  `m * m` fits `m^2`; `N/m^2` equals `m^-2 N`; a conversion through `pa-per-bar` gives `Pa`.
- D-5 `TestGuessInputMakesGuessResult`: one guess input; the use shows `(guess)` once IT2.2 renders the mark, and
  `se.derived` has `guess: true`.
- D-6 `TestChainAndCycle`: a derived value of a derived value computes; a cycle gives one `values.derive`.
- D-7 `TestDecimalArithmetic`: `0.1 + 0.2` shows `0.3`; division by zero and a text input are `values.derive`.
- D-8 `TestShapeIsCUE`: IT2.1's forms parse as before (V-3, V-5 ported); an unknown key, a bad name and a unit
  without a number are faults from CUE; `{derive}` with an extra key is a fault.
- D-9 `TestSampleProject` (C11.a, C11.b, inspection aid): `values/testdata/sample/` holds inputs (a decision, a
  measurement, a guess) and derivations over them; every value resolves with no finding. The person or the gate
  inspects this sample.

IT2.1's tests stay and pass; V-3 and V-5 change only their fault texts.

## Open

Nothing for the person beyond the list above.

Findings for the integrator, not blocking:

- IT2.2 compares a value at a using item's checkpoint with today's value. For a derived value, the old value needs
  the old inputs. Proposal: IT2.2 compares the calculation text and the inputs' values at that commit. Whichever of
  IT2.2 and IT2.3 merges second adds this.
- C11.a and C11.b are inspections of templates and a sample project. This package gives the sample (D-9). No
  template has a value today; the requirement and RAID templates (PS2.7, PS2.8) should name their numbers as
  values.
- `#Item` in the template set could name `values?: #Value` once the schema walker accepts a choice of structs.

## Red

Each test failed first for the right reason, against stubs with the final API that do nothing:

- D-1 `TestDerivedValueShowsAtItsUse`: `the use map[]`; `se.derived map[]`; findings `values.bad ... has the
  unknown key derive` (IT2.1's hand-written parser) and `values.missing ... F12 has no value design-load`.
- D-2 `TestConditionIsRefused` (values): `{if [[#a]] > 1 {x: 1}}.x: <nil>; want a refusal of flow`, the same for
  each of the 12 constructs. `TestDerivationWithConditionIsRefused` (items): `findings map[values.bad ...]; want one
  values.flow`.
- D-3 `TestChangedInputMarksCacheOutOfDate` (values): `changed max-load: stale []`.
  `TestChangedInputMarksCachedResultOutOfDate` (items): `the use map[]`.
- D-4 `TestUnitsAreChecked`: `N/m^2 and m^-2 N: <nil> <nil>` (no unit read); `[[#m]] + [[#l]] []: <nil>; want a
  unit fault`. `TestUnitsAreCheckedInItems`: `findings map[values.bad ...]; want one values.derive`.
- D-5 `TestGuessInputMakesGuessResult`: `result {...Guess:false}; want a guess`; in items: `se.derived map[]; want a
  guess`.
- D-6 `TestChainAndCycle`: `the chain: map[]`; `values.derive@docs/H.md#a: {...}` (none).
- D-7 `TestDecimalArithmetic`: `0.1 + 0.2 = "<nil>"`; `[[#a]] / 0 ...: <nil>; want a fault`.
- D-8 `TestShapeIsCUE`: `design-load {Kind: ...}`; `odd-derive: fault {... the unknown key derive ...}; want a
  cause with "guess"`.
- D-9 `TestSampleProject`: `findings map[values.bad ... unknown key derive ...]`; `0 derived values; want at least
  3`.
- `TestInputs`: `inputs ` (empty). `TestMissingInputIsAFinding`: `findings map[values.bad ...]; want a values.derive
  that names #safety`.

The first run of D-6 and D-9 in items failed for a wrong reason: their fixtures had no `template`, so the answer
broke `#Item` (the same slip as IT2.1). The fixtures were fixed, then both failed for the right reason.

## Design output

Outcome: reached. A person or an agent writes a value as a calculation over named values; every use shows the
computed result with its unit; a calculation with a condition, or with units that do not fit, is an error finding.

Bottom line: done, as blessed. `design-load: {derive: "[[#max-load]] * [[#safety-factor]]"}` shows as `1800 kg` at
each use. CUE checks the value shape and computes the result. `go test ./...` in `se/` passes.

### For the person

- Built as blessed; nothing changed in what you see. A derived value shows at each use like any value, and its
  item answers `se.derived` with each computed value.
- The calculation text in a finding shows the inputs as you wrote them, for example `[[#max-load]] +
  [[#safety-factor]]: the units kg and a plain number differ`.
- A result is kept in memory only. It goes when SE stops; the next read computes it again.

### What was built, and where

- `se/internal/items/values/values.cue` (embedded): `#Name`, `#Value` and its forms `#Scalar`, `#Measured`,
  `#Derived`, with `#Date`, `#Quantity` and `#NumText`. `values.Shape()` gives the source.
- `se/internal/items/values/name.go`: `Checker` (made by `New`) holds the CUE context. `Parse` now asks CUE
  for each name and value. Go only reads a checked value:
  it picks the form, and splits `300 bar` into number and unit. IT2.1's hand checks (name rule, map keys, unit
  text, guess, date and number parsing) are gone.
- `se/internal/items/values/derive.go`: `Compile` (links to CUE names, CUE's parser, the allow-list of D3),
  `Inputs`, `Eval` (units, guess, then CUE computes `out`), `Unit` with `ParseUnit`, `Equal` and `String`, and
  `Cached` with `Stale`.
- `se/internal/items/derive.go`: the join with the index. It resolves inputs (`[[#name]]` is the same item),
  follows chains, finds cycles, keeps each result with its inputs, gives `se.derived`, and the findings
  `values.flow` and `values.derive`.
- `se/internal/items/values.go`: a use of a derived value carries the computed value and `derive`; `items/get`
  adds `se.derived`; the item findings call the derivation findings.
- `se/internal/items/index.go`: the index holds the kept results (`kept`).
- Tests: `values/derive_test.go`, `values/name_test.go` (D-8), `items/derive_test.go`, and the sample project
  `se/internal/items/testdata/derived-sample/` (a pump with a measurement, a decision, a guessed margin, a
  conversion and two chained derivations; a budget).

### How it differs from the design input

- `Parse` and `Compile` are methods of `values.Checker`, made by `values.New()` and owned by the index. Reason: SE
  has no package-level state (`TestNoGlobalState`), and the checker holds the CUE context and the compiled shape.
  So the Go calls of the Interfaces table are `checker.Parse(fields)` and `checker.Compile(calc)`.
- The item tests are in `se/internal/items/derive_test.go`, not in `values_test.go`, and the sample is in
  `se/internal/items/testdata/derived-sample/`, beside the tests that read it.
- IT2.1's V-3 and V-5 needed no change: they check that a fault has a cause and a remedy, not its words.
- A value checked by CUE keeps IT2.1's forms with one small difference: a number text must match `#NumText`, so a
  hex text such as `0x10` is a text now, not a number.
- The guess mark at a use (`(guess)`) is IT2.2's. Here the use and `se.derived` carry `guess: true`.

### Findings for later packages

- IT2.2: a derived value's `se.values` entry has `derive`. To compare a derived value at a checkpoint, compute it
  from the inputs at that commit, or compare the calculation and its inputs' values. Whichever merges second adds
  it.
- A derived value's item lists its inputs from other items as uses in `se.values` (they are links in its front
  matter). With IT2.2 this makes the defining item out of date when an input of another item changes. That fits
  F7, but the person may find it noisy.
- `#Item` could carry `values?: #Value` once the template schema walker accepts a choice of structs.
- The kept results are per index. A rebuild of the index starts empty; that costs one computation per value.
- Obsidian shows `[[#max-load]]` inside a property as a link to a heading of the same note. It does not open the
  value. Pages should render it as the value.

### Open

Nothing for the person.

### Time

- **Work:** 60 minutes: the design input, the tests, the CUE shape, the derivations and the join with the index.
- **Overhead:** 35 minutes: reading the card, records, IT2.1 and IT2.2; two base merges; three full test runs of
  about 3 minutes each; reports.
- **Lost:** 15 minutes: two fixtures without `template` (wrong red), CUE's unused `math` import, and moving the
  CUE context out of package state for `TestNoGlobalState`.
