# The head of a page is read once

- **What is different:** the reader of a page took its front matter apart up to five times: for the kind, the statement, the facets, and what
  they trace to. Now `headOf` reads it once, and the kind of a heading or its ID comes from one small function (`deepest`).
  The function `items.IsItem` is gone: only `items.Mark` called it, and `Mark` still gives its answer.
- **For whom:** nobody sees it. All pages of this repository, and 12 broken forms of each, give the same definitions, IDs, links
  and fields as before (402 pages, 5,000 texts, compared byte for byte).
- **What is lost:** nothing.
- **Back:** the commit alone.
