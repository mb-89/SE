# agent, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of cc12e4c1d. Name the commit in your last commit.
- **Your folders:** `se/internal/agent`, `se/internal/mcp`, `se/internal/delegate`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-agent-1-<your letter>`. **Wave:** 4. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 4,847 | 2,424 |
| Reach: share of the code that a change here can break | 10.9 % | 5 % |

**Ways:** each entry takes its own.

- **a:** Cut first: what nobody needs, what stands twice, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.

**Seen by others, checked by nobody:**

- agent/notes has 24 functions that no program reaches
