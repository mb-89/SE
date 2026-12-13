---
kind: story
id: Story 9
title: "develop and release SE"
---

# Story 9: develop and release SE

**Want**
As the developer of SE, I want to change SE, release it and measure each release against a plain agent, so that I know SE gets better, not only bigger.

| You do | SE does |
|---|---|
| Open SE's own repository and describe new work | Works on itself as on any SE project: its guidance loads, and the work goes through the steps |
| Start a release | Runs the release suite, then asks: run the benchmark on this version? |
| Answer, or start the benchmark by hand at any time | The benchmark agent checks the last run and what changed since, then recommends to run or to skip, with its reasons |
| Let it run in its own session, and read its report | Runs the same setup every time, and writes the result to the benchmark history: SE version, released or not, model, exact cost |
| Read the overhaul | Asks the same question for the overhauled version, released or not |

## Usage

### Open SE's own repository and describe new work
```shell
git clone https://github.com/<owner>/<repository> se && cd se
se/RUNME setup install --editable .
# expect: SE is built from this working tree; `se/RUNME setup list` shows SE as "editable, from ."
claude
# expect: SE starts as in any SE project; the status bar shows the project "se" and the step in work
```
In editable mode the session runs the SE in the working tree, and SE rebuilds when its source changes. If the tree is
broken, `se/RUNME setup install` without `--editable` brings back the release.

### Start a release
```shell
se release
# expect: runs the release suite, then asks "Run the benchmark on 0.4.0? [y/N]"
```
The release is any project's release (Story 5). The question comes from the benchmark component, a dev dependency of
SE: it is installed only in a clone of SE's own repository, so a customer's project gets no question (C12).

### Answer, or start the benchmark by hand at any time
```shell
se benchmark
# expect: the benchmark agent compares the last run with the changes since, and recommends to run or to skip, with its reasons
# expect: asks "Run the benchmark on 0.4.0? [y/N]"; runs only after a yes
```
```session
/se:benchmark
# expect: the same, in the session
```
`benchmark` is a command of the benchmark component; a component adds its own commands to `se` and `/se:`.

### Let it run in its own session, and read its report
```shell
se benchmark history
# expect: one row per run, newest first: SE version, released or not, model, exact cost
se benchmark history --head 3
# expect: the last three runs
se benchmark history status: released and model: opus*
# expect: only the runs that match the filter
```

### Read the overhaul
```shell
se overhaul
# expect: asks "Run the benchmark on the overhauled version? [y/N]"
```
