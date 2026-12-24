# Still wanted after the sweep, line comments

## The comments of a returned page become notes

- **What:** `se form` reads the comments of a returned document, and each becomes a note. For other pages there is no such way. The parts
  that waited for one are out: no program called them. Open point 1 of #2988 wants this and has no issue.
- **For whom:** the person who shares a page for review (Story 15) and gets it back with remarks.
- **How big:** small. The import of `se form` in `internal/pages/review` can take the copies. A command and the part that answers it are missing.
- **Proposal:** build it when somebody shares a page that is no document. Each comment then becomes one note, marked as from outside and
  not checked.
