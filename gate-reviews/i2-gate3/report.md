# Gate 3, iteration 2: review report

Reviewer: a fresh agent. Read only `work.md` (chapters 1 to 8 as exported, the RAID register), `method.md` and
`preparation.md`. Scope: chapter 3 in full; chapters 1 and 2 as a delta (what changed this iteration, and what that
touches). Chapters 4 to 8 are out of scope; what I saw there is in "Notes for later chapters".

Prefixes: **G** findings, **GQ** questions for the person, **GN** notes for later chapters.
Ratings: impact and difficulty, each H, M or L. Blocking is impact H, or impact M with difficulty H.

## Bottom line

**Proposed verdict: Passed.** No finding is blocking under the rule. Chapter 3 is complete in structure: every use
case, value proposition, context box and matrix cell is worked, and most requirements are sharp and testable.

Two findings make an "Ok" in the preparation untrue, and both are cheap: **G1** (the record field Adds is missing
from every requirement) and **G2** (one marked matrix cell has no requirement). The person may want to list them as
fixes. The most important open points are **G4** (the "only a person" rule is stated five times with different
exceptions), **G5** (three different retro triggers) and **G7** to **G9** (where the guardrails can be bypassed or
stall).

## Findings

| ID | Finding | Where | Impact | Difficulty | Proposed fix |
|---|---|---|---|---|---|
| G1 | The requirement record has a field **Adds** ("Empty means it is a tag, not a requirement"). No requirement has it. Passes-when item 4 ("with its record fields") is marked Ok in the preparation but is not met. Related: the method's "Rules pull their weight" says it applies to "every rule: requirements, …" and asks for Guards against, Cost, Caught elsewhere, Replaces and Review at. No requirement has these either. | Ch3 tables; Methods: Requirement record, Rules pull their weight | M | M | Add an Adds column: one short line per requirement. Candidates that may turn out as tags: Q13 (IF1.h says the same), Q20 (IF4.b), Q10 (a case of Q17). Then decide whether requirements are rules in the "Rules pull their weight" sense. If not, change that method's parenthesis. |
| G2 | UC16 is marked for phase 5b (misuse), but no requirement from UC16 has phase 5b (F53, F58, F61, Q18: all 5a only). Passes-when item 5 is marked Ok but has one gap. | Ch3 3.1 matrix, F53 | L | L | F53 is the misuse case (F53.a refuses the agent's mark): give it phase "5a and 5b". |
| G3 | Dangling or stale references: **A3** (3.4 line, not in the register); **C3** (A4); **C2 to C4** (I3); **F12** (A13, From); **Q16** (R8, folded into Q3.a); From fields that are not a use case, a value proposition or a RAID entry: Q2 "Speed", Q19 "Recoverability", C10 and C11 "The person". | 3.4, RAID, Q2, Q19, C10, C11 | L | L | Fix each reference. For C10 and C11, record the person's decisions as DEC entries and cite them (see G11). The link and trace validators did not catch these. |
| G4 | The "only a person" rule is stated five times with different exceptions: F11.d (settings), F51.c (guard override), F53.a (backlog and gate sign-off, **except at the highest autonomy**), F56.e (bless, "as in F53": does the exception apply?), F61.d ("only a person gives the verdict", yet it cites F53.a, which lets an agent sign off a gate at the highest autonomy). At the highest autonomy, it is unclear whether an agent may bless, override a guard or change a setting. | F11.d, F51.c, F53.a, F56.e, F61.d; UC16 | M | L | One requirement that lists the acts only a person does (setting, override, backlog, bless, verdict) and the one autonomy exception, with what the exception covers. The others refer to it. |
| G5 | Three different retro triggers. Story 7: "after a set number of landings on the default branch", and the newcomer holds a retro "at the end of your first own project". UC9 and F22: "every 5* iterations". With 5 iterations, a first project gets no retro, and the learning loop (Tools value proposition) runs rarely. | Story 7, UC9, F22 (ch2 change this iteration) | M | L | Pick one trigger and write it in Story 7, UC9 and F22. |
| G6 | Harness and sub-agent remnants inside this gate's scope. **DEP5** (from Story 11, UC15) says "both harnesses". UC1 and UC8 rely on **A7** (Copilot manifests). UC4 and UC15 rely on **A12** (nested sub-agents), which contradicts C1.d ("never as sub-agents"). UC4 relies on **A8, A9** (chapter 4 design assumptions): a use case leans on a later chapter's design. UC1 says "other harnesses later (Q13)": a source names its consumer. The preparation carries A7, A12, A13, DEC2 and DEC9 to the walks of chapters 4 to 7, but not these lines. | UC1, UC4, UC8, UC15; DEP5 | L | L | Write DEP5 for Claude Code. Drop A7, A8, A9 and A12 from the Relies-on lines; where a use case needs child sessions, rely on DEP4. Remove "(Q13)" from UC1. |
| G7 | Red team: the push guard covers only work that passes through an SE session with working hooks. With no CI (C13) and no server-side protection, these land on the dev branch unchecked: a person's push from a plain terminal, a colleague's package branch (IF5.c) merged outside SE, and any session without hooks (DEP4: "blocks fall back to warnings"). The Guardrails measure counts "improper work that lands". | F26, C13, IF5.c, DEP4 | M | L | Add to F26: where the host offers branch protection, SE uses it (IF6.b); in any case, at the next session start SE reports each commit on the dev branch that bypassed the guard as an error. Or log a RAID risk with the decision to accept it. |
| G8 | Red team: F10 checks that SE's machinery is in force only at session start. An agent that unregisters the guard mid-session (or edits the harness settings) works unguarded until the next start. | F10 | M | L | Run the same check before every push, landing and release (F26, F15, F56.c). |
| G9 | Red team: a blessed output that cannot land. F56.c says "On the bless, SE lands the work", but F26 can refuse the push (an error opened by another item, a merge conflict with work landed meanwhile). Nothing says what happens then. Q19 promises to lose no blessed work. | F56.c, F26, Q19 | M | L | A facet in F56: when landing fails, the item returns to the queue with the cause (Q5); the bless stands, or is asked again when the merged result differs. |
| G10 | F4.f prescribes an event log and says a direct edit of the state is refused. "State" is not defined. If it includes work items, this conflicts with F44.e (the person edits items in an editor), F11.e (a hand edit of a setting applies at the next read) and Story 8 / IF3 (other tools read and edit the Markdown). A refusal of a file edit outside a session is also not possible. It also states how (event sourcing), not what. | F4.f, F11.e, F44.e, IF3 | M | L | Define "project state" in the glossary. Rewrite F4.f as what: every state change is recorded and the state can be rebuilt from the record; a hand edit of the state is detected and reported. |
| G11 | Design inside requirements, and I3 still undecided. I3 (P5) asks to "decide whether they stay" and its text is stale. Design in requirements: C1 (agent tiers), C8 and C9 (modules, fakes), F29 (the test tool), F4.f (event log), C11.c ("the Go binary"), Q17 ("the RUNME script"). Chapter 3's goal: "Each requirement says what, not how." Decisions taken by the person (Go, YAML in C10, no CI in C13, child sessions in C1.d) have no DEC entry. | I3; C1, C8, C9, C11, Q17, F4.f, F29 | M | L | Decide I3. Where a constraint stays by the person's decision, record a DEC entry and let the requirement cite it in From; remove the technology from the statement where it is not the decision. Close I3. |
| G12 | Q17 contradicts other requirements. "SE itself installs nothing" against F1.a and IF2.a ("SE installs every missing dependency"). "RUNME setup" against F62.a (`se`). The statement says "only the RUNME script and the folders in use remain"; the test says "only the RUNME script remains". | Q17, F1, IF2, F62 | L | L | Name the installer once (the install line and its command), and align Q17's statement and test. |
| G13 | The Windows half of F1.a, F17, IF2 and Q12 is verified "through F1.d": a self-test that reports after a release reaches a user. Nothing on Windows passes before a release. This is a test debt (chapter 7 cites it as CR-12), but the register has no debt entry with its repayment, as the RAID method asks. | F1, F17, IF2, Q12; RAID | M | L | Add a debt entry: what is not tested, why accepted, and its repayment (for example a Windows run in the release suite). |
| G14 | Red team: F60.d says the audio "stays in memory; nothing leaves the machine", but the text comes from "any dictation app". Many dictation apps are cloud services. Q8 says project content goes only to the agent and the repository. | F60.d, Q8 | M | L | Say in F60 that the tool shows whether the chosen dictation app works offline, and state F60 as an exception in Q8, or add a RAID assumption. |
| G15 | The Methods page says a timing budget is a ratio to a reference task, with no machine factor. Q2, Q11.a and Q18 state minutes "on the reference machine", and the footnote defines it as "this cloud box", which another reader cannot reproduce. | Q2, Q11.a, Q18; Methods: Timing budgets | L | L | State the budgets as ratios to the reference task, or say that the guessed minutes are turned into ratios where the tests are written. |
| G16 | The Guidance value proposition is only partly delivered. "By default, a task is walked through the full process; the person can override that" and its measure "steps skipped without the person's word" have no requirement: nothing detects or logs a skipped step (F7 proposes, F47 is backlogged). The measure "corrections we have to make twice" is not counted anywhere (F22.b does not list it). The Modularity measure "loaded parts the work does not use" is not collected either. | Ch1 Guidance, Modularity; F7, F8, F22.b | M | L | A facet in F8: SE runs every step of the process unless the person skips it; a skip is logged. F22.b also reports repeated corrections, skipped steps and loaded parts that were unused. |
| G17 | F13 turns off monitors in a foreign project, but not guards. F26 and F51 are not limited to SE projects, while Story 4 says "its guardrails do not fire" and F13.d's test expects "nothing is refused". | F13.b, F26, F51 | L | L | F13.b: "run none of its monitors or guards". |
| G18 | Two use case lines without a requirement. UC4 main path and Story 3: SE "speaks simple technical English and gets to the point". F32 checks prose outputs at the end of the implementation step, not chat answers. UC2 variation: with no agent, "SE still checks the work", but F10 reports findings only to the agent. | UC4, UC2; F32, F10 | L | L | F32 also covers chat answers (a judged, suite-only test). F10 reports to the command line when no agent runs (Q20). |
| G19 | Terms not explained or linked in the written work: harness; the plan (F56.a, F57.a); tab (F56.d, UC14); pool (F7.c); the registry (IF1.a, IF4.b; no requirement creates it); operation log, event log and log (F11.c, F4.f, Q14: one log or three?); the autonomy setting and its highest level (F53.a, UC16: undefined, like rigor, which F47 backlogs); checkpoint (F7.b); the private list; "RAID entries … each condition that has code" (F22.c: the register has no condition field); CR-2, CR-3, CR-12; "the benchmark project" (F7). | Glossary | L | L | Glossary entries. Either define autonomy levels or backlog them with F47. |
| G20 | Facts said twice: Q19.b and F4.e (undo); Q13 and IF1.h; Q20 and IF4.b; F26 defines the dev branch again (the glossary has it). | Q19, Q13, Q20, F26 | L | L | Keep one, refer from the other. |
| G21 | Drafts left on the boards: "Guess: row 2 is mine; correct it." (Story 3); "Guess: every probability and impact is mine; correct them." (RAID); day 5 "to fill". Gate preparation: "No drafts stay." | Story 3, RAID, learning path | L | L | Confirm and remove the markers, or turn each into a RAID issue as I2 does for the numbers. |
| G22 | Form against the requirement template: "about 5*" (F57.c) is vague; "more than two jobs" (F55.d) and "16-bit" (IF8.a) are numbers with no source and no guess mark; Q9 holds two ideas (the release list; who blessed and when); F10, F29, F31, F32 and Q17 use bullets instead of facets with their own verification; F61's kind "process content" is not a kind. | F57, F55, IF8, Q9, F10, F29, F31, F32, Q17, F61 | L | L | Fix in place. |
| G23 | The interface requirements, except IF1 and IF4, do not say "as defined in" their definition (chapter 6.1). IF4 covers two boxes (You, SE developer); the method asks one per box. | IF2, IF3, IF5 to IF10; IF4 | L | L | Add the pointer; split IF4 or say why one fits both. |
| G24 | Queue order: F56.a lists items "in the plan's order"; Story 10 and UC14 say "the most important first". | F56.a, UC14 | L | L | Pick one. |
| G25 | Phases 2 (manufacture) and 7 (refurbishment) have no mark in any row, with no reason. The reason Safety does not apply is only in the preparation, not on the board. | 3.1 matrix | L | L | One line under the matrix for each empty phase and for Safety. |

## Questions for the person

- **GQ1** Did Gate 2 write review notes for chapter 3? The preparation lists the note from Gate 1 but none from Gate 2 (F61.e asks for each with its state).
- **GQ2** Scope names CAD designs among the deliveries. Apart from C6, no use case or requirement addresses CAD. Is CAD out of this iteration? If so, say so in the scope.
- **GQ3** Q1, the efficiency requirement that carries the bet's kill criterion, is a "should" and can only be judged by a benchmark that is not built (I1). That is known and carried, but it means the bet stays untestable through this iteration. Is that accepted for this iteration?

## Notes for later chapters (do not count in this verdict)

- **GN1** Chapter 8 Passes when cites F38, folded into C8.c.
- **GN2** Chapters 7 and 8 and A4 speak of waves; chapter 3 now has streams (F58) and C1.c's caps.
- **GN3** DEC3 ("no state file; state read from the repository") against F4.f (event log); DEC5 and A12 (harness sub-agents) against C1.d.
- **GN4** Chapter 4.1 asks that every F requirement has a function; F47 is backlogged and should be clipped from that check (F53.b).

## Round by round

### Round 1: understandable and in form

Explained back: chapter 3 turns 17 use cases and the ISO 25010 tree into about 70 requirements. F requirements say what
SE does for a person at each use case step: start, keep state, propose the next step, guide a step, guard, release,
learn from its own work, review work twice, build on two fronts and in streams, share work with people without SE.
IF requirements say what crosses each context box. C requirements fix constraints on delegation, tests, modules, data
and CI. Q requirements give the qualities, many with guessed numbers. The matrix maps use cases and qualities to
lifecycle phases; the register holds risks, assumptions and decisions.

The chapter can be understood from what is written; the terms in G19 are the exceptions. Brevity is good for this size.
Things said twice: G20, G4.

### Round 2: verify

Open points of the last review: the note from Gate 1 (Q1 in three zones, F33 traced) is applied. Notes from Gate 2: GQ1.

| Passes when | Verdict |
|---|---|
| Every step has its outputs | Met. 3.4 names A3, which does not exist (G3). |
| Each use case's main path, variations and failures have requirements | Met, with small gaps: G18, G24, G5. |
| Each value proposition and goal is delivered by named requirements | Met for six of seven; Guidance partly (G16). The goal system's goals (good output that stays good; low effort) are not in the preparation's table, but F37, F26, F15 and Q1 cover them. |
| Each requirement follows the template, with its record fields | Not met: Adds is missing everywhere (G1); form points G22. |
| Each marked cell has a requirement, and each requirement's cell is marked | Not met in one cell: UC16 × 5b (G2). The other direction holds. |
| Each assumption is in the RAID register | Met, apart from A3 (G3), unrecorded decisions (G11) and an unrecorded test debt (G13). |
| Each context box is touched and each touch names a box | Met: eleven boxes, all touched; ten interface requirements (G23). |

### Round 3: validate

Chapter 3 answers its question: what SE must do, for whom, at which phase. It stays close to the vision (guidance,
tools, guardrails, lean output, work without an agent). Prior art for the method is cited (EARS, MASTeR, INCOSE,
29148). What is out of place: design inside requirements (G11, G10). What is missing: the Guidance default of the full
process (G16), CAD (GQ2). Assumptions to log: the dictation app (G14), the Windows test debt (G13).

### Round 4: goals and traces

| Value proposition or goal | Met by |
|---|---|
| Guidance | F8 (a, b, g), F7, F13. Partly: the default of the full process and its measure have no step (G16). |
| Guardrails | F10, F26.a, F51, F15.c, F11.d, Q9. Bypass paths: G7, G8. |
| Tools | F8.b, F22.d, F22.e, F33, C5, F62. |
| Lean output | F31, F32, F37.d. |
| Efficiency | Q1, Q2, F55. Verification waits for the benchmark (GQ3). |
| Modularity | Q17, F11.h. Its measure is not collected (G16). |
| Without an agent | Q20, IF4.b, IF5.b, F59. Checks without an agent: G18. |
| Ch3 goal: each use case line has requirements | Met, small gaps (G18, G24). |
| Ch3 goal: each value proposition and goal delivered | Met, Guidance partly (G16). |
| Ch3 goal: what, not how, and verifiable | Partly: G10, G11; Q13 is verified by "Analysis" with no pass value. |
| Ch3 goal: each phase and quality checked for gaps | Met, apart from G2 and G25. |

Traces point to what is consumed: one break in UC1 (G6).

### Round 5: red team

- The guard rests on hooks in an SE session; plain pushes, colleagues and hookless sessions pass it (G7).
- The machinery check runs only at session start (G8).
- A blessed output can fail to land, with no defined path (G9).
- "State" refuses hand edits that other requirements allow (G10).
- The call listener's privacy depends on an app SE does not control (G14).
- At the highest autonomy, the person-only acts are ambiguous (G4).
- Windows is tested only by users, after release (G13).

Kill criterion for this chapter: chapter 3 has failed if, in chapter 7, more than a tenth of its facets cannot get a
ready case without first changing the requirement, or if a walk of the stories finds a step that no requirement covers.

### Round 6: steelman the opposite

The strongest case against this chapter's size. The register's top risk is R1: the process degenerates and costs too
much, as it did twice before; chapter 1 says quack and old SE "ground down when we did too much with it". Chapter 3 now
holds about 70 requirements and over 200 facets, and the method makes each facet an atomic test. That is a large test
load before a line is written. Chapter 1 also says bigger fleets come later and only the delegation mechanism is built
now. On that reading, the first iteration needs start, state, what next, step work, settings, the push guard, notes and
release; the inner loop with two fronts (F56, F57), streams (F58), share for review (F59) and the call listener (F60) are
scale or side tools. The backlog mark (F53) exists for exactly this: backlog them with a reason and keep their
requirements, and the iteration ships a smaller SE that can be benchmarked sooner, which is what Q1 and the kill
criterion need.

The case for the opposite of G11 is also strong: keeping C1, C8, C9 and C11 as constraints records hard lessons (a
91-minute battery, sub-agents that hid work) where the next agent will read them. If they stay, they need DEC entries,
not removal.

### Round 7: rating

In the findings table. No finding is H; none is M with difficulty H. Eleven are M, all with difficulty L or M.

### Round 8: verdict

For the person. Proposed: **Passed**, with G1 to G25 carried as open points. If the person wants the preparation's
"Ok" lines to hold, list G1 and G2 as fixes; both are mechanical.
