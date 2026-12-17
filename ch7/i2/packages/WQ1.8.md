---
id: WQ1.8
title: Remove project.iteration
group: WQ1
serves: [MS1]
in: [WQ1.6]
where: [se/internal/work/, se/internal/cli/line.go, se/internal/agent/statusbar/, se/internal/registry/manifests/work.yaml, se.yaml]
estimate_min: 20
---
# WQ1.8 Remove project.iteration

Outcome: no setting, state field or status line of SE names an iteration; `se status` and the band show the project
name and SE's version.

Bottom line: the setting `project.iteration` is gone, the Work module writes no `iteration`, and neither `se status`
nor the band shows one, even when a `work/state` still carries it. In this repository `se status` now starts with
"SE: ".

## For the person

- Done as you decided. `project.name` stays.
- The contract follows (the integrator authorized it for this field, DEC-U75): `contracts.cue` has no `iteration?`
  in `work/state`, its example "se status" and the fixture `state/se-status.yaml` have no `iteration`.

## Interfaces

No new way in or out. Removed: the setting `project.iteration` (work manifest), `state.Writer.Iteration`, the
`iteration` part of `se status`'s line and of the band's state text.

## Tests

- `TestWorkStateNamesTheProject` (work): `work/state` has the project and no `iteration`.
- `TestStatusNamesTheProject` (app): `se status` starts with `brake-test-rig: `.
- `TestSchemaKnowsTheManifestParameters` (app): no settings key names an iteration.
- `TestNoIteration` (statusbar): a `work/state` with `iteration: 2` and no step gives no state text.
- `TestStatusReadsWorkState`, `TestStatusFilter` (cli): `brake-test-rig, step 6.3: …` with no iteration.
- `TestContractWritesSeStatus` (work/state): no longer expects the example's `iteration: 2`.
- Fixtures `item/manifests-built-into-se.yaml` and `settings/all-defaults-from-manifests.yaml` written again.

## Red

- `TestNoIteration`: `feed step "iteration 2", <nil>; want no iteration`.
- `TestStatusReadsWorkState`, `TestStatusFilter`: the line still held `iteration 2`.
- `TestSchemaKnowsTheManifestParameters`: `the settings schema has project.iteration; want none`.

## Design output

### For the person

- **Outcome reached on the live path.** After `RUNME setup install`, with `se mcp` running: `se status` prints
  `SE: Q ? N ? S ? I ? W ? E ? C ?`; the band's feed is `{"v":1,"version":"7.2.0","counts":{},"step":"out of date:
  kickoff, 6.1, 6.2, 6.3, notes"}`. No setting, manifest or Go test names `project.iteration`.

### Findings

1. Done in this card after the integrator's word: `contracts.cue` (field, example, shape text), `contracts.md`,
   the copy `se/internal/msg/contracts.cue` (types generated again, no change), and the fixture. The `values` of
   `work/state` stay an open struct, so a writer could still add an unknown key. → no issue: closing it is a
   wider contract change that no card asks for.
2. The plan tools (`se plan publish`, `se/internal/issues/`) still use "iteration" for the cut folders `ch6/i<n>/`.
   That is the plan's folder, not SE's status. → no issue: outside the card.

### Decided without a person

- The band and `se status` ignore an `iteration` that a `work/state` still carries. Sure: high.

### Time

- **Work:** 15 min. **Overhead:** 10 min (merge of night, full test run). **Lost:** 2 min (a contract test that
  named the field).
