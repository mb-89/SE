# 5.5 Decoupling Level of the candidate structures

Tool: `dl55.py` over `decisions-dsm.json` (the 47 decisions of 5.4 and 20 design rules: the hub, the message types, ACP, Git, GitHub issues, CUE; x depends on y when a change to y may force a change to x). Candidates in `candidates.json`. Propagation cost of the decision DSM: 5.1%.

| Candidate | DL | Modules | Largest | Cycles |
|---|---|---|---|---|
| Each decision alone (the design as it stands, upper bound) | 0.919 | 67 | 1 | 0 |
| Four layers, each split into elements that hide one decision | 0.795 | 36 | 8 | 0 |
| ... repository, settings and log as one infrastructure element | 0.757 | 34 | 8 | 0 |
| ... release notes into Checks | 0.742 | 33 | 8 | 0 |
| ... state hashes into the work queue | 0.729 | 32 | 8 | 0 |
| ... guards into the process steps | 0.688 | 31 | 8 | 0 |
| ... push to dev into the work queue | 0.644 | 30 | 8 | 0 |
| ... both actor doors (agent and person) as one | 0.536 | 29 | 13 | 0 |
| Agent binding apart from Process (5.5 so far) | 0.547 | 27 | 23 | 1 |
| All in one element | 0.293 | 21 | 47 | 0 |
| Gate 4 modules | 0.263 | 25 | 36 | 1 |
| Learn apart from the agent runtime | 0.191 | 26 | 31 | 1 |
| Four layers, one element each | 0.105 | 22 | 39 | 1 |

Reading:
- The Gate 4 modules score below a single box: they are large and tied in a cycle. The flow score Q had picked them.
- The person's four layers (actors, process, work, infrastructure) score best once each layer is split into elements that hide one decision each; as four big elements they score worst (a cycle and size).
- DL falls with every merge; the table shows what each costs. Where to stop is a judgment on drivers.
- The dependencies were written by one agent; a fresh reviewer checks them before the numbers decide.
