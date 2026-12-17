---
id: ST1.8
title: Settings types from CUE
group: ST1
kind: port
serves: [DEC-U57, F11.e, DEC-U81]
in: [MSG1.4, ST1.5, MOD1.3]
where: [se/internal/settings/resolve.go, se/internal/registry/manifest.go, the manifests]
estimate_min: 120
---
# ST1.8 Settings types from CUE

Outcome: a setting's type, allowed values, range and default are one CUE expression in its module's declaration,
and SE checks every value against it; Go keeps only which layer wins and where a value came from.

Bottom line: today a parameter has `type` (text, int, number, bool, list, any), an optional `values` list and a
`default`, and `settings.Param.take` checks them in hand-written Go. An int has no range (CK3.3 found this for
`tests.quiet`). Each parameter gets `schema`, a CUE expression such as `int & >=1 & <=120 | *5` or
`"off" | "warn" | *"block"`. The default is CUE's `*` mark. `take` unifies the value with the schema; a wrong value
gives the allowed values from CUE, as the template check already does.

## For the person

1. **What changes for you:** nothing in `se.yaml`. A wrong value now names its range or its allowed values, for
   example "tests.quiet takes 1 to 120", where today any whole number passes.
2. **The declaration (decision P1):** a parameter is `{key, schema, help}`. `type`, `values` and `default` go
   (DEC-U66: the manifests are SE's own, so all move at once). Rejected: keep `type` and add `schema` beside it,
   which would be two places for one fact.
3. **Order:** MOD1.3 moves the manifests to `module.yaml` in their module folders; this package changes the
   parameter field. Built after MOD1.3, it changes the new files; before, the old ones. Either order works.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | A parameter declares `schema`: one CUE expression; its default is the `*` value. A schema with no default is refused at load (`settings.param.no-default`). | One source for type, values, range and default (the card). | A CUE file per parameter. |
| T2 | The registry compiles each schema once at load, with the CUE runtime SE already has. A schema that does not compile is refused with its key and CUE's message. | Fail early (DEC-U81). | Compile at each read. |
| T3 | `Param.take(v)` unifies `v` with the schema and validates it concrete. A conflict is a refusal with the key, the value, the allowed values (`templates.allowed()`, which SE already has) and the remedy. | The same wording for settings and templates. | Port the Go switch to CUE by hand per type. |
| T4 | The guard rule's reason check (a guard away from its default needs a `why`) and the precedence (session over project over default) stay in Go. | The card: SE keeps precedence and source. | |
| T5 | `guard.<name>` parameters get the schema `"off" \| "warn" \| "block"` with the rule's level as default, made by the registry from each sentinel rule. | They are made from rules today too. | Hand-write one per rule. |
| T6 | The all-defaults fixture and a sample `se.yaml` resolve to the same values and sources before and after. The fixture is written again only where a value's form changes (none expected). | The card's test. | |

## Interfaces

| Way | Who | Through what | What |
|---|---|---|---|
| A parameter | a module declares | its manifest (`module.yaml` after MOD1.3): `parameters: [{key, schema, help}]` | the CUE expression |
| The effective settings | the settings element writes | hub value `settings/effective` (unchanged) | `{key, value, source, by, why}` |
| A wrong value | the person reads | the refusal of `se cfg set`, a finding for `se.yaml` | key, value, allowed values, remedy |

## Tests

- T1 `TestSameValuesAndSources` (card): every registered parameter resolves to the same value and source as before,
  with no `se.yaml`, with a sample `se.yaml` and with a session setting.
- T2 `TestRangeFromCUE` (with CK3.3's settings once merged): `tests.quiet: 500` is refused and names 1 to 120.
- T3 `TestAllowedValuesFromCUE`: `tests.background: maybe` names `off, on`.
- T4 `TestSchemaWithoutDefaultRefused` and `TestSchemaThatDoesNotCompile`.
- T5 `TestGuardNeedsWhy`: unchanged.

## Open

- P1: `schema` replaces `type`, `values` and `default` in every manifest. → mb-89/SE#2656
