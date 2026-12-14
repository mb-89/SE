---
id: CK4.1
title: Prose rules through Vale
group: CK4
serves: [F32.b, F32.d, F32.g, DEC-8c]
in: [CK1.1, PR1]
where: [se/process/vale/]
---
# CK4.1 Prose rules through Vale

For the person:

- SE checks prose with Vale and an SE style (DEC-8c). The rules a tool can decide: sentences over 25 words,
  paragraphs over 6 sentences, words from SE's word list (simple English); guess markers such as "probably" or
  "TBD"; references that foreshadow ("see below", "as we will see"); an inline list of four or more items that
  belongs in a list or a table.
- "Each fact once" is checked where a tool can: the same sentence of 12 or more words in two items is a finding.
  This one check runs in SE, not in Vale, because Vale reads one file at a time.
- Each break is a warning by default; each rule is a setting, so you can lower or switch off one for a chat or the
  project.
- Code, tables' cell breaks and quoted sources are not checked as prose.
- What you must have: Vale, which RUNME installs with Go (`go install`, a pinned version). Judged rules (bottom
  line first, written for a reader) stay with the review agent.
- Rejected: SE's own prose linter in Go (DEC-8c); an STE-only linter (it misses foreshadowing).

## What the package does

It writes SE's Vale style (`se/process/vale/SE/*.yml`), runs Vale through the programs module on the changed prose,
and maps Vale's JSON alerts to findings in CK1.1's shape. It adds one Go check for repeated sentences across items.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| V1 | Style package `se/process/vale/SE/`, one YAML rule per check, embedded. A `.vale.ini` is written per run into a temporary folder (styles path, the SE style, Markdown only). | DEC-8c; prelim CK4 D1. A format the tool forces comes with the tool (C10). | A committed `.vale.ini` in each project: a file the person did not ask for. |
| V2 | Rules: `SE.Sentence` (over 25 words), `SE.Paragraph` (over 6 sentences), `SE.Words` (old `prose.go` list, with the common word as the message), `SE.Guess` (guess markers), `SE.Foreshadow` (F32.g), `SE.Enumeration` (four or more comma-joined items in one sentence, F32.d). | The tool-decidable parts of F32 (prelim D2; card b, d, g). Old `doc-003` moves to Vale. | Passive voice: Vale's check misfires on technical text, and no requirement names it. |
| V3 | F32.b in Go: `checks/prose_once.go` finds a sentence of 12 or more words that appears in two items (normalised spaces and case), from the items Checks holds. | Vale reads one file at a time. | Leave b to the review agent: the card serves b. |
| V4 | Scopes: Vale's default skips code; block quotes are skipped by a scope rule; a table cell is one sentence, and `<br>` splits it (probe P4: 41 false alerts from joined cells). | Prelim open point 1; probe P4. | Skip tables whole: table text is prose too. |
| V5 | Vale runs through `programs/run` (PR1 has `vale` on its list), on the changed Markdown files only; its `--output=JSON` is mapped to findings `prose.<rule>@<path>:<line>` with cause (the alert), expectation (the rule's one line), remedy (the alert's suggestion or the rule's) and link `se help prose.<rule>`. | C38; CK1.1's shape. | Vale as a Go library: its API is internal, and DEC-8c chose the tool. |
| V6 | Levels: each rule registers `finding.prose.<rule>` in the Checks manifest, default `warning` (F32's default). | F51.b, Q10. | |
| V7 | Install: Vale v3 built with `go install github.com/vale-cli/vale/v3@<pinned>`, done by `RUNME setup` (IN1 D3). A missing Vale is one critical finding naming the remedy `se/RUNME setup install`, and the Go check still runs. | Probe P4 built it this way; the bare-host rule: RUNME installs everything else. | Vale's release binaries: one more download source per system. |
| V8 | The old `prose.go` stays for the old `doc-003` callers until they move (as VC2.1 K9). | Old tests stay green. | |

## Ports and message types

- Calls `programs/run` (`request` → `answer`). Reads `items/changed` for the Go check. Writes through CK1.1's
  `Publish` (`findings/checks`). No contract row for CK4.1.

## Tests

`se/process/vale/vale_test.go` (programs fake returning recorded Vale JSON) and a real suite (`SE_REAL=1`, Vale
installed):

- P-1 `TestEachRuleFiresAndStaysQuiet` (the card): per rule, a sample file gives one alert, its counter-sample none
  (real suite, Vale itself).
- P-2 `TestAlertsMapToFindings`: recorded JSON gives findings with all Q5 parts and the rule's level.
- P-3 `TestRepeatedSentenceAcrossItems` and `TestShortRepeatIgnored` (Go check).
- P-4 `TestScopes`: code, a block quote and a `<br>` table cell.
- P-5 `TestMissingValeIsCritical`.
