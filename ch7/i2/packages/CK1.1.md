---
id: CK1.1
title: Finding shape
group: CK1
serves: [Q5.a, Q5.b, Q5.c, Q5.d]
in: [MSG1.1, MSG1.2]
where: [se/internal/checks/finding.go]
---
# CK1.1 Finding shape

## What the package does

It gives every check one finding shape: `msg.Finding` of MSG1.1, with a severity and four parts (cause,
expectation, remedy, link, Q5). It does not add a second type. It adds, in `se/internal/checks/finding.go`: the
id rule, the link rule, a constructor, the level of a rule from `settings/effective`, and an adapter that gives the
17 old rules of `checks/check.go` the shape, with one expectation line per rule (CK1 Open 1). It also writes
`findings/checks` on the hub, so the next packages (CK1.2, CK1.3) have one place to publish.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| K1 | The shape is `msg.Finding`. Its `Check` already asks cause, expectation, remedy and link, and a severity of `info`, `warning`, `error` or `critical`. | CK1 D1; the session's instruction: reuse it. One type on the hub. | A `checks.Finding` type: two shapes again. |
| K2 | The id is `<rule>@<path>`, then `:<line>` when the line tells the finding apart, or `#<part>` when a named part does (a section, a link target; no space, no `@`). A finding with no path is `<rule>`. | The contract example `links.missing@docs/plan.md:14`; items (IT1.3) already use `<rule>@<path>`. A part keeps the id stable when lines move. | `<rule>/<path>/<what>` (VC1.3, DI1): a slash is also the path's separator, so the parts cannot be read back. |
| K3 | The link is `se help <rule>`. | Every check today writes it; EX1 resolves the name (Q5.d). | A URL into the book: the book moves; help resolves. |
| K4 | The 17 old rules keep `api.Finding` and their pipeline (`findings.json`, `cli.Answer`). `Shape` gives an old finding the new shape with the expectation of its rule. A rule with no expectation is refused. | Moving `api.Finding` out touches `app`, `cli`, `state`, `testsel`, `learn` and `findings.json`: not mechanical. CK1 D2 drops `findings.json` later. | Move the old rules now: a large change across old packages with no package of its own. |
| K5 | The level of a rule comes from `settings/effective`, key `finding.<rule>`: `off` drops the finding, `warn` is `warning`, the others are as written. No key: the severity the check gave. | CK1 D5; MF1.2's finding (the story writes `warn`, the type says `warning`). ST1.1 gives the value. | Read `rule.<id>.level` of old SE: the new keys are `finding.<rule>`. |
| K6 | The merged checks that build `msg.Finding` by hand move to the id rule K2 by a change of their id string: VC1.3 (`boundary`), DI1.1 (`designinput`), DI1.2 (`designoutput`). They do not import `checks`. | Mechanical: one string each. `checks` imports the old world (`state`, `cli`, `learn`); the new checks must not. | Import `checks` in each: drags old SE into new packages. |
| K7 | `Publish` writes `findings/checks`: each finding must pass `Check`; two findings with one id are refused (the invariant is a set keyed by id). | The contract row asks the writer tests; CK1.3's monitors need one door to the hub. | No writer until CK1.3: the row's tests would have nothing to run. |

## Ports and message types

Instance `checks` of `wiring.yaml`: writer of `findings/checks` (type `finding`); reader of `settings/effective`
(type `settings`). Message types: `msg.Finding`, `msg.Settings`, `msg.Refusal`.

## Tests

In `se/internal/checks/finding_test.go`:

- T1 `TestEveryCheckEmitsTheShape` (card): each check that exists runs on a planted sample (VC1.3 boundary, DI1.1
  design input, DI1.2 design output), and each of the 17 old rules gives a finding through `Shape`. Every finding
  passes `Check`, has the four parts, a link `se help <rule>`, an id by K2, and meets the kit.
- T2 `TestEveryOldRuleHasAnExpectation`: each rule of `levels()` has an expectation; an unknown rule is refused.
- T3 `TestIDRule`: the id of a path, a line, a part, and no path.
- T4 `TestLevelFromSettings`: `warn` gives `warning`, `off` drops, no key keeps the check's severity.
- T5 `TestPublishRefusesABrokenFinding`: a finding without expectation, and two with one id, are refused; nothing
  is written.

Contract tests (`verification.md`, CK1.1: `findings/checks` 3), in `finding_contract_test.go`, as the instance
`checks`:

- C1 writes example "a link that names no item": the finding of the example, built with `New`, is written and read
  back; it meets `then`.
- C2 writes the default: before any write the value is the unknown default (shown as "?").
- C3 writes within the invariant: every finding of T1 is written, and the kit checks each.

## Red

`finding.go` was a stub: `ID`, `HelpLink`, `New` and `Shape` gave empty values, `Expectation` knew no rule,
`Publish` wrote nothing.

- T1 `TestEveryCheckEmitsTheShape`: for each of the 17 old rules, `old se-003: refused: the finding message breaks
  its type: field "id" is empty or missing`, and `has no cause`, `has no expectation`, `has no remedy`, `link ""`.
  For the merged checks: `VC1.3 boundary: the id "boundary.git/internal/plant/p.go/6" is not
  <rule>@<path>[:line|#part]`, and the same for each finding of DI1.1 and DI1.2.
- T2 `TestEveryOldRuleHasAnExpectation`: `the rule des-004 has no expectation` (17 lines), and `kit: want a refusal
  with cause, expectation and remedy (Q5), got no refusal`.
- T3 `TestIDRule`: `ID("links.missing", "docs/plan.md", 14, "") = ""; want "links.missing@docs/plan.md:14"`.
- T4 `TestLevelFromSettings`: `Level(no-example, error) = "error" true; want "warning" true`.
- T5 `TestPublishRefusesABrokenFinding`: `kit: want a refusal ... got no refusal`.
- C1: `findings/checks: {... Provided:false Unknown:true}`. C3: `44 findings written, 0 read`.
- C2 passed on the stub: the default is the hub's, before any write.

After `finding.go` was in, T1 still failed for the id of VC1.3, DI1.1 and DI1.2 alone. Their id strings moved (K6).

A mutation check after green: the `:<line>` form off fails two tests; `warn` not mapped to `warning` fails one.

## Design output

**Built.** `se/internal/checks/finding.go`: `ID`, `HelpLink`, `New`, `Expectation` (one line for each of the 17
old rules), `Shape` and `ShapeAll` (an old `api.Finding` to `msg.Finding`), `Level` (reader of
`settings/effective`, key `finding.<rule>`), `Publish` (writer of `findings/checks`, `FindingsName`). Tests:
`finding_test.go` (T1 to T5) and `finding_contract_test.go` (C1 to C3, as the instance `checks`).

**Moved (K6), by their id string only:** VC1.3 `boundary/git.go` (`boundary.git@<path>:<line>`, and
`#door`), DI1.1 `designinput/designinput.go` (`<rule>@<path>#<what>`), DI1.2 `designoutput/designoutput.go`
(`design-output.section@<path>#<section>`). The test of VC1.3 that names the id, and the fixture
`finding/a-design-input-without-a-story.yaml`, follow. IT1.5 merged while this package was in work; after the
merge its link findings moved from `<rule>@<path>:[[<target>]]` to `<rule>@<path>#<target>` (two strings in
`items/findings.go`, five in its test), because `:` is the line's mark. The MSG1 fixture
`finding/a-link-that-names-no-item.yaml` had the id `links.missing/docs/plan.md/14`; it now has the contract's key
`links.missing@docs/plan.md:14`. `ch7/i2/packages/VC1.3.md` G5 still names the old form; it
is another package's record, so it is not edited.

**Every check and where it stands.**

| Check | Package | Shape today | Moved here |
|---|---|---|---|
| Git boundary | VC1.3 | `msg.Finding` | id only |
| Design input | DI1.1 | `msg.Finding` | id only |
| Design output | DI1.2 | `msg.Finding` | id only |
| Item template answer (`items.template`) | IT1.3 | `msg.Finding`, id `<rule>@<path>` | no change needed |
| Item findings (`items.unreadable`, `items.link-missing`, `items.link-ambiguous`) | IT1.5 | `msg.Finding` | id only: `:[[<target>]]` became `#<target>` |
| Shell rules | SH1.1 | `msg.Verdict` (a guard, no finding) | no |
| Private check | PC1 | `msg.Refusal` and hits (no finding) | no |
| The 17 old rules (`des-004` ... `se-009`) | old SE: `checks`, `testsel`, `state`, `learn`, `land`, `app` | `api.Finding`, no expectation, no link | no: `Shape` gives them the shape on the way out |

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included.

**Differences from the design input.** CK1 D1 is kept: no new type. D2 (no `findings.json`), D3 (the verdict) and
D4 (monitors) are CK1.2 and CK1.3. The expectations of the 17 old rules (Open 1) are written here, in Go, not yet on
the output page for the person.

**Findings for later packages.**

- IT1.5 (item findings; merged during this package, its ids moved as said above): build each new finding with `checks.New(rule, severity, path, line, part,
  cause, expectation, remedy)`, or, without importing `checks`, write the id as `<rule>@<path>` with `:<line>` or
  `#<part>` and the link as `se help <rule>`. Check the result with `msg.Finding.Check` and `kit.Sends` against
  `finding/a-link-that-names-no-item.yaml` (with a line) or `finding/a-design-input-without-a-story.yaml` (without).
  `findings/items` has its own writer; `checks.Publish` is for `findings/checks` only, but its two refusals (shape,
  one id) are the rules to copy.
- CK1.2 and CK1.3: publish through `checks.Publish`; take the level with `checks.Level` from `settings/effective`;
  shape the old rules' findings with `checks.ShapeAll` until each rule is ported.
- The rules need keys `finding.<rule>` in a manifest (ST1.1, MF1.2): only `finding.no-example` exists. The old ids
  (`des-004`) or new names (`links.missing`): the rule names are not decided (MF1.2 D6).
- `msg.Verdict` has no `link`. Q5.d asks a link on every stop; a guard refusal names its guard instead. MSG1 should
  decide whether the verdict gets a link.
- `checks` imports the old packages (`state`, `cli`, `learn`). A new check that wants `checks.New` pulls them in. A
  small package (`checks/finding`) would avoid that; the card put the file in `checks`.
- `TestElementSuitesHubOff` failed once under load in `items` (`TestTwoThousandItems`), and passed alone. It is a
  time test; it is not from this package.

## Open

1. **The id rule (K2).** Provisional decision: `<rule>@<path>` with `:<line>` or `#<part>`. The `/` form of VC1.3,
   DI1.1 and DI1.2 moved to it. Question for the person: is the id form part of the contract? If yes,
   `contracts.cue` should state it in `#Finding`.
2. **The expectation lines of the 17 old rules.** Written by the agent from each rule's comment. Question: are they
   what each rule expects? CK1 Open 1 asks the person to review them on the output page.
3. **The old rules keep `api.Finding` (K4).** Question: port them one by one with their monitors (CK1.3), or move
   the type in one change?
