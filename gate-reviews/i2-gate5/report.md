# Gate 5, iteration 2: review report

Reviewer: a fresh agent. I read `preparation.md`, the exported boards (`board-export/`), `ch5/i2/` (5.1 to 5.6),
`changes/CR-16.md`, `gate-reviews/i2-gate4/` (report and answers) and `ch4/i2/v2/model.json`, on branch
`concept-research` (50dbf91b). Target: the chosen line W, its decision records, its elements and their fit.

The step model tables (SIPOC) of chapter 5 are not in `board-export/work.md`, although the preparation says so. The
only copy I found is `ch5/method5.md`, an older export. I checked against it and against the current board step text
(G5-15).

Prefixes: **G5-** findings, **GQ5-** questions for the person, **GN5-** notes for later chapters.
Ratings: impact and difficulty, H, M or L. Blocking is impact H, or impact M with difficulty H.

## Bottom line

**Proposed verdict: Failed under F61.i, with a small repair.** No finding is blocking by its rating. But four step
outputs are missing or partial, and F61.i fails a gate on any of them:

- **5.2 (G5-1, G5-2):** the guessed marks that flip the winner were not spiked, and no skip reason is written. The
  spike record does not say which mark or veto it changed.
- **5.5 (G5-3):** no element DSM and no interface list per element pair exist for the chosen structure.
- **5.1 (G5-4):** in 7 of 47 records, a losing option has a false reason, or an option that W took is listed as lost.

A fifth item depends on the person (GQ5-1): 38 of the 47 decision records have no entry in the RAID register.

The repair is a few hours of writing and one re-run of the matrix. Then a gate on the changed parts only.

The architecture itself is sound in most parts. The records are thorough, the decision DSM is checked, the budgets
add up, and the walk is honest. Three points need the person's attention more than the rest:

- **G5-6:** the matrix does not compute the declared W. The W column is stale on two facets, and the counter-scoring
  that favours W saw the person's reasons.
- **G5-9:** the bless lives in an issue body that agents also write, under the person's GitHub identity.
- **G5-10:** W leans on ACP everywhere, and its fallback has the same terms risk.

## Every step has every output its step model names (F61.i)

| Step | Output (step model in `ch5/method5.md`) | Found | Verdict |
|---|---|---|---|
| 5.1 | Facet matrices, every option against the datum's, with reasons | `facets/g1` to `g5` | Ok |
| 5.1 | The optimal line, with close facets, ties and conflicts | `optimal.md`; `5.1-pugh.md` | Ok (T1) |
| 5.1 | Decision note: line matrix, verdict, sensitivity, weak spots, checklist | `5.1-pugh.md` | Present; W column stale (G5-6) |
| 5.1 | Each losing option with its reason | `records.md`, "Rejected" | **Partial (G5-4)** |
| 5.1 | Close calls and feasibility doubts for 5.2 | `5.1-pugh.md` | Ok; none listed for W (T6) |
| 5.2 | One record per spike: claim, prediction, refutation, budget, result, **the mark or veto it changed** | `spikes/acp.md` | **Partial (G5-2)** |
| 5.2 | Changed marks and vetoes in the 5.1 matrix | No facet or line file cites the spike; only W's efficiency text does | **Partial (G5-2)** |
| 5.2 | RAID assumptions confirmed or refuted | R19 | Ok |
| 5.2 | What the spike taught | `acp.md`, "Result" | Ok |
| 5.2 | Skip reason for flip marks not spiked (skip rule: "Record why") | None; the preparation says so | **Missing (G5-1)** |
| 5.3 | The declared winner, its line through the box | `decisions.md` | Ok, but changed again in 5.4 (G5-6) |
| 5.3 | Combinations, each kept, dropped or flagged, with its reason | `synergy-review.json`: 60, 19, 8 | Ok (T5) |
| 5.3 | Findings for chapters 3 and 4, recorded in the RAID register | Dispositions in the preparation; no RAID entries; no change request | Partial (G5-8) |
| 5.4 | Decision entries in the RAID register, with all fields | 47 in `records.md`; 9 in the register (DEC18 to DEC26) | **Depends on GQ5-1 (G5-5)** |
| 5.5 | Elements with their black boxes | `elements/blackboxes.md`, 10 elements and 5 side tools | Ok (T3, T4) |
| 5.5 | The allocation (DMM) and the element DSM, derived | `dmm.json`, `chosen.json`; the decision DSM. The flow DSM in `elements.md` is for superseded candidates | **Partial (G5-3)** |
| 5.5 | The interfaces: each element pair that a flow crosses | Message types per element only; no pair list | **Missing (G5-3)** |
| 5.5 | The numbers per element, each move with its driver | `dl-results.md`, `moves.json`, `elements.md` | Ok |
| 5.6 | The trace, every requirement reached | `fit/trace.md`: 0 not reached | Ok; coarse (G5-13) |
| 5.6 | Budgets per element | `fit/budgets.md`; I re-added all five | Ok |
| 5.6 | The walk, each scenario with its verdict and carrying decision | `fit/walk.md` | Ok (T2) |
| 5.6 | RAID risks and issues | R5, R6, R10, R12, R14, R15, R20, R21, A19 | Ok; register stale (G5-12) |
| 5.6 | Fitness test candidates | `walk.md`, 15 | Ok |
| 5.7 | Passes when, each with its evidence | `preparation.md` | Ok; some states wrong (round 2) |

## Findings

| ID | Finding | Where | Impact | Difficulty | Proposed fix |
|---|---|---|---|---|---|
| G5-1 | **The flip marks were not spiked, and no skip reason is written.** The sensitivity lists 13 one-step marks that flip or tie W against O. Most are guessed. The 5.2 skip rule says "Record why". The preparation proposes a reason but does not record it. | `5.1-pugh.md`, "One-step marks"; preparation | M | L | Write the skip reason in the spike file or the Pugh note. The person confirms it (GQ5-2). |
| G5-2 | **The spike record does not close the loop to 5.1.** It has claim, prediction, refutation, budget and result. It does not name the mark or veto it changed. Prediction 5 (overhead under 20 %) was refuted, but no facet mark of 3c changed, and no file says "no change, because". | `spikes/acp.md`; `facets/g1-agent-binding.json` | L | L | Add "Back to 5.1": each mark changed or kept, with the reason, and "no veto". |
| G5-3 | **No element DSM and no interface list for the chosen structure.** `elements.md` computes a flow DSM for 7 to 9 element candidates and is marked superseded. For the chosen 15 parts, `blackboxes.md` gives message types per element and "Depends on". It does not say which types cross between which pair. Pages and Work queue both list "item", but no pair entry says whether a flow joins them. | `elements/elements.md`, `blackboxes.md`, `chosen.json` | M | L | Derive the element-by-element table from `model.json` and `chosen.json`: per pair, the message types that cross. Add it to `blackboxes.md`. |
| G5-4 | **Losing options with false reasons.** In 4 records, a rejected option scored more than the choice: 4a R4.40 (6 against 2), 9a L3 (12 against 9), 10a N5 (4 against 1), 7f F2 (3 against 0). Yet each reason says "no mark below what exists; lost on points". The real reason is in "Why". In 3 records, an option that W also took is listed as rejected: 6d R6.35, 10e A3, 4e R4.23 ("both"). A later reader asks "why not X" and gets a wrong answer. | `records.md`; `records54.py` | M | L | Fill "Rejected" from the person's reason where the person overrode the engine. Remove the taken options from "Rejected". |
| G5-5 | **Most decision records have no RAID entry.** The board step 5.4 says "one per architectural decision, in the RAID register". The register holds 9 (DEC18 to DEC26, those with a tripwire). The other 38 live only in `records.md`. | Board 5.4; RAID register | M | L | The person rules (GQ5-1). Either `records.md` is the decision part of the register, and the RAID card says so, or each record gets a register line. |
| G5-6 | **The matrix does not compute the declared W.** (a) The W column was marked before two changes: 9a became L2 (serial landing) in 5.4, and 4d became jj. The marks still cite "Merge train (9a L3)" and "Undo is a forward commit". (b) The matrix suggests O (30 against 28); random weights give O 85 %. (c) The counter-scoring (W 33, O 21) gave the scorer W as "the person's decisions" with their notes, and O as names only. Step 3 forbids the person's preferences. (d) The weight changes that make W win include setting a weight to 0. Step 10 calls such changes "strange". | `5.1-pugh.md`; `scoring/BRIEF-W-vs-O.md`; `decisions.md` | M | L | Re-mark the W column as decided, with a fresh agent that gets W and O at the same detail and no notes. Re-run the engine. In the note, say in one paragraph why W stands over the computed winner. For example: W is O with its infeasible cells repaired (2d O22, 3e for Copilot). |
| G5-7 | **The Simplicity criterion was added after the facet marks and is derived from W's picks.** Its source is "the decided line chose the simpler option in 7 facets", and its requirements are "none of its own". Chapter 4 fixed the weights before the candidates, and each criterion traces to a requirement. The checklist line "Fair criteria" passes although it states this. | `ch4/i2/criteria-pairwise.md`, row 12; Pugh checklist | M | L | Record it as a change to 4.2 with its requirement (for example R2 or Q17). Or keep it as a sensitivity column outside the totals. Correct the checklist answer. |
| G5-8 | **Changes to chapters 3 and 4 made inside chapter 5 have no change request.** IF6, F4, F44.c, C1, F11.a, F11.d, F64, DEC11 and DEC14 were reworded in 5.1 to 5.4. The 4.2 criteria gained Simplicity. F37 asks for a change request, suspects and a delta review. Only CR-16 exists, for the 5.6 outcomes. | Chapter 3 rows; `decisions.md` ("reworded"); `changes/` | M | L | Write one change request for these changes, list the suspects, and let this gate count as their delta review. The glossary line "Integrator, worker: see C1" is one suspect (T9). |
| G5-9 | **The bless record lives where agents write.** DEC-9d puts each package's design input, output and blesses in its issue body. Workers write their output into the same body, with the person's GitHub token. A dispatcher on another machine cannot tell a page bless from an edited line. DEC22's tripwire covers only an agent pressing the page button. | `records.md` DEC-9d, DEC-7c; IF6.b; Q9.b | M | M | Keep the bless out of the field agents write: for example, a commit or label that only SE's page path makes, checked against the log. Or state the threat model (GQ5-3) and accept the risk in RAID. |
| G5-10 | **W leans on ACP everywhere, and the fallback shares the risk.** DEC-3c is "the largest enabler" (P 2, I 5). DEC-3e, DEC-10a and the start port build on it. Its fallback is "SE drives the agent through its SDK". But R19 says Anthropic's terms ask SDK products to use API keys, and the adapter is built on that SDK. A local run is untested, and project threads wait on an open sign-in bug. | `records.md` DEC-3c; R19; DEC19; `spikes/acp.md` | M | L | Name a fallback outside the SDK: the headless command line through the start port, or "the agent calls SE", as R19 does. Name what DEC-3e and DEC-10a then do. Align the ratings of R19 and DEC19. |
| G5-11 | **Two sources for the project state.** The 5.3 flag "9d issues against 4a derived state" recommended that the derived state wins. The disposition does not say which wins. F4.f now derives the state "from the repository and the plan's issues". After a crash, a hand push or a colleague's work they can differ. | `synergy-review.json`; preparation, flags; F4.f | M | L | Decide the rule: which source wins on a difference, and who repairs the other. Write it in DEC-9d. |
| G5-12 | **The RAID register is stale and contradicts itself.** Iteration 1's DEC2 to DEC9 stay. DEC2 picks APM, which DEC-3a rejects. DEC5 picks harness subagents; DEC11 says "never as sub-agents". DEC9 picks Copilot OpenTelemetry; DEC23 picks the ACP stream. A7, A13 and A14 assume iteration 1's design. Closed and merged entries stay. The heat map shows them and misses DEC18 to DEC28, R19, R20 and R21. The Timing budgets card cites DEC2. | `work.md`, RAID register; Methods, Timing budgets | M | L | Apply the "every register" rule: close or replace each iteration 1 entry, remove closed ones from the heat map, add the missing ones. Move the K1.12 citation to its iteration 2 source. |
| G5-13 | **The trace is too coarse to give each element its case.** It maps a requirement to every element that realizes one of its functions. Q19.b and F4.e (undo) reach Items and Work queue, not Undo, although the walk rests Q19.b on jj. F22 (retro) reaches Agent binding, Learn and Log equally. So `cases.md` says six elements carry nothing alone. No element has a value proposition. The Passes-when line asks for both. | `fit/trace.md`, `fit/cases.md`; Passes when | M | L | Trace through the facets as well: requirement, function, facet, element. Then rerun `cases56.py`. Add one line of value per element, or drop that part of the Passes-when line. |
| G5-14 | **The hub-less line was not marked.** The Gate 4 answers say "its first graft to try is a line without a hub". The 5.3 search did not try it. W itself now uses the hub little. Git's push is the lock, GitHub holds the plan, pages fall back to files, and the logic is one Go binary. | Gate 4 answers, GQ4-2; preparation | M | L | Mark one column "W without the hub" (Go interfaces with stand-ins) by a fresh agent, or the person drops the graft with a reason (GQ5-4). |
| G5-15 | **The chapter 5 step models are not in the export.** The preparation says they are in `work.md`. They are only in `ch5/method5.md`, an older export. It differs from the board in the 5.6 step (level by level) and in two Passes-when lines. Gate 4's GQ4-1 asked for the step models where a gate finds them. | `board-export/work.md`; `ch5/method5.md` | M | L | Export the current step model tables with the board, and remove or mark the old copy. |
| G5-16 | **Test selection exists only for Go.** DEC-8f binds "non-Go modules need their own selection". Row 8's question "non-Go projects: whole suite this iteration?" has no answer. The savings claimed for Q1 and the Q2 push budget rest on test selection. | `records.md` DEC-8f; `ch4/i2/open-questions.md`; F29 | L | M | The person answers the row 8 question. Chapter 6 names the selector per language, or Q2 states the project languages it covers. |
| G5-17 | **G4-4 is only half closed.** The row picks were scored. Whether Q21 states what or how was to be "taken up first in 5.1". Q21 still prescribes the warm index, a watcher and a hash reconcile. W then picked that index (R4.3) against the engine's pick (6 against 2). | Q21; preparation, open points | L | L | Restate Q21 as a time budget for reads and state queries, or record that the person keeps it as a design rule. |

## Trivial findings (for the integrator to fix; not for the person)

- **T1** `decisions.md` gives 2a's engine pick as "O1 (1)"; `optimal.md` gives "O12 (0), tie, datum".
- **T2** `walk.md` cites `alloc56.json`, which no longer exists (CR-16 removed direct allocations).
- **T3** `elements.md` names nine elements and "Packages"; `blackboxes.md` names ten and "Work queue". The preparation cites `elements.md` for the moves.
- **T4** Explain says "Depends on: no element", but Items and Settings list Explain among their users.
- **T5** `synergy-review.json` drops "9a L12 + 4d R4.26" because "W lands by the merge train" and undo is a forward commit. W now has L2 and jj.
- **T6** The Pugh note lists feasibility doubts for B, C, D, E and O, but none for W. W shares O's 3c and 2b doubts.
- **T7** The checklist answer "Fair criteria" passes while it says Simplicity came after the marks (see G5-7).
- **T8** The 4.1 design rule for C12 says "no function knows which project it runs in". C12 says less, and F13 needs the foreign mode. The walk cited the rule against Q3.b.
- **T9** The glossary says "Integrator, worker: see C1"; C1 has no integrator now.
- **T10** The Q11 design rule in the 4.1 model cites DEC28, a 5.5 decision. A chapter 4 item now names a later source.
- **T11** GN4-2: the Pugh note does not state the Efficiency proxy and its limits in one place, as 4.2 says it will.

## Questions for the person

- **GQ5-1** Is `records.md` the decision part of the RAID register, or must each architectural decision have its own register entry? Under F61.i, G5-5 turns on it.
- **GQ5-2** Do you accept the author's skip reason for the flip marks? It says: W and O differ only where you decided, with a reason. Efficiency needs the benchmark (I1).
- **GQ5-3** How strong must "only a person" be against an agent with your GitHub token: against a careless agent, or against one that tries? G5-9 turns on it.
- **GQ5-4** Do you drop the hub-less graft (GQ4-2) with a reason, or shall one column "W without the hub" be marked?
- **GQ5-5** You set Q1 to "addressed, no risk" while no instrument measures it (I1), and you closed R9. Is R1 the entry that carries the bet's risk from now on?

## Notes for later chapters (do not count in this verdict)

- **GN5-1** Chapter 6: a test selector per project language, or a stated scope for Q2 (G5-16).
- **GN5-2** Chapter 6: the name and grouping of Work queue stay an open point (`blackboxes.md`).
- **GN5-3** Chapter 6 or 8: run ACP locally and in a project thread; check whether Copilot's hooks fire under `--acp`.
- **GN5-4** GN4-1 carried: most of the 14 row questions are answered by W's records (3c, 4b, 2b, A20, 10c, 9c). Open: uncommitted edits as changed inputs; the lock file under F4.f; non-Go suites; a container engine for benchmark runs; an effort unit per harness.
- **GN5-5** Chapter 7: 15 fitness test candidates; Q12 waits on D1 and DEC15.
- **GN5-6** Retro: the ad hoc scripts listed in the preparation (F22.i, F54.e).
- **GN5-7** Retro: Gate 4's kill criterion said 5.1 must add no option outside the box. W's 3e "ACP session stream" is new, a combination with 3c. Record whether the box missed it.
- **GN4-4** (Gate 3 notes) and **GN4-5** (Copilot seams) stay carried.

## Round by round

### Round 1: understandable and in form

Explained back: 5.1 marked every option of 47 facets against old SE on the hub. The engine picked the best per facet
(line O). The person walked every facet and decided line W: O with seven changes and some combinations. 5.2 spiked ACP and found it
works in a cloud box, at about 1 s more per turn. 5.3 tried 87 combinations against W. 5.4 wrote 47 records. 5.5 cut
W into ten elements in four layers, plus five side tools, scored by change impact. 5.6 traced 240 requirement units,
split five time budgets, and walked 20 quality scenarios.

The work can be understood from what is written. Facts said more than once and out of step: W's line (`decisions.md`,
the Pugh W column, `synergy-review.json`, `records.md`; G5-6, T5), the element count (T3), and the decisions in the
RAID register against the records (G5-12).

### Round 2: verify

Open points of Gate 4:

| Point | Stated state | My check |
|---|---|---|
| G4-4 | Closed | Half closed: the Q21 part is not taken up (G5-17). |
| G4-5 | Closed | Closed for the page act (DEC-7c, DEC22). The stored record of a bless is open (G5-9). |
| G4-10 | Closed | Closed: ports per element (DEC28); Checks runs tests, the start port starts agents. |
| GQ4-2 | Not done | Correct. Not done, and no disposition (G5-14). |
| GQ4-3 | Closed | Closed: D scored 9 with its doubts. |
| R2-1 | Closed | Closed with G4-5, same limit as G5-9. |
| GN4-1 | Not traced | Correct; most items are answered in fact (GN5-4). |
| GN4-2 | Not written | Correct (T11). |
| GN4-3 | Closed | Closed. |
| GN4-4, GN4-5 | Carried | Carried. |

| Passes when | Verdict |
|---|---|
| Every step has its outputs | Not met: G5-1 to G5-4; G5-5 per GQ5-1. |
| Flip marks and feasibility doubts spiked, or a skip reason | Doubt of 3c: met. Flip marks: not met (G5-1). |
| The matrix computes the winner against today | The matrix runs against A. It computes O, and a stale W (G5-6). |
| The combination search in the box, each with its result | Met: 87, each with "because". Stale in places (T5). |
| Each decision has a record with rejected options and requirement | Records: met. Rejected reasons: partly false (G5-4). "Forced by" mostly names a criterion, not a requirement; that traces through 4.2, except Simplicity (G5-7). |
| Function on an element, interfaces, drivers, a case per element | Functions and drivers: met. Interfaces per pair: missing (G5-3). Cases: partly (G5-13). |
| Every requirement reached; budgets add up | Met. I re-added all five budgets with their margins. |
| Each scenario has a fresh agent's verdict; at risk is a RAID risk; unaddressed an issue | Met for the walk. Q1, Q5 and Q20 now carry the person's verdict, not a fresh agent's (GQ5-5). |

### Round 3: validate

The chapter answers its question: which architecture, and does it fit every requirement. W is a sound line. It keeps
the strong parts of O and repairs O's weak cells: Git notes that colleagues and the cloud proxy cannot use, a model
proxy with no route for Copilot, a time-boxed override that changes by itself. It also drops two moving parts (a
merge train and a standing integrator) that the worker cap does not need.

What is missing or wrong: the Pugh note does not show this case for W (G5-6); the RAID register still holds the
iteration 1 architecture (G5-12); the bless record (G5-9) and the state rule (G5-11) are open. The spike checked
ACP in a cloud box, and the adapter and the Copilot documentation are current. Assumptions to log: the ACP terms
fallback (G5-10) and the threat model behind DEC22 (GQ5-3).

### Round 4: goals and traces

| Goal | Met by |
|---|---|
| A choice anyone can check | Partly. The engine, seeds and marks are reproducible. The declared W is not the column the engine scored (G5-6). |
| Better than today, or keep today | Met. Every line beats A; W scores 28 against 0. |
| Close calls rest on evidence | Partly. Each close facet has the person's reason. Flip marks are guessed and not spiked (G5-1). The 3c doubt was spiked. |
| Every requirement has a home; each decision recorded once | Home: met (trace, 0 left), coarse (G5-13). Once: not met; DEC2 to DEC9 and the 5.4 records state different decisions for the same parts (G5-12). |

The value propositions reach the structure through the criteria and the trace. Efficiency is the weakest: its marks
are guessed, and its scenario Q1 was set to addressed without an instrument (GQ5-5). Traces point the right way,
except the Q11 rule (T10).

### Round 5: red team

- An agent that writes a package's output into the issue body can also change the bless line in it, under the
  person's identity (G5-9).
- If Anthropic enforces API keys for SDK products, DEC-3c and its fallback fail together. Then DEC-3e and DEC-10a
  lose their source (G5-10).
- A hand push, a crash or a colleague's work makes the issues and the repository disagree. Nothing says which wins
  (G5-11).
- A Python project gets no test selection. The push then runs the whole suite, and the Q2 budget does not cover it
  (G5-16).
- Notes as tagged lines in the stream miss every platform-started session, where no ACP stream exists. The 5.3 flag
  names this; DEC-10a's fallback (an SE note tool) must be the path there, not only a fallback.
- The Pugh note can be read as "the matrix chose W". It did not (G5-6).

Kill criterion for this chapter: chapter 5 has failed if chapter 6 must move a decision to another element to design
it, or if the first local ACP run fails and no named fallback keeps the observation and the notes.

### Round 6: steelman the opposite

The strongest case against W is the matrix's own winner, O. O leads on the line matrix and in 85 % of random weight
draws. W's lead comes from a second scoring that saw the person's notes, and from Simplicity, a criterion added
after the marks. A fair rebuttal exists: O carries cells that cannot work for colleagues or Copilot. But the note
does not make it.

The second case is W without the hub. W already lands by Git's push, plans in GitHub issues, and serves pages as
files. Inside one Go binary, the hub's message types could be Go interfaces with stand-ins, which keeps the CR-15
discipline. That removes a daemon per machine, the hub client in every hook, and 10 s of contract kit. DEC17 kept
the hub for other machines and other languages; in W, GitHub carries the cross-machine work. One column by a fresh
agent would settle it (G5-14).

### Round 7: rating

In the findings table. No finding is H, and none is M with difficulty H. G5-9 is M with difficulty M. G5-1 to G5-4
count under F61.i whatever their rating, because they are missing or partial outputs. G5-5 joins them if GQ5-1 is
answered "own entries".

### Round 8: verdict

For the person. Proposed: **Failed (F61.i)**, on G5-1 to G5-4, and G5-5 if GQ5-1 asks for own entries. The repair:
write the skip reason, close the spike's loop to 5.1, derive the element DSM and the interface pairs, and correct
the rejected reasons. Then a new preparation and a gate on the changed parts. If the person reads these as gaps in
form only, **Passed, once G5-1 to G5-4 are fixed** is the fair verdict. In both cases, G5-6 to G5-17 are carried
as open points, and G5-6, G5-8 and G5-12 should be fixed before chapter 6 starts. The trivial findings go to the
integrator.
