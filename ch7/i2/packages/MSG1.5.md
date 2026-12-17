---
id: MSG1.5
title: Wiring and manifests as CUE
group: MSG1
kind: port
serves: [DEC-U57, DEC-U81, DEC-U88]
in: [MSG1.4, MOD1.3]
where: [se/internal/registry/manifest.go, se/internal/registry/manifest.cue]
estimate_min: 90
---
# MSG1.5 Wiring and manifests as CUE

Outcome: the shape of a module's declaration is one CUE definition; every refusal of a bad declaration comes from
CUE, with the same cause as today; Go only loads the file and binds the result.

Bottom line: half of this card is covered by MOD1. The wiring files (`wiring.yaml`, `ports.yaml`) and their checks
go with MOD1.2: the resolver checks ports and names from each `module.yaml`. What MOD1 does not cover is the schema
of the declaration itself: `registry.Manifest.check` holds about 30 hand-written rules (places, needs-agent,
reserved-act inputs, parameter and sentinel fields, help kinds). They become `#Module` in CUE, beside the catalog.
This package waits for MOD1.3, so it writes the schema of `module.yaml`, not of today's manifests.

## For the person

1. **Overlap with MOD1:** the wiring part goes to MOD1.2 (mb-89/SE#2750); this package does only the declaration's
   schema. Rejected: a CUE schema for `wiring.yaml` now, which MOD1.2 deletes.
2. **What you see:** nothing changes for a correct declaration. A wrong one is refused with the same cause and
   remedy as today, now with CUE's path to the field.
3. **No point needs you.**

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | Scope: the schema of `module.yaml` (MOD1 D14: commands, parameters, sentinel rules, help, errors, owned paths, hook duties, ports). The wiring's checks are MOD1.2's. | No double work with MOD1. | Both. |
| W2 | `#Module` lives in `se/internal/registry/manifest.cue`, embedded, compiled once with the catalog's runtime. The cross-field rules (a reserved act names inputs the command declares; a session command without the agent has a request) are CUE comprehensions. | The rules are data rules. | Keep them in Go. |
| W3 | The remedy of each rule stays as today, as a CUE attribute `@remedy("...")` on the field. The loader turns a CUE error at that path into a refusal with the cause from CUE and the remedy from the attribute. | The card: the same cause; DEC-U81: a remedy for each error. | Lose the remedies. |
| W4 | `Manifest.check` and its `problems` type are deleted (DEC-U52); the loader keeps decode and bind. | The card. | |
| W5 | Parameter schemas follow ST1.8 (`schema` per parameter), which this package checks only for being a valid CUE expression. | ST1.8 owns the parameter's own rules. | |

## Interfaces

| Way | Who | Through what | What |
|---|---|---|---|
| A declaration | a module | `module.yaml` (after MOD1.3) | checked against `#Module` |
| A refusal | the person, the agent | the load error | path, cause (CUE), remedy (`@remedy`) |

## Tests

- T1 `TestSameRefusalsAsToday` (card): each bad manifest of today's `registry` tests gives a refusal with the same
  cause and remedy from CUE.
- T2 `TestNoHandChecks`: `registry` has no `check` method and no `problems` type.
- T3 `TestCrossFieldRules`: a reserved act naming an undeclared input, and a session command with no request and
  no agent, are each refused.

## Open

- The wiring half of the card is MOD1.2's. → mb-89/SE#2750
- Builds after MOD1.3 (module.yaml). → mb-89/SE#2751
