# 5.5 Element structure: seed, DSMs, clusters, numbers

Superseded: the structure is scored by change impact, not flow cohesion; see `dl-results.md` and `blackboxes.md`.

Tool: `elements55.py`. Seed: one element per option of W (`dmm.json` places each option on the functions it realizes, from 4.1's `model.json`). Option DSM = DMMᵀ · function DSM · DMM, plus a tie where two options realize the same function. The five design-rule types and `log` are the bus and are taken out, as in the 4.1 study. Clusters: the 4.1 greedy modularity with refinement. Candidates the agent tried are in `moves.json`.

No co-change DSM: none of W's elements has code yet, and old SE's code belongs to another structure.

| Candidate | Elements | Q | Narrow links | Loops | Functions cut | Largest (options) |
|---|---|---|---|---|---|---|
| Tool's proposal | 7 | 0.286 | 11 | 3 | 4 | 17 |
| Gate 4 modules | 7 | 0.241 | 10 | 2 | 3 | 20 |
| Learn apart (with 3e, 10a) | 8 | 0.265 | 15 | 3 | 4 | 13 |
| Learn apart, observation stays with the agent binding | 8 | 0.251 | 10 | 2 | 4 | 15 |
| ... and the checks and the push to dev as one element | 7 | 0.260 | 8 | 3 | 4 | 16 |
| Learn apart, the agent element only what drops away without an agent (chosen) | 9 | 0.143 | 12 | 1 | 6 | 8 |
| Gate 4 modules, the checks and the push to dev as one | 6 | 0.249 | 8 | 3 | 3 | 20 |

The tool's proposal joins the checks, the push to dev, dispatch and the repository into one element of 17 options and pulls the warm index (4a) and the drum (9e) out of the cockpit.

Moves that trade one number for another go to the person:
1. Learn apart from the agent runtime (driver: change rate, tested alone on recorded logs; fits one agent): Q up, largest 20 to 15, links and loops unchanged; costs one function cut (Learn's observation rides on the agent binding). Accepted: the cut adds no new interface; the log already exists and the benchmark reads it too.
2. Checks and the push to dev as one element (driver: a worker pushes to dev by running the checks, 9a): two links fewer; costs one loop. Rejected: the checks prove that a push may go (dev: no error or critical finding, F26.a; release: no warning either, F15.e); who works on what and how it reaches dev is another matter.

Chosen structure: Learn apart; the agent element holds only what drops away without an agent, the work process is its own element (the person's split rule; 9 elements, candidate `agent-drops-away`).

Open point for a later stage: the element called Packages here (dispatch, claims, blesses, checkpoints, undo, push to dev) needs a better name and a second look at its grouping; packaging belongs to shipping.

## Words

"Gate" means only the chapter and iteration gates. The element that runs SE's local checks, trace, selected tests and release notes is **Checks**. A worker **pushes to dev** (or SE pushes to release); there is no other word for it. The element that dispatches packages, takes claims, binds blesses, keeps checkpoints and pushes to dev is **Packages**.
