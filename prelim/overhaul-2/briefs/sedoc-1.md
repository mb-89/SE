# sedoc, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** the head of `provisional/ovh-joined` when you begin. The numbers below are of 83fe70dd3. Name the commit in your last commit.
- **Your folders:** `se/internal/sedoc`, `se/internal/templates`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-sedoc-1-<your letter>`. **Wave:** 5. **Time:** one hour.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 5,191 | 2,596 |
| Reach: share of the code that a change here can break | 37.3 % | 19 % |

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** Write it new: read what the callers and the tests ask for, and write the smallest thing that gives it.

**Seen by others, checked by nobody:**

- html.go, form.go and formviews.go draw by hand, beside obs-html: SE could write notes and obs-html build the page
- home.go stands beside frontmatter.go; before one goes, the gate must keep a person's own text
- freeze.go and move.go serve old versions of templates: does any project need one?
- six parts each make a sedoc.Service with its own cache
