# pages, stage 1: half the code

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** `83fe70dd3`. Name the commit in your last commit.
- **Your folders:** `se/internal/pages`, `se/internal/help`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-pages-1-<your letter>`. **Wave:** 1. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 7,253 | 3,626 |

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.

**Seen by others, checked by nobody:**

- pages/forms/widgets/shape.go reads a CUE field, and so do gate.go, choices.go and template.go of sedoc: one description of a field in sedoc is enough
- pages/review has 39 functions that no program reaches
- dictate.js stands in the flow tool too
