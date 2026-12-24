# One maker of a finding

**What is different.** Five checks built `msg.Finding` by hand, each with its own rule for the ID. All call `store.New` now. One ID changed: a Markdown
file of SE with TOML front matter gives `datalang.other@<path>:1`, before it was without `:1`.

**For whom.** Only the tests of SE run this rule, so nobody sees it.

- **The harm** that the copies prevented: an import cycle, which the package `checks/store` ends.
- **The one rule** that does: `store.ID`.
- **What is lost:** nothing.

**How it comes back:** revert the commit "one maker for each finding".
