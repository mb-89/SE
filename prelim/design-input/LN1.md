---
id: LN1
title: Notes and the field report
status: preliminary
element: Learn
serves: [F54, IF1.f, Q8, DEC-10b, DEC-10c, DEC20]
in: [LOG1, AB2]
review: person
---
# LN1 Notes and the field report

## Bottom line

A person or an agent says "make a note of this"; SE records it with its source and goes on. Notes stay private, in
the local log. When a worker's work is done, its notes become a field report. Each note maps to a finding or is
closed with a reason, and duplicates merge. A pattern scrub removes private details before anything leaves. An empty session
leaves no report.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | A note is a `request` of kind `note` (text, source: session, step, file); the Learn element writes it as a `log` entry of the session. So it lives where the log lives, outside the repository | F54.b (private, outside the repository); the person: logs and notes never in the repository | A notes file in the repository |
| D2 | Where the harness offers artifacts, the notes go into one private notes artifact per project, one document per note; that is the copy SE reads. Else the local log. A retro deletes each note it collected | DEC-U9: an artifact stays until deleted, so a collector on any machine reads it; deleting documents needs no confirmation per artifact | Artifact only: not harness-neutral; one artifact per session: many artifacts, each deletion confirmed by the person |
| D3 | When a worker's work is done, SE drafts the field report. Each note is mapped to a finding (new or existing) or closed with a reason. Duplicates merge. Each learning gives what went wrong, the proposed fix, the owner and place, and its state (done or proposed) (DEC-U29). The session's agent writes the drafts, and SE checks that every note is accounted for | F54.c; the notes of a local session stay open in its log until a gate or a retro collects them (DEC-U9) | Copy notes into the report as they are |
| D4 | The pattern scrub (DEC-10c) runs before the report leaves the session: emails, tokens, keys, URLs with credentials, names from a project-local deny list. A hit is replaced and counted | DEC-10c, DEC20 tripwire (a leak), Q8 | A model judges privacy: not deterministic (C5) |
| D5 | A session with no notes and no findings leaves no report (DEC-10b) | DEC-10b | An empty report |
| D6 | The field report is written into the package's issue (IF6.b) or, without one, as a finding item in the repository | Field reports persist in GitHub for retros (the person) | Kept local |

## Open points

1. **Who writes the drafts when the session crashed.** Problem: no agent to map notes. Risk: medium. Confidence:
   medium. Proposal: the notes stay in the log; the next retro maps them (F22.b reads notes too).
2. **Deny list contents.** Proposal: the person's name and email are added by RUNME from Git's identity, locally,
   never committed.

## What this package covers

Declared: the `note` request, the field report template, the scrub. Reused: the Log (LOG1), the start port's session
end (AB2), the plan's issues (WQ2) for where the report goes.

## Settled inputs

F54 (a to d), IF1.f, Q8, DEC-10b, DEC-10c, DEC20, the notes design (project memory: private notes, field report on
close, retro reads finished sessions).

## Story

During a step the person says "note: the template's help text for 'risk' is confusing". The agent records it and
goes on. When the package is done, the field report maps it to a new finding against the requirement template. The scrub finds
nothing. The report is written into the package's issue.

## Example

```markdown
## Field report: package WQ2, session s-7f3a
- note 1 "help text for 'risk' is confusing" -> finding tpl-risk-help (new), template requirement/2
- note 2 "check ETag handling" -> closed: done in this package (commit 3e1f2a9)
scrubbed: 1 email address
```

## Goals and non-goals

- G1: a note is recorded with its source, outside the repository, and the work goes on in the same turn.
- G2: at the end of a worker's work every note is mapped or closed; duplicates merge. A gate and a retro collect the
  open notes of the local sessions.
- G3: a planted secret or email is scrubbed before the report leaves.
- G4: an empty session leaves no report.
- Non-goals: the retro (LN2).

## How

`se/internal/learn/notes/` (capture, report, scrub); scrub patterns as YAML in the process content.

## Test plan

G1 to G4 with the fake log and hub; the scrub with a table of planted values and look-alikes that must stay.

## Builds on

- **seold wrapup (se note, field report, cleanup), public-check (scrub with a clean blob store).** Notes per session, the field report, the scrub before anything leaves the box.
- **quack5 spec/design_output/private.md.** The private half under the ignored folder and its six checks.

## Sources

F54, IF1.f, Q8, DEC-10b, DEC-10c, DEC20, project memory (notes design, private data never in the repository).
