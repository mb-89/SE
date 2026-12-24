---
kind: story
id: Story 9
title: "develop and release SE"
traces: [Efficiency]
---

# Story 9: develop and release SE

**Want**

As the developer of SE, I want to change SE and release it. The goal is that SE gets better, not only bigger.

| You do | SE does |
|---|---|
| Open SE's own repository and describe new work | Works on itself as on any SE project: its guidance loads, and the work goes through the steps |
| Start a release | Runs the release suite, then asks for your yes |

## Usage

### Open SE's own repository and describe new work
```shell
git clone https://github.com/<owner>/<repository> se && cd se
se/RUNME.cmd setup install --editable .
# expect: SE is built from this working tree; `se/RUNME.cmd setup list` shows SE as "editable, from ."
claude
# expect: SE starts as in any SE project; the status bar shows the project "se" and the step in work
```
In editable mode every project of the machine runs the SE of the working tree. After a change of the source, run
`se/RUNME.cmd setup install` again: SE never builds during a session. If the tree is broken, that build fails and the
installed SE stays. To go back to a release, check out its tag with Git and run `se/RUNME.cmd setup install se`.

### Start a release
```shell
se release
# expect: runs the release suite, then asks for your yes; nothing is released before it
```
The release is any project's release (Story 5).
