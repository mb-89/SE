# learn, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** `83fe70dd3`. Name the commit in your last commit.
- **Your folders:** `se/internal/learn`, `se/tools/benchmark`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-learn-1-<your letter>`. **Wave:** 1. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 10,918 | 5,459 |
| Reach: share of the code that a change here can break | 30.0 % | 15 % |

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.

**Seen by others, checked by nobody:**

- learn/notes has 27 functions that no program reaches
- the retro and the overhaul have 11,400 lines, the second biggest place in SE
