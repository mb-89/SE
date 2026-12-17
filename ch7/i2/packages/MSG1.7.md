---
id: MSG1.7
title: SE on CUE v0.18
group: MSG1
serves: [DEC-U34]
in: [MSG1.4]
where: [se/go.mod, se/cue.mod/module.cue, se/internal/msg/, ch6/i2/contracts/contracts.cue, ch6/i2/contract-language-research.md, ch6/i2/contracts63.py]
estimate_min: 90
---
# MSG1.7 SE on CUE v0.18

Outcome: SE builds, checks and tests on CUE v0.18.1, in the Go library, the language version and the command-line
tool. No part of SE needs an older CUE.

Bottom line: `cuelang.org/go` is v0.18.1 and SE's CUE module is at language v0.18.0. `cue fix` and `cue mod upgrade`
rewrote the CUE files; two spots needed a hand fix. `verify65.py` shows errors 0 with `cue` v0.18.1.

## For the person

- CUE v0.18.1 needs Go 1.26, so `se/go.mod` now says `go 1.26.0`. RUNME already builds with `GOTOOLCHAIN=auto`, so
  the first install on a machine with an older Go downloads Go 1.26 once.
- The new language closes an embedded definition unless `...` follows it. `cue fix` added the `...` and left 65
  advisory notes (`TODO(cue-fix)`, `NOTE(cue-fix)`) where a struct may now be more open than before. All tests pass;
  each note is a finding for a review (finding 2).
- Use `cue` v0.18.1 from now on (`go install cuelang.org/go/cmd/cue@v0.18.1`), also for `verify65.py`.

## What changed

- `se/go.mod`, `se/go.sum`: `cuelang.org/go` v0.15.4 → v0.18.1 (and the modules it needs); `go 1.26.0`.
- `se/cue.mod/module.cue`: language v0.15.0 → v0.18.0. All 12 CUE files of the module rewritten by `cue fix
  --exp=explicitopen --exp=aliasv2` and `cue mod upgrade v0.18.0` (alias `[V=string]` → `[string]~(V,_)`; `#X` → `#X...`
  where embedded).
- Hand fixes in `contracts.cue` (and its copy in `se/internal/msg/`):
  - `#valueChecks`: the example's own `ask`, `reply` and `given` are opened (`c.ask...`) before they meet the message
    types; else the closed example literal refused the stamp fields (`calls.0.ask.type: field not allowed`).
  - `#ValueContract.default`: `*#Empty`. An empty set met both `#Empty` and the invariant, and v0.18 kept both, so
    the default did not export (`cannot convert incomplete value`).
- `se/internal/msg/cue_types_gen.go` generated again: the new generator writes `omitzero` for `omitempty` and orders
  embedded fields differently. Only `Detail map` behaves differently: an empty non-nil map now encodes as `{}`.
- `se/internal/msg/msg.go`: `optional(tag)` reads `omitempty` and `omitzero` (in `Fields` and `fillRequired`).
- `ch6/i2/contract-language-research.md`: the samples embed `#Stamp...`; they pass `cue vet` at v0.18.1.
  `ch6/i2/contracts63.py`: its message names v0.18.1.

## Tests

- No new test: the existing suite is the check. Red before the hand fixes: `contracts SE is built with do not
  compile: old-style alias syntax (=) is not allowed as of language version v0.18.0`, then
  `#valueChecks…calls.0.ask.type: field not allowed`, then `#values."session/events".default: cannot convert
  incomplete value`, then `kit: the element's finding message lacks the fields at, source` (the `omitzero` tags).
- After: gofmt, go vet (Linux and Windows), go test ./... pass; `verify65.py` errors 0 with `cue` v0.18.1;
  `se/tests/contracts/cases.json` unchanged (586 cases).

## Design output

### For the person

- **Outcome reached.** Go library v0.18.1, language v0.18.0, tool v0.18.1; no part of SE needs an older CUE.

### Findings

1. `contracts63.py` reports "outside thing 'forge' has 2 owning I/O modules: ['work', 'vc']", on the base with v0.13.2
   too. → new card: forge has two owning modules in the contracts
2. 65 `cue-fix` notes mark embeddings that no longer close their struct (6 files). The tests pass, but a struct may now
   take a field it refused before. → new card: Review the cue-fix notes of the CUE v0.18 move
3. The night brief names `cue` v0.13.2 for `verify65.py`. → no issue: the integrator updates the brief.
4. The fakehub suite `TestElementSuitesHubOff` failed once in a full run and passed alone. → mb-89/SE#2747

### Decided without a person

- `*#Empty` as the default mark, and opening the example data in `#valueChecks`. Sure: high (the tests and both
  scripts agree).
- Leaving the `cue-fix` notes in place for a review. Sure: medium.

### Time

- **Work:** 50 min. **Overhead:** 15 min. **Lost:** 10 min (a block cut at the wrong brace; a first run of the
  samples in a folder inside another CUE module).
