---
id: PS2.1
title: Derived templates
group: PS2
serves: [F44.a, DEC-8a]
in: [SP2]
where: [se/internal/templates/derive.go]
---
# PS2.1 Derived templates

For the person:

- Templates are written in CUE (DEC-8a). A template derives from another and states only its differences; a
  template may nest another, as a step nests its SIPOC.
- **The main choice:** a child can only narrow a parent's field (fewer allowed values, a tighter pattern) or add
  fields. It cannot widen or replace a parent's field. A template that must widen a field derives from a base that
  leaves the field out. This is how CUE works; SP2 asked whether it is enough, and the design takes it.
- A field the item must write is marked as required in the parent and again in each child that fixes its value, so
  a child cannot quietly drop the duty.
- Each template gets a version from its content (`requirement@708ee71f`); nobody has to raise a number.
- SE writes each template's JSON Schema with the help texts, for forms, views and agent tools.
- CUE runs natively in Go in each module that loads templates (DEC-U46; spike D). One check of an item takes about
  0.1 to 0.2 ms; CUE in WebAssembly took 2 to 4 ms.
- **Question for you:** the CUE version follows the hub, as in PS1.1. Every project uses the CUE version built into
  the SE version that serves it. Do you agree? Rejected: a CUE version per project (spike D's option A).
- Left out: checking items against templates (PS2.2), freezing versions per item (PS2.3).

## Hub decision

Changed by DEC-U46. `Load` runs natively in Go in whichever module needs templates (the process module, Help for
EX1.2). The template files come as a declared input that the hub pushes; the embedded ones stay the default (T1).
The module keeps no state; a loaded set may stay as a cache keyed by the hash of its files (T10). T8 says the CUE
version follows the hub, which is the question above. Test T-8 is new.

## What the package does

It loads the item templates from CUE, resolves each derived and nested template, gives each its content version,
and writes its JSON Schema with SE's own walker. PG1.4 reads the schema; PS2.2 checks items with the evaluated
template.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | Package `se/internal/templates`, `derive.go`: `Load(fsys) (*Set, []msg.Finding)`, `Set.Get(name)`, `Template{Name, Parents, Version, Value, Schema}`. The templates live in `se/process/templates/*.cue`, embedded, CUE package `templates`. In a module, `fsys` is built from the template files the hub pushes; `Load` reads no disk. | The card's `where`; DEC-8a. | |
| T2 | Derivation by embedding: `#Requirement: {#Item, ...}`. A child that uses `#Item & {...}` with a new field is reported as a finding with the remedy "embed the parent: {#Parent, ...}". | SP2: `&` with a closed parent refuses a new field. | Allow both forms silently. |
| T3 | A child narrows or adds; it never widens or replaces. To widen, derive from a base without the field. The finding for a widening child names the field and gives that remedy. | CUE has no replace (SP2). One model, no second derivation rule. | quack5's `$ref` with replacing keys: not CUE, and DEC-8a chose CUE. |
| T4 | Required: a field an item must write is `name!:`. A child that fixes its value writes `name!: "value"` again. A loader check refuses a child that fixes a required parent field without `!`. | SP2: `kind: "failure"` in a child satisfies `kind!` itself, so the item would no longer have to write it. | Trust authors: a silent loss of a required field. |
| T5 | Version: `<name>@<first 8 hex of SHA-256 of the expanded definition>` (`Syntax(cue.Final())`). | SP2: a hash of the raw syntax misses a parent's change. F44.b needs a version people need not raise. | A version field people raise; a CUE module version (too coarse). |
| T6 | JSON Schema (draft 2020-12) from SE's own walker, ported from the SP2 probe (`ownSchema`), with each doc comment as `description`. It covers structs, closedness, required and optional fields, defaults, enums, string patterns, `!=""`, integer bounds and lists with a minimum length. A template outside that subset is a finding naming the construct, not a wrong schema. | SP2: CUE's own generators write wrong schemas and drop help texts. PG1.4 takes this schema. | `jsonschema.Generate`, `openapi.Generate` (SP2: wrong or refused). |
| T7 | Nested templates (a SIPOC inside a step) are fields of a template type; the schema nests them; their help texts stay. | F44.a: a nested template is checked as part of its parent. | |
| T8 | The CUE library and version are PS1.1's (v0.15.4), native in Go. The version follows the hub (proposed; see the question). | One CUE for model and templates (DEC-8a). Spike D: native is about 25 times faster than WebAssembly and needs no 29 MB module. | CUE in WebAssembly with a version per project (spike D, option A). |
| T9 | Content: the probe's `#Item`, `#Requirement` and `#SIPOC` move in as the first templates; the shipped ones follow in PS2.6 and the chapter packages. | The tests need real templates. | |
| T10 | No state in a module (DEC-U46). A loaded `Set` may stay as a cache keyed by the SHA-256 of its files; a restart loses only the cache. | The hub Pugh R23: disposable caches are allowed. | Keep a set per workspace in module memory: state, and a leak between workspaces. |

## Ports and message types

None of the hub. No contract row for PS2.1. Types: `msg.Finding`.

## Tests

`se/internal/templates/derive_test.go` (in memory):

- T-1 `TestChildChangesOneField` (the card): a child that narrows `status` resolves to the parent with that change
  and every other field as the parent's.
- T-2 `TestNestedTemplateChecksAsPart`: a SIPOC inside a step appears in the step's value and schema.
- T-3 `TestWideningChildRefused` and `TestAndWithNewFieldGivesRemedy`.
- T-4 `TestRequiredKeptInChild`: a child that fixes a required field without `!` is a finding.
- T-5 `TestVersionFollowsParent`: a change in `#Item` changes the version of `#Requirement`.
- T-6 `TestSchemaAcceptedWithDescriptions`: each schema passes a draft 2020-12 validator; good and seeded bad items
  give the same errors as CUE (SP2's table); every doc comment is a `description`.
- T-7 `TestUnsupportedConstructNamed`: a disjunction of structs gives a finding, no schema.
- T-8 `TestSameSetAfterRestart` (DEC-U46): two loads of the same files, with the cache dropped between them, give
  equal versions and schemas; another workspace's files give their own set.
