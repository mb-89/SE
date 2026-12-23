# sedoc, stage 1: half the code, half the reach

Read first: `play.md` in this folder's parent. It has the rules for each entry. Then work, and ask nobody.

- **Repository:** mb-89/SE. **Start at:** `83fe70dd3`. Name the commit in your last commit.
- **Your folders:** `se/internal/sedoc`, `se/internal/templates`, `se/internal/pages/forms`. Outside them change only what must follow a change of yours, such as the call of a function.
- **Your branch:** `provisional/ovh-sedoc-1-<your letter>`. **Wave:** 1. **Time:** two hours.

| Number | At the start | Goal |
|---|---|---|
| Lines of code | 7,934 | 3,967 |
| Reach: share of the code that a change here can break | 26.5 % | 13 % |

**Who wins:** the entry that takes away the most lines, starts of programs, reads of files, impure functions or seconds, and loses nothing. Half is the aim; a tenth at
no loss beats a half with one.

**Ways:** each entry takes its own.

- **a:** Join first: what stands twice, what only hands on, what no program reaches. Rewrite nothing that you can remove.
- **b:** An empty page: what would the simplest design of forms and documents be that passes these tests? Read the tests, the cases and the callers first, and the old code last. Write the design down in half a page, build it beside the old code, and take the old code away when the tests are green.
- **c:** Order first: decide what the callers may see, hide the rest, and take out what then has no use.

**Seen by others, checked by nobody:**

- pages/forms/widgets/shape.go reads a CUE field, and so do gate.go, choices.go and template.go of sedoc: one description of a field in sedoc is enough
- html.go, form.go and formviews.go draw by hand, beside obs-html: SE could write notes and obs-html build the page
- home.go stands beside frontmatter.go; before one goes, the gate must keep a person's own text
- freeze.go and move.go serve old versions of templates: does any project need one?
- six parts each make a sedoc.Service with its own cache
