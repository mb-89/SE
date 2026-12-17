---
id: EX1.3
title: Field values from templates
group: EX1
serves: [F8.g]
in: [EX1.2, PS2.1]
where: [se/internal/help/resolve.go]
estimate_min: 90
---
# EX1.3 Field values from templates

Outcome: a person or an agent can ask help where a template field's value comes from, and get the value and the
template that set it, one click away. A mistyped key gets the closest keys, for settings and fields alike.

Bottom line: `se help requirement.status` answers `requirement.status: "review" | "done",
source: template`, with the link `se help requirement template`. For `requirement.title` the link is `se help item
template`, because the parent Item sets it. That link opens a new help entry for the template Item. Help reads
whatever set the one template loader gives; it has no template path of its own.

## Versions

| v | What changed |
|---|---|
| v1 | Initial version. |
| v2 | After the person's note: help reads the set of the one template loader; no path of its own for built-in templates. |
| v3 | Bless with a change: `se help <name>` takes a key or field path, not a sentence, and help resolves the name. |
| v4 | Design implemented: names resolve, each template has an entry, mistyped names get the closest. |

## Changes at bless

The person blessed with one change: "se help as called here in the cmd would not parse the sentence, yes? [...] more
like se help requirement.status and then the help system tries to resolve that." So the command takes a name, and
help resolves it (F9). A bare setting key or field path now gives the resolve answer; EX1.2's rule "a bare key gives
the entry" goes. The resolve answer of a setting carries the key's entry text, so its link still leads to the entry.
Sentences from an agent still work: any question with a known dotted name resolves. Tests E-8 and R-1 change.

## For the person

- Answer to your note: help has no path of its own for "built-in" templates. It answers from the set that the one
  template loader gives (PS2.1's `Load`, or what it becomes): the generic templates first, overlaid by others and
  the project's own last. Until the card that loads se-templates is built, that set holds the generic templates
  only. That is the one mechanism at work, not a limit of help.
- `se help <name>` takes a setting key or a field path (`se help requirement.status`), not a sentence, and
  resolves it (bless). A question with such a name in it, from an agent, resolves the same way.
- A field question gets one line, as for a setting: `<template>.<field>: <value>, source: template`. The value is
  the field's CUE value in the merged template, cut to one line.
- The template that set the field is named in the link, not in the line (EX1.2's bless: one word). For a field
  from a parent, the link goes to the parent: `requirement.title` links `se help item template`.
- New: each template has a help entry, `se help <name> template`. It shows the template's help text, its parents,
  its version and its fields. Without it, the link of a field answer would lead nowhere.
- A mistyped key (`gaurd.git.force-push`, `requirment.status`) gets the closest setting keys and template fields.
- Left out: values set per step (F8.g's "step"), until PS1.2 exists.

## What the package does

It completes EX1.2's R4: the template half of the resolve answer. Help loads PS2.1's template set and answers a
question about a field with the field's value and the template that set it. It also adds a help entry per
template, so that each link of a field answer works. It replaces EX1.2's "template model not built" answer (R5),
which goes (DEC-U52). It writes the F8.g verification test: each kind of question gets a working link, and help
runs no command.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | Help takes the template set from the one template loader and nothing else. `Serve` gets the loader's set through one call, today `templates.Cache.Load(templates.Default())`; `Resolve` and `Answer` take a `*templates.Set` and never name a source of files. When the loader overlays se-templates and the project's own, help changes in that one call only. | The person: one mechanism for everything; templates overlay like style. DEC-U46 allows a cache keyed by the files' hash. | A help path of its own for "built-in" templates: a second mechanism. A help-only contract value for template files: the loader owns the overlay. Read the project's files: help has no door (`io: []`). |
| F2 | A dotted word is a field when its first part names a template of the set (`Set.Get`), a setting when it is a setting key or its first part is one of a key, else unknown. A template name wins over a setting's first part. | One rule, decided by the set, not by "not a setting". It closes EX1.2's finding about a mistyped first part. | EX1.2's rule "any other dotted word is a field": a typo in a setting read as a field. |
| F3 | The answer line: `<template>.<field>: <value>, source: template`. The value is the field's evaluated value in the merged template, formatted by CUE on one line (a probe gives `"review" | "done"` and `!=""`). A required field (`title!`) is looked up with CUE's required selector. A struct value longer than 60 characters is cut to `{…}`; the template entry shows the rest. | The same shape as a setting (EX1.2's bless). F8.g asks how the value resolves; the constraint is the value. | Show the raw text of the defining file: it misses the parent's part of a merged field. Name the template in the line: the bless asked for one word. |
| F4 | The source is `Template.Source(field)`. The link is `se help <source> template`, the template that set the field. A nested path (`stepitem.sipoc.process`) takes the value at the path and the source of its top field (PS2.1 finding). | PS2.1 gives the source per top-level field. The link names the template, as the card test asks. | Walk nested templates for a nested source: PS2.1 does not give it, and a nested field belongs to its outer field. |
| F5 | One help entry per template, kind `template`, topic `<Name> template`. Text: the template's doc comment, then "Parents: …", "Version: …", "Fields: …" (each with its source when it is a parent). Help builds these from the set; manifests do not hold them. | A working link for each field answer (F8.g). `se help item template` finds it by EX1.1's rule "all topic words in the question". | Topic `item`: it meets the term Item. Topic `#Item`: a shell comment. One entry per field: many entries that repeat the template. |
| F6 | An unknown key or field: the closest names among all setting keys and all `<template>.<field>` names, with `settings.Closest`. A known template with an unknown field searches that template's fields first. | The card test. One closest-key rule, ST1.1's, for both kinds. | A second distance rule in help. |
| F7 | The "template model not built" answer and its test R-5 go. | DEC-U52: the new path replaces the old one. | Keep both. |
| F8 | No new port, no new message type, no contract change. | Help answers `help/ask` with `answer` as before. | |
| F9 | (bless) A dotted name in the question resolves, with or without asking words; EX1.2's list of asking words goes. A setting's answer: the value line, then the key's entry text and the `se cfg get` line in `lines`; the link stays `se help <key>`. A field's answer links its template's entry. | The person: the command takes a name and help resolves it. The entry text in the answer keeps the link working. | Keep "a bare key gives the entry" (EX1.2): refused at bless. A separate command `se help resolve <name>`: one more word to learn. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Ask where a field's value comes from | person (shell) | `se help <question>`, for example `se help where does requirement.title come from` | `request` kind `help/ask`, args `question` (text) | `answer`: `text` (the one line), `link` (`se help <template> template`), `lines` (empty) |
| Ask about a template | person (shell) | `se help item template` | as above | `answer`: `text` (the template entry), `link` (`se help Item template`) |
| The same in a session | person (chat), agent | `/se:help <question>`, the agent's help tool, both on NATS `help/ask` | as above, with `session` | as above |
| A mistyped key or field | person, agent | the same ways | as above | `answer`: `text` ("no setting or field <word>; the closest follow"), `lines` (the closest names) |
| The templates | Help itself | the one template loader, a Go call: today `templates.Cache.Load(templates.Default())` (PS2.1), later the overlaying loader | the files the loader overlays | `*templates.Set`; findings of a bad set go to the answer as a refusal |
| Settings and manifests | the hub (declared inputs) | `settings/effective` on `help.settings`, `registry/manifests` on `help.manifests` | - | as in EX1.1 and EX1.2, unchanged |
| A refused ask | person, agent | the same ways | - | `refusal`: `cause`, `expectation`, `remedy` (Q5) |

## Ports and message types

Unchanged from EX1.2: answers `help/ask` (`request` in, `answer` or `refusal` out); reads `registry/manifests`
(`item`) and `settings/effective` (`settings`). The port `help.query` (`items/query`) is not called. No contract
row for EX1.3 (verification.md, "Per package").

## Tests

Element (`se/internal/help/resolve_test.go`, in memory, the embedded templates and a small test set):

- E-1 `TestValueFromParentTemplateNamesIt` (the card, EX1.2's R-1): `requirement.title` answers `source:
  template` and links `se help item template`; `requirement.status`, set by Requirement itself, links `se help
  requirement template`.
- E-2 `TestMistypedFirstPartGivesClosest` (the card): `gaurd.git.force-push` gives `guard.git.force-push` among the
  closest; `requirment.status` gives `requirement.status`; `requirement.statu` gives `requirement.status`.
- E-3 `TestTemplateEntryIsFound`: `se help item template` gives the entry with the parents, the version and the
  fields; every template of the set has one.
- E-4 `TestNestedFieldTakesOuterSource`: `stepitem.sipoc.process` answers the value at the path and links `se help
  stepitem template`.
- E-5 `TestTemplateBeatsSettingFirstPart`: with a setting key and a template that share a first part, the field
  answer wins.

Verification of F8.g (`se/internal/help/verify_test.go`, through the fake hub):

- E-6 `TestEachKindHasWorkingLink`: a command, a guard, a parameter, a term, a topic, a setting's value and a
  template field's value each get an answer with a link. Asking the link gives a help entry, not "no help entry".
- E-8 `TestBareNameResolves` (bless): `se help requirement.status` and `se help workers.cap` give the resolve
  answer; the setting's answer holds its entry text.
- E-7 `TestHelpRunsNoCommand`: across the same asks, the fake hub sees reads of the two inputs and no other call
  and no write.

Kept and adjusted: EX1.2's R-1 (a bare key now resolves), R-2, R-3, R-4 and R-6. R-6 also checks that a restart gives the same field answers.
Removed: R-5 (F7).

## Red

Run against stubs with the new signatures (`Resolve(ss, es, ts, q)`, `Templates`, an empty `TemplateEntries`):

- R-1 `TestWhichQuestionsResolve`: `"workers.cap": <nil> false`
- E-1 `TestValueFromParentTemplateNamesIt`: `"requirement.title": no resolve answer`
- E-2 `TestMistypedFirstPartGivesClosest`: `"requirment.status": no resolve answer`
- E-3 `TestTemplateEntryIsFound`: `se help item template: ... no help entry for "item template"`
- E-4 `TestNestedFieldTakesOuterSource`: `"stepitem.sipoc.process": no resolve answer`
- E-5 `TestTemplateBeatsSettingFirstPart`: `"guard.level": no resolve answer`
- E-8 `TestBareNameResolves`: `"requirement.status": no resolve answer`
- E-6 `TestEachKindHasWorkingLink`: `a setting's value, se help plan.deadline: "the date the plan must meet, ..."; want
  ", source: "`, and `a template field's value, se help requirement.title: no link`
- E-7 `TestHelpRunsNoCommand` and `TestSameFieldAnswersAfterRestart` passed against the stubs: help made no call
  before, and the stub answers were equal. They guard what the build must keep.

## Design output

Outcome: a person or an agent can ask help where a template field's value comes from, and get the value and the
template that set it, one click away. A mistyped key gets the closest keys, for settings and fields alike.
**Reached** for every asker of `help/ask` (the session, the agent's tool, a module). The shell's `se help` still
gives "not implemented": no process serves `help/ask` there yet (EX1.1's finding for RG1, unchanged).

Bottom line: `se help requirement.status` answers `requirement.status: "review" | "done", source: template`, link
`se help requirement template`. `se help requirement.title` links `se help item template`, the parent that set it.

### For the person

- `se help <name>` resolves a setting key or a template field path, as blessed. A question that holds such a name
  resolves the same way; EX1.2's list of asking words is gone.
- A setting's answer keeps its line (`workers.cap: 2, source: se.yaml`) and now also carries the key's help text,
  so its link (`se help workers.cap`) leads to that text.
- Each template has a help entry, `se help requirement template`: "The template Requirement is an item that states
  what SE must do. Parents: Item. Version: requirement@5e502be3. Fields: id, title (from Item), status, ...".
- A mistyped name gets the closest names: `requirment.status` gives `requirement.status`, `gaurd.git.force-push`
  gives `guard.git.force-push`.
- A value is shown as CUE simplifies it: `requirement.title: !="", source: template`. CUE drops `string &` because
  `!=""` already implies it. I kept CUE's form rather than write my own printer.

### What was built, where

- `se/internal/help/resolve.go`: `Resolve` takes the template set; `Templates` (the one call to the loader);
  `TemplateEntries`; `field`, `child`, `fieldsOf`, `oneLine`, `closest`, `names`. The asking-words list and the
  "template model not built" answer are removed (DEC-U52).
- `se/internal/help/help.go`: `Serve` takes the set from `Templates` once; `Ask(p, ts, ask)` adds the template
  entries to the manifest entries on each ask.
- Tests: `resolve_test.go` (R-1 changed, R-5 removed, E-1 to E-5, E-8), `verify_test.go` (E-6, E-7 and the field
  restart check).

### How it differs from the design input

- F1: `Serve` loads the set once with `templates.Load`, not through a `Cache` per ask. The files do not change while
  help runs, so a cache keyed by their hash would only add code. When the loader takes pushed files, that one call
  changes.
- F2, the order: an exact setting key first, then a help entry's topic (so `work.rule` and `boundary.git` keep their
  entries), then a template name, then a setting's first part, then near names. An unknown dotted word with no near
  name falls back to EX1.1's search.
- F6: a mistyped first part uses `cli.Near` (only close names), so a dotted word such as `e.g` gives no false hit.
- An empty setting value shows as `""`.

### Findings for later packages

- The card that moves SE's templates to se-templates and overlays them: change only `help.Templates`. The source
  label stays `template`; if the person wants the layer (generic, other, project), that is a new label there.
- RG1 (EX1.1's finding, still open): the shell's `se help` needs a process that serves `help/ask`.
- PS2.1: `Template.Source` names the template for a top-level field only; a nested field takes its outer field's.

### Time

- **Work:** 20 minutes (design input 12, build and tests 8).
- **Overhead:** 10 minutes (reading the brief, cards, records and code; two merges; three reports).
- **Lost:** 3 minutes (a script edit deleted `SettingsName`; a closest-answer text redone for R-4; two probes for
  the CUE value format).

## Open

Nothing for the person.
