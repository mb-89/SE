---
name: rule-ids
description: 'How a rule of SE is written: its id, its section and its fields, and the old principle numbers. Read it before you add, change or retire a rule.'
---

# Rule ids and shape

Reader: whoever designs, reviews or judges a change to se or a project that uses it, and every
place that cites a rule.

Every rule is one guidance note, `guidance/rules/<section>/<id>.md`, its id its name, cited by its
id. Other places name the id and link its note; they never restate the rule.

There is no rule book file: the rule book is the query over these notes
(`se_guidance.py collect --tags rules`), and the documentation renders it as one table.
`uv run --no-project python <se>/scripts/rule_book.py` checks the notes, and the suite runs it.

## Ids

An id is `<area>-<number>` for a cross-cutting rule and `p-<project>-<number>` for a project's
rule, lowercase, the number with at least three digits: `gen-001`, `p-se-001`. A number may grow
past 999.

The areas; no area starts with `p-`:

| Area | What it covers |
|---|---|
| `gen` | everything we do |
| `des` | software design |
| `tst` | testing and quality |
| `doc` | documentation and surfaces |
| `wrk` | work and fleet |
| `dec` | decisions |
| `pub` | publishing and security |

- **Projects:** each project has its own section, `p-` and its short name in lowercase letters and
  digits: `p-se`, `p-obs`, `p-go` for the frozen Go line. Any number of projects can be added.
- **Never reused:** a retired rule keeps its id and says why it was retired.
- **Assigned by integrators:** a worker that needs a new rule proposes it with a placeholder name
  in its field report; the integrator gives it the next free number of its section.

## The shape of a rule

Each section is a folder, `guidance/rules/<prefix>/`, whose note `rules-<prefix>.md` opens with
the heading `# <prefix>: <title>` and holds the section's prose. Each rule is the note `<id>.md` in
its section's folder, named `<id>`, which opens with the heading `# <id> <name>`, followed by these
fields:

| Field | What it holds |
|---|---|
| the rule's sentence | one sentence stating the rule |
| **Why:** | the reason |
| **Without it:** | what we lose if the rule is dropped |
| **Prevents:** | the kinds of defects it prevents, named as defect classes, not single incidents |
| **Implementations:** | one item per language or project, each linking the check, script or skill passage that does it, or saying "by judgment"; an item labelled `Go line (frozen):` records how the frozen Go line did it and does not count as a live implementation |
| **Related:** | the ids of related rules, or "none" |
| **Retired:** | only on a retired rule, the reason |

The check refuses a malformed id, a project id without `p-`, a duplicate or reused retired id, a
rule outside its section's folder, a note whose name is not its file's, and a rule missing any of
these fields; it lists, without failing, every
rule whose only implementation is "by judgment".


## Old principle numbers

The 22 design principles that came over from `main` and the rules they became.

| Principle | Rule | Name |
|---|---|---|
| 1 | gen-001 | Mechanize first |
| 2 | gen-002 | Single point of truth |
| 3 | des-001 | Locality |
| 4 | des-002 | Modularity |
| 5 | des-003 | Thin adapters |
| 6 | des-004 | One door per outside thing |
| 7 | tst-001 | Fakes that behave |
| 8 | tst-002 | Fast tests |
| 9 | tst-003 | Measured performance, no blind waits |
| 10 | tst-004 | Every mechanical rule is a check |
| 11 | wrk-001 | GitHub is the only shared state |
| 12 | wrk-002 | One work system |
| 13 | wrk-003 | Every session starts at the newest integration branch |
| 14 | gen-003 | Fail open for advice, closed for enforcement |
| 15 | dec-011 | Persons decide, agents execute |
| 16 | gen-004 | Blameless |
| 17 | gen-005 | Consistency |
| 18 | doc-001 | Talk only about what you own |
| 19 | doc-002 | Write for your reader |
| 20 | wrk-004 | The fleet works, sessions discuss |
| 21 | doc-006 | The rule of five |
| 22 | wrk-005 | Steer before, check at the push |

The principles file's "How code is written" became `des-005` to `des-015`.
