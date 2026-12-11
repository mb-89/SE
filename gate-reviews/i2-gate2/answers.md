# Gate 2, iteration 2: the person's answers and the fixes

The review is in `report.md`. This file records the person's answers and where each fix went.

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

Not answered yet: G2-6, G2-7, G2-9 to G2-14, G2-16, G2-18.

## Notes for later reviews

- **Chapter 3:** F1 says "with only Git present"; drop it (G2-1). G2-2 and G2-15 give requirements: the push wall,
  logged overrides, only a person backlogs.
- **Chapter 3:** the notes of `report.md` (review effort, the work item page's look).
