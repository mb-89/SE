---
id: CK1
title: Findings and the push rule
status: preliminary
element: Checks
serves: [Q5, F26.a, F15.e, F10.a, DEC-8d]
in: [MSG1, IT1, ST1]
review: person
---
# CK1 Findings and the push rule

## Bottom line

Every check speaks one finding shape (severity, cause, expectation, remedy, link) and publishes it on the hub. The
push verdict becomes one rule: no open error or critical finding for a push to dev, and no warning either for a
push to release. Monitors run in the daemon against the warm index instead of on each command.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | The finding is MSG1's `finding`: rule, path, line, severity, cause, expectation, remedy, link; `expectation` and `link` are new and required | Q5: every stop and finding has cause, expectation, remedy and a link to why | Keep today's shape without expectation and link |
| D2 | Open findings are derived on read from the warm index and the last test results; no `findings.json` file is kept | State is derived, never stored (the person); C11 | Keep `.se/findings.json` |
| D3 | `Verdict(target)` for `dev` refuses on any open error or critical; for `release` also on any warning; info never blocks | F26.a, F15.e, as the person restated on 12 Dec | One level for both targets |
| D4 | Monitors subscribe to `item` messages and check only what changed; a finding reaches the agent within one minute (F10.a) through the Agent binding | DEC-8d (daemon with watcher) | Run every check on every command |
| D5 | Rule ids stay as they are (des-004, doc-001, ...); each rule's level is a registered setting (ST1) | Settings own levels (F51.b); ids are referenced by people's overrides | Rename the rules |

## Open points

1. **Expectation for today's 17 rules.** Problem: each rule must state what it expected; today only cause and
   remedy exist. Risk: low. Confidence: high. Proposal: write them in this package, one line per rule, reviewed by
   the person on the output page.
2. **Findings during an agent's turn.** Problem: a burst of findings while an agent edits many files. Risk: medium.
   Confidence: medium. Proposal: the Agent binding batches findings per turn; this package only publishes them.

## What this package covers

Declared: the Checks element's `Verdict(target)` call and its monitor loop. Reused: `finding` and `verdict` (MSG1),
Items (IT1), Settings (ST1), test results (CK3 later).

## Settled inputs

Q5, F10, F26.a, F15.e, DEC-8d, the 17 rules and their levels in `se/internal/checks/check.go`, today's guard in
`guard.go` (step settings, release branch key).

## Story

An agent saves a requirement with a link to a missing id. Within a second the links monitor publishes an error
finding; the agent sees it at its next turn. The agent tries `git push origin dev`; the pre-push hook asks for the
verdict, which refuses and names the finding.

## Example

```
refused: push to dev
  cause: 1 open error: links.missing in docs/requirements.md:14
  expected: no open error or critical finding before a push to dev
  remedy: fix the link, then push again
  why: se explain rule links.missing
```

## Goals and non-goals

- G1: every existing rule emits the new shape with all fields filled.
- G2: dev refuses on an error and passes on a warning; release refuses on a warning.
- G3: a finding reaches the agent within one minute of the save that caused it.
- Non-goals: the hook that asks for the verdict (PS3), test selection (CK3), prose rules (CK4).

## How

`se/internal/checks/` keeps its rules; `findings.go` drops the file and derives open findings; a monitor loop
subscribes to the hub; `Verdict` replaces the push parts of `guard.go`.

## Test plan

- G1: a table test runs each rule on its sample and checks every field is non-empty.
- G2: three cases (error, warning, info) against both targets.
- G3: with the fake hub and fake clock, a changed item gives a finding message before the clock moves a minute.

## Builds on

- **quack5 src/modules/check (one checker every front asks).** One checker behind the command line, the hook and the editor.
- **se1 internal/checks (17 rules, findings.json).** The rules as first content.

## Sources

Q5, F10.a, F26.a, F15.e, F51.b, DEC-8d, C11, `se/internal/checks/check.go`, `findings.go`, `guard.go`.
