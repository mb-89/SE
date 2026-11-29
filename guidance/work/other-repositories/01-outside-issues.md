---
name: other-repositories-outside-issues
description: 'other-repositories: Outside issues.'
---

## Outside issues

An outside issue reaches a repository from outside the fleet: from the person's other side or any
other source. It arrives unlabelled and nothing is asked of whoever files it; the fleet tells its
own issues apart instead, and SE labels it once it routes it ([Issues](../02-issues.md)):

- Every issue the fleet files carries the hidden marker `<!-- se:fleet -->` in its body: the issue
  templates hold it, and `file` and `backlog file` add it. An issue labelled `field-report` (one of
  the old field-report issues) counts as marked.
- `se.toml` `[outside]` names each repository SE watches with its cut-off, the last issue number
  that existed before the marker (`"<host>/<owner>/<repo>" = <number>`); issues up to it are known,
  never outside issues.
- An outside issue is handled once its body or one of its comments carries `<!-- se:handled -->`,
  so the record lives on the issue itself.
- Routing one (`work_tickets.py route`) is one edit: its title becomes its name, given or
  derived from the first five words of its title, and it gets the work labels.
  - Its body, unchanged above, gets the handled marker and one section headed Routing: a
    `Routed from:` line with the original title, then the
    [work.md](../../../.github/ISSUE_TEMPLATE/work.md) sections it lacks, one heading level down,
    with a Package kind naming `route --type` where they have none.
  - Every reader of the issue's sections reads these as its own; `field-report --check` enforces
    the numbered requirements there, named "Routing".
- `work_tickets.py intake --outside` lists the open, unmarked, unhandled issues above each
  cut-off, read in one query. What SE does with each is its
  [outside-issue routine](../../se/04-outside-issues.md).
