# 5.6 Allocation and fit: method research

Sources checked 2026-12-13. Each finding says what it changes in the 5.6 step model (`ch5/method5.md`).

| Source | Finding | What it changes in 5.6 |
|---|---|---|
| SEBoK allocation, quoted by [Jama Software](https://community.jamasoftware.com/discussion/26573/the-basics-of-systems-engineering-allocation); [MathWorks System Composer](https://www.mathworks.com/help/systemcomposer/ug/allocate-and-trace-requirements-from-design-to-verification.html) | Allocation assigns each requirement to the elements of the next level. Techniques: through functions, or by direct assignment. Cross-cutting requirements go to several elements, and then the interfaces matter. | Confirms the two trace paths. Adds: a requirement on several elements names the interface it crosses. |
| [SEI ATAM collection](https://sei.cmu.edu/library/architecture-tradeoff-analysis-method-collection/); [ATAM outline (Clemson)](https://people.computing.clemson.edu/~johnmc/courses/cpsc875/ATAM_files/v3_outline_expanded.htm) | A utility tree ranks the quality scenarios. Each scenario is checked against the approaches that carry it: sensitivity points, tradeoff points, risks and non-risks. Risks group into risk themes. | The walk ranks scenarios by importance and difficulty (H, M, L) first. Each verdict names its sensitivity point, any tradeoff, and the non-risks. Risks are grouped into themes. |
| [Lightweight evaluation review (Sensors, 2022)](https://www.ncbi.nlm.nih.gov/pmc/articles/PMC8838159/); [LAAAM](https://blog.csdn.net/Agilelee/article/details/6635301) | Lightweight variants keep the quality tree and a coarse rating. Decision-centric review (DCAR) walks the decisions, which suits short iterations. | The walk is decision-centric: each scenario names the 5.4 records that carry it. Ratings stay coarse (addressed, at risk, unaddressed), with no fake precision. |
| [Building Evolutionary Architectures, ch. 2 (O'Reilly)](https://oreilly.com/library/view/building-evolutionary-architectures/9781492097532/ch02.html); [InfoQ](https://www.infoq.com/articles/fitness-functions-architecture/) | A fitness function is an objective, automated check of an architectural characteristic. It keeps the architecture from drifting. | Confirms step 6. A fitness test candidate states its measure and how a tool checks it. |
| [Performance budget allocation](https://hardwareaireview.pages.dev/articles/how-to-allocate-system-performance-budgets-to-subsystems); [Margin management (System Requirements Analysis, ch. 8.3.3)](https://www.oreilly.com/library/view/system-requirements-analysis/9780124171077/xhtml/CHP008_a.html); [NASA SE Handbook, TPMs](https://www.nasa.gov/sites/default/files/atoms/files/nasa_systems_engineering_handbook_0.pdf) | A budget allocates a system limit to the parts that add to it, with a margin kept back first. Early allocations are design targets, not mature values. | A budget keeps a system margin (about 15 to 20 %) before it splits. Each share is a design target for chapter 6, and the margin is tracked. |

## The step, refined

1. Trace (tool), as in the step model.
2. Allocate (agent), level by level only. A requirement no function carries is cited by the functions it constrains. A requirement that binds every function goes to a design rule of the same level. No path jumps from a requirement straight to an element.
3. Budgets (tool). Keep a margin first, then split. The shares are design targets.
4. Walk (fresh session). Rank the scenarios (importance, difficulty). Per scenario: the carrying decisions, the sensitivity point, any tradeoff, the verdict. Group the risks into themes. List the non-risks.
5. and 6. as in the step model.

The person asked whether the trace belongs in 5.5, since 5.5 already computes a fit score. Decided: it stays in 5.6, as planned. 5.5 may run the trace tool early as a warning, at no cost.
