# Gate 2, iteration 2: the person's answers and the fixes

The review is in `report.md`. This file records the person's answers and where each fix went.

**Verdict (the person): passed.** The listed fixes are in.

## Blocking finding

- **G2-2, the push guard is a wall and a warning.** A wall. While an error is open, nothing reaches the default
  branch, also not a plain push by the agent. Every guard has an error level in the settings, and the person can
  override a guard, or every guard at once (the old god mode, now in F11). Each override is logged and audited; the
  retro reads it. Fixed: Story 3 step 5, Story 3.1 step 4, Story 7 step 4; UC4, UC5, UC9.

## Open points

| Finding | Answer | Place |
|---|---|---|
| G2-1 Story 1 assumes Git | Wrong: SE can also arrive as a copy. The line needs only the system's shell and package manager | Story 1, its Assumes line |
| G2-3 Stories 11, 12 need several workers | Parallel workers are built and governed by two caps, both settings. Outside a wave: one dispatcher, one integrator, one worker; the integrator may do the work itself. Inside a wave: about 3. Both can rise later | Chapter 1 "Later, and must slot in"; RAID A4; Story 11 step 4 |
| G2-4 "Relied on by" breaks the trace rule | Agreed. A consumer names what it relies on; "relied on by" is generated backwards, never written. The column is gone; each use case names its assumptions ("Relies on") | RAID; UC1 to UC17; Passes when |
| G2-5 A3 has no row; matrix stale | A3 left with F20 (CR-4). The heat map is redrawn from the table and shows every entry | RAID heat map |
| G2-8 No step asks for concrete examples | Asking for concrete examples is one way to clarify, most useful in requirement elicitation. A step in the story that walks the steps, no new story | Story 3; UC4 |
| G2-15 An agent can backlog to turn the gate green | Agents may not backlog. A person signs off each gate and sees what was backlogged. Only at the top of the autonomy dial may an agent sign off a gate, and backlog | Story 12; UC16; chapter 1 "Later, and must slot in" |

| G2-6 Story 9 holds benchmark design | The details belong in the requirements or design chapter; not reinvented, kept in the backlog | Story 9; `backlog.md` "Benchmark design" |
| G2-7 Story 10 describes the page's look | The look is a chapter 3 interface requirement. The story keeps what you do and see | Story 10; `backlog.md` |
| G2-10 Lean output has no step | You notice two things: SE's answers are short, and a rework lists what no requirement needs any more | Story 3 step 7; Story 3.2; UC11 |
| G2-11 Unexplained terms | A glossary, and a day 1 step: you meet a term you do not know, and SE explains it and links the glossary. One name: default branch. "Review notes" for a gate's notes | Methods "Glossary"; Story 3; Stories 7, 9; UC4, UC12 |
| G2-12 Leftovers | Removed: the chapter pointers in Stories 10 and 12, "Dropped" on the path notes. Kept: day 5 is filled later. Open: Story 3's guess marker | Stories 10, 12; path notes |
| G2-13 Context export flat | The export lists the context as groups and connections | `tools/export_board.py` |
| G2-14 DEC10 holds class design | No class design in chapter 2. DEC10 keeps the scope; the class design waits in the backlog | RAID DEC10; `backlog.md` |
| G2-16 No step shows what the private check removed | Accepted. Items on the private list never appear in public data; showing them would make them public | None |
| G2-18 Silent updates change defaults | Accepted. An update may change defaults | None |

Not decided yet: G2-9 (use cases that name a path idea or a gate, not a story).

## Notes for later reviews

- **Chapter 3:** F1 says "with only Git present"; drop it (G2-1). G2-2 and G2-15 give requirements: the push wall,
  logged overrides, only a person backlogs.
- **Chapter 3:** the notes of `report.md` (review effort, the work item page's look).
