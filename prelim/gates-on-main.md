# The gate pieces and the call pieces on main

They build and are green on main 4205a597e. Each goes over by its own issue, after the yes to it. Nothing here is merged.

**The reader wants repairs before any of them goes in:** the build has to do all that the text of its issue says. It is under way, on the same two branches. The
counts below are of the state before these repairs.

- `provisional/gates-on-main` f7e55e9db, 17 commits: full suite 2166 passed, 0 failed, 235 not run.
- `provisional/TL2.3-on-main` 39ccd5b41, 8 commits: full suite 2164 passed, 0 failed, 234 not run. One change of layout came after it.
- **Before #2516 and #2985 go in, the flow tool that SE uses has to know the kind `step`.** Build 3fa845eae5 on main and d1ec82761, which #3029 (FLOW4) copies into
  SE, refuse `template step`, and `se gate-6` tells the agent to call `new step`. The tool of se-flow 552c821ac knows both. So #3035 (FLOW5, SE holds no
  copy) or a newer copy goes in first. Until then no gate can pass in a project with the flow tool.

## Order

- First #3035, or a newer copy of the flow tool: before #2516 and #2985.
- #2515, #2816, then #2516, then #2517, #2518, #2519, #2712. #2816 without #2516 leaves functions that nothing calls.
- Alone: #2626.
- #2627 needs #2626, and #2628 needs both.
- Not tried: another order.

## Commits

| Piece | Commits | What a person notices |
| --- | --- | --- |
| #2515 PS5.1 | fdd4936db | `se gate-6` gives the agent the exact text for a fresh reviewer |
| #2816 PS2.12 | 1834ae8f3 cf2c74e9d | an open point in a notes report needs a criticality; little shows before #2517 |
| #2516 PS5.2 | 4b183491d 8389f045f 54c4ef040 7eb3b8339 3fd17e6cf aaf581d76 8ff3e01df | a gate passes only by the bless, or by a y in the person's own terminal |
| #2517 PS5.3 | ff0f7ee11 149561785 | a gate preparation ends only when each open note has an answer |
| #2518 PS5.4 | c92611d95 918473bac | a small late change gets a small review; `se step done` passes no gate |
| #2519 PS5.5 | fd275ca90 47ce39b37 | a gate waits until each step of the chapter gave its output |
| #2712 TPL1.34 | f7e55e9db | the gate preparation has a checked form |
| #2626 TL2.1 | 7bd78e643 e7916829f ab045226e, repair 4b15bd4ab | `se tool call-listener check` names the way to hear a call |
| #2627 TL2.2 | 9683cfde9 394244b22 05061d5e9, repair c81490027 | start, stop and status play both sides of a call into one device |
| #2628 TL2.3 | 16f8cf1ce 39ccd5b41, repair 3f2d6d516 | tasks for VS Code, and `map` ties what was said to the open items |

**The call pieces in their order, each with its repair:** `provisional/calls-in-order` on main 4205a597e. #2626 ends at 312e4e7eb, #2627 at c25801fc3 and #2628 at
c8fa1cfdc. Take the pieces from there. The commits in the table are those of `provisional/TL2.3-on-main`; the tree at the end is the same.

## What is left out, and why

- bba0ca1a3 and c208a5dde: the design before a gate passes by an issue. e29854fc2 and b0009d014 replace them.
- e9abcbe40: the older try of d62cef44c. 9eacb964e: only counts in two texts.
- What belongs to other pieces: #2902 (private/tool.go, send_test.go, 6c5ce301b), #2985 (decided.go and two tests), #2524 (kinds in items/ids), #2996 (ripple.go).
  So the line "a look that nobody signed waits for your yes" in the message of aaf581d76 is not true on main.
- d3108430b: it holds only the closing of a look by an agent.
- The message of 1834ae8f3 still names the check of a review, and that of 4b183491d the form. Each stands in the other commit.

## Open looks, for the person

- 18 on both branches after #2515. They rest on Story 1, Story 3, F4, Q17 and Q3, whose texts these pieces do not touch. Main itself was not looked at.
- UC11, which rests on Story 3.2: #2518 takes "Parked" away there.

## Not checked

- A real hand-in of a gate with a flow tool that knows `step`, and the sound of the call listener on Windows.
- The walks, the tests in JavaScript, and most real tests. 64 real tests of the gates and 2 of the calls passed, with the paid agent out of reach.
- Until #2527 is in, the list "what nothing needs" of #2519 is empty.
