---
kind: story
id: Story 5
title: "deliver"
traces: [Guardrails]
---

# Story 5: deliver

**Want**
As a user, I want to release my project, so that I can rely on it being right.

| You do | SE does |
|---|---|
| Say that the project is ready to release | Checks it with every guardrail at full strictness, and shows what passes and what does not |
| Fix what failed, or ask SE to fix it | Checks again, until everything passes |
| Confirm the delivery | Pushes it to the release branch and tags the release there |
| A day later, open the project's pages | Has published the documentation of the release, and of the development version beside it |

## Usage

### Say that the project is ready to release
```session
/se:release
# expect: runs every guardrail at full strictness; lists what passes and what fails
```
```shell
se release
# expect: the same; exit 1 while anything fails
```

### Fix what failed, or ask SE to fix it
```shell
se release
# expect: exit 0 once everything passes; asks "Release 1.2.0? [y/N]"
```

### Confirm the delivery
```shell
y
# expect: the commit is on `release`, tagged v1.2.0
```
```page
release confirmation: press "Release 1.2.0"
# expect: the same, from a cloud session
```
Confirming a release is a reserved act (F64): the person answers in the terminal, or blesses the issue of the release,
never the agent. There is no `--yes`.

### A day later, open the project's pages
```session
# expect: the status bar's "?" links the documentation; it links the release and the development version beside it
```
There is no `se pages`.
