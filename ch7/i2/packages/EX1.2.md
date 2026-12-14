---
id: EX1.2
title: Resolved values with source
group: EX1
serves: [F8.g]
in: [EX1.1, ST1.1]
where: [se/internal/help/resolve.go]
estimate_min: 90
---
# EX1.2 Resolved values with source

Outcome: a person or an agent can ask help where a setting's value comes from, and a template field's value once
PS2.1 is built, and get the value with its source in one short line.

Bottom line: help answers "where does this value come from?" with one short line, for example
`guard.git.force-push: off, source: chat`. The settings half is built now; the template half waits for PS2.1.

For the person:

- Help answers "where does this value come from?" for a setting and for a field of a template.
- The answer is one line: the key, the value and one source label: `default`, `se.yaml`, `chat` or `template`.
- Details stay one click away: the answer links the help entry of the key (the element that declares it). `se cfg
  get <key>` shows who set it and why; help names that command and runs nothing.
- Risk taken: the template half needs the template model (PS2.1), which the card does not list as an input. Until
  PS2.1 merges, a field question says that the template model is not built.
- Help runs as one shared process for every project on the machine. It keeps nothing of a project between two
  questions: SE hands it the settings and templates with each question.
- Left out: values set per step (PS1.2's resolved steps) until that package exists.

## Changes at bless

The person blessed this design input with one change, about the example "status: from template item, the parent of
requirement": "too verbose. one word". The source of a value is now one short label: `source: default`, `source:
se.yaml`, `source: chat` or `source: template`. Which element, which template, who and why are not in the answer
line. They stay one click away: the answer links the help entry of the key, and names `se cfg get <key>`. R2, R4 and
the tests R-1 and R-2 change to match.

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
| R1 | `help/ask` with a question that names a setting key (`guard.git.force-push`) or a template field (`requirement.status`) and asks for its value or source (a word such as where, source, value, from, come, set, resolve) gives a resolve answer; other words keep EX1.1's search. A bare key keeps EX1.1's entry answer, so the link of a resolve answer reaches the entry. Code in `se/internal/help/resolve.go`. | F8.g: one help, also for "how is a value resolved". | A new request `help/resolve`: a change to `contracts.cue`. |
| R2 | Settings: `settings/effective` comes with each `help/ask` as a declared input that the hub pushes (DEC-U46); Help keeps no copy (the contract rows `settings/effective` 3). The answer line: `<key>: <value>, source: <label>`, with the label `default`, `se.yaml` (ST1.1's `project`) or `chat` (ST1.1's `session`). The help entry of the key, one click away, names the element that declares it (changed at bless). | ST1.1 gives source and setter on each value; the person asked for one word. | Read `se.yaml` here: a second resolver. Who, why and the element in the answer line: too verbose (bless). |
| R3 | The answer names `cfg get <key>` as the command that shows the live value, and runs nothing. | F8.g: help runs no command; where a command gives the answer, help names it (EX1 D4). | Call `cfg get`. |
| R4 | Template fields: Help links PS2.1's package and loads the template files that the hub pushes as a declared input. It walks the template's parents (PS2.1's `Template.Parents`), most derived first; the source is the first template whose own definition (not the evaluated value) names the field. The answer line says `source: template`; the template's name and version are in the link to its help entry (changed at bless). | CUE keeps no provenance after unification (SP2, DEC-6b), so SE looks at each template's own syntax. | Ask CUE for the source: it does not keep it. |
| R5 | The template half waits for PS2.1. Until then, a field question answers "template model not built" with the remedy to ask for a setting instead. | PS2.1 is not in the card's `in`. The card's test needs it; this is said in the report. | Build a template reader here: a second template model. |
| R6 | An unknown key or field: EX1.1's search answer with the closest keys (ST1.1's closest-key rule). | One way to handle a miss. | |
| R7 | No state in Help (DEC-U46). The only thing kept between asks is a cache of loaded template sets, keyed by the hash of the pushed files; a restart loses only the cache. | DEC-U46 and R23 of the hub Pugh: disposable caches are allowed; the restart test checks the answers. | Keep the last settings in memory: state in a module. Ask the process module for each template: a call per question, and a second owner of template loading. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Ask where a value comes from | person (shell) | `se help <question>` | `request` kind `help/ask`, args `question` (text) | `answer`: `text` (the one line), `link` (`se help <key>`), `lines` (the `se cfg get <key>` line) |
| The same in a session | person (chat), agent | `/se:help <question>`, the agent's help tool, both on NATS `help/ask` | as above, with `session` | as above |
| The effective settings | the hub (declared input) | value `settings/effective`, read by the port `help.settings` | - | `settings` messages: `key`, `value`, `source`, `by`, `why` |
| The help entries | the hub (declared input) | value `registry/manifests`, port `help.manifests` | - | `item` messages (EX1.1) |
| A refused ask or value | person, agent | the same ways | - | `refusal`: `cause`, `expectation`, `remedy` (Q5) |

## Ports and message types

- Answers `help/ask` (EX1.1). Gets `settings/effective` (`settings`), `registry/manifests` (`item`) and the template
  files as declared inputs, pushed by the hub (DEC-U46). Uses PS2.1's template set as a Go value, loaded in Help.

## Tests

Contract (`se/internal/help/resolve_contract_test.go`, instance `help`): `settings/effective` read as default (not
provided), read from the example "a session setting", and a newer version refused.

Element (`se/internal/help/resolve_test.go`):

- R-1 `TestValueFromParentTemplateNamesIt` (the card): `requirement.status` says `source: template` and links the
  help entry of `item`, the parent that sets it (after PS2.1).
- R-2 `TestSettingSources`: a default says `source: default`, a project value `source: se.yaml`, a session value
  `source: chat`; each answer is one line and links the entry of the key.
- R-3 `TestNamesCommandRunsNone`: the answer holds `cfg get <key>`; no call is made.
- R-4 `TestUnknownKeyGivesClosest`.
- R-5 `TestTemplateModelMissing` (until PS2.1).
- R-6 `TestSameAnswersAfterRestart` (DEC-U46): the same two questions, with Help restarted between them, give equal
  answers; the second ask for another workspace sees only that workspace's settings.

## Red

Each test ran against a stub `resolve.go` with the right signatures and empty bodies. Each failed for its reason:

- C12 `TestContractSettingsReadsTheDefault`: `SettingsOf the default: 0 settings, <nil>`
- C13 `TestContractSettingsReadsTheExample`: `on the example: "the level of the finding that a requirement has no
  example (an input and the output you expect) For its value and its source: se cfg get finding.no-example."`
- C14 `TestContractSettingsRefusesNewer`: `kit: want a refusal with cause, expectation and remedy (Q5), got no
  refusal`
- R-1 `TestWhichQuestionsResolve`: `"source of workers.cap": <nil> false`
- R-2 `TestSettingSources`: `guard.git.force-push: no resolve answer`
- R-3 `TestNamesCommandRunsNone`: `the answer: <nil>; want a line with se cfg get guard.git.force-push`
- R-4 `TestUnknownKeyGivesClosest`: `the answer: <nil> false; want no setting workers.caps and the closest
  workers.cap`
- R-5 `TestTemplateModelMissing`: `the answer: <nil> false; want the template model not built and the remedy`
- R-6 `TestSameAnswersAfterRestart`: `the other workspace: "A force push is refused so that no worker loses
  another's work. For its value and its source: se cfg get guard.git.force-push."; want its own default`

## Design output

Outcome: a person or an agent can ask help where a setting's value comes from, and a template field's value once
PS2.1 is built, and get the value with its source in one short line. Reached for settings; not yet for template
fields, which wait for PS2.1.

Bottom line: the settings half is built and green. `se help where does guard.git.force-push come from` answers
`guard.git.force-push: off, source: chat`. The template half waits for PS2.1, as R5 says.

For the person:

- A question that names a setting key and asks for its value or source gets one line: `<key>: <value>, source:
  <label>`. The labels are `default`, `se.yaml` and `chat`.
- The answer links `se help <key>`, the key's help entry. That entry now also names the element that declares the
  key. A second line names `se cfg get <key>` for who set it and why. Help runs nothing.
- A bare key (`se help workers.cap`) still gives the help entry, not the resolve answer. So the link does not lead
  back to the same line.
- A field question (`requirement.status`) says that the template model (PS2.1) is not built yet.

### What was built, where

- `se/internal/help/resolve.go`: `Resolve`, `SettingsOf`, `ReadSettings`. `Ask` in `help.go` reads
  `settings/effective` on each ask, after `registry/manifests`, and keeps no copy (DEC-U46).
- `help.go`, `way`: a parameter or guard entry says "Declared by the element <name>." This is the detail that the
  bless moved out of the answer line.
- `se/internal/settings/resolve.go`: `closest` is now exported as `Closest`, so help uses ST1.1's closest-key rule
  and does not copy it.
- Tests: `se/internal/help/resolve_contract_test.go` (C12 to C14, the three `settings/effective` rows) and
  `resolve_test.go` (R-1 to R-6; R-1 is now the question rule, see below).

### How it differs from the design input

- The card test (a value from a parent template names the template) is not written. It needs PS2.1's template
  model. R-1's name is used for the question rule instead. After PS2.1 merges, a follow-up adds
  `TestValueFromParentTemplateNamesIt` and the template half of R4. No seam was built: an interface with no
  implementation now would only guess PS2.1's shape.
- R1 is narrower: a key alone does not resolve. The question must also hold a word that asks for a value or a
  source (where, source, value, from, come, set, resolve, who). Reason: the link of the answer is `se help <key>`.
- How help tells a field from a setting: a dotted word whose first part is the first part of a setting key is a
  setting (an unknown one gives the closest keys). Any other dotted word that is no help topic is a field.
- Help reads `registry/manifests` and `settings/effective` itself on each ask, through its port. This is EX1.1's
  way; the hub's push of declared inputs (DEC-U46) is the hub's work, and help keeps no state either way.

### Findings for later packages

- PS2.1 or a follow-up of EX1.2: add the template half (R4) and the card test. The field rule above then asks
  PS2.1's model whether the first part names a template.
- PS1.2: values per step are left out; a step's value would need a fifth label, for example `source: step`.
- The rule "first part of a setting key" makes a mistyped first part (`gaurd.git.force-push`) read as a template
  field. The closest-key search could also run there once fields are known.
