---
id: EX1.2
title: Resolved values with source
group: EX1
serves: [F8.g]
in: [EX1.1, ST1.1]
where: [se/internal/help/resolve.go]
---
# EX1.2 Resolved values with source

For the person:

- Help answers "where does this value come from?" for a setting and for a field of a template.
- For a setting it gives the value and where it was set: SE's default (naming the element that declares it), the
  project's `se.yaml`, or this chat, with who set it and why. It also names the command that shows it, `cfg get
  <key>`; help itself runs nothing.
- For a template field it names the template that sets it: the item's own template, or the parent template it
  comes from, for example "status: from template item, the parent of requirement".
- Each answer links the help entry of the setting or the template.
- Risk taken: the template half needs the template model (PS2.1), which the card does not list as an input. It is
  built after PS2.1 merges; the settings half does not wait.
- Help runs as one shared process for every project on the machine. It keeps nothing of a project between two
  questions: SE hands it the settings and templates with each question.
- Left out: values set per step (PS1.2's resolved steps) until that package exists.

## Hub decision

Changed by DEC-U46. Help is a module process, shared by every workspace on its version, with no state. The hub
pushes `settings/effective`, `registry/manifests` and the template files as declared inputs with each `help/ask`
(R2, R4). Help links PS2.1's Go package and loads the pushed template files; it does not call another module for
them. A loaded template set may stay as a cache keyed by the hash of its files (R7). Test R-6 is new.

## What the package does

It adds a resolve answer to the Help element (EX1.1's `help/ask`): given a setting key or a template field, it says
the value and its source. Settings come from `settings/effective`; template fields from PS2.1's template set.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `help/ask` with words that name a setting key (`guard.git.force-push`) or a template field (`requirement.status`) gives a resolve answer; other words keep EX1.1's search. Code in `se/internal/help/resolve.go`. | F8.g: one help, also for "how is a value resolved". | A new request `help/resolve`: a change to `contracts.cue`. |
| R2 | Settings: `settings/effective` comes with each `help/ask` as a declared input that the hub pushes (DEC-U46); Help keeps no copy (the contract rows `settings/effective` 3). The answer: value, source (`default`, `project`, `session`), `by`, `why`, and for `default` the element whose manifest declares the key (from `registry/manifests`, also a declared input). | ST1.1 gives source and setter on each value. | Read `se.yaml` here: a second resolver. |
| R3 | The answer names `cfg get <key>` as the command that shows the live value, and runs nothing. | F8.g: help runs no command; where a command gives the answer, help names it (EX1 D4). | Call `cfg get`. |
| R4 | Template fields: Help links PS2.1's package and loads the template files that the hub pushes as a declared input. It walks the template's parents (PS2.1's `Template.Parents`), most derived first; the source is the first template whose own definition (not the evaluated value) names the field. The answer gives the field's constraint and default as evaluated, and that template's name and version. | CUE keeps no provenance after unification (SP2, DEC-6b), so SE looks at each template's own syntax. | Ask CUE for the source: it does not keep it. |
| R5 | The template half waits for PS2.1. Until then, a field question answers "template model not built" with the remedy to ask for a setting instead. | PS2.1 is not in the card's `in`. The card's test needs it; this is said in the report. | Build a template reader here: a second template model. |
| R6 | An unknown key or field: EX1.1's search answer with the closest keys (ST1.1's closest-key rule). | One way to handle a miss. | |
| R7 | No state in Help (DEC-U46). The only thing kept between asks is a cache of loaded template sets, keyed by the hash of the pushed files; a restart loses only the cache. | DEC-U46 and R23 of the hub Pugh: disposable caches are allowed; the restart test checks the answers. | Keep the last settings in memory: state in a module. Ask the process module for each template: a call per question, and a second owner of template loading. |

## Ports and message types

- Answers `help/ask` (EX1.1). Gets `settings/effective` (`settings`), `registry/manifests` (`item`) and the template
  files as declared inputs, pushed by the hub (DEC-U46). Uses PS2.1's template set as a Go value, loaded in Help.

## Tests

Contract (`se/internal/help/resolve_contract_test.go`, instance `help`): `settings/effective` read as default (not
provided), read from the example "a session setting", and a newer version refused.

Element (`se/internal/help/resolve_test.go`):

- R-1 `TestValueFromParentTemplateNamesIt` (the card): `requirement.status` names `item` as the parent that sets it
  (after PS2.1).
- R-2 `TestSettingSources`: a default names its element; a project value names `se.yaml`; a session value names who
  and why.
- R-3 `TestNamesCommandRunsNone`: the answer holds `cfg get <key>`; no call is made.
- R-4 `TestUnknownKeyGivesClosest`.
- R-5 `TestTemplateModelMissing` (until PS2.1).
- R-6 `TestSameAnswersAfterRestart` (DEC-U46): the same two questions, with Help restarted between them, give equal
  answers; the second ask for another workspace sees only that workspace's settings.
