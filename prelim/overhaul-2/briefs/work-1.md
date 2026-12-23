# work, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of 406f75125. Name the commit in your last commit.
- **Your folders:** `se/internal/work`, `se/internal/vc`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-work-1-<your letter>`. **Wave:** 3. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 5,958 | 2,979 |
| Reach: share of the code that a change here can break | 45.2 % | 23 % |

**Ways:** each entry takes its own.

- **a:** Cut first: what nobody needs, what stands twice, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.

**Seen by others, checked by nobody:**

- 32 of the 84 functions of vc are reached by no program
