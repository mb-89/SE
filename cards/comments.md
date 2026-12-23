# Still wanted after the sweep, line comments

## The comments of a returned page become notes

- **What:** `internal/pages/review` reads the comments out of a page that comes back, and `pages/data.ReadBack` takes the data
  back out of it. The name `pages/import` has a caller's side and no answer. Open point 1 of #2988 wants this and has no issue.
- **For whom:** the person who shares a page for review (Story 15) and gets it back with remarks.
- **How big:** small. The parts and their tests exist. A command `se review import <file>` is missing, and the part that answers
  `pages/import`.
- **Proposal:** build it: each comment becomes one note, marked "from outside, not verified". Until then the parts stay as they are.
