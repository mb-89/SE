---
kind: story
id: Story 6
title: "remove SE"
traces: [Quality]
---

# Story 6: remove SE

**Want**
As a user, I want to remove SE completely with one command, so that nothing of it is left on my machine. My projects keep their files.

| You do | SE does |
|---|---|
| Run SE's uninstall command, the counterpart of the line that installed it | Removes everything it installed, and deregisters itself from your harnesses |

## Usage

### Run SE's uninstall command, the counterpart of the line that installed it
```shell
se/RUNME.cmd setup remove
# expect: exit 0
# expect: nothing of SE is left on the machine; the harnesses no longer list SE
# expect: the projects keep every file
```

`setup remove` is the counterpart of `setup install` (iteration 1). There is no `se uninstall`.
