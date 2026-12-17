---
id: AT1.4
title: Contract test cases
group: AT1
serves: [Q11.b, Q11.c]
in: [AT1.2]
where: [se/tests/contracts/]
---
# AT1.4 Contract test cases

For the person:

- SE generates, in Go, the full list of contract tests that every element owes the others (about 560), from the
  contracts themselves, by the same fixed rules as the chapter 6 script. The list is checked to equal the
  script's list, line for line, so the script can go.
- Each contract test is a case in the test suite. It counts as done only when the element has a Go test that names
  it; until then it is red, "not built yet". So the progress count shows which contracts are still owed.
- When one element relies on a field of another's value that no example holds, that is one failing case that names
  the field (Q11.c).
- Each element's tests run against stand-ins of the other elements, never the real ones (Q11.b).
- Choice: the generated cases are a checklist that element tests claim by name. Rejected: one generic runner that
  starts every element itself; it would need every element to be startable in one way, which no package has yet.

## What the package does

It ports the test rules of `ch6/i2/contracts63.py` (per port direction: responder, caller, writer, reader) and its
`relies` check to Go, generates the contract test cases into the case tables of AT1.2, and checks that each case is
claimed by exactly one Go test.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | `se/tests/contracts/gen.go`: `Generate(names, wiring) []Case`, with MSG1.3's `ParseNames` and `LoadWiring` as input. The rules are those of `contracts63.py` lines 307 to 341: per answer port one case per example, per error case, per F64 example and for a newer version; per call port per example and error case (plus proof for an act); per out port per example and the default; per in port the default, each example and a newer version. "Always on" checks stay kit checks, not cases. | The card: generate from the contracts as runner cases. One rule set, ported. | Keep the script: Python is throw-away (standing rule). |
| C2 | Parity: a test parses "Contract tests per instance" of `ch6/i2/contracts.md` and compares it with `Generate`, line for line. | The card: the generated list equals the list of `contracts63.py`. No Python in the test. | Run the script in the test. |
| C3 | The cases go to `se/tests/cases/i2/contracts.json`, written by AT1.2's writer pattern (`go run ./tests/contracts/write`), with ids `CT.<instance>.<name>.<n>` and the rule's text. A currency test fails when the contracts change and nobody ran the writer. | AT1.2 B3, B6: generated tables, a writer, a currency test. | Write the table in a test. |
| C4 | A case is claimed by a Go test whose doc comment holds `// Contract: CT.<instance>.<name>.<n>`. A test in `se/tests/contracts` reads the Go files of `se/internal` (a scan of comments, no build) and gives each case: claimed once (pass), not claimed (pending, red "not built yet"), or claimed twice (an error). | Progress counts passing tests (6.7); an owed contract must show. Elements already have hand-written contract tests; a comment ties them without moving them. | Run each contract generically: needs a uniform way to start every element (HUB1.4 builds one; not an input here). |
| C5 | `relies` (ports.yaml): for each reader port's relied field that no example of the value holds, one case `CT.relies.<instance>.<port>.<field>` that fails with "unmet: <instance>.<port> relies on <field> of <name>, which no example carries". | Q11.c, IT28. | A warning only: Q11.c says an unmet expectation is an error. |
| C6 | Q11.b (each element tested with every other removed): an inspection test checks that no test file of an element imports another element's package; it may import only `msg`, `kit`, `fakehub` and its own doors. | Q11.b is shown by the stand-ins; the import rule makes it checkable. | Run each element in a process alone: the fake hub already isolates it. |
| C7 | The existing contract tests of the merged elements are not given comments here. Each element's next package adds them; the cases stay pending until then. | This package changes no other package's tests. | Edit eleven contract test files now. |

## Ports and message types

None of the hub. Reads `contracts.json`, `ports.yaml`, `wiring.yaml` and Go source through the files module.

## Tests

`se/tests/contracts/gen_test.go`:

- A-1 `TestListEqualsContracts63` (the card).
- A-2 `TestUnmetRelianceFailsOneCase` (the card): a seeded reader that relies on a field no example holds gives one
  failing case naming it.
- A-3 `TestClaimedOncePassesTwiceIsError`.
- A-4 `TestUnclaimedIsPending`.
- A-5 `TestTableIsCurrent`.
- A-6 `TestElementTestsImportNoOtherElement`.

## Interfaces

Added after the bless, as the brief now asks. No hub subject, MCP tool or HTTP route.

- A developer or an agent runs `go run ./tests/contracts/write` in `se/`. In: `ch6/i2/contracts/contracts.json`,
  `ports.yaml`, `wiring.yaml`. Out: the file `se/tests/contracts/cases.json`, a JSON list of runner cases (`id`,
  `source`, `text`, `serves`, and AT1.2's pending `run` and `want`).
- `go test ./tests/contracts/` (the developer, an agent, the gates) reads the same files, `ch6/i2/contracts.md`
  and the Go test files under `se/internal`. Out: one subtest per case, pass, skip ("not built yet") or fail.
- An element's package claims a case with a line `Contract: CT.<instance>.<name>.<n>` in the doc comment of a
  Go test function.
- Another Go package (AT1.3) calls `contracts.Load`, `Generate`, `Relies`, `ScanClaims` and `Status`. `Case` has
  `ID`, `Instance`, `Name`, `Dir`, `Text`, `Always` and `Unmet`; `Result` has `ID`, `State` and `Msg`.

## Red

The tests were written first, against stubs with the final signatures (before the stubs: `undefined: Source`).
Each test failed for its own reason:

- A-1 `TestListEqualsContracts63`: `line 1: got "" want "## Contract tests per instance"`.
- A-2 `TestUnmetRelianceFailsOneCase`: `0 cases for one unmet field; want 1: []`.
- A-3 `TestClaimedOncePassesTwiceIsError`: `first reader case ""`.
- A-4 `TestUnclaimedIsPending`: the first version passed on no cases (an early pass). It now asks for the seven
  cases of the seed first: `0 results; want 7 (writer: 2 examples and the default; reader: the default, 2
  examples, a newer version)`.
- A-5 `TestTableIsCurrent`: `se/tests/contracts/cases.json: missing; run go run ./tests/contracts/write in se/`.
- A-6 `TestElementTestsImportNoOtherElement`: `element packages: map[]`.

## Design output

For the person:

- SE now generates the 558 contract tests that the elements owe each other, in Go, from the contracts. The list
  equals the list in `ch6/i2/contracts.md` line for line, so `contracts63.py` is no longer needed for it.
- `go test ./tests/contracts/` shows each contract test as a case: claimed by one Go test it passes; not claimed it
  is skipped as "not built yet" (all 558 today); claimed twice it fails.
- A reader that relies on a field no example carries fails one named case. Today no reliance is unmet.
- Choice: the table is in `se/tests/contracts/cases.json`, not in `se/tests/cases/i2/`. AT1.2's writer deletes
  every table there that it does not make itself.
- Risk: the main runner (`go test ./tests/`) does not read this table. So the runner's progress count does not
  show the contract cases yet; the count of `go test ./tests/contracts/` does.

What was built, in `se/tests/contracts/`:

- `gen.go`: `Load` and `Parse` read `contracts.json`, `ports.yaml` and `wiring.yaml` with MSG1's `ParseNames` and
  `LoadWiring`; examples and error cases keep the order of the contracts. `Generate` ports the rules of
  `contracts63.py` per direction. `Relies` gives the unmet cases. `Markdown` writes the section as the script does.
  `Table` writes the cases with AT1.2's `casegen.Merge`, so a written case is kept while its text is the same.
- `claim.go`: `ScanClaims` parses the Go test files under `se/internal` (comments and imports, no build).
  `Status` gives pass, pending or error. `Unknown` reports a claim whose id names no case. `ImportFaults` checks
  Q11.b.
- `write/main.go`: `go run ./tests/contracts/write` in `se/` writes the table.
- `gen_test.go`: A-1 to A-6, and `TestContractCases`, one subtest per case.

How it differs from the design input:

- C3: the table path (see above). The ids and the writer are as designed.
- C1: the "always on" lines are generated too, with no id, so that A-1 compares every line of the section. They
  are no cases.
- C6: the import rule applies only to test files that claim a case. Applied to every test file, it fails today on
  the tests of `checks`, `items` and `learn`, and C7 keeps those files unchanged. An element's package is
  `se/internal/<instance>`; the real hub `se/internal/hub` is refused, `fakehub` is allowed.
- Added `TestContractCases` and `Unknown`; the design listed neither.

Findings for later packages:

- When `items` claims its cases, its claiming tests must drop `se/internal/hub` and `se/internal/vc`. The same
  holds for `checks` (`install`, `cli`, `state`) and `learn` (`api`, `cli`).
- The instances `shell`, `agent`, `work`, `benchmark`, `clock` and `programs` have no `se/internal/<instance>`
  folder. `shell` lives in `se/internal/cli`, so the import rule does not see it yet.
- `Generate` lists the writer or responder of a name before its readers or callers. The script uses the order of
  `wiring.yaml`. The two differ only if one instance both writes and reads one name; none does today.
- A-1 reads `ch6/i2/contracts.md`, which the script writes. When the script goes, A-1 must compare with a kept
  copy of the list, or with the table. `contracts.json` still needs `cue export`.
- AT1.3 (the red run) should read `se/tests/contracts/cases.json` beside the tables of the runner.
- To show the contract cases in the runner's count, a later package needs a run kind for "a Go test claims this
  case", like the `suite` run for the I/O modules.

## Open

None for the person.
