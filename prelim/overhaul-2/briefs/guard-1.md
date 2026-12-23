# guard, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** `83fe70dd3`. Name the commit in your last commit.
- **Your folders:** `se/internal/process`, `se/internal/guard` without `se/internal/process/guards`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-guard-1-<your letter>`. **Wave:** 1. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 3,210 | 1,605 |
| Reach: share of the code that a change here can break | 15.1 % | 8 % |

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.

**Seen by others, checked by nobody:**

- process/guidance.go has its own way to split front matter, beside keep.Cut
