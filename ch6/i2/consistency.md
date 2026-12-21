# 6.2 Consistency check, iteration 2

A fresh reader checked the walk of 6.1 (DEC-U1 to DEC-U15, `stories/`) against the rest. Sources: `stories/`,
`use-cases/`, `board-export/work.md`, `ch5/i2/records.md`, `prelim/`, `ch5/i2/elements/`. Items that `HANDOVER.md`
already carries to 6.4 are not repeated.

## Bottom line

- The walk is sound in itself; most conflicts are older text that the walk did not reach.
- Notes conflict: they must stay open, show a count and block a gate, but they live private on one machine and close at session end.
- A person in a cloud session has no route to a project setting, and the walk's pages rest on an unrecorded assumption.
- The plan does not follow the walk: RG1 ports every old tool, and no package serves the cockpit, the status bar, the filter or components.
- 25 findings: 6 H, 14 M, 5 L. The notes for 6.3 are in their own section.

## Findings

| ID | Kind | What | Where | Evidence | Proposed fix | Sev | Goes to |
|---|---|---|---|---|---|---|---|
| C62-1 | conflict | Notes must stay open across sessions, but they are private to one machine and close at session end | F54.b, F54.c, F61.g; DEC-U9; DEC24; `prelim/design-input/LN1.md:23-25`; `LOG1.md:22`; 5.5 Learn; `use-cases/UC09-improve-se-from-its-own-work.md:9` | DEC-U9: a note stays open, and a gate does not pass while one is open. Story 3.2 shows an N count, and Story 3 resumes "on any machine". LN1 D3 maps or closes each note at session end. LOG1 D1 keeps notes in the user's state folder. A gate in a cloud session cannot see them. | Decide where an open note lives so that the next session, the status bar and the gate can read it, after the private check. LN1 D3 keeps unmapped notes open. Reword F54.b, UC9 and DEC24. | H | board, design input, 6.3 |
| C62-2 | gap | A project setting and a project guard override have no route without a shell | F11.a; DEC22; IF4.c, IF4.f; Q20; `stories/story-03.1-change-how-se-behaves.md:45-48`; PG4 | F11.a and Story 3.1 name "the SE page". The page list of IF4.c has no settings page, and no story has a page action for a setting. The session form is refused. The IF4.f inspection fails for this act. | Add a settings view (in the cockpit or its own page) to IF4.c, with a usage in Story 3.1. Or state that SP7 is the cloud route, with a fallback. | H | board, design input |
| C62-3 | stale | RG1 ports every old tool as a command and an MCP tool | `prelim/design-input/RG1.md:14, 69`; `prelim/plan.yaml:364-366` | RG1 G1 and the plan test: "each of the 21 existing tools ... reachable as a command and as an MCP tool". DEC-U2 rejects this. The walk drops explain, correct, check, findings, decide, mode and others. The registry entry has no places. | The registry entry declares its places: shell, session skill, agent tool. Port only the commands that the stories use; list the dropped ones. | H | design input, plan |
| C62-4 | gap | No package serves the cockpit's views, the status bar, `se status` or the filter language | `prelim/plan.yaml`; `prelim/design-input/` | No design input names the cockpit. PL1 only gives it data. SP6 is a spike; no package builds the bar after it. No package owns `se status` (F10.a) or the filter (IF4.e, DEC-U5). DEC-U14 leaves only the cockpit's requirements open. | In 6.4, add packages for the cockpit views on Pages (process view, progress map, trace, backlog, gate bless). Also add packages for the status bar on Agent binding, and for one filter library. | H | plan |
| C62-5 | gap | Components and the editable mode have no package, and the Git port drops what they need | DEC-U11; F11.h, F11.j; `prelim/design-input/IN1.md`; `ST1.md`; `VC1.md:24` | IN1 and ST1 do not name remotes, `component.yaml`, the `components:` list, pins, the lock file or `--editable`. VC1 D2 drops `Remotes`. Component discovery and the clone's address (Story 1) need it. | IN1, or a new package, serves F11.h and F11.j. VC1 keeps `Remotes`, with its callers named. | H | design input, plan |
| C62-6 | RAID | An SE page must open from a cloud session; no entry records this | DEC-U3 ("Open for 6.4"); SP5; Stories 5, 10, 11, 12; RAID register | In a cloud session, release confirmation, bless, backlog and the gate verdict exist only on pages. SP5 assumes a local server. The register has no assumption, tripwire or spike for it. | Add an assumption with a spike, a tripwire and a fallback, for example SP7's typed command as the second route. | H | board |
| C62-7 | conflict | Story 3.1 gives the same session form two opposite results | `stories/story-03.1-change-how-se-behaves.md:48, 84` | Line 48: `/se:cfg set ... --project` is refused. Line 84: `/se:cfg set component.release-notes off --project` succeeds. Neither line says that it depends on SP7. | Move line 84 to the shell or the settings page, or mark both lines as SP7-dependent. | M | board (stories) |
| C62-8 | conflict | A retro proposal is blessed in plain words in the chat | `stories/story-07-se-learns-from-its-own-work.md:44-52`; F22.e; F64.a; `story-10-bless-a-work-item.md:49` | Story 10: "only the person blesses, on the page. The agent has no tool for it." Story 7 uses "Bless", and also lets the chat do it. Accepting a tool changes the project's tools, which F11.e calls a setting. | Decide. If it is reserved, use the page only (or SP7), and add it to F64.a. If not, rename the button "Accept". | M | board |
| C62-9 | conflict | An overhaul in a customer's project asks about the benchmark | `stories/story-07-se-learns-from-its-own-work.md:57`; F22.g; F55.a; UC13 | DEC-U12: the benchmark is in SE's own clones only, and "a customer's project gets no benchmark question". Story 7 is the user's own project. | F22.g and UC13: "where the benchmark component is installed". Remove the expect line from Story 7. | M | board |
| C62-10 | conflict | IN1 updates SE from a session | `prelim/design-input/IN1.md:24, 55` | IN1 D1 offers the switch at start, and on yes it updates. F1.e and Story 1: SE only tells; the upgrade runs only through `se/RUNME setup upgrade`. DEC-U11: no install in a session. | IN1 D1: tell, and name the RUNME command. Change the IN1 story. | M | design input |
| C62-11 | conflict | Side tools are built or installed on their first call | `prelim/design-input/TL1.md` D2; `IN1.md` D3 (jj on first `se tool undo`) | DEC-U11: only `RUNME setup` installs a component, and a build does not belong in a session. The 5.5 component rule makes each side tool a component. | Build or install at `RUNME setup install <tool>`, or record an exception with its reason. | M | design input |
| C62-12 | conflict | IT1 uses a different filter syntax and a command that no story has | `prelim/design-input/IT1.md:38, 56` | `se items query --filter 'kind == "Interface"'`. DEC-U5 has one filter language (`kind: Interface`), and DEC-U2 has no command without a declared place. | `Query` takes the DEC-U5 filter. Drop `se items`, or declare its places. | M | design input |
| C62-13 | conflict | `se push` has two flows and two owners | `prelim/design-input/PS3.md:58`; `stories/story-03-continue-a-project.md:112`; DEC26; WQ4 | PS3, written in the walk: "merge, checks, push with lease". DEC26 replaced the lease with a merge on the merged result. Story 3 calls `se push` the Version control door's push. WQ4 owns the push to dev. | One owner and the DEC26 flow in PS3, Story 3 and WQ4. | M | design input, 6.3 |
| C62-14 | gap | The release confirmation has no package | DEC-U15; F15.e; `prelim/plan.yaml` PG4, CK5; `stories/README.md:12` | PG4 confirms bless, override, backlog, setting and gate verdict, but not a release. CK5 names neither the shell prompt nor the page. The README's list of reserved acts also omits it. | Add the release confirmation to PG4 and to CK5's shell prompt. Complete the README list from F64.a. | M | plan, board |
| C62-15 | stale | Milestones are still in use | F57.f; `stories/story-11-build-your-product-on-two-fronts.md:20, 64`; `prelim/plan.yaml:12` and each `milestone:` | CR-19 drops milestones M1 to M4 for green points. Story 11's usage already says "at a green point". | F57.f, Story 11's row and the plan: "green point". | M | board, plan |
| C62-16 | stale | Packages serve commands or a component use that no story has | UN1, SP3 (undo), TL1 (`se tool`), TL2 (call listener); BM1 | No story or use case uses undo or `se tool`. The call listener is only a "New" idea. BM1 does not serve DEC-U12 (component, `se benchmark run`, `history`, the release question). | In 6.4: give each a story usage or backlog it (DEC-U2). BM1 serves DEC-U12. | M | plan |
| C62-17 | synergy | Each element registers three times | RG1 D1; EX1 D1; ST1 D1 | Commands with their places (DEC-U2), help entries and parameters are three separate registrations per element. | One element manifest holds all three. It generates the command line, the MCP tools, the skills, the plugin, help and the settings help. | M | design input, 6.3 |
| C62-18 | synergy | The ticket rail and the cockpit's queue are one view | WQ6 in `prelim/plan.yaml`; IF4.c; Story 10 | WQ6 builds a separate page that lists the person's queue. IF4.c has no ticket rail, and Story 10 opens the queue in the cockpit. | WQ6 builds the cockpit's queue view. | M | plan |
| C62-19 | synergy | One status summary has four readers | DEC-U4; F10.a; A25; IF4.c | The status bar, `se status`, the start report (SP6 fallback) and the cockpit's lists show the same counts. No owner is named. | One producer of the status summary; each surface only renders it. | M | 6.3, plan |
| C62-20 | synergy | One proof of a person, three routes | PG4; DEC-U15 (shell `y`); SP7; DEC28 | A page button, the shell prompt and a typed command caught before the model each prove a person's act. | One "person's act" port, with three adapters, best first. | L | 6.3 |
| C62-21 | conflict | Pages reuse obs, but the element and PG1 make their own | CR-19 6.1; `prelim/reuse.yaml:150-152`; 5.5 Pages; PG1, PG2 | CR-19 and reuse.yaml: the frame comes from obs and obs-html, kept running behind the Pages door. 5.5 says "make (Go templates, own widgets)". No RAID entry covers these outside tools. | PG1 and PG2 name the reuse. Add a dependency entry for obs and its runtime. | M | design input, board, 6.3 |
| C62-22 | stale | A project setting is "listed at each session start" | `stories/story-03.1-change-how-se-behaves.md:15`; `use-cases/UC05-change-how-se-behaves.md:11` | DEC-U4 removes the start report. | Say where it shows, for example in `cfg get *`, or in the status bar while SP6 holds. | L | board (stories, use cases) |
| C62-23 | stale | `se state` is a command that no story has | `prelim/design-input/AB4.md:31`; `VC2.md:82` | The stories use `se status` in the shell. DEC-U2: there is no command without a declared place. | Use `se status`, or the restated state message without a command. | L | design input |
| C62-24 | RAID | R18 predates DEC-U9 | R18 | R18 accepts that a crashed session loses its notes. With DEC-U9 a note stays open, so the loss now depends on where notes live (C62-1). | Reword R18 when C62-1 is decided. | L | board |
| C62-25 | RAID | DEC-U11 implies assumptions with no entry | DEC-U11; F11.h | Component repositories are reachable on the clone's remotes with its credentials. Each machine that builds a component has the Go tool. | Add one assumption with a tripwire. | L | board |

Nits: EX1 still serves DEC-6f, which DEC-U1 replaces. RG1 says 22 tools, the plan says 21. Story 10 says "Bless" and
Story 11 says "Bless input". F56.c says the dev branch, Story 10 says `main`.

## Notes for 6.3

1. Status bar: it reads findings and the trace (Checks), the queue (Work queue), open notes (Learn) and the step in
   work. Agent binding reads none of these as a status type today. Name one owner of the summary (C62-19).
2. Open notes: the gate (Process steps) and the status bar must read them. Learn sends Process steps only `item`.
   This needs a note type or an item with an owner (C62-1).
3. Cockpit: Pages needs `package`, `state`, `step`, `trace` and the gate states. Checks sends Pages no `trace`, and
   Process steps sends Pages only `finding`.
4. Reserved acts from a page: release confirmation needs a verdict from Pages to Checks. The gate verdict needs one
   to Process steps, and a retro proposal needs one to Learn. None of these rows carries a verdict.
5. Components: Installation reads remotes through Version control, but no Version control to Installation row
   exists. A component adds commands to the registry and a question to `se release` (Benchmark and Checks have no
   row). A contract for "a component extends a command" is missing.
6. The filter language is a library, not a message. Decide its owner. Benchmark, a side tool that depends only on
   Log, uses it for `history`.
7. `se push`: one owner and one contract (C62-13).
8. 5.5 Settings says "settings are Markdown items"; DEC-U13 says key-value pairs in `se.yaml`. Explain becomes Help
   in more than its name: entries registered per element, with no explain method per kind.
9. Rows the usage no longer needs:
   - Pages to Explain (no help page);
   - Benchmark to Pages (the "benchmark ask" page has no usage);
   - the Undo rows while no story uses undo (C62-16).

## Disposition (integrator)

| Finding | Disposition |
|---|---|
| C62-1 | Decided by the person: notes stay private. A worker's field report, a gate and a retro collect them (DEC-U9); F54.c, F22, R18, DEC24, LN1, UC9 and Story 7 follow. |
| C62-2 | Fixed: the cockpit has a settings view (IF4.c); F11.a, Story 3.1 and UC5 name it. |
| C62-3 | Fixed: RG1 and the plan port only the tools a story uses, each with its places; the rest is listed as dropped. |
| C62-4 | 6.4: packages for the cockpit's views, the status bar after SP6, `se status` and the filter library. |
| C62-5 | VC1 keeps `Remotes`. 6.4: a package for components and the editable mode. |
| C62-6 | RAID A26, with a spike planned in 6.4. |
| C62-7 | Fixed: the project-scope command in Story 3.1 runs in the shell. |
| C62-8 | Fixed: the button is "Accept". F22.e lets the chat accept, so it is no reserved act. |
| C62-9 | Fixed: F22.g, UC13 and Story 7 ask about the benchmark only where it is installed. |
| C62-10 | Fixed: IN1 D1 names `se/RUNME setup upgrade`; a session never updates SE. |
| C62-11 | IN1 D3 fixed (jj with the undo tool's install). Settled in 6.4: `se tool` stays (DEC-U32) and F62.c stands. A side tool runs in the shell, outside a session (Story 15). So its first-call build does not break DEC-U11, which keeps builds out of sessions (TL1.1). |
| C62-12 | Fixed: IT1's example is a port call with the DEC-U5 filter. |
| C62-13 | PS3 has the DEC26 flow. 6.3: one owner and one contract for `se push`. |
| C62-14 | Fixed: PG4 and CK5 carry the release confirmation; the stories' README lists every reserved act of F64.a. |
| C62-15 | Fixed: F57.f and Story 11 say green point. The plan's milestones give way to green points in 6.7. |
| C62-16 | 6.4: each of UN1, SP3, TL1, TL2 gets a story usage or goes to the backlog; BM1 serves DEC-U12. |
| C62-17 | 6.3: one element manifest for commands, help entries and settings. |
| C62-18 | Fixed: WQ6 builds the cockpit's queue view. |
| C62-19 | 6.3: one producer of the status summary. |
| C62-20 | 6.3: one port for a person's act, with three adapters. |
| C62-21 | Fixed: the Pages card and PG1 name obs, obs-html and obs-html-style-generic; RAID DEP6. |
| C62-22 | Fixed: Story 3.1 and UC5 say where a project setting shows. |
| C62-23 | Fixed: AB4 and VC2 say `se status`. |
| C62-24 | Fixed with C62-1: R18 names the accepted gaps. |
| C62-25 | RAID A27. |
| Nits | EX1 keeps DEC-6f on purpose: DEC-U1 replaces it, and the trace still needs the link. "Dev branch" in the requirements is the default branch, `main`. RG1's count is gone. |
