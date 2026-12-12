# Gate 3, iteration 2: the person's answers

Verdict: **passed**. The findings were fixed after the gate, as below. Each fix is a late change (F37); this list is its
delta review.

| Finding | Answer and fix |
|---|---|
| G1 Adds | Adds column filled for every requirement in both tables |
| G2 UC16 × 5b | F53 and F64 carry phase 5b |
| G3 References | Fixed; a script checks every reference in chapters 1 to 3, the Methods page, the RAID register and both side boards. F31.e makes the check a requirement |
| G4 "Only a person" | One requirement, F64 Autonomy, lists the reserved acts; F11, F51, F53, F56 and F61 refer to it. Lower rungs for agents and an agent at the top rung are backlogged (scale from quack v3) |
| G5 Retro trigger | Every 3* iterations, or when a person asks (F22, UC9, Story 7). Story 7's early retro is a person asking |
| G6 Harness remnants | DEP5 for Claude Code; A7, A8, A9, A12 dropped from the use cases; A12 deleted (no sub-agents). Copilot: Story 13 and UC18, backlogged |
| G7 Push guard | F26.d: the guard is a Git hook for everyone with SE installed, also by hand. No CI because the organization offers none (DEC15) |
| G8 Machinery check | F10.b: checked within 1 second* before each push, landing and release |
| G9 Landing | F56.f: the bless stands when the output lands unchanged, and lapses when it must change |
| G10 Project state | F4.f: derived from the repository, may be cached in memory, never stored. Glossary entry |
| G11 Design in requirements | Kept by the person's decisions DEC11 to DEC16; I3 closed. C8 and C9 folded into Q11 (d to f); C1 as roles on the autonomy scale; C14 one RUNME file for Windows and Linux |
| G12 Installer | The RUNME script installs; SE installs nothing (F1.a, IF2.a, Q17) |
| G13 Windows | Debt D1 with its repayment |
| G14 Call listener | F60.d: an audio tee; it stores and sends nothing |
| G15 Timing | Times hold on the reference machine (the cloud box, reference task about 2 s*) and scale elsewhere (Methods: Timing budgets) |
| G16 Guidance | Dropped: delivered by F7, F8 and the guards |
| G17 Foreign projects | F13.b: monitors and guards only advise |
| G18 Chat, no agent | F8.h chat style; F10.a findings on the command line without an agent |
| G19 Terms | Fourteen glossary entries |
| G20 Said twice | IF1.h dropped; Q19.b refers to F4.e; F26 no longer defines the dev branch |
| G21 Drafts | Guess markers removed; F32.f forbids them |
| G22 Form | Numbers marked; F10, F29, F31, F32, Q17 in facets; F61's kind fixed |
| G23 Interfaces | "As defined in chapter 6.1" added; IF4 serves the SE developer through the same channels |
| G24 Queue order | The plan's order (F56.a, UC14, Story 10) |
| G25 Empty phases | Settled under the matrix: phases 2 and 7, and Safety, never apply |
| GQ1 Gate 2 notes | G2-17 (review effort) is counted in Q1 and bounded by F57.c. G2-18 (a silent update can change defaults unseen) is closed by F1.e: SE announces a newer version and updates only on the person's yes; an update may change defaults |
| GQ2 CAD in scope | Not in this iteration. SE stays delivery-neutral (Scope card); a CAD showcase is backlogged as Story 14 and UC19 |
| GQ3 Q1 untestable | Accepted: the benchmark waits (I1) |
| Steelman (size) | Kept: the flow builds it over a few days |

Late change after the gate (F37), delta: Q11.c reversed to the person's intent (CR-15, H3). Each component states what
it expects of the others; SE collects the expectations towards each component as that component's contract tests.
Late change after the gate (F37), delta: new Q21 "in memory first" (warm index, reads from memory, derived results
recomputed only on change), from the chapter 4 walk (row 4).
