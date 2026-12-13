# Preliminary acceptance cases per milestone

Preliminary: written without the walk with the person; chapter 7 (7.2) replaces it. The outer loop: each story row
becomes an acceptance case. Every case runs with no person. "Work" cases need no model, clock or real harness;
"suite" cases (C6) run in the release suite (a real harness, a real browser, timing). "Needs" names the packages of
[plan.yaml](plan.yaml) that must be done before the case can turn green.

## M1 Walking skeleton

| Case | Story row | Given / when / then | Needs | Kind |
|---|---|---|---|---|
| A1.1 | Story 3: "Your agent pushes straight to the default branch with git" | Given an open error finding, when a recorded agent's `git push origin dev` comes through the PreToolUse hook, then the verdict refuses with cause, expectation, remedy and names `se push dev`, and the log has the refusal | HUB1, MSG1, AB1, PS3, CK1, LOG1 | work |
| A1.2 | Story 3: "Read what SE says" | Every refusal of A1.1 and of the guard's test table has non-empty cause, expectation, remedy and link (Q5) | CK1, PS3 | work |
| A1.3 | Story 3: "Your agent's tokens run out for the day" | With no agent, `se check` and `se push dev` from the command line give the same verdicts as through the hook | RG1, CK1, PS3 | work |
| A1.4 | Story 1: "Run it ... starts a session" | Given SE installed and no hub running, when a session's SessionStart hook fires, then the hub starts, the start report names SE and its documentation, and a second hook call joins the same hub | HUB1, AB1 | work |

## M2 SE without the board

| Case | Story row | Given / when / then | Needs | Kind |
|---|---|---|---|---|
| A2.1 | Story 2: "Describe your problem freely" | Given an empty folder, when the person describes a new problem, then SE creates a Git repository, loads only the guidance of the first step, and the first checkpoint commits SE's own files | PS1, VC2, IT1, AB4 | suite |
| A2.2 | Story 3: "Open the project's repository, or clone it on another machine" | Given a project with checkpoints, when it is cloned to a new folder and a session starts, then SE reports what is done and the next step, read from the checkpoints alone | VC2, WQ1 | work |
| A2.3 | Story 3: "Ask what do we do next?" | Given a sample project, `se next` proposes the earliest out-of-date step, per role, and changes no file, commit or setting | WQ1 | work |
| A2.4 | Story 3: "Meet a term or an abbreviation" | `se explain` of a glossary term answers in one line with its glossary link; of a setting, names its source | EX1, ST1 | work |
| A2.5 | Story 3.1: "Type a settings command in the chat for this chat" | A chat override changes the value at once, is logged, holds after a compaction, and is gone in a new chat | ST1, LOG1 | work |
| A2.6 | Story 3.1: "Type the same command for the project" | A project change by the person is written to the settings item with who, when and why; the same change by an agent is refused with the person's command | ST1, PS3 | work |
| A2.7 | Story 3.1: "Ask what is set" | `se config show` lists each setting that differs from its default with its source | ST1 | work |
| A2.8 | Story 3.2: "Name an idea that belongs to an earlier chapter" | A recorded request makes the first step it touches out of date and the later steps unknown; work on the current step goes on | WQ1, CK2 | work |
| A2.9 | Story 4: "Start SE in a repository without SE's marker file" | In a sample foreign project a breach gives advice, never a refusal, and SE reads only the house rules | PS4 | work |
| A2.10 | Story 9 (side tool): "discuss in a Teams call" | `se tool call-listener` on Linux says it runs on Windows only and why; on Windows it starts and restores every device on stop | TL1, TL2 | work (Linux), suite (Windows) |
| A2.11 | Iteration goal | Given the SE agent file and the plugin installed, a recorded session works one step end to end through MCP tools and hooks, without the board | AB1, AB4, RG1, PS1, VC2, WQ1 | suite |

## M3 Inner loop

| Case | Story row | Given / when / then | Needs | Kind |
|---|---|---|---|---|
| A3.1 | Story 11: "Bless the architecture" | Given a blessed architecture item, SE writes a plan of packages (inputs, outputs, files, tests, reviewer; no estimate) as issues, scheduled milestone first, then longest chain | WQ2 | work (fake issues) |
| A3.2 | Story 11: "Work through your review queue" | With 5 items in the person's queue the dispatcher starts no worker; with 2 it starts up to the cap | WQ3, WQ5 | work |
| A3.3 | Story 10: "Open the review queue" | The rail shows the items that wait for the person in plan order, with their age, offline and live | WQ6, PG1 | suite (browser) |
| A3.4 | Story 10: "Take each proposal ... then bless the design input" | Blessing freezes the design input; a change after the bless needs a new bless; an agent's bless is refused | WQ5, PG4 | work |
| A3.5 | Story 10: "Later the same day, open the output" | The output page shows the evidence of SE's own test run and each deviation from the frozen input; while the run fails, the output bless is refused | WQ5, CK3 | work |
| A3.6 | Story 10: "Bless the output" | The worker's package is merged into dev with the checks on the merged result and a push with a lease; a moved dev makes it merge and retest | WQ4, VC1 | work (bare remote) |
| A3.7 | Story 11: "a colleague takes a task on their machine" | A package claimed by a pushed branch is not dispatched again; a returned branch is checked like any worker's | WQ4, WQ3 | work |
| A3.8 | Story 12: "Backlog one feature" | A person's backlog mark clips the item and its subtree from the trace; an agent's mark is refused; a link into the clipped branch is a missing-reference error | CK2, PS3 | work |
| A3.9 | Story 11: dispatcher starts a worker | A start message reaches the ACP adapter (replayed), falls to headless when ACP is refused, and becomes a ticket when no harness exists | AB2, AB3 | work (replayed), suite (real ACP) |

## M4 Learn and ship

| Case | Story row | Given / when / then | Needs | Kind |
|---|---|---|---|---|
| A4.1 | Story 7: "Say make a note of this" | A note is recorded with its source and the work goes on; it stays outside the repository | LN1 | work |
| A4.2 | Story 7: "Let a session end" | The session's notes become a field report; every note maps to a finding or is closed; a planted secret is scrubbed; an empty session leaves no report | LN1 | work |
| A4.3 | Story 7: "Read the retro" | From recorded logs, the retro shows the costliest steps, repeats and overrides, and each finding becomes a work item | LN2 | work |
| A4.4 | Story 5: "Say that the project is ready to release" | A release with an open warning is refused and lists it; a clean one merges into the release branch locally, tags it and writes notes, with no CI | CK5 | work (bare remote) |
| A4.5 | Story 9: "Start a release ... run the benchmark?" | At a release SE asks whether to run the benchmark, with a recommendation and its reasons; nothing runs without a yes | BM1 | work |
| A4.6 | Share for review (new row) | A review copy goes out as one HTML file; three returned copies bring their comments back to their places | PG3 | suite (browser) |
| A4.7 | Recovery (new row) | After a wrong merge, `se tool undo` brings the earlier state back and pushes nothing | UN1 | suite (needs jj) |

## Story rows without a case yet

- Story 1 "Start SE on an operating system its release was not tested on", "Later: run the same line again": IN1's
  design input will add them.
- Story 6 (remove SE), Story 8 (read the work without SE): no package in this plan beyond IN1 and IT1; cases follow
  with their design input.
- Story 11 "At a milestone ... a check of the whole against the architecture": no package yet (open point for the
  walk).
