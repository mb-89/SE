# app, stage 2: half the functions that are not pure, half the tests

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the commit that the keeper names for this group; it holds the winner of stage 1. The numbers below are of 83fe70dd3, before stage 1. Name the commit in your last commit.
- **Your folders:** `se/internal/app`, `se/internal/cli`, `se/internal/api`, `se/internal/install`, `se/internal/runme`, `se/internal/tools`, `se/cmd/se`, `se/cmd/runme`, `se/cmd/se-hook`, `se/modules.go`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-app-2-<your letter>`. **Wave:** 2. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Functions that are not pure | 102 | 51 |
| Lines of tests | 15,699 | 7,850 |

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Pure first: hand the content in, keep the doors at the edge, then make the tests small.
- **b:** Tests first: one table in place of many tests, one proof in place of three, then make pure what still needs a set-up.

**Seen by others, checked by nobody:**

- app.go names by hand which function answers a command; a table for each module would do
