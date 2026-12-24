---
kind: story
id: Story 9
title: "develop and release SE"
traces: [Efficiency]
---

# Story 9: develop and release SE

**Want**

As the developer of SE, I want to change SE, release it and measure each release against a plain agent. The goal is that I know SE gets better, not only bigger.

| You do | SE does |
|---|---|
| Open SE's own repository and describe new work | Works on itself as on any SE project: its guidance loads, and the work goes through the steps |
| Start a release | Runs the release suite, then asks: run the benchmark on this version? |
| Answer, or start the benchmark by hand at any time | The benchmark agent checks the last run and what changed since, then recommends to run or to skip, with its reasons |
| Let it run in its own session, and read its report | Runs the same setup every time, and writes the result to the benchmark history: SE version, released or not, model, exact cost |

## Usage

### Open SE's own repository and describe new work
```shell
git clone https://github.com/<owner>/<repository> se && cd se
se/RUNME setup install --editable .
# expect: SE is built from this working tree; `se/RUNME setup list` shows SE as "editable, from ."
claude
# expect: SE starts as in any SE project; the status bar shows the project "se" and the step in work
```
In editable mode every project of the machine runs the SE of the working tree. After a change of the source, run
`se/RUNME setup install` again: SE never builds during a session. If the tree is broken, that build fails and the
installed SE stays. To go back to a release, check out its tag with Git and run `se/RUNME setup install se`.

### Start a release
```shell
se release
# expect: runs the release suite, then asks "Run the benchmark on 0.4.0? [y/N]"
```
The release is any project's release (Story 5). The question comes from the benchmark component, a dev dependency of
SE. It is installed only in a clone of SE's own repository, so a customer's project gets no question (C12).

### Answer, or start the benchmark by hand at any time
```shell
se benchmark run
# expect: warns that a run is expensive and asks "Run the benchmark on 0.4.0? [y/N]"; runs only after a yes
se benchmark run --no-ask
# expect: runs at once
```
```session
/se:benchmark
# expect: the agent compares the last run with the changes since, and recommends to run or to skip, with its reasons
# expect: after your yes, runs `se benchmark run --no-ask`
```
`benchmark` is a command of the benchmark component. In the shell it runs the fixed setup; in a session it adds the
skill that judges whether a run is useful.

### Let it run in its own session, and read its report
```shell
se benchmark history
# expect: one row per run, newest first: SE version, released or not, model, exact cost
se benchmark history --head 3
# expect: the last three runs
se benchmark history status: released and model: opus*
# expect: only the runs that match the filter
```
