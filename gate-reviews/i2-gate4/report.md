# Gate 4, iteration 2: review report

Reviewer: a fresh agent. Read `preparation.md`, `work.md` (main board), `method.md` (Methods page), `board-export/`,
and `ch4/i2/` (v2, criteria, rows, box, cards) on branch `claude/project-thread-8sz7a6` (813a5397). For the step
models I read both the step text on the chapter 4 board and the step model tables (SIPOC) in `ch4/chapter4.md`, which
the 4.3 brief names as "the step model you follow". Target: the candidate set (the box and lines A to E), never a
winner.

Prefixes: **G4-** findings, **GQ4-** questions for the person, **GN4-** notes for later chapters.
Ratings: impact and difficulty, H, M or L. Blocking is impact H, or impact M with difficulty H.

## Bottom line

**Proposed verdict: Failed under F61.i, with a small repair.** Two steps lack part of the output that their step
model names. The fix takes about an hour, followed by a new preparation and a gate on only the changed parts:

- **4.2 (G4-1):** the criteria have no definition and no "how judged" line. The 4.2 step model asks for both, and
  iteration 1 had both (`ch4/criteria.json`). Without them, 5.1 cannot score Efficiency, the top criterion, before
  the benchmark exists.
- **4.1 (G4-2):** the box rows are grouped by subject, not taken from clustering the DSM, as the step text says
  ("its clusters are the rows of 4.4"). The step model's "gaps" and "renames count" outputs are not written.

If the person reads the board's step text as the whole step model, only G4-2 stands against F61.i. Then **Passed,
once G4-1 and G4-2 are fixed** is the fair verdict (GQ4-1).

Everything else is complete and strong. 4.3 is the best-evidenced step so far: every finder ran in every open row,
there are 25 probes, every option has a dated source, and the coverage table is checkable. No other finding blocks.
The findings that most affect the candidate set are **G4-3** (the hub fixed block is undefined, and one exclusion
rests on that), **G4-4** (Q21 and the person's row picks set the favourite before 5.1) and **G4-5** (no line has a
proof that an act comes from a person that holds against an agent trying to get around it).

## Every step has every output its step model names (F61.i)

| Step | Output (board text; SIPOC in `ch4/chapter4.md`) | Found | Verdict |
|---|---|---|---|
| Kickoff | Goals | Board | Ok |
| 4.1 | Functions as transformations of typed flows | `v2/model.py`, 21 functions, 15 message types | Ok |
| 4.1 | Each function serves an F requirement; each F has a function | `model.py`: "F without function: []" (F47 clipped) | Ok |
| 4.1 | Function DSM, derived | `v2/dsm-rows.md` (derived from the joins) | Ok |
| 4.1 | **Its clusters = the rows of 4.4** | Rows are grouped by subject; `dsm-rows.md` says so | **Partial (G4-2)** |
| 4.1 | SIPOC: gaps (missing or changed requirements); renames count | Not written in 4.1 (Q11.c and Q21 appear only in Gate 3's `answers.md`) | **Missing (G4-2)** |
| 4.2 | 7 VPs filled to 11 with rated groups; pairwise order; weights before candidates | Board card; `criteria-pairwise.md` | Ok (the table was written down later; see G4-9) |
| 4.2 | **SIPOC: criteria table with definition, how judged, ratings** | Name, requirements and weight only | **Partial (G4-1)** |
| 4.2 | Order with a reason per place; groups left out; findings | Close calls cover every adjacent pair; 4 groups left out with ratings; strict order | Ok |
| 4.3 | Per row: every finder runs or is skipped with a reason | `step-4.3-4.4.md` coverage; `rows/row-*.md` section 3; one probe skipped with a reason (row 7) | Ok |
| 4.3 | Option list: name, what, source, flow types, evidence; pruned with reason | All eight row files, columns present | Ok (counts: T1) |
| 4.3 | Fixed blocks (rows 1, 5, S1) | Skip reason: "decided by the person" | Ok as a reason; see GQ4-2 |
| 4.4 | Box, one row per cluster, fixed blocks | `box/box.json`, `box.png` | Ok |
| 4.4 | Excluded pairs with reasons | 8, each with a reason | Present; 7 of 8 are not pairs of cells (G4-7) |
| 4.4 | Candidates: how it works, seams, leans on, feasibility | 5 cards | Ok; doubts missing in some cards (G4-5, G4-6) |
| 4.4 | Options no line uses | `box/unused.txt`, 41 | Ok |
| 4.4 | New RAID assumptions | A20 to A23, DEC17 | Ok; A20 and A21 are flawed (G4-6, G4-3) |
| 4.5 | Preparation, pruning, exports | `gate-reviews/i2-gate4/` | Ok; one false "Ok" (G4-7: "checked by script") |

## Findings

| ID | Finding | Where | Impact | Difficulty | Proposed fix |
|---|---|---|---|---|---|
| G4-1 | **The 4.2 criteria have no definition, no "how judged" and no rating for the 7 VP criteria.** The 4.2 step model's output is "criteria table: name, definition, how judged, source, requirement ids, ratings, weight", and iteration 1 filled it (`ch4/criteria.json`). In iteration 2, 5.1 would score 5 lines on 11 bare labels. Efficiency (weight 3, Q1, Q2, F55) cannot be judged by benchmark before one is built (GQ3 of Gate 3), so "how judged" must name the proxy 5.1 uses instead. | Board card 4.2; `criteria-pairwise.md` | M | L | Add two columns per criterion: definition, and how judged before the benchmark exists. Add the I and difficulty ratings for the 7 VPs as well, or say that VPs are not rated. |
| G4-2 | **The rows are not the DSM's clusters, and two 4.1 outputs are missing.** The step says the DSM's clusters are the rows of 4.4. `dsm-rows.md` says the rows are grouped by subject, and 113 of 125 joins cross rows. My check: on the narrow message types (without request, answer, item, settings, finding, log), 17 of the 20 functions form one hub-and-spoke component around D2, C1 and `package`. D4, D6 and C5 have no narrow tie at all, so D6 sits in row 10 only by subject. With a hub, clustering tells nothing, and grouping by subject is defensible. But it is a different method from the one the step states. The SIPOC outputs "gaps" and "renames count" (functions that only restate one requirement, such as C5 = F8.g and C12 = F15) are not written. | Board card 4.1; `v2/dsm-rows.md`; `ch4/chapter4.md` 4.1 | M | L | The person picks one of two: (a) change the 4.1 step text: with a hub, rows group functions by subject, and the derived DSM serves the 4.4 fit check; or (b) cluster and accept the result. Either way, write the gaps (Q11.c and Q21, with links) and the renames count. |
| G4-3 | **The hub fixed block has no card, and lines rest on different readings of it.** Row 3 excluded HTTP hooks because "the hub block says no TCP listener", but nothing in the repository or on the board says that. DEC17 keeps the hub because "parts can run on other machines, and other languages can connect", which needs a listener. A21 says "the hub runs while anyone works on the project, also for takers off the hub", which contradicts itself. Line C (claims and settings in the hub) leans on how far the hub reaches. The same holds for the RUNME block, less sharply. | `rows/row-3.md` P1 and Q1; DEC17; A21; line C | M | L | Write one card per fixed block: what it is, where it runs (in the process, one per machine, one per project), and whether it listens and on what. Then recheck the HTTP hook exclusion and restate A21. |
| G4-4 | **The favourite is set before 5.1.** (a) Q21, a late change after Gate 3 from the row 4 walk, makes the warm index (with a watcher and a hash reconcile) a "shall" for every line, and says how, not what. Lines A, C and E pick other cells in 4a "State from", and their cards do not say whether they keep a warm index. Row 4's search does not cite Q21. 4a and 6c also overlap: input hashes and the lock file appear in both. (b) The person's picks in rows 2, 3, 4 and 6 (`box-walk.md`) match line B almost cell for cell. The preparation calls the picks "preferences that 5.1 scores; not decisions", and `box-walk.md` heads its column "Chosen". If they are decisions, those sub-rows are fixed blocks and the box is smaller than it shows. If they are preferences, Q21 overtakes them. | Q21; box 4a, 6c; `box-walk.md`; preparation, Notes | M | L | The person says which they are. If decisions: record each as a DEC and make it a fixed block in every line. If preferences: restate Q21 as what (a time budget for a state query and a search), and add to each card whether the line has a warm index. Merge 4a and 6c, or split them cleanly ("where the out-of-date facts live" and "where reads are served from"). |
| G4-5 | **No line can prove that an act comes from a person against an agent that tries to get around it, and the cards do not say so.** F64 rests on telling a person's act from an agent's. B and E use a typed command caught before the model. That is the one probe that was skipped. In a child session (C1.d), the "user prompt" is written by the parent agent (row 7, C1), and Copilot's hook cannot block it. A uses a terminal command, but the agent markers are only hints, since any process can unset them (row 7, P3). C uses an act on an SE page with a token; where the page is a file, an agent with file access can read the token. D takes the harness's "ask" as the person's yes, but when SE drives the agent, SE itself answers the harness's permission requests. Row 7 asks the person (question 1) how strong "only a person" must be. | Row 7 C1, C3, C4, C7, P3; cards A to E | M | L | Each card states its proof of a person and its doubt under Feasibility. The person answers row 7's question 1 before 5.1, because that answer decides which lines can meet F64 at all. |
| G4-6 | **A20 cannot hold as written.** A skipped client hook logs nothing, so a `--no-verify` push is not a "logged override" (F51.d). F10.b finds a removed hook, but not a single push that skipped it. Lines B and E (tracked pre-push hook) therefore break F51.d on that path. A20's source names only candidate B. | A20; F51.d; F10.b; lines B, E; row 7 P1 | M | L | Either restate A20 as "a hand push that skips the hook is found afterwards and reported", and add that detection to the cards (at the next session start, SE reports each commit on the dev branch that no guard passed, as Gate 3 G7 proposed), or accept the gap as a RAID risk. Name E in A20's source. |
| G4-7 | **The excluded pairs are mostly not pairs, and no tool ran the fit check.** Only R3.9 Cage × D1 is two cells. The others set one cell against a requirement (A4 × F11.e, 8.40 × F29.c), a fixed block (R3.10 × hub), a condition (O3 × Firefox; E1 × "must be stopped"; R4.17 × events without ids), or an option the box does not hold (T2). An option that breaks a requirement is a 4.3 prune; one that depends on a condition is a feasibility doubt. Ritchey's cross-consistency assessment ([2015](https://www.swemorph.com/pdf/amg-4-2-2015.pdf)) checks pairs of values. The step model says "fit check, by tool first, by flow type", but box cells carry no message types, and `box.py` only checks that each line picks one cell per sub-row. The preparation's "checked by script against the 8 pairs" has no script. By hand, I found no line that holds an excluded cell. | `box/box.py`, `box.json`; preparation | L | L | Move requirement breaks to the pruned lists, and conditions to feasibility. Run a type check over the 21 narrow joins (`dsm-rows.md`), or say that the person judged them. Correct the preparation line. |
| G4-8 | **Baseline A is not "what exists today".** The step model says "what exists today is one line", and A is 5.1's datum. A takes Quackitect v5's nested steps (6a), Quackitect's suspect fields (8e) and an htmx page (2a), and it runs on the hub. The datum is a hybrid, so "better than the datum" means less. | Line A; `box.py` | L | L | Mark in card A which parts are old SE as shipped and which are stand-ins, or put old SE's own part in each sub-row where it has one. |
| G4-9 | **Criteria overlap, and one rating postdates the candidates.** F51 sits in Guardrails and in Stays in bounds; F13 in Guidance and in Stays in bounds; Q19 in Two fronts and in Project state. An option that is strong there scores twice in 5.1. The Two fronts rating cites A21, an entry made at 4.4 for candidate C. The weights were fixed before any candidate, but the written evidence for one rating was not. | Board 4.2; `criteria-pairwise.md` | L | L | Give each requirement one criterion. Rate Two fronts from an entry that existed before 4.4, or from F56 to F58 directly. |
| G4-10 | **Some functions touch the outside without a door.** "Only doors touch the outside" (4.1) and Q11.d (only boundary modules reach files, Git, other programs, the network, the clock and models). C9 runs test programs, C6 runs a review agent (F32), C12 publishes to the host (F15.f), and C13 reads harness transcripts (F22.a). No door covers running programs or models. | `v2/model.py`; Q11.d | L | L | Add a door "Run programs" (tests, tools, review agents), or route each through D2 or D3, and list it. 5.5 takes the doors as interfaces. |

## Trivial findings (for the integrator to fix; not for the person)

- **T1** Option counts on the board card and in `step-4.3-4.4.md` differ from the row files: row 7 says 41 and lists 34, row 8 says 41 and lists 40, row 9 says 36 and lists 40, row 10 says 44 and lists 48.
- **T2** Box cells with no ID and no source in a row file: "3c Agent calls SE (MCP, hooks)", "3d MCP beside native tools", "8g Whole suite on change", "9d Separate dispatcher".
- **T3** Excluded pair "9c T2 custom ref namespace": T2 is pruned in row 9 and is not in the box (see G4-7).
- **T4** Line E "leans on A11", but A11 is about Spec Kit, OpenSpec and Superpowers, and line E uses none of them. A22 says "both harnesses" (Copilot is backlogged).
- **T5** The Decision model card says "the vital few (under 11)", and the chapter fills to 11. Write "at most 11".
- **T6** Terms used on the board with no glossary entry or link: CR-15 (`changes/CR-15.md`), door, fixed block, merge train, "the person as the drum", warm index, ACP, APM.
- **T7** IF3 and IF9 are listed under no function in `model.py` (IF3 belongs to D3, IF9 to C3). No check requires it, but the model reads as complete.
- **T8** The board card says "all seven finders ran"; one probe in row 7 was skipped (with its reason). Say "ran or were skipped with a reason".

## Questions for the person

- **GQ4-1** Which is the step model that F61.i checks: the one-line step text on the board, or the SIPOC tables in `ch4/chapter4.md` (named in the 4.3 brief as "the step model you follow", and not on the board)? The verdict turns on it (G4-1). If the SIPOC, it should be on the board or the Methods page, so a gate can find it.
- **GQ4-2** The hub and installation rows were fixed by the person and not searched, and no option "without a hub" sits in the box, while the goal asks for "the option of not building a part". The 4.3 skip rule allows a fixed block "when nobody proposes a second", but Quackitect v5 weighed gRPC, and `ch8/git-research.md` weighed Git as the bus. Is it accepted that the graft check (5.3) is the only place this reopens (DEC17)?
- **GQ4-3** Does 5.1 score all five lines, or does line D leave first? Its feasibility is in doubt: I found no first-party ACP support for Claude Code, only adapters (Zed's, and community ones).

## Notes for later chapters (do not count in this verdict)

- **GN4-1** 5.1: 14 open questions from the row searches are "needed by 5.1" (`open-questions.md`). Row 7's question 1 (G4-5) and row 9's question 1 (colleagues off the hub) change which lines can win, so ask them first.
- **GN4-2** 5.1: Efficiency is judged by proxy until the benchmark exists (G4-1). Record the proxy and its limits in the Pugh note.
- **GN4-3** 5.5: the doors become interfaces; G4-10 changes their number.
- **GN4-4** Gate 3 notes GN1 to GN3 stay carried, as the preparation lists them. GN4 is applied: F47 is clipped in `model.py`.
- **GN4-5** Row 3 probe P3: APM showed three Copilot seams (event names, matcher case, hooks firing twice). This belongs to the backlogged Copilot story, not to this iteration.

## Round by round

### Round 1: understandable and in form

Explained back: 4.1 rebuilds SE's functions around one message hub. There are 6 doors to the outside, 14 core
functions, the hub, and a side tool; 15 message types are the only flows. The functions are grouped into 10 rows. 4.2
fixes 11 criteria, the 7 value propositions plus 4 rated requirement groups, in three weight bands. 4.3 ran seven
finders over each of the 8 open rows. 4.4 puts the result into a 47-sub-row box with 170 cells and draws five lines:
A old SE on the hub, B everything is a file, C the hub holds the live picture, D SE drives the agent, E outside tools
wherever one exists.

The work can be understood from what is written, apart from the terms in T6. The board cards are brief, and the
detail lives in the files. Facts said twice: the option counts, in two places that disagree (T1).

### Round 2: verify

Open points of the last review: Gate 3 notes GN1 to GN3 are carried and GN4 is applied. Gate 3's findings were fixed
after its gate (`i2-gate3/answers.md`), and the late changes Q11.c and Q21 are recorded there as F37 changes.

| Passes when | Verdict |
|---|---|
| Every step above has its outputs | Not met under the SIPOC reading: G4-1, G4-2. Met under the board's step text, apart from "its clusters" (G4-2). |
| Each function serves a requirement; each F has a function; no function names a technology | Met (`model.py`; names are verbs). Interfaces IF3 and IF9 are unassigned (T7). |
| Each flow is typed, has a producer and a consumer, joins matching types | Met: 15 types, no orphan. The flow kind (artifact, signal, store, control) from the method card is not recorded; it is not needed with a hub. |
| Each criterion traces to a VP or a requirement group, weight before candidates | Met for the trace and the weights. The rating's evidence: G4-9. |
| Each cluster has options from prior art, and trimming was tried | Met for every open row: prior art 18 to 26 options, trimming 2 to 5 options. Fixed rows: GQ4-2. |
| Each excluded pair has a reason; each candidate is a consistent line | Reasons: met. Pairs: G4-7. Consistency: met by hand, not by script. |
| Two or more candidates | Met: five. |

### Round 3: validate

The chapter answers its question: which whole solutions are worth comparing. The candidates differ in real ways:
who holds the state, who drives whom, how much is borrowed. They are not five variants of one idea. The prior art is
live: the row searches checked their sources on 2026-12-12, and I spot-checked D's main feasibility claim. A search
found only adapters for ACP with Claude Code (Zed's, and community ones), no first-party support. This matches card D.

What is missing or out of place: Q21 puts design into chapter 3 (G4-4), the hub is undefined (G4-3), and the proof
of a person is open in every line (G4-5). Assumptions to log or restate: A20 (G4-6) and A21 (G4-3).

### Round 4: goals and traces

| Goal or value proposition | Met by |
|---|---|
| Real alternatives, outside frameworks and trimming in the box | Met in rows 2 to 10: each holds a trimming cell, such as O34, R3.25, R4.31, A8, "Whole suite on change", L11, T10, S7, R9, N7, M5 and B2, and line E is borrowed tools. Not met for the hub and installation rows (GQ4-2). |
| No favourite built in | Partly: function names are free of technology, and the weights came before the candidates. Q21 and the row picks lean toward line B (G4-4). |
| Each candidate judged on what the VPs need, through requirements | Partly: the criteria carry requirement IDs but no definition or way of judging (G4-1), and they overlap (G4-9). |
| Lean | Met: cards are four lines each, and the detail is in the row files. |
| Value propositions as criteria | Every VP is a criterion with requirements: Efficiency, Guidance, Guardrails, Tools, Lean output, Modularity, Without an agent. |

The traces point the right way. Criteria name their requirements, lines name their RAID entries, and RAID entries
name their candidate (A20's source is incomplete, T4).

### Round 5: red team

- Every line's proof of a person can be worked around by an agent that tries: child-session prompts, env markers,
  a token in a readable page, or SE answering its own permission request (G4-5). F64 is only as strong as this.
- A `--no-verify` push in B and E leaves no record, and the override log (F51.d) misses it (G4-6).
- The hub's reach is undefined. If it listens, a local agent or process can talk to it directly and pass the doors;
  if it does not, DEC17's multi-machine reason and line C's claims fall (G4-3).
- Line D depends on adapters outside both projects (A22), and it puts SE between the person and the harness's own
  permission prompts.
- Line E bends the one-language rule; A23 lets RUNME install Python and Node, which touches Q17 (SE installs
  nothing itself) and C14.
- In line C, the hub must run while anyone works (A21); a colleague by hand is off the hub and needs branch claims
  too (row 9, unprobed seam).

Kill criterion for this chapter: chapter 4 has failed if 5.1 or 5.3 must add an option or a line that is not in
the box to reach a winner that passes 5.6, or if 5.5 finds a seam in the winner that its card did not name.

### Round 6: steelman the opposite

The strongest case against this candidate set: it is narrower than it looks. Go, the NATS hub, YAML, child
sessions, no CI and RUNME are fixed in every line. So all five lines are "a Go binary on an embedded message bus",
and they differ only inside that shell. The opposite is a line without a hub. SE would be one Go binary in which
each message type is a Go interface with a fake for tests. That keeps CR-15's discipline (every part talks through
one contract and is tested against a stand-in), and NATS is added only when a second machine or a second language
actually appears. Such a line has no listener to secure (G4-3), no daemon that must run while anyone works (A21),
and less to install. It may beat every current line on Modularity and Stays in bounds. It is also closer to what
exists today (old SE has no hub), which would make the datum honest (G4-8). DEC17 says the graft check may reopen
the hub. Making that the first graft to check costs one line in the box now and could save the hub's whole cost.

The opposite of G4-1 also has a case: with the person present at 5.1, bare criteria with requirement IDs may be
enough, because the person judges anyway. But then the Pugh note cannot be audited later, and Efficiency would be
scored by gut.

### Round 7: rating

In the findings table. No finding is H, and none is M with difficulty H. Six are M, all with difficulty L. G4-1 and
G4-2 count under F61.i whatever their rating, because they are partial outputs.

### Round 8: verdict

For the person. Proposed: **Failed (F61.i)**, on G4-1 and G4-2 only. The repair: add a definition and a way of
judging to each criterion; for 4.1, settle the row rule and write the gaps and the renames count. Then a new
preparation and a gate on the changed parts. If GQ4-1 is answered "the board's step text", then **Passed, once G4-1
and G4-2 are fixed**. In both cases, G4-3 to G4-10 are carried as open points, and the trivial findings go to the
integrator.
