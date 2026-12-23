# sedoc, stage 2: half the functions that are not pure, half the tests

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the commit that the keeper names for this group; it holds the winner of stage 1. The numbers below are of 406f75125, before stage 1. Name the commit in your last commit.
- **Your folders:** `se/internal/sedoc`, `se/internal/templates`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-sedoc-2-<your letter>`. **Wave:** 3. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Functions that are not pure | 20 | 10 |
| Lines of tests | 3,756 | 1,878 |

**Ways:** each entry takes its own.

- **a:** Pure first: hand the content in, keep the doors at the edge, then make the tests small.
- **b:** Tests first: one table in place of many tests, one proof in place of three, then make pure what still needs a set-up.

**Seen by others, checked by nobody:**

- html.go, form.go and formviews.go draw by hand, beside obs-html: SE could write notes and obs-html build the page
- home.go stands beside frontmatter.go; before one goes, the gate must keep a person's own text
- freeze.go and move.go serve old versions of templates: does any project need one?
- six parts each make a sedoc.Service with its own cache
