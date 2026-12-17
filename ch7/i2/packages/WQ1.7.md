---
id: WQ1.7
title: se next names a foreign project
group: WQ1
serves: [F7.f, F13]
in: [WQ1.2, WQ1.6]
where: [se/internal/work/next.go, se/internal/work/module.go]
estimate_min: 20
---
# WQ1.7 se next names a foreign project

Outcome: in a repository that is not an SE project, `se next` says so and names the project folder, instead of "not
derived yet".

Bottom line: `next/get` checks for `se.yaml` first. Without it, it answers with the folder and the remedy, and reads
nothing else.

## For the person

- `se next` in a repository with no `se.yaml` now prints:
  `foreign: their-repo is no SE project: SE keeps no state here` and
  `remedy: add se.yaml at the top of the repository to make it an SE project`.
- Choice: the remedy names the file, not `se new`, because `se new` is not built yet (MS1.1 finding 3).

## Interfaces

| Way | Who calls | Through what | Answer |
|---|---|---|---|
| next/get | `se next`, the agent's `se_next` | hub request `next/get` | `#Answer.text`: the two lines above in a foreign project |

`work.Answer` gets the field `Foreign` (the folder); `Answer.Text` writes it first.

## Tests

- `TestNextNamesAForeignProject` (work): no `se.yaml`, folder `their-repo`: the two lines.

## Red

- `next/get gave "broken: the step states are not derived yet: work/state holds none\nremedy: wait until the Work
  queue has read the repository, then ask again"; want "foreign: their-repo is no SE project: …"`.

## Design output

### For the person

- **Outcome reached on the live path.** After `RUNME setup install`, `se next` in a new Git repository `their-repo`
  with no `se.yaml` printed the two lines, exit 0.

### Findings

- None.

### Time

- **Work:** 10 min. **Overhead:** 5 min. **Lost:** 0.
