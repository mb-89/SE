# state, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of 406f75125. Name the commit in your last commit.
- **Your folders:** `se/internal/state`, `se/internal/keep`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-state-1-<your letter>`. **Wave:** 4. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 4,894 | 2,447 |
| Reach: share of the code that a change here can break | 30.8 % | 15 % |

**Ways:** each entry takes its own.

- **a:** Cut first: what nobody needs, what stands twice, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.

**Seen by others, checked by nobody:**

- se config here and se cfg in settings do one thing
