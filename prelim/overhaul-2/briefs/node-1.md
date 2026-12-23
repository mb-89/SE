# node, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/se-flow. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of 39d312d56. Name the commit in your last commit.
- **Your folders:** `src/node`, `src/commands`, `contract` without `src/node/runner`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-node-1-<your letter>`. **Wave:** 3. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 6,703 | 3,352 |
| Reach: share of the code that a change here can break | 14.4 % | 7 % |

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.
