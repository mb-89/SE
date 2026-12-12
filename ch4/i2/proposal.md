# Chapter 4, iteration 2: steps 4.1 and 4.2 (proposal)

## Summary

- **4.1** gives 48 functions on 85 typed flows, in 15 clusters. The checks pass: every flow has a producer and a
  consumer, every function gives a new output, every F requirement in force has a function, and no function names a
  technology. The cluster DSM is close to one-way: settings and findings are the only hubs.
- **4.2** proposes 11 criteria: the 7 value propositions and 4 requirement groups. The order and the weights are
  yours. A proposed order is below; change any pair.
- Chapter 3 gaps found: none by flow closure. Two shared stores (the project repository and the installation) are
  read or written by 27 and 15 functions. They are buses, not clusters, and become interfaces in 5.5.

## 4.1 Function structure

**Black box.** SE takes the person's words, commands, blesses and yes or no, the agent's actions and session events,
packages and releases, colleagues' files, a benchmark suite and call audio. It gives back answers, findings, verdicts,
pages, files for colleagues, a pushed project and a release.

**Clusters** (the rows of the 4.4 box). The derived DSM gives 30 small groups, since most flows end outside SE. I
merged them by judgment into 15; each merge joins functions that share a flow or one subject.

| Cluster | Functions | Box row or fixed block |
|---|---|---|
| K1 Install and life cycle | install, move version, self-test, remove, build side tool | Row |
| K2 Session binding | identify the agent, command line, correct tool input | Row |
| K3 Project state | create project, derive state, record work, recover work | Row |
| K4 Step resolution | detect mode, read house rules, propose next action, resolve step | Row |
| K5 Settings and explain | change settings, resolve settings, explain | Row |
| K6 Item model | check items, named values, render pages, read form answers | Row |
| K7 Checks and guards | report findings, check machinery, guard actions, check prose | Row |
| K8 Trace and tests | trace, select and run tests, late ideas, backlog | Row |
| K9 Inner loop | queue, take bless, land | Row |
| K10 Flow | cut packages, dispatch | Row |
| K11 Release | release | Row |
| K12 Learning | notes, field report, retro, build accepted tool, benchmark | Row |
| K13 Exchange with colleagues | export for review, bring back comments | Row |
| K14 Gates | review gate, export chapter | Fixed block: shipped process content (F61) |
| K15 Call listener | route call audio, map call to items | Fixed block: the existing tool (F60) |

**Cluster DSM** (flows from row to column; the two buses left out):

| from \ to | K1 | K2 | K3 | K4 | K5 | K6 | K7 | K8 | K9 | K10 | K11 | K12 | K13 | K14 | K15 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| K1 |  |  |  |  |  |  | 1 |  |  |  |  |  |  |  |  |
| K2 |  |  |  | 1 | 2 |  | 1 |  |  |  |  |  |  |  |  |
| K3 |  |  |  | 1 |  |  |  |  | 1 |  |  |  |  |  |  |
| K4 |  |  |  |  |  |  | 2 |  |  |  |  |  |  |  |  |
| K5 |  |  |  | 1 |  |  | 1 | 1 |  | 1 |  | 1 |  |  |  |
| K6 |  |  | 1 |  |  |  | 1 |  |  |  | 1 |  |  |  |  |
| K7 |  |  |  |  | 1 |  |  | 1 | 1 |  | 1 | 1 |  |  |  |
| K8 |  |  | 1 |  |  |  | 1 |  | 1 |  | 2 |  |  |  |  |
| K9 |  |  |  |  |  |  |  |  |  | 1 | 1 |  |  |  |  |
| K10 |  |  |  | 1 |  |  |  |  | 1 |  |  |  |  |  |  |
| K11 |  |  |  |  |  |  |  |  |  |  |  |  |  |  |  |
| K12 |  |  |  |  |  |  |  |  |  |  |  |  |  |  |  |
| K13 |  |  |  |  |  |  |  |  |  |  |  |  |  |  |  |
| K14 |  |  |  |  |  |  |  |  |  |  |  |  |  |  |  |
| K15 |  |  |  |  |  |  |  |  |  |  |  |  |  |  |  |

Read it this way: K5 (settings) and K7 (findings and verdicts) feed most rows; K11 to K15 only read the buses. So the
settings and the finding format are the two contracts every candidate must share.

**Renames:** 18 of 48 functions serve exactly one requirement. The rest join facets across requirements, so the skip
rule does not apply.

**Full tables:** [functions-table.md](functions-table.md) (each function with its flows and requirements, and each
flow with its type). Source: `functions.json`; checks and DSM: `step41.ts`, `clusters.py`.

## 4.2 Decision criteria

**Seed: the 7 value propositions**, each with the requirements that deliver it (from the Gate 3 preparation).

| Criterion | Requirements | Judged by |
|---|---|---|
| Efficiency | Q1, Q2, F55 | Tokens and the person's effort at equal quality, against a plain agent |
| Guidance | F7, F8, F13 | Corrections made twice; steps skipped without the person's word |
| Guardrails | F10, F26, F51, F15.c | Improper work that lands or reaches a release |
| Tools | F8.b, F22.d, F22.e, F33, C5, F62 | Tokens and time on boilerplate |
| Lean output | F31, F32, F37.d | Code and prose no requirement needs |
| Modularity | Q17, F11.h | Changes that span components; loaded parts not used |
| Without an agent | Q20, IF4.b, IF5, F59 | Steps a person cannot do without an agent |

**Fill: 4 requirement groups**, rated importance and difficulty (H, M, L) from the RAID register and the stories.

| Criterion | Requirements | Source, rating | Judged by |
|---|---|---|---|
| Two fronts | F56, F57, F58, Q18, Q19.a | UC14 to UC16; A4 (P3, I4), DEP5. H, H: the iteration's core, never built | Blessed items per day; the person never waits on the build, the build never waits on the person |
| Stays in bounds | Q3, F13, F51 | UC6, UC8; R5, R8 (P3, I4). H, M | Writes outside the bounds that nobody asked for |
| Project state and recovery | F4, Q19, C13 | UC2; A14 (P3, I3). H, M | Work lost or redone after a crash, a compaction or a bad change |
| Version moves | F1.e, Q6 | UC1; R6 (P3, I4). H, M | Manual steps to move a project to another version |

Left out, with their ratings: harness reach (IF1, Q13, DEP4) M, M, since Copilot is backlogged; install on both
systems (Q12, C14, D1) M, M; colleagues' review (IF5, F59, A17, A18) M, M, mostly in "Without an agent"; test cost
(Q11, F29, R3, R4) M, H, mostly in Efficiency and Tools.

**Proposed order and weights** (two lines give three bands):

| Place | Criterion | Weight | Reason for the place |
|---|---|---|---|
| 1 | Efficiency | 3 | The bet; R1 is the top risk (P4, I5) |
| 2 | Guidance | 3 | Most of the steering; it carries the method |
| 3 | Two fronts | 3 | The iteration's goal |
| 4 | Guardrails | 3 | Keeps output in shape where guidance fails |
| 5 | Tools | 2 | Lowers cost, but serves Efficiency |
| 6 | Lean output | 2 | Shows in every output, cheap to check |
| 7 | Project state and recovery | 2 | Daily use, but options differ little |
| 8 | Stays in bounds | 2 | Rare, but costly when it fails |
| 9 | Modularity | 1 | Matters once several teams use SE |
| 10 | Version moves | 1 | Few projects yet |
| 11 | Without an agent | 1 | Needed, but few people work without an agent today |

No single requirement is scored alone: 5.6 checks the winner against every requirement.
