# git-door, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** `cc12e4c1d`. Name the commit in your last commit.
- **Your folders:** `se/internal/io/vcs`, `se/internal/io/forge`, `se/internal/issues`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-git-door-1-<your letter>`. **Wave:** 1. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 6,281 | 3,140 |
| Reach: share of the code that a change here can break | 46.7 % | 23 % |

**Ways:** each entry takes its own.

- **a:** Cut first: what nobody needs, what stands twice, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.
- **c:** Order first: decide what the callers may see, hide the rest, and cut what then has no use.

**Seen by others, checked by nobody:**

- 31 of the 40 functions of io/forge are reached by no program, and the flow tool has a client for GitHub too
