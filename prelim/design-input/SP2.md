---
id: SP2
title: CUE for the process model and the templates
status: preliminary
element: Process steps
serves: [F43, F44.a, F44.d, Q5, DEC-6a, DEC-8a, C10]
in: []
review: SE agent
---
# SP2 CUE for the process model and the templates

Step 5.2 spike. 5.1 chose CUE for the process model (6a) and for the schemas (8a); items stay Markdown with YAML
front matter (C10). PS1 and PS2 build on four things this spike checks: parameters per use, derived templates,
checking a YAML item through the Go API with an error a person can act on, and the JSON Schema an MCP tool needs.

## Claim

With the CUE Go API (`cuelang.org/go`), SE can load a process model and a set of templates written in CUE, check
an item's YAML front matter against its template, give a finding with file, field, expectation and remedy, and
export each template as JSON Schema, fast enough to run on every save.

## Prediction

1. Parameters per use (F43): a step defined once with declared parameters is used twice with different values; a
   use that sets an undeclared parameter fails to unify, and the error names the parameter and the use.
2. Derived templates (F44.a): `#Requirement: #Item & {...}` states only its differences; a nested template (a
   SIPOC inside a step) checks as one.
3. Item check (F44.d): a YAML front matter with a wrong type, a missing required field and an unknown field gives
   three errors, each with the file, the line of the field (from the YAML positions), and what was expected.
4. Q5 text: from the CUE error, SE can write cause, expectation and remedy without parsing English error strings
   (CUE's error positions and paths are enough).
5. JSON Schema: each template exports as JSON Schema that a standard validator accepts (for MCP tool inputs and
   the HTML forms, PG2); help texts survive as `description`.
6. Speed: a model of 200 steps and 50 templates loads in under 300 ms*; one item checks in under 5 ms*.

## What refutes it

- Errors that cannot be mapped to a field and line without parsing message text.
- No JSON Schema export, or one that loses the help texts.
- Load times that force a cache SE would have to keep fresh (C11.d allows a cache only where computing is
  expensive; then it must name its derivation).

## Questions it must answer for PS1 and PS2

- How guidance tags (6e) and pinned resolution per use (6b) are written in CUE.
- Whether template versions (F44.b freeze) are best a field, a package version, or a content hash.
- Which CUE version to pin; how a CUE change in a later SE version reaches projects (Q6).

## Budget

One child session, about three hours. Code is thrown away; the note goes to `ch5/i2/spikes/cue/`.

## Builds on

- **quack5 spec/design_output/schema.md, spec/schemas/*.schema.yaml, src/projection.** Schemas over Markdown notes with front matter and chapters, a grammar layer for paragraphs, one checker for every front. **Open point:** quack5 writes schemas in YAML; our pick is CUE. The spike compares CUE with quack5's schema reader on the same three templates.

## Sources

- DEC-6a, DEC-8a (records), F43, F44, C10, C11, Q5.
- Today's model: `se/internal/state/model.toml` (the steps the model has now).
- CUE: `cuelang.org/go/cue`, `cue/load`, `encoding/yaml`, `encoding/jsonschema` (export through
  `cuelang.org/go/encoding/openapi` or `jsonschema` generation, whichever the pinned version offers).
