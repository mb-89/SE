# Gate 6, iteration 2: review report

Reviewer: a fresh agent. I did not write chapter 6. I read `preparation.md`, the exported boards (`board-export/`),
`stories/`, `ch6/i2/`, `ch5/i2/records.md` (DEC-U1 to DEC-U36), `HANDOVER.md`, and the Gate 5 report and answers.
The chapter's work branch, commit 2fc0a7d. Target: the stories' usage, the contracts, the packages, their
verification, the integration tests, the plan and the red state of every test.

Prefixes: **G6-** findings, **GQ6-** questions for the person, **GN6-** notes for later chapters.
Ratings: impact and difficulty, H, M or L. Blocking is impact H, or impact M with difficulty H.

## Bottom line

**Proposed verdict: Passed, once the listed fixes are made.** No finding is blocking by its rating. The chapter is
complete in structure, and every tool exits 0. Each tool I seeded with a fault failed, except in two places (G6-9,
G6-10).

Three outputs are partial under F61.i. Each is a few hours of work, with no new design:

- **6.7 (G6-1):** story green points come too early. Story 3.1 turns green at round 37, but it needs packages up to
  round 72. Story 1 has the same fault.
- **6.8 (G6-2):** the 558 contract tests and 105 always-on checks are not in the red check. The red run (AT1.3,
  round 16) comes before the contract test cases exist (AT1.4, round 17).
- **6.9 (G6-7):** the preparation does not list the Gate 5 notes GN5-1 to GN5-7 with their state. GN5-3 (a local
  ACP run) has no card and no spike.

Four more fixes are cheap and touch what a worker builds: trivial marks that meet the person (G6-3), a port from
the wrong source (G6-4), old chapter numbers in F58 and its tests (G6-5), and an adapter for a backlogged story
(G6-6).

Two points need the person. The bless must also cover three rewritten tests and the fixes of this gate (GQ6-1).
The person must also decide on the second harness of Story 13 (GQ6-2). The person already confirmed that the bless covers
AT1.1 to AT1.5 and SP11 (DEC-U36, commit 1f471ccc).

The work is strong in most parts. The contracts are checked by CUE, and a seeded break of an example fails `cue
vet`. Each verification sentence has one place. The 6.6 read fixed 29 gaps. The plan is worker-bound: 79 rounds on
3 workers is 236 packages divided by 3, and the longest chain is only 13 packages.

## Tools I ran

Each tool exits 0 on the commit above. The working tree stays clean after each run, so the generated files are
current. I seeded faults in a copy of the repository, never in the repository.

| Tool | Result | Seeded fault | Caught |
|---|---|---|---|
| `ch5/i2/fit/trace56.py` | not reached: none; facet link errors: none | - | - |
| `ch5/i2/fit/cases56.py` | no element without a case | - | - |
| `tools/raid.py check` | cannot run from the repository (G6-11) | - | - |
| My check of the exported RAID table | 86 entries, 69 live; states valid; heat map equals the live entries | - | - |
| `prelim/reuse.py`, `prelim/plan.py` | ok; 55 packages, 19 rounds | - | - |
| `ch6/i2/usage61.py` | 70 rows, 69 usages, 4 in prose, 0 errors | An `# expect:` line removed in Story 2 | Yes |
| | | The same fault, and a heading with no row, in Story 12 | **No (G6-9)** |
| `ch6/i2/contracts63.py` (CUE v0.13.2) | 0 errors, 0 warnings; 558 tests | A story command that reaches no name | Yes |
| | | A wire to a port that does not exist | Yes |
| | | An empty `cause` in a refusing verdict | Yes (`cue vet`) |
| | | An example ask with an actor outside `assume` | Yes (`cue vet`) |
| `ch6/i2/cut64.py` | 236 packages, 0 errors, 0 warnings | A trivial mark on an agent-reviewed package | Yes |
| | | `serves: []`, then `where: []` | **No (G6-10)** |
| `ch6/i2/verify65.py` | 252 sentences, 0 errors | - (it66 seed covers the 6.6 split) | - |
| `ch6/i2/it66.py` | 37 of 37 sentences, 0 errors | IT5 removed | Yes: "F31.a: no integration test" |
| `ch6/i2/plan67.py` | 6 streams, 98 sync points, 52 green points | - | - |
| `ch6/i2/red68.py` | 52 tests red; 37 of 37 can fail | IT1's then made only negative | Yes |

## Every step has every output its step model names (F61.i)

| Step | Output the step model names | Found | Verdict |
|---|---|---|---|
| 6.1 | Each story with its usage: the acceptance tests | `stories/`: 15 stories, 77 rows, 76 usages; Story 12 checked by me, not by the tool | Ok (G6-9) |
| 6.1 | The outside interfaces: commands, agent tools, page actions | `stories/README.md`; the `commands` and `actions` of `contracts.cue` | Ok |
| 6.1 | The design changes with their reasons; new spikes | DEC-U1 to DEC-U15; SP6, SP7 | Ok |
| 6.2 | The findings, each fed forward or with its reason | `consistency.md`, "Disposition" | Ok; C62-11 has no final word (T7) |
| 6.2 | The tools at exit 0 | All exit 0 | Ok (G6-11) |
| 6.3 | One contract per message type, with its examples | `contracts.cue`: 57 names, 94 examples, 14 error cases | Ok |
| 6.3 | The ports per element and the wiring file | `ports.yaml`, `wiring.yaml` | Ok (T3) |
| 6.3 | The contract tests per element | `contracts.md`: 558 tests and 105 always-on checks | Ok |
| 6.3 | The tool report | `contracts63.py`; `review63.md`, 30 findings, each disposed | Ok |
| 6.4 | The packages, each with its prepared card and no design input | `packages.yaml`: 236 packages; no card carries a Gate 5 note (G6-7) | Ok, with G6-3, G6-4, G6-6 |
| 6.4 | The enabler packages and spikes | 63 enabler packages, 11 spikes | Partial: no spike for GN5-3 (G6-7) |
| 6.5 | Per package: the sentences and contract tests it must pass | `verification.md` | Ok |
| 6.5 | The sentences that span unordered packages | 37 to 6.6 | Ok |
| 6.6 | The integration tests, each with its words and needs | `integration.yaml`, `integration.md`: 37 tests | Ok; IT19 uses old chapter numbers (G6-5) |
| 6.6 | The change requests from the read | `integration-read.md`: 4, each disposed | Ok; AB3.3 not aligned with IT30 (G6-6) |
| 6.7 | The packages in streams, scheduled | `streams.yaml`, `plan.md` | Ok (G6-13) |
| 6.7 | The green points: the only milestones | 37 integration, 15 story | **Partial: story green points too early (G6-1)** |
| 6.7 | The projection; the baseline of the progress map | `plan.md`, in rounds | Ok |
| 6.8 | Every test red, each with its reason | `red.md`: 52 story and integration tests | **Partial: contract tests not covered (G6-2)** |
| 6.8 | The tests that failed for a wrong reason, fixed | IT23, IT28, IT35 (DEC-U36) | Ok |
| 6.9 | Passes when, each item with its evidence | `preparation.md` | **Partial: Gate 5 notes not listed (G6-7)** |

## Findings

| ID | Finding | Where | Impact | Difficulty | Proposed fix |
|---|---|---|---|---|---|
| G6-1 | **Story green points come too early.** `plan67.py` derives a story's needs only from the names its commands reach, plus `story_extra`. Expect lines that need other packages are missed. Story 3.1 turns green at ST1.2 (round 37). It also needs AB5 (status bar, 54), AB6 (typed commands, 55), IN1.8 (components, 60), PS3.2 (guards as settings, 68) and ST1.7 (72). Story 1 turns green at AB1.3 (51), but its expect "the status bar shows SE 0*" needs AB5 (54). A story test run at its green point then fails, and the progress map counts a false red. | `plan67.py`; `streams.yaml`, `story_extra`; `plan.md` | M | L | Derive each story's needs from every expect line, not only from commands. Or let an agent list the needs per story in `story_extra`. Rerun 6.7 and 6.8. |
| G6-2 | **The contract tests are outside 6.8.** The 6.8 input is "every test written in this chapter". `red68.py` checks 52 story and integration tests. The 558 contract tests and 105 always-on checks get no red reason and no can-fail check. Also, AT1.3 (the red run, round 16) does not take AT1.4 (contract test cases, round 17) as input. So the red run cannot see a contract test. | `red68.py`; `packages.yaml`, AT1.3 and AT1.4 | M | L | Add AT1.4 to the inputs of AT1.3. Extend `red68.py`: each contract test is red with "no responder" or "not implemented" until its package, and each can fail. |
| G6-3 | **Some trivial marks meet the person.** F56.g: a trivial package has no page, no command and no message. TL2.1 serves F60.b and F60.d, which name other routes and remind the person. Story 15 runs it as `se tool call-listener`. VC2.2 serves F4.c, which reports to the person at session start. PS1.3 and PS1.4 port process content that the person walks in each chapter. CK3.1 builds the two-layer test selection of DEC25, which needs design decisions. The check misses these because `person_facing` lacks F4, F60, IF8 and F62, and `se tool` is not a hub name. | `packages.yaml`, `person_facing` and the marks; `cut64.py` | M | L | Remove the marks on TL2.1, VC2.2, PS1.3, PS1.4 and CK3.1. Add F4.c, F60, IF8 and F62 to `person_facing`. Let `cut64.py` treat `se tool` lines in stories as commands. |
| G6-4 | **PS1.3 and PS1.4 port from the wrong source.** Both say "Port the steps ... from model.toml". The only `model.toml` (`se/internal/state/model.toml`) holds five steps of an old chapter 6. The iteration 2 step models are the board's "Step models" (chapters 1 to 7). BD1 moves only the requirements and the RAID register. So no package ports the current process. | `packages.yaml`, PS1.3, PS1.4, BD1 | M | L | Name the board's step models (`board-export/work.md`, "Step models") as the source. Or add a BD1 package that moves them into items first. |
| G6-5 | **F58 and what follows it still use the old chapter numbers.** F58.a says chapter 7 plans the streams and they run in chapter 8. CR-19 moved the plan to 6.7 and the build to chapter 7. WQ7.5 runs "streams inside chapter 8". IT19 refuses a stream in chapter 6 and keeps "the streams inside chapter 8". `streams.yaml` and `stories/README.md` repeat it. Built as written, SE refuses the process it runs. | F58.a; WQ7.5; IT19; `streams.yaml` line 2; `stories/README.md` line 128 | M | L | Change F58 through a change request: streams planned in chapter 6, run in chapter 7. Update WQ7.5, IT19, `streams.yaml` and the README. |
| G6-6 | **AB3.3 builds the adapter for a backlogged story.** AB3.3 drives the second harness of Story 13 over its native ACP. Story 13 is backlogged: "not in this iteration". The 6.6 read found this conflict and changed IT30 to "a stand-in harness over ACP". AB3.3 still names the backlogged harness. | `packages.yaml`, AB3.3; IT30; `stories/README.md`, Story 13 | M | L | Align AB3.3 with IT30 (a stand-in harness over ACP), unless the person brings Story 13 into this iteration (GQ6-2). |
| G6-7 | **The preparation does not list the Gate 5 notes.** The Methods page asks the preparation to list "the open points and notes of the last review, each with its state". The table lists the round 2 hand-ons, not GN5-1 to GN5-7. GN5-3 asks to run ACP locally and in a project thread, and to check the hooks of the second harness under ACP. No card or spike carries it. AB2.2 (the ACP adapter) rests on it. GN5-4 lists open row questions (uncommitted edits as inputs, the lock file under F4.f, an effort unit per harness). | `preparation.md`, "Points carried"; Gate 5 report, "Notes for later chapters"; `packages.yaml`, spikes | M | L | List GN5-1 to GN5-7 with their state. Add a spike for GN5-3 before AB2.2, or name the card that carries it. Put each open GN5-4 question on the card it touches. |
| G6-8 | **The plan bless predates changes to the acceptance tests.** F57.b: the plan bless covers the acceptance tests. The person confirmed that the bless covers AT1.1 to AT1.5 and SP11 (DEC-U36, commit 1f471ccc). IT23, IT28 and IT35 were rewritten after the bless, and no record says the bless covers them. The fixes of this gate change the plan and IT19 again. | DEC-U35; DEC-U36; `preparation.md` | M | L | The person confirms that the bless covers the rewritten tests and the fixes of this gate (GQ6-1). |
| G6-9 | **`usage61.py` skips Story 12.** It skips a story when "backlogged" appears before "## Usage". Story 12's table says "Marks the item backlogged", so the tool never checks it. A seeded missing expect line and a heading with no row passed. I checked Story 12 by hand: 7 rows, each with its usage and expect lines. The true counts are 77 rows and 76 usages. | `usage61.py` line 14; `preparation.md` ("14 stories, 1 backlogged") | L | L | Skip only on a backlog mark in the story's heading or front matter. Correct the counts in the preparation. |
| G6-10 | **`cut64.py` accepts empty required fields.** It refuses a missing field, but not an empty list. `serves: []` and `where: []` both passed with 0 errors. No card has an empty field today. | `cut64.py`, the REQUIRED check | L | L | Refuse an empty list for `serves`, `where` and `test`. |
| G6-11 | **`tools/raid.py check` cannot run from the repository.** It reads the board's element file, which the repository does not hold. The preparation cites it on "board export", which is Markdown. A reviewer cannot repeat this "exit 0". I checked the exported table with my own script: valid states, and a heat map equal to the live entries. | `tools/raid.py`; `preparation.md`, "Tools" | L | L | Let `raid.py` read `board-export/work.md` too. Or export the element file with the board. |
| G6-12 | **SP10 brings back the slow-disk stand-in.** SP10 compares the two Git options "on a slow disk" and "on the slow-disk setup". The person's settled answer at Gate 5 dropped the simulated slow machine. Budgets scale with the reference task instead. | `packages.yaml`, SP10; Gate 5 answers, round 2 | L | L | Measure both options on the reference machine and, where one exists, on a managed machine (as SP11). Remove "slow disk". |
| G6-13 | **The hand-offs between streams are packages, not contracts.** The 6.7 step model says the hand-offs between streams are the 6.3 contracts. Each of the 98 sync points waits on a built package. Every stream waits on three or four others. Many links need only a contract, for example PS3.1 on LOG1.1 and ST1.1. At 3 workers this costs nothing, because the schedule is worker-bound. | `streams.yaml`; `plan.md`, "Sync points"; `packages.yaml`, `in` | L | M | Mark each `in` link as "needs the built package" or "needs the contract". Count only the first kind as a sync point. Can wait for chapter 7 (GN6-2). |

## Trivial findings (for the integrator to fix; not for the person)

- **T1** The 6.1 step model names its customers "6.2 Integration tests" and "6.4 Consistency check". They are 6.6
  and 6.2.
- **T2** The 6.7 step model names `prelim/plan.py` as its tool. `plan67.py` replaced it.
- **T3** `ports.yaml` line 26 and `wiring.yaml` line 4 say Undo and the call listener wait for 6.4. 6.4 decided:
  they stay, as side tools outside the hub (DEC-U32).
- **T4** The `guard/check` example pushes to `origin dev`. The development branch is `main` (IF6.a).
- **T5** `HANDOVER.md` gives 177 sentences to one package and 34 to a chain. `verify65.py` now gives 176 and 35.
- **T6** The preparation gives "558 generated tests (105 always on)" in one place and "663 contract tests" in
  another. Say 558 tests and 105 always-on checks, 663 in all.
- **T7** C62-11 (a side tool built on its first call, against DEC-U11) has no final disposition. Story 15 runs
  `se tool` in the shell, which settles it. Write that in the disposition.
- **T8** `stories/README.md` names the call product of Story 15. The rule for this work is to describe products
  generically.

## Questions for the person

- **GQ6-1** Does the plan bless also cover the rewritten IT23, IT28 and IT35, and the fixes of this gate? G6-1 to G6-6
  change the green points, the trivial marks and IT19. The bless already covers AT1.1 to AT1.5 and SP11 (DEC-U36).
- **GQ6-2** Story 13 (a second agent harness) is backlogged, but AB3.3 builds its adapter. Do you keep Story 13
  backlogged, so AB3.3 builds a stand-in harness over ACP? Or does Story 13 come into this iteration?

## Notes for later chapters (do not count in this verdict)

- **GN6-1** Retro: the seven ad hoc scripts of chapter 6 (F54.e, F22.i). Each has its Go replacement in the cut.
- **GN6-2** Chapter 7: the sync points are package links (G6-13). With more than about 18 workers, the 13-package
  chain and these waits set the pace. A link that needs only a contract can start against the fake hub.
- **GN6-3** Chapter 7: `red68.py`'s can-fail check is a text test on each then clause. A then clause that sounds
  positive can still hold when SE does nothing. AT1.3 with the can-fail mode is the real check.
- **GN6-4** Chapter 8: 6.5 step 3 removes only 6.6 sentences that a story checks in full. A package sentence that a
  story also checks in full is tested twice. Check this in the V&V trace.
- **GN6-5** Retro: the trivial trial (DEC-U32). Look at what the 27 marked packages sent back.
- **GN6-6** Carried: GN4-4, GN4-5, GN5-5, GN5-6 and GN5-7, with their states once G6-7 lists them.

## Passes when

| Passes when | Verdict |
|---|---|
| Every step above has its inputs and its outputs | Partly: 6.7, 6.8 and 6.9 partial (G6-1, G6-2, G6-7). |
| Each story row has its usage and expected result, and runs through the runner (tool) | Usage: met, 76 of 77 rows (one row needs none). The tool skips Story 12 (G6-9). The runner: met by the plan only (AT1.2, AT1.3). |
| The consistency check ran, tools first; each finding fed forward or with its reason | Met (T7). |
| Each message type has one owner, a version and examples; both sides agree; no contract past the hub (tool) | Met. CUE checks every example; four seeded faults failed. |
| Each package names its element, its files, what it serves and its contracts | Met. Offered names on 48 cards; used contracts per package in `verification.md`. The tool accepts empty lists (G6-10). |
| Each verification sentence at one level (tool) | Met (GN6-4). |
| Each package in the plan with its stream and reviewer; each integration test has a green point; the person blessed the plan | Streams and reviewers: met. Integration green points: met. Story green points: too early (G6-1). Bless: covers AT1.1 to AT1.5 and SP11 (DEC-U36). The rewritten tests and this gate's fixes are open (G6-8, GQ6-1). |
| Every test is red for the right reason (tool) | Met in concept form for 52 tests. Contract tests not covered (G6-2). |
| Every note has a disposition (F61.g); trace, cases, RAID, reuse and plan exit 0 (tools) | Tools: met; RAID by my own check (G6-11). Notes are private (C62-1); I cannot check them. |

## Round by round

### Round 1: understandable and in form

Explained back: 6.1 wrote a usage block with expect lines under each story row; these are the acceptance tests. 6.2
ran the tools and a fresh reader; 25 findings were disposed. 6.3 wrote 57 contracts in CUE, with ports and wiring,
and generated 558 contract tests. 6.4 cut 236 packages in 85 groups; 27 are trivial. 6.5 placed 252 sentences, 37
of them for 6.6. 6.6 wrote 37 integration tests, and a reader fixed 29 gaps. 6.7 put the packages in six streams
with 52 green points. 6.8 checked in concept form that each test is red for its reason.

The work can be understood from what is written. Facts out of step: the usage counts (G6-9), the sentence counts
(T5), the contract test count (T6), and the chapter numbers of streams (G6-5).

### Round 2: verify

Open points of Gate 5:

| Point | Stated state | My check |
|---|---|---|
| Git inside SE against one kept Git process | SP10 | Carried; SP10 brings back the slow disk (G6-12). |
| Measure the test cache and Vale on a managed machine, split Q2 (R22) | SP11 | Carried. |
| The pre-push hook reuses the merge verdict (R22 fallback) | PS3.3 | PS3.3 asks the checks' verdict. It does not say it reuses the verdict for the same tree. CK1.2's contract does (`checks/verdict`). Ok. |
| GN5-1 to GN5-7 | Not listed | Not listed (G6-7). GN5-1 is closed by DEC25 and CK3. GN5-2 is closed by R63-4. GN5-3 is open. |

The Passes-when lines are in the table above.

### Round 3: validate

The chapter answers its question: what crosses each interface, what to build, in which order, and how each part is
checked. The outside comes first: the contracts take their command and page examples from the story lines, and a
tool checks that each story command reaches a name. The split of human and mechanical review (DEC-U34) is sound.
The person judges the stories and requirements; CUE and the generated tests judge the rest.

What is wrong or missing: the story green points (G6-1), the contract tests in 6.8 (G6-2), the trivial rule's gaps
(G6-3), the process content's source (G6-4), and the old chapter numbers (G6-5). Assumption to log: a local ACP run
works as the cloud spike did (GN5-3, G6-7).

### Round 4: goals and traces

| Goal | Met by |
|---|---|
| The outside written first; the inside meets it; simple APIs | Met: 6.1 usage, 77 rows; `contracts63.py` ties each story command and page action to a name. |
| Each interface decided once, before the cut | Met: 57 contracts, one responder or writer each, checked before `cut64.py` runs. |
| Each check once, at the lowest level | Met: `verify65.py` places each sentence once (GN6-4). |
| A plan workers follow without waiting | Partly. Ready packages and green points exist. Story green points are early (G6-1). Hand-offs are packages, not contracts (G6-13). |

Traces: the trace tool reaches every requirement; every 5.4 decision and every standard name has a package. F58
traces to the wrong chapters (G6-5).

### Round 5: red team

- A worker builds WQ7.5 as written. SE then refuses streams in chapter 7, where they run (G6-5).
- Story 3.1's test runs at round 37 and fails on the status bar, the guards and the components. The progress map
  shows a story red after its green point (G6-1).
- A contract test that passes against an empty element is never seen, because no red run covers it (G6-2).
- PS1.3 ports five old steps and merges with no person's review, because it is trivial (G6-3, G6-4).
- TL2.1 changes the message that reminds the person to tell the others on a call, and no person sees it (G6-3).
- The first local ACP run fails, and the plan has no spike that would have found it first (G6-7).
- A later edit breaks Story 12's usage; `usage61.py` stays green (G6-9).

Kill criterion for this chapter: chapter 6 has failed if chapter 7 must change a contract to build a package, or if
a green point's test fails at its green point because a need was missing.

### Round 6: steelman the opposite

The strongest case against this chapter is that it plans too much before it builds. 236 packages, 558 contract
tests and 52 green points are fixed before one line of code. The Last Planner System, cited by the chapter, plans
in detail only near the work. Contracts written before any element runs may be wrong in ways only code shows.

A fair rebuttal exists, and the chapter makes most of it. Cards are prepared, not designed (DEC-U30). Findings move
forward into later packages (F57.e). The contracts are checked by CUE now, so a wrong one fails early. The plan is
an order, not a calendar. What the rebuttal lacks is a rule for a contract that chapter 7 finds wrong. 7.4 routes it
as a change request to chapter 6, which is the right path, but it stops the streams that hand off through it.

### Round 7: rating

In the findings table. No finding is H, and none is M with difficulty H. Eight findings are M with difficulty L.
Five are L. G6-1, G6-2 and G6-7 count under F61.i as partial outputs.

### Round 8: verdict

For the person. Proposed: **Passed, once the listed fixes are made.** The listed fixes are G6-1, G6-2 and G6-7
(partial outputs), and G6-3 to G6-6 (cheap, and each changes what a worker builds). Then the person confirms that
the bless covers the rewritten tests and the fixes (GQ6-1, G6-8). G6-9 to G6-13 are carried as open points. The trivial findings go to the integrator.
