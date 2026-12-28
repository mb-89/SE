# Gates

Gates 1 to 6 are marked as passed, in iteration 2. Gate 7 is not yet reviewed.

Each gate had a review that proposed a verdict. Agents wrote and committed every record. Git holds no message of the person with a verdict: it holds only what an agent wrote down as their verdict.

| Gate | Mark | Verdict recorded | What the record says of the person |
|---|---|---|---|
| 1 | passed | 2026-12-11, `315107023` | "Verdict (the person): passed. The listed fixes are in." |
| 2 | passed | 2026-12-11, `c2a10294b` | "Verdict (the person): passed. The listed fixes are in." |
| 3 | passed | 2026-12-12, `4bad1f7b5` | "Verdict: passed", on a page named "the person's answers". It does not say who gave the verdict. |
| 4 | passed | 2026-12-12, `189f31da8` | "Verdict, by the person: passed." It is the second round; of the first, the record says "by the person: failed". |
| 5 | passed | 2026-12-13, `07da8fffe` | "Verdict, by the person: passed." It is the second round; of the first, the record says "by the person: passes once the findings are fixed". |
| 6 | passed | 2026-12-13, `13a45955c` | "Verdict (the person): passed. The person blessed the rewritten IT23, IT28 and IT35 and the fixes of this gate" |
| 7 | not yet reviewed | | |

## The reviews

| Gate | Report | Verdict that the review proposed |
|---|---|---|
| 1 | 2026-12-11, `85d3606fe` | Passed once the listed fixes are made. Two points block. |
| 2 | 2026-12-11, `fc6ebd678` | Passed once the listed fixes are made. One point blocks. |
| 3 | 2026-12-12, `4bad1f7b5`, the same commit as the verdict | Passed. |
| 4, round 1 | 2026-12-12, `2ebb4eb4b` | Failed, with a small repair. |
| 4, round 2 | 2026-12-12, `3abbc5e91` | Passed. |
| 5, round 1 | 2026-12-13, `c3c398411` | Failed, with a small repair. |
| 5, round 2 | 2026-12-13, `8a2d6341c` | Passed with conditions. |
| 6 | 2026-12-13, `b0ab97227` | Passed, once the listed fixes are made. |

The whole reviews are in Git: `git show c76bb23f4^:gate-reviews/i2-gate1/report.md`, with `answers.md` beside it, and so on to `i2-gate6`.
