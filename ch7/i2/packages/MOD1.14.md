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

- P1 above.
