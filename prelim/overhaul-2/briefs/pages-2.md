# pages, stage 2: half the functions that are not pure, half the tests

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the commit that the keeper names for this group; it holds the winner of stage 1. The numbers below are of 83fe70dd3, before stage 1. Name the commit in your last commit.
- **Your folders:** `se/internal/pages`, `se/internal/help`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-pages-2-<your letter>`. **Wave:** 1. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Functions that are not pure | 24 | 12 |
| Lines of tests | 6,250 | 3,125 |

**Ways:** each entry takes its own.

- **a:** Pure first: hand the content in, keep the doors at the edge, then make the tests small.
- **b:** Tests first: one table in place of many tests, one proof in place of three, then make pure what still needs a set-up.

**Seen by others, checked by nobody:**

- pages/forms/widgets/shape.go reads a CUE field, and so do gate.go, choices.go and template.go of sedoc: one description of a field in sedoc is enough
- pages/review has 39 functions that no program reaches
- dictate.js stands in the flow tool too
