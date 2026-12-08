**CR-4: catch-up before the build** (8 Dec 2026)

State: decided; feeding forward. Input: [CR-4-inventory.md](CR-4-inventory.md) (ids K, P, B, I, T, G below).

## The idea
The person's words (8 Dec):
- "do one more trace through the whole thing ... Our chapters name impact test rules, but nothing turns them in requirements yet. What else is there like this?"
- "do one more cleanup, go over all of this, make sure we didn't miss anything, make sure it's consistent, check our backlog. Anything else that makes sense to put in before we start building, you put in before we start building."
- "I feel like it makes sense that now you go running, you do what you planned." This was a go-ahead for my recommendations as a whole, not a blessing of each item. Items the person answered directly are marked "person".

## Decisions
| # | Decision | By |
|---|---|---|
| I-1 | A landing is refused only for an open error or critical finding; warnings are not read while we build. A release (on the release branch, later) is refused while any warning is open (F16, F26 unchanged). The ratchet baseline (K5.11) goes from C05, E6 and E8. "We're not releasing anything here. So warnings are okay." | person |
| I-2 | Prose review: tools check what a tool can decide; one review agent judges the rest, once, at the end of the implementation step, reading all prose together: "this is a whole read on the whole thing ... you can't judge if bottom line up front is properly held up from having your scope too narrow." Each prose rule has a severity (warning or error); for now every prose rule is a warning. The review agent is a step activity, not a monitor, so F10 ("without agent turns of their own") stays. | person |
| I-3 | IF2: the machine needs only winget (Windows) or the system package manager (apt or another, Linux). Every other dependency comes through a tool installed from there (winget -> uv -> APM from PyPI). A dependency that needs another start (Scoop) goes. "you need to run on a machine that only has winget." | person |
| I-4 | Q17: every component can be removed. The RUNME script removes one component, or everything with its uninstall flag; only the RUNME script and a folder in use stay. A removal may break what uses the component; SE then names what broke. The agent does not remove components. "everything except the runme script ... can be removed." | person |
| G-1 | No machine factor (DEC2, K1.12, Gate 5): F20 and A3 go. A time budget is a ratio to a fixed reference task (about 2 s on a normal machine), timed in the same run; tests never read the clock (v5, 6 Dec); the retro reads the times. The person: "it's basically the same idea that I had ... It's okay." | person |
| G-2, K-1 | Copier goes from DEC3. Every stored format gets a version field now (T-1). Migration (Q6) stays a named gap for a later release. | go-ahead |
| K-3 | K8.7 (skill-creator) goes from DEC9. | go-ahead |
| K-4 | Routes and notes (K2.21) go from DEC3. An idea mid-work is a change request (C34, C35). | go-ahead |
| P-4 | Release 1 ships E1 to E10 and the method: the process model (chapters 1 to 9), the step models, the gate review, the templates. The step tools (trace, pugh, iface check, design pages, matrix, waves) become `se` commands in Go when a step needs them. | go-ahead |
| P-1, P-2, P-3, P-13, P-14 | Later: HTML forms, templates as tools, private components, rigor matrix, the later ideas. They stay on the backlog. | go-ahead |
| B-1 to B-14 | B-8 closes (sandbox line dropped). The others stay on the backlog, later. e236, e358, e380 are done. | go-ahead |
| G-3 | The Copilot halves of wave 0 wait for the person's machine; they block only the Copilot dialect. | go-ahead |
| G-4, G-5 | The benchmark stays open (the build can start); C1 to C4, C8, C9 stay as constraints. | go-ahead |
| Run | Worker cap 1 for wave 1, then 2. | go-ahead |
| K-2, K-5, P-5 to P-12, P-15 to P-19, I-5 to I-19, T-1 to T-4 | Trivial: made as the inventory proposes, in the ripple below. | go-ahead |

## Ripple
| Chapter | Change |
|---|---|
| 3 | F20, A3 removed; IF2, Q17, F32 restated; R10 restated (ratio). Board e336 and `ch4/ch3.json` |
| 4 | f04 removed; `perf-factor` flow removed; trace rerun |
| 5 | DEC2 note (K1.12), DEC3 (no Copier, no routes), DEC6 (no ratchet), DEC9 (no K8.7; overhaul every third retro) |
| 6.1 | C04 key schema; C05 without baseline; C22 sources from winget or apt; a process-model contract (T-2); one refusal format (T-3); version field per format (T-1); missing operations (T-4) |
| 6.2 | E1 (IF2 chain, uninstall, sandbox settings, progress, Q17); E2 (handover on clear, SE down); E6 (prose rules with severity, no ratchet, replaced commands); E7 (background runs, no selector -> none); E8 (no baseline, release agent); E9 (refusal count, retro parts, overhaul) |
| 7 | matrix rerun; cases for the changed contracts; waves; in-memory runner |
