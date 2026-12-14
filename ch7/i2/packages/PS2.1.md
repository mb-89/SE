---
id: PS2.1
title: Derived templates
group: PS2
serves: [F44.a, DEC-8a]
in: [SP2]
where: [se/internal/templates/derive.go]
estimate_min: 150
---
# PS2.1 Derived templates

Outcome: A template builds on another template, so a change in the parent reaches all its children.

Bottom line: a child template names its parent with `@extends(Parent)` and writes only what it changes. A field the
child writes replaces the parent's field of the same name, as in normal inheritance. SE resolves the chain before
CUE checks the result.

For the person:

- Templates are written in CUE (DEC-8a). A template derives from another and states only its differences; a
  template may nest another, as a step nests its SIPOC.
- **The main choice (changed at bless):** a child can narrow, widen or replace a parent's field, and add fields.
  The child's definition of a field wins, as in normal inheritance. SE merges child and parent by field name, then
  CUE checks the merged template. Rejected: plain CUE unification (it can only narrow) and SE rewriting CUE's own
  embedding (the same text would mean two things).
- **Required, the rule for authors:** a field the parent requires stays required in a child, also when the child
  gives it a new value. A child that wants it optional writes `?` on it.
- SE says for each field which template set it (`source: template`, for help in EX1.2).
- Each template gets a version from its content (`requirement@708ee71f`); nobody has to raise a number. A change in
  a parent changes the version of each child.
- SE writes each template's JSON Schema with the help texts, for forms, views and agent tools.
- CUE runs natively in Go in each module that loads templates (DEC-U46; spike D). The CUE version follows the hub,
  as in PS1.1 (proposed before bless; the bless did not change it). Rejected: a CUE version per project.
- Left out: checking items against templates (PS2.2), freezing versions per item (PS2.3).

## Changes at bless

The person blessed this design input with one change, on the line "It cannot widen or replace a parent's field":
"disagree. it can. like in normal inheritance". So a child now can widen or replace a parent's field; its
definition of the field wins. Plain CUE unification cannot do that, so SE resolves the inheritance chain itself
(T2, T3) before CUE evaluates the merged template. The required rule became simpler (T4): required stays required,
and only an explicit `?` in the child makes it optional. The loader check for a missing `!` is gone. New: the
source of each field (T11), for EX1.2. Tests T-1, T-3 and T-4 changed; T-9 and T-10 are new.

## Hub decision

Changed by DEC-U46. `Load` runs natively in Go in whichever module needs templates (the process module, Help for
EX1.2). The template files come as a declared input that the hub pushes; the embedded ones stay the default (T1).
The module keeps no state; a loaded set may stay as a cache keyed by the hash of its files (T10). T8 says the CUE
version follows the hub, which is the question above. Test T-8 is new.

## What the package does

It loads the item templates from CUE, resolves each derived template against its parent chain, lets CUE check the
merged template, gives each its content version and the source of each field, and writes its JSON Schema with SE's
own walker. PG1.4 reads the schema; PS2.2 checks items with the evaluated
template.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| T1 | Package `se/internal/templates`, `derive.go`: `Load(fsys) (*Set, []msg.Finding)`, `Set.Get(name)`, `Template{Name, Parents, Version, Value, Schema}`. The templates live in `se/process/templates/*.cue`, embedded, CUE package `templates`. In a module, `fsys` is built from the template files the hub pushes; `Load` reads no disk. | The card's `where`; DEC-8a. | |
| T2 | Derivation by a declaration attribute: `#Requirement: {@extends(Item), verification: ...}`. One parent per template. SE parses the files (CUE parser), builds the merged definition of each template, writes the merged source and compiles it with CUE. A template that embeds another template (`{#Item, ...}`) or unifies with one (`#Item & {...}`) at its top is a finding with the remedy "write @extends(Item)". An unknown parent and a cycle are findings naming the chain. | The bless: inheritance with replace. The files stay valid CUE: a child read alone by CUE tools is just smaller. One derivation rule. | Plain CUE unification: narrow only (refused at bless). SE gives CUE embedding a replace meaning: `cue vet` would refuse the same files, and one text would mean two things. quack5's `$ref` with replacing keys: not CUE (DEC-8a). Several parents: the order of a conflict is a second rule. |
| T3 | Merge by top-level field name: the parent's fields in the parent's order, each one the child writes replaced by the child's field, then the child's new fields. A replaced field is replaced whole, a nested struct too; to change one sub-field, write the struct again or derive the nested template. A child cannot remove a parent's field. The parent's help text stays when the child's field has none. | Normal inheritance, as the person asked; the field is the unit a person sees in a form. | A deep merge of nested structs: a second rule for authors. A delete marker: not normal inheritance. |
| T4 | Required: a field an item must write is `name!:`. A child's field with no mark takes the parent's mark, so required stays required. A child that writes `name?:` makes it optional; the child wins. | The bless asks for a simple rule. SP2's trap (`kind: "failure"` in a child dropping the duty) cannot happen. | A loader check that refuses a child without `!` (the design before bless): a rule authors must learn and a finding they must fix. Drop the mark with the value: a silent loss of a duty. |
| T5 | Version: `<name>@<first 8 hex of SHA-256 of the merged, expanded definition>` (`Syntax(cue.Final())`). | SP2: a hash of the raw syntax misses a parent's change; the merged definition holds the parent's fields. F44.b needs a version people need not raise. | A version field people raise; a CUE module version (too coarse). |
| T6 | JSON Schema (draft 2020-12) from SE's own walker, ported from the SP2 probe (`ownSchema`), with each doc comment as `description`. It covers structs, closedness, required and optional fields, defaults, enums, string patterns, `!=""`, integer bounds and lists with a minimum length. A template outside that subset is a finding naming the construct, not a wrong schema. | SP2: CUE's own generators write wrong schemas and drop help texts. PG1.4 takes this schema. | `jsonschema.Generate`, `openapi.Generate` (SP2: wrong or refused). |
| T7 | Nested templates (a SIPOC inside a step) are fields of a template type; the schema nests them; their help texts stay. | F44.a: a nested template is checked as part of its parent. | |
| T8 | The CUE library and version are PS1.1's (v0.15.4), native in Go. The version follows the hub (proposed; not changed at bless). | One CUE for model and templates (DEC-8a). Spike D: native is about 25 times faster than WebAssembly and needs no 29 MB module. | CUE in WebAssembly with a version per project (spike D, option A). |
| T9 | Content: the probe's `#Item`, `#Requirement` and `#SIPOC` move in as the first templates; the shipped ones follow in PS2.6 and the chapter packages. | The tests need real templates. | |
| T10 | No state in a module (DEC-U46). A loaded `Set` may stay as a cache keyed by the SHA-256 of its files; a restart loses only the cache. | The hub Pugh R23: disposable caches are allowed. | Keep a set per workspace in module memory: state, and a leak between workspaces. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Load | another module (process, Help in EX1.2, later PS2.2 and PG1.4) | Go call `templates.Load(fsys fs.FS)` | the `*.cue` files of CUE package `templates`, from the files the hub pushes, or the embedded default `templates.Default()` | `*Set` and `[]msg.Finding` (`ID`, `Rule` `PS2.1/<what>`, `Severity` `error`, `Path`, `Line`, `Cause`, `Expectation`, `Remedy`, `Link`) |
| Get | another module | Go call `Set.Get(name)`, `Set.Names()` | a template name with or without `#` (`Requirement`) | `*Template{Name, Parents, Version, Value, Schema}`, or nil |
| Source | Help (EX1.2) | Go call `Template.Source(field)` | a top-level field name (`status`) | the template name that set it (`Item`), or "" |
| Cache | another module | Go call `templates.LoadCached(fsys)` | as Load | the same `*Set` for the same file hash; a restart loses it |
| Template files | the person or an agent | files `se/process/templates/*.cue` (embedded) or the project's pushed template files | CUE source with `@extends(Parent)` | read by Load |

No CLI command, NATS subject, MCP tool or HTTP route in this package.

## Ports and message types

None of the hub. No contract row for PS2.1. Types: `msg.Finding`.

## Tests

`se/internal/templates/derive_test.go` (in memory):

- T-1 `TestChildChangesOneField` (the card): a child that narrows `status` resolves to the parent with that change
  and every other field as the parent's. `TestChildWidensAndReplaces`: a child that widens `status` and replaces the
  type of `title` resolves with its own fields; an item valid only under the child's field is accepted.
- T-2 `TestNestedTemplateChecksAsPart`: a SIPOC inside a step appears in the step's value and schema.
- T-3 `TestEmbeddingGivesRemedy`: `{#Item, ...}` and `#Item & {...}` at a template's top each give a finding with the
  remedy "write @extends(Item)".
- T-4 `TestRequiredKeptInChild`: a child that writes a new value for a required field without a mark keeps it
  required; a child that writes `?` makes it optional.
- T-5 `TestVersionFollowsParent`: a change in `#Item` changes the version of `#Requirement` and of its child.
- T-6 `TestSchemaAcceptedWithDescriptions`: each schema passes a draft 2020-12 validator; good and seeded bad items
  give the same errors as CUE (SP2's table); every doc comment is a `description`, also an inherited one.
- T-7 `TestUnsupportedConstructNamed`: a disjunction of structs gives a finding, no schema.
- T-8 `TestSameSetAfterRestart` (DEC-U46): two loads of the same files, with the cache dropped between them, give
  equal versions and schemas; another workspace's files give their own set.
- T-9 `TestSourceNamesTemplate` (for EX1.2): in a chain of three, each field's source is the template that set it.
- T-10 `TestBadParentNamed`: an unknown parent and a cycle each give a finding that names the chain.
- T-11 `TestEmbeddedDefaultLoads`: the embedded templates load with no findings.
