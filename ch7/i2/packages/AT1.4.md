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
