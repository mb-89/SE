---
id: MOD1.14
title: Completion of connect values
group: MOD1
kind: feature
serves: [MOD1 D8]
in: [MOD1.2, MOD1.13]
where: [se/internal/resolve/]
estimate_min: 60
---
# MOD1.14 Completion of connect values

Outcome: the editor offers, for a `connect:` value, only catalog names and module links whose type matches the
port.

Bottom line: SE has no language server yet: CK6.1 (mb-89/SE#2542) builds it, and the boundary check lists the
editor as an outside thing with no door. This card builds the part that needs no editor: a pure function
`resolve.Complete` that gives the values a port may take. The language server calls it when CK6.1 is built.
One point needs you: P1.

## For the person

1. **P1 Without a language server.** **Recommended:** build `resolve.Complete` now, tested in memory, and give its
   call in the editor to CK6.1. The card's outcome "the editor offers" is then reached with CK6.1. Rejected: wait
   for CK6.1 with the whole card; the rule of what to offer is the resolver's, and it can be tested now.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| X1 | `resolve.Complete(names, modules, "<module>.<port>") []string` gives the catalog names whose kind and type match the port. An `in` port gets values of its type; a `call` port gets the requests it can ask. Then come the `<module>.<port>` links that would match, sorted. A reader is offered a family as itself. | MOD1 D8, D9. | Every name: most would fail the check. |
| X2 | A key that is no port gives no values. | | |

## Tests

- T1 (card) `TestCompleteOffersOnlyMatchingTypes`: for `checks.findings` (out finding) the values are the
  finding names and no other; a name of type `state` is not offered.
- T2 `TestCompleteOffersLinks`: for `show.last` (in state) the link `echo.last` is offered.
- T3: each value offered, put in `connect:`, passes `resolve.Check`.

## Open

- None. P1 was blessed as recommended; the card's outcome in the editor waits for CK6.1 (mb-89/SE#2542).

## Red

- With the type filter and the check both switched off, T1: `work.status: offers benchmark/advice of type
  answer`, and more names of other types.

## Design output

### For the person

- Outcome reached for the resolver's part; the editor's part waits for CK6.1. For a port, `resolve.Complete` gives
  only catalog names of its kind and type, and the links to other modules' writers or responders of that type.
  Each value it gives passes the whole check with that `connect:` set (T3, over every port of the 17 modules).
- With the type filter alone switched off, T1 still passes: the check refuses a wrong type too. The filter only
  saves checks.

### What I built

- `se/internal/resolve/complete.go`: `Complete(project, names, modules, "<module>.<port>")`.
- Tests: T1 `TestCompleteOffersOnlyMatchingTypes`, T2 `TestCompleteOffersLinks`, T3 `TestCompleteValuesPassCheck`.

### How it differs from the design input

- `Complete` takes the project too, so a value is checked with the project's other port changes in force.
- A reader is offered a family only where it reads one; a writer is offered no family (MOD1.4).

### Findings

- None.

### Time

- **Work:** 25 minutes: the function, the tests, this file.
- **Overhead:** 10 minutes: the full suite, the report.
- **Lost:** 5 minutes: the first red run passed, because the check refuses a wrong type by itself.
