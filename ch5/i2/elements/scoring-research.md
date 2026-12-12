# Scoring an architecture's modularity: what is used, what we adopt

## What modularity means
ISO/IEC 25010 defines modularity as the degree to which a system is composed of discrete components such that a change to one component has minimal impact on other components. That is change impact and replaceability, not cohesion. Parnas (1972) cut by hidden decisions; Baldwin and Clark (2000) value a structure by the option to replace each module on its own behind stable design rules.

## The usual scores
| Score | Measures | Source | Strengths | Weaknesses |
|---|---|---|---|---|
| Newman's Q, DSM clustering cost | ties inside groups vs. outside | Newman 2006; Thebeau, Eppinger and Browning | finds candidate groups | cohesion only; weak on buses; depends on how ties are rated |
| Coupling and cohesion (CBO, LCOM, MQ) | links between and within parts | Stevens, Myers and Constantine; Mancoridis (MQ) | simple | a weakly coupled cut can still change badly |
| Instability and abstractness | depend on the more stable part | Martin | direction of dependencies | package level, says nothing about size |
| Propagation cost | share of the system a change can reach | MacCormack, Rusnak and Baldwin 2006 | one number for change reach | falls as size grows; misses structural change |
| Core size | share of parts in the largest cycle | MacCormack and Baldwin, core and periphery | finds the tangle | one number for the worst part only |
| Decoupling Level | share in small, independently replaceable modules | Mo, Cai, Kazman, Xiao and Feng, ICSE 2016 (129 projects) | built on design rule theory | penalises size only in the last layer; ignores how many dependencies; jumps with isolated parts |
| M-score | as DL, with size penalty in every layer, cross-layer dependency density and inner density | Pisch, Cai, Kazman, Lefever and Fang, ESEM 2024 (1,220 releases, 37 projects) | stable; tracks maintenance effort; rewards small independent modules | rewards splitting without limit |
| Component Balance | number of components near an ideal, and even sizes | Bouwers, Correia, van Deursen and Visser, WICSA 2011 | matches experts' analyzability ratings | needs an ideal count (benchmark or setting) |
| Dependency profile | share hidden inside components vs. in their interfaces | Bouwers, van Deursen and Visser 2011 | more hidden code, more changes stay local | needs code |
| Scenarios (ATAM) | qualities against concrete scenarios, trade-offs named | Kazman, Klein and Clements (SEI) | judges what numbers cannot | manual |

The reviews say architecture-level metrics are many (over 40 in Koziolek's overview) and under-validated, and that metrics and scenarios should be combined.

## What we adopt
Two scores that pull against each other, plus a check:
1. **M-score** over the decision DSM: how much of the design sits in small modules that change and are replaced on their own. It rewards splitting.
2. **Component Balance** over the elements: whether a person can hold the structure in mind (a count near the ideal, even sizes). It punishes splitting too far. Ideal count: 7 (a setting; shown at 5 and 9 as well).
3. **Propagation cost** as a check on the whole design (ours: 5.1%).
The structure is chosen on the front where neither score can rise without the other falling, by drivers. 5.6 judges the qualities by scenario (ATAM-like), as it already does.

## What they say about us
| Candidate | M-score | Balance (7; 5, 9) | DL |
|---|---|---|---|
| Four layers, split fine (16 elements) | 0.891 | 0.22 (0.00, 0.37) | 0.795 |
| ... infrastructure as one, release notes in Checks, state in the queue, guards in the process steps, push to dev in the queue (11 elements) | 0.824 | 0.54 (0.34, 0.65) | 0.644 |
| Agent binding apart from Process (9 elements) | 0.713 | 0.59 (0.41, 0.69) | 0.547 |
| Gate 4 modules (7 elements) | 0.635 | 0.53 (0.42, 0.39) | 0.263 |
| All in one | 0.562 | 0.00 | 0.293 |

- The Gate 4 modules are beaten on both scores by the four-layer structure with 11 elements: M 0.82 against 0.64 at the same balance.
- Splitting all the way (16 elements) wins M and loses balance: the trade-off is real, and where to stop is a judgment.
- The dependencies were written by one agent; a fresh reviewer checks them before the numbers decide.

Note: the Component Balance formula is implemented from its published description (count term times one minus the Gini of the sizes); the paper's exact count curve was not retrieved.
