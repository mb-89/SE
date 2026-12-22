# 4.2 Decision criteria

## The criteria

Each requirement sits in one criterion only. "How judged" is what 5.1 marks each line on against the datum (line A),
before the benchmark exists. A probe's measurement counts where one was taken. Efficiency is judged by proxy until
the benchmark (F55) runs; the Pugh note records the proxy.

| # | Criterion | Weight | Definition | How judged in 5.1 | Source | Requirements |
|---|---|---|---|---|---|---|
| 1 | Efficiency | 3 | Same or better quality than a plain agent at a lower total effort. Effort is tokens, and the person's answers, blessings and correction rounds | Proxy: per typical step, the model calls the line needs and the times the person is asked, counted from its cells. It adds the per-call overhead the probes measured | VP Efficiency | Q1, Q2, F55 |
| 2 | Guidance | 3 | The agent gets only the guidance and tools a step needs, and SE can say which it followed and why | How the line loads guidance (on demand or always) and whether it can explain a step's guidance, from rows 3 and 6 | VP Guidance | F7, F8 (not b) |
| 3 | Two fronts | 3 | The person designs ahead while blessed work is built; each item reaches the person twice through one queue | Whether building and designing run at once without the person waiting, and what a crash mid-stream loses, from rows 4 and 9 | Group: UC14, UC15 | F56, F57, F58, Q18, Q19.a |
| 4 | Guardrails | 3 | Improper work does not land or reach a release; walls are few, overrides are logged | Which acts the line can stop (action, push, landing, release, reserved act), and how each can be got around, from row 7 and its probes | VP Guardrails | F10, F26, F51, F15.c |
| 5 | Tools | 2 | Frequent work runs as fast, deterministic tools for the agent and the person | The share of a step's parts the line serves by tool, and the tool overhead the probes measured | VP Tools | F8.b, F22.d, F22.e, F33, C5, F62 |
| 6 | Lean output | 2 | Output carries only what a requirement needs; what none needs is found | Whether the line traces each output to a requirement and finds orphans and padding, from row 8 | VP Lean output | F31, F32, F37.d |
| 7 | Project state and recovery | 2 | Anyone sees where each item stands, and work resumes after a crash or restart | How state is derived, how long a read takes (probes), and what a crash loses, from row 4 | Group: UC9, R18 | F4, Q19 (b on), C13 |
| 8 | Stays in bounds | 2 | SE changes nothing outside its installation and the project, and only reads a foreign project | Where the guard stands and what it can see (shell commands, other tools), from rows 3 and 7 | Group: UC12, R5, R8 | Q3, F13 |
| 9 | Modularity | 1 | Components are chosen and ordered per machine and project; private parts stay private | How many components a typical change spans, and what loads unused, from row 3 and the hub contracts | VP Modularity | Q17, F11.h |
| 10 | Version moves | 1 | SE updates on the person's yes without breaking a project | What an update must migrate in the line: stored formats, outside tools and their versions | Group: UC1, R6 | F1.e, Q6 |
| 11 | Without an agent | 1 | Every step can be done by a person with the CLI and HTML pages | The steps the line leaves that need an agent, from rows 2 and 6 | VP Without an agent | Q20, IF4.b, IF5, F59 |
| 12 | Simplicity | 2 | Few moving parts a person must understand: outside tools, mechanisms, stores and special cases; behaviour changes only when someone changes something | Count per line the outside tools, the separate mechanisms and stores, and the behaviours that change on their own (timers, background publishing) | A ground rule of engineering, kept by the person; Methods card "Rules pull their weight". Forgotten in 4.2, added in 5.1 (CR-18 A7) | R2 (guardrails grow back into scar tissue) |

The 7 value propositions are seeded, not rated; only the groups that fill the list to 11 are rated (below).

## Pairwise comparison

Each cell names the more important of the two criteria (row against column). Wins per criterion give the order.
The weights follow from the cuts. The cuts are the bet and the three ways SE produces it (3). Then comes what makes
the work stay right (2), and what makes SE fit and last (1). Weights were fixed before the first candidate.

| | Eff | Gui | Two | Grd | Tls | Lean | State | Bnd | Mod | Ver | W/o | Wins |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Eff |  | Eff | Eff | Eff | Eff | Eff | Eff | Eff | Eff | Eff | Eff | 10 |
| Gui | Eff |  | Gui | Gui | Gui | Gui | Gui | Gui | Gui | Gui | Gui | 9 |
| Two | Eff | Gui |  | Two | Two | Two | Two | Two | Two | Two | Two | 8 |
| Grd | Eff | Gui | Two |  | Grd | Grd | Grd | Grd | Grd | Grd | Grd | 7 |
| Tls | Eff | Gui | Two | Grd |  | Tls | Tls | Tls | Tls | Tls | Tls | 6 |
| Lean | Eff | Gui | Two | Grd | Tls |  | Lean | Lean | Lean | Lean | Lean | 5 |
| State | Eff | Gui | Two | Grd | Tls | Lean |  | State | State | State | State | 4 |
| Bnd | Eff | Gui | Two | Grd | Tls | Lean | State |  | Bnd | Bnd | Bnd | 3 |
| Mod | Eff | Gui | Two | Grd | Tls | Lean | State | Bnd |  | Mod | Mod | 2 |
| Ver | Eff | Gui | Two | Grd | Tls | Lean | State | Bnd | Mod |  | Ver | 1 |
| W/o | Eff | Gui | Two | Grd | Tls | Lean | State | Bnd | Mod | Ver |  | 0 |

Close calls:

- Eff over Gui: Efficiency is the bet (R1); guidance is one way to reach it.
- Gui over Two: guidance steers every step; two fronts is one way of working.
- Gui over Grd: the guidance VP says guidance does most of the steering, walls are few.
- Two over Grd: the inner loop is what this iteration builds; guardrails sit mostly at landing.
- Two over State: two fronts relies on state but is the larger outcome.
- Grd over Tls: improper work that lands costs more than boilerplate.
- Grd over Bnd: guardrails cover bounds and more.
- Tls over Lean: tools cut tokens on every step; padding is cut once.
- Lean over State: overbuild happens on every task; state loss is rare (R18 is P3 I2).
- State over Bnd: recovery is needed on every restart; leaving bounds needs a foreign project.
- Bnd over Mod: leaving bounds harms someone else's files (R5, R8 are I4).
- Mod over Ver: components are the base that version moves stand on.
- Ver over W/o: an update that breaks a project (R6, I4) hurts more than a step needing an agent. CLI and HTML keep
  most steps open.

Findings: no cycle and no unjudged pair; a strict order, 10 to 0 wins, the same as the order on the board. Without an
agent lost every pair and stays as a seeded value proposition.

## The four requirement groups that fill the list to 11

Rated from the RAID register where an entry threatens the group. The ratings are importance (I) and difficulty (P
of that entry). They are on the register's 1 to 5 scale (1 and 2 low, 3 medium, 4 and 5 high).

| Group | Requirements | RAID | I | Difficulty | In |
|---|---|---|---|---|---|
| Two fronts | F56, F57, F58, Q18, Q19.a | No RAID entry. Importance: UC14, UC15, the iteration's goal. Difficulty: F56 to F58 have no prior build in SE. The person has experience with a similar process at work. Public analogue: dual-track agile (Sy 2007; Cagan) | 5 | 4 | yes |
| Stays in bounds | Q3, F13 | R5, R8 | 4 | 4 | yes |
| Project state and recovery | F4, Q19 (b on), C13 | R18 | 4 | 3 | yes |
| Version moves | F1.e, Q6 | R6 | 4 | 3 | yes |
| Harness reach | Q13, IF1 | R13, R16 | 3 | 3 | no: mostly held by Guidance and Tools |
| Install on both systems | Q12, Q4 | R12, R16 | 3 | 3 | no: mostly held by Without an agent |
| Colleagues' review | F59, IF5 | A17, A18 | 3 | 3 | no: held by Without an agent |
| Test cost | Q11, F29 | R17 | 2 | 3 | no: held by Efficiency |
