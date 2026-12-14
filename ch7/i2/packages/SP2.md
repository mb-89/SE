---
title: SP2 CUE spike, design input and output
---
# SP2 CUE for the process model and the templates

Card: `ch6/i2/packages.yaml` SP2. Serves F43, F44.a, DEC-6a and DEC-8a. Design input of the group:
[`prelim/design-input/SP2.md`](../../../prelim/design-input/SP2.md). Output: the spike note
[`ch5/i2/spikes/cue/note.md`](../../../ch5/i2/spikes/cue/note.md).

## What the package does

It probes the CUE Go API for four things that PS1 and PS2 build on. Steps with parameters per use. Derived and
nested templates. A check of an item's YAML front matter with findings a person can act on. JSON Schema export
for MCP tools and forms. It times each check against the budgets of the design input and measures the cost of the
dependency for `se`.

## Decisions

- **CUE version v0.15.4.** It is the last release that builds with Go 1.24, the version in `se/go.mod`. Rejected:
  v0.18.0, the newest; it needs Go 1.26 and would force a Go upgrade on `se`.
- **Probe module.** `ch5/i2/spikes/cue/probe/`, its own Go module. The `se` module is not changed. The `se` cost was
  measured on a copy of `se/` in the scratch folder.
- **Speed load.** A generated model of 200 steps (400 uses) and 50 templates, in chains up to 5 deep. Rejected:
  only today's `model.toml` (5 steps), too small to test the budget.
- **JSON Schema validator.** `santhosh-tekuri/jsonschema/v6`, draft 2020-12, as the "standard validator". Only
  in the probe module.
- **quack5 comparison.** The front matter halves of three quack5 schemas (`design_input`, `design_output`,
  `failure`), written in CUE. quackitect was read from a clone, not changed.

## Tests

A spike writes no contract tests. The probe prints what it found per prediction; `results.txt` is its output. The
suite of `se/` stays green and unchanged.

## Red

No red step: the spike has no tests of its own (brief: spikes are different).

## Design output

See the note. In short: the claim held, with three corrections.

1. One CUE `Validate` call reports a conflict and hides the other errors of the struct. SE walks the fields and
   lets CUE decide each value. Then three seeded errors give three findings, each with its line.
2. CUE's `jsonschema.Generate` writes wrong schemas for derived templates and drops the help texts. A small walker
   of SE writes correct ones with `description`.
3. Templates derive by embedding (`{#Item, ...}`), not by `&`. A child can only narrow its parent.

The model loads in 54 ms (budget 300 ms); one item checks in 0.34 ms (budget 5 ms). `se` should take the
dependency: +8.9 MB stripped, +3 s cold build, +1.8 ms start.

Differences from the design input:

- Prediction 2 wrote `#Requirement: #Item & {...}`. That form fails; embedding works.
- Prediction 5 named CUE's export. It is not usable as it is; SE writes its own.

Findings for later packages are in the note, "What PS1 and PS2 should take".

## Open

- F44.a test (a) says a child "changes one field". In CUE a child can only narrow. Question for the person: is a
  narrowing child enough, or must a child also widen or replace a field? If so, the template derives from a base
  without that field.
- F43 asks that a change to a step makes each use out of date. The probe offers two hashes: one per definition
  (every use) and one per resolved use (only the uses whose values changed). The note takes the definition hash
  for F43. Question for the person: should a use whose values did not change still need a re-review?
- Template versions by content hash need the old template text to check against. Finding it in Git by the hash is
  not probed. PS2 should record the commit beside the hash.
