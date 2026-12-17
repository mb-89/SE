---
id: SET1.4
title: Work-item templates as SE templates
group: SET1
kind: port
serves: [R1, R4, DEC-U52]
in: [SET1.1, SET1.3]
where: [se/std/item/, se/internal/sedoc/, se/process/templates/, se/internal/templates/]
estimate_min: 200
---
# SET1.4 Work-item templates as SE templates

Outcome: SE has one template system. A package card is written and checked through SE templates' write gate, like
a Pugh matrix, and PS2's own check of cards is gone.

Bottom line: most of PS2 maps onto SE templates. Three parts do not map as they are: PS2's inheritance may widen a
field, which SE templates forbid; a work item's home is a Markdown file with front matter and `##` sections, not a
fenced block; and PS2 names versions by a content hash, SE templates by the module's version. I propose a front
matter home form for SE templates, a rewrite of the children as narrowings, and semver names. This package moves the
card template; two cards move the rest.

## For the person

1. **Inheritance (decision P1).** PS2 lets a child template replace a parent's field, also with a wider type (the
   tests have an `#Archive` that widens `status`). SE templates only tighten (handover decision 18). The real
   templates in `se/process/templates/` only narrow today, so they move with no change of meaning. My proposal: the
   replacement goes; a widening child becomes a template of its own with no ancestor. Rejected: keep replacement for
   work items only, which would be two rules again.
2. **The home of a work item (decision P2).** Work items stay what they are today: Markdown with YAML front matter
   and `##` sections. SE templates get a second home form for documents of that shape: the front matter holds the
   scalar fields, and each `##` section is a prose part (today's `#Part`). No file of this repository changes form.
   Rejected: a fenced `se:card` block, which would rewrite every card and design input.
3. **Version names (decision P3).** PS2 freezes `template: requirement@708ee71f` (a content hash, PS2.3). SE
   templates pin `se-std/item/requirement@1.0.0` (SET1.3). My proposal: the semver name from now on; an item that
   names a hash keeps its hash until an agent moves it when the person asks (DEC-U66: no migration code).
4. **Issue bodies.** Cards on GitHub are checked by the cockpit's `check.cjs`, not by CUE. They stay so in this
   package. → new card SET1.7 below.

## The comparison

| Part | PS2 work-item templates (`se/internal/templates`, `se/process/templates`) | SE templates (SET1.1 to SET1.3) | Maps? |
|---|---|---|---|
| Language | CUE, language v0.15 | CUE, language v0.18 (MSG1.7) | yes, with MSG1.7's fixes |
| Content | closed definitions `#Item`, `#Requirement`, `#Card`, `#DesignInput`, `#DesignOutput`, `#StepItem`, `#SIPOC` | closed definitions per template package | yes |
| Inheritance | `@extends(Parent)`: merge by field name, the child replaces, then CUE evaluates | ancestry list; CUE unification: tighten only | no: P1 |
| Home | Markdown, front matter fields, body split into `#Part` by headings (`Parts`) | front matter `se:` plus fenced blocks (SET1.1) | no: P2 adds a form |
| Check | `Check`: a field walk; `Problem{Field, Kind}` with `allowed()` | the write gate: `doc-errors` {path, rule, observed, allowed, example, remedy}; SET1.1 reuses `Check`'s walk | yes, superset |
| When | on read: findings after any edit (`items/findings`, `checks/designinput`) | on write: refuses; a hand edit is a pull through the gate | changes: the gate also reads files edited by hand (SET1.1 T8) |
| Versions | `name@<content hash>` (PS2.3) | `<module>/<path>@<semver>` | no: P3 |
| Schema | `Schema()`: JSON Schema for help | the reference generator (report step 6) | later |
| Field source | `Source(field)`: which template set a field | ancestry | yes |
| Step outputs | `Outputs()`: a done step has its outputs with their templates (`findings/process`) | none | stays with the process element; it asks the gate whether an output has its template |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | The item templates move to `se/std/item/` as one package per template: `item`, `requirement`, `card`, `design-input`, `design-output`, `step-item`, `sipoc`, `part`. Each child lists its ancestry (`se-std/item`) and unifies with it. | One template system (the card); se-std holds the generic templates. | Keep them in `se/process/templates/`. |
| W2 | SE templates get the home form `front-matter`. The instance's top-level scalar and list fields are the front matter. A field of type `#Part` is the body, split by headings as `Parts` does today. A template declares its home form; the Pugh keeps `fenced`. | P2: no file changes form. | One form for all. |
| W3 | This package moves `#Card` only: its template in se-std, its check through the gate, and its old path gone (the card's test). The others follow in SET1.5. | One template end to end first, as SET1.1 did. | All at once: a 600-minute package. |
| W4 | Readers of findings that check items (`items/findings`, `checks/designinput`) call the gate's check mode: `sedoc.Check(template, instance)`, which gives `doc-errors` without writing. | A file edited by hand is still checked; the same rules give the same errors. | Two checks of one item. |
| W5 | `@extends` and the merge by field name go with the last template (SET1.6), with `derive.go`. | DEC-U52. | Keep the old loader for old items. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Check an item | `items/findings`, `checks/designinput` | Go: `sedoc.Check(template, instance)` | the template name and the item's fields and parts | `doc-errors`, or none |
| Write a card | an agent; a person | `doc/create`, `doc/patch` (SET1.1) | template `se-std/item/card@1.0.0`; front-matter home | as SET1.1 |
| Home form | a template declares | field `home: "front-matter" \| "fenced"` in its package | - | - |

## Tests

- T1 `TestCardThroughTheGate` (card): a card with a missing `estimate_min` is refused with path `/estimate_min` and
  the remedy; a right card is written as front matter and passes T2.
- T2 `TestFrontMatterHomeCanonical`: home to instance to home is byte for byte the same for each card example.
- T3 `TestCardOldPathGone` (card): `#Card` is no longer in `se/process/templates/`, and no code checks a card with
  `templates.Check`.
- T4 `TestChildOnlyNarrows`: a child template that widens a parent field fails at load with
  `doc.template.conflict` (SET1.3).
- T5 the existing tests of `items/findings` and `checks/designinput` on cards, now on the gate's errors.

## Proposed cards

- SET1.5 Item templates through the gate: move `#Item`, `#Requirement`, `#DesignInput`, `#DesignOutput`,
  `#StepItem`, `#SIPOC`, `#Part` as W1; readers as W4. Test: every item of this repository checks as before.
  estimate_min 240. → new card: SET1.5 Item templates through the gate
- SET1.6 Remove PS2's template loader: delete `derive.go`, `check.go`, `@extends`, the hash versions; `Outputs` asks
  the gate. Test: `se/internal/templates` is gone; the help still shows the item templates. estimate_min 120.
  → new card: SET1.6 Remove PS2's template loader
- SET1.7 Issue bodies through the gate: the cockpit's `check.cjs` and the gate give the same errors for a card in an
  issue body. estimate_min 150. → new card: SET1.7 Issue bodies through the gate

## Open

- P1, P2, P3. → mb-89/SE#2765
