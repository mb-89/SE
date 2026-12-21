---
id: ER1
title: Every error message has an ID, a description and a remedy
group: ER1
kind: audit
serves: [DEC-U81, DEC-U88, DEC-U52]
in: [TL1.2]
where: [se/internal/msg/, se/internal/cli/, se/internal/checks/errshape/, se/internal/registry/]
estimate_min: 180
---
# ER1 Every error message has an ID, a description and a remedy

Outcome: every error that SE shows to a person or an agent has an ID, a description and
a remedy, in one shape. A code search finds the ID. An error without these parts shows up as a
finding until it is fixed.

Bottom line: the shape is TL1.2's `msg.Refusal` with its `ID`, which only 11 of about 375 error places use today.
ER1 builds the shape for the command line too, and the module's own list of its error IDs. It also builds a check
that gives a finding for each error place without the shape. Five move cards then fix the places, area by area. No list
of old exceptions: the findings are the list (DEC-U52).

## For the person

1. **The shape (decision P1):** an error is `ID`, description (today's `cause`), `expectation` where one exists,
   and `remedy`. The ID is `<module>.<what>`, lower case, words joined by `-`: `hub.port.taken`,
   `plugin.hook.invalid`, `doc.template.conflict`. TL1.2's three tool IDs (`tool-not-built`, `tool-no-go`,
   `tool-build-failed`) become `tools.not-built`, `tools.no-go`, `tools.build-failed`. Rejected: TL1.2's hyphen-only
   form, which does not say which module owns the error.
2. **A module brings its own IDs (DEC-U88):** each manifest gets an `errors:` list with ID, description and remedy.
   `se help <id>` shows the entry. Code names the ID; the check refuses an ID that no manifest declares.
3. **How the gap shows:** a new check rule, `err.shape`, gives one finding (severity error) for each place that
   makes an error without the shape. Today that is about 365 findings, in the E count. Each move card removes its
   share. Rejected: a baseline file of the old places, which is a list of old exceptions (DEC-U52).
4. **The size:** 163 refusals (11 with an ID), 212 command-line refusals and failures, and Go errors that reach a
   person through the command line. One package for all is too large; five move cards split it by area.

## The places

| Area | Error places (count today) | Move card |
|---|---|---|
| Command line: `cli.Refuse`, `cli.Fail`, `cli/line.go`, `cli/input.go` | 212 calls, 13 refusals | ER1.1 |
| Hub and doors: `hub/`, `io/*`, `localdoor`, `mcp/server.go`, `agent/bridgehead`, `tools/launch.go` | about 40 | ER1.2 |
| Settings and registry: `settings/components.go`, `settings/resolve.go`, `registry/` | about 30 | ER1.3 |
| Notes and log: `learn/notes`, `agent/notes`, `log/` | about 41 | ER1.4 |
| The rest: `pages/data`, `msg/contract`, `vc/`, `issues/`, `private/`, `help/`, others | about 50 | ER1.5 |
| Findings (`checks.New`, `api.Finding`) | have `rule` and `id` already | none: the rule is the ID |
| Go errors inside a module (`fmt.Errorf`, wrapped) | 335, most never shown | none: only an error that reaches a person or an agent needs the shape |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| E1 | `msg.Refusal` keeps `ID`, `Cause`, `Expectation`, `Remedy` (TL1.2). `Cause` is the description. `cli.Refuse` and `cli.Fail` take an ID as their first argument and print `se: refused: <id>: <cause>; remedy: <remedy>`. | One shape for every door (DEC-U81). | A second error type for the command line. |
| E2 | The ID form `<module>.<what>` (P1). The module is the manifest's element name. | A search finds the ID and its owner. | Free IDs. |
| E3 | Each manifest gets `errors: [{id, description, remedy}]`. The registry checks that each ID starts with the module's name and appears once over all manifests. | DEC-U88: the module brings its errors. MOD1 D14 already lists "error IDs" in `module.yaml`. | One shared error catalog in the core. |
| E4 | The check rule `err.shape` (package `se/internal/checks/errshape`) reads the Go source of SE. A `msg.Refusal` literal or a `cli.Refuse`/`cli.Fail` call without an ID, or with an empty remedy, gives a finding with path and line. An ID that no manifest declares gives a finding too. | A static check finds every place, also one that no test reaches. | A run-time check only: it sees the errors the tests make. |
| E5 | A remedy may be left out only where none exists; the place then says so with the remedy text `none: <why>`. | DEC-U81: "a remedy if possible". The check can tell a missing remedy from a stated "none". | An empty remedy that means "none". |
| E6 | At the command line's boundary, a Go error that is no refusal is shown as `se.unexpected` with the remedy "report it with this line". The `err.shape` check names its source, so it is temporary. | No generic message reaches a person with no ID. | Print the bare Go error. |
| E7 | The move cards each fix one area and add the IDs to that area's manifests. ER1 itself fixes only the shape (E1), the manifests' field (E3), the check (E4) and the boundary (E6). | A reviewable size per card. | One package for 375 places. |

## Interfaces

| Way | Who calls | Through what | Messages |
|---|---|---|---|
| A refusal | any element, any door | `*msg.Refusal` on the hub; `cli.Answer` on the command line | `{id, cause, expectation, remedy}` |
| The command line's line | the person, an agent in the shell | stderr | `se: refused: <id>: <cause>; expected: <expectation>; remedy: <remedy>` |
| A module's error list | a module brings | manifest `errors: [{id, description, remedy}]` | - |
| Help on an error | the person, an agent | `se help <id>` | the description and the remedy |
| The gap | the person | finding rule `err.shape`, severity error, in the E count and `se status E` | path, line, what is missing |

## Tests

- T1 `TestPlantedErrorWithoutRemedy` (card): a source file with a `msg.Refusal` that has an ID and no remedy gives
  one `err.shape` finding at its line.
- T2 `TestErrorWithoutID` (card): a `cli.Refuse` call with no ID, and a refusal with an undeclared ID, each give a
  finding.
- T3 `TestStatedNoRemedy`: `remedy: "none: the remote refused"` gives no finding.
- T4 `TestManifestErrors`: an ID that does not start with its module's name, and one declared twice, are refused at
  load.
- T5 `TestUnexpectedAtTheBoundary`: a bare Go error at the command line prints `se: refused: se.unexpected: ...`
  with the remedy.
- T6 `TestHelpShowsAnError`: `se help hub.port.taken` shows its description and remedy.

## Proposed cards

- ER1.1 Error IDs for the command line (212 calls). estimate_min 150. → new card: ER1.1 Error IDs for the command line
- ER1.2 Error IDs for the hub and the doors. estimate_min 90. → new card: ER1.2 Error IDs for the hub and the doors
- ER1.3 Error IDs for settings and the registry. estimate_min 60. → new card: ER1.3 Error IDs for settings and the registry
- ER1.4 Error IDs for notes and the log. estimate_min 75. → new card: ER1.4 Error IDs for notes and the log
- ER1.5 Error IDs for the other modules. estimate_min 90. → new card: ER1.5 Error IDs for the other modules

## Open

- P1: the ID form `<module>.<what>`, and the rename of TL1.2's three tool IDs. → mb-89/SE#2719
- MOD1.3 moves the manifests to `module.yaml`; the `errors:` field moves with them. → mb-89/SE#2751
