# guard, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of cc12e4c1d. Name the commit in your last commit.
- **Your folders:** `se/internal/process`, `se/internal/guard`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-guard-1-<your letter>`. **Wave:** 4. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 8,967 | 4,484 |
| Reach: share of the code that a change here can break | 22.3 % | 11 % |

**Ways:** each entry takes its own.

- **a:** Cut first: what nobody needs, what stands twice, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.
- **c:** Order first: decide what the callers may see, hide the rest, and cut what then has no use.

**Seen by others, checked by nobody:**

- process/guidance.go has its own way to split front matter, beside keep.Cut
- guards/shell/lex.go and guards/line hold the functions with the most branches
