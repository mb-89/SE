---
kind: story
id: Story 4
title: "work on a foreign project"
traces: [Guidance]
---

# Story 4: work on a foreign project

**Want**

As a user, I want SE's help in a project that SE does not manage. Then I can work there under that project's own house rules.

| You do | SE does |
|---|---|
| Start SE in a repository without SE's marker file | Treats it as foreign: works as usual, but the project's house rules win over its own, and its guardrails do not fire |
| Remove the marker file from one of your SE projects | Treats that project as foreign too: it still recommends, but its guardrails stop firing |

## Usage

### Start SE in a repository without SE's marker file
```shell
cd someone-elses-repo && claude --agent se:se
# expect: the status bar stays, with "?" for each count, and says "No SE marker found: SE does not manage this project"; the project's house rules win
# expect: findings are advice only: the counts show, and the sentinel refuses nothing
```
A repository is foreign when it has no `se.yaml`, or when its `se.yaml` holds only sections of other tools, such as `runme:`.

### Remove the marker file from one of your SE projects
Does `se.yaml` hold sections of other tools, such as `runme:`? Then keep the file, and remove the key `project:` and SE's
other keys from it. Else delete it:
```shell
git rm se.yaml && git commit -m "leave SE"
git push
# expect: the sentinel refuses nothing; SE still recommends
```
