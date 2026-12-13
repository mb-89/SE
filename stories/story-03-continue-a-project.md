---
kind: story
id: Story 3
title: "continue a project"
---

# Story 3: continue a project

**Want**
As a user, I want to pick up a project where I left it, on any machine, and be guided step by step, so that the work can span many sessions and I never need to know the process.

| You do | SE does |
|---|---|
| Open the project's repository, or clone it on another machine, and start a session with SE | Boots, identifies itself, and reads the project's state from the repository |
| Meet a term or an abbreviation you do not know | Explains it in one line, and links its entry in the glossary |
| Ask "what do we do next?", as often as you like | Knows where the work stands in the process, and proposes a good next step |
| Agree, or say what to do instead | Does it, through agents of its own if the work is long, and stays free to talk to you while they work |
| Write the requirements with SE | Asks where it lacks something, instead of assuming. One way: it asks for concrete examples of what you expect, input and output |
| Correct SE when it gets something wrong | Takes the correction, and keeps it in later sessions |
| Your agent pushes straight to the default branch with git | Refuses while an error is open, and names SE's command that checks the work before it pushes |
| Read what SE says | Speaks simple technical English, gets to the point, and gives it a structure. When it needs you, it says so and names the one thing |
| Your agent's tokens run out for the day | Its commands still work from the command line: you go on by hand, and SE still checks the work |

## Usage

### Open the project's repository, or clone it on another machine, and start a session with SE
```shell
git clone https://github.com/<owner>/<project>.git && cd <project> && claude
# expect: the start report says "SE 0.3.0", the project, "chapter 3, step 3.2 in work" and the documentation link
```
A plain `claude` starts SE in an SE project: the project's `.claude/settings.json` names SE as its agent. Outside a
project, `claude --agent se` starts it.

### Meet a term or an abbreviation you do not know
```session
/se:help what is DSM?
# expect: the glossary entry's line, then its link; runs nothing
```
In the shell, `se help` searches the same entries and starts no agent:
```shell
se -h
# expect: prints the help of se and lists its commands
se help DSM
# expect: the glossary entry's line, then its link
se help gate
# expect: no exact entry: lists the entries that match, one line each
```

### Ask "what do we do next?", as often as you like
```session
/se:help what do we do next?
# expect: names `se next`, says what it does and how to call it; runs nothing
/se:next
# expect: proposes one step with its reason
# expect: changes no file, commit or setting
```

### Agree, or say what to do instead
Plain words answer the proposal of `/se:next`; there is no command.
```session
yes
# expect: starts step 3.2; long work goes to its own agents, and the chat stays free
no, first fix the glossary
# expect: fixes the glossary first
```

### Write the requirements with SE
```session
the rig must hold 200 bar
# expect: asks for an example: the input and the output you expect
/se:check
# expect: the list of open findings, critical first, then errors, warnings and information
# expect: the requirement without an example is a finding in it
/se:check --head 5
# expect: the first five findings
/se:check requirement and not info
# expect: only the findings that match the filter
```
`se check` runs no check. The language server and the monitors keep the list of open findings current; `se check`
shows it.

### Correct SE when it gets something wrong
```shell
se correct "Call it a test rig, not a test bench"
# expect: says "kept for this project"; the next session's start report lists it
```

### Your agent pushes straight to the default branch with git
```shell
git push origin main
# expect: refused while an error is open; names `se push`
```

### Read what SE says
Every answer ends with "Needs you:" and one thing, or "Needs you: nothing".

### Your agent's tokens run out for the day
```shell
se next
se check
se push
# expect: the same results as through the agent
```
