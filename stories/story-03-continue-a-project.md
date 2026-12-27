---
kind: story
id: Story 3
title: "continue a project"
traces: [Guidance, Lean output, Without an agent]
---

# Story 3: continue a project

**Want**

As a user, I want to pick up a project where I left it, on any machine, and be guided step by step. The goal is that the work can span many sessions and I never need to know the process.

| You do | SE does |
|---|---|
| Open the project's repository, or clone it on another machine, and start a session with SE | Boots, identifies itself, and reads the project's state from the repository |
| Meet a term or an abbreviation you do not know | Explains it in one line, and links its entry in the glossary |
| Ask "what do we do next?", as often as you like | Knows where the work stands in the process, and proposes a good next step |
| Agree, or say what to do instead | Does it, through agents of its own if the work is long, and stays free to talk to you while they work |
| Write the requirements with SE | Asks where it lacks something, instead of assuming. One way: it asks for concrete examples of what you expect, input and output |
| Correct SE when it gets something wrong | Takes the correction for the rest of the session, and notes it for the next retro |
| You or your agent push straight to the default branch with git | Refuses while an error or a critical finding is open, and says how many are open. The agent pushes only through SE's push tool |
| Read what SE says | Speaks simple technical English, gets to the point, and gives it a structure. When it needs you, it says so and names the one thing |
| Your agent's tokens run out for the day | Its commands still work from the command line: you go on by hand, and SE still checks the work |
| Work on the first chapters with SE | Does one step at a time with you: asks, proposes, shows, and writes down what you decide. At the end of the chapter you decide on the whole of it once. After chapter 4 it asks you only at the start and end of a chapter and at a real choice |

## Usage

### Open the project's repository, or clone it on another machine, and start a session with SE
```shell
git clone https://github.com/<owner>/<project>.git && cd <project> && claude
# expect: the status bar shows "SE 0", the counts of findings, "brake-test-rig · iteration 2 · step 3.2" and "?"
```
The status bar above the prompt shows that SE runs; there is no start report. From left to right:
- `SE 0`: SE and its major version, in every folder, as one link: a click prints the versions of SE and of each installed
  component, as `se/RUNME setup list` does. Behind the version of SE stands the day of the installed code. A `*` behind it
  marks an update, and the list then shows what is new. Ask for it in your words: the agent runs `se update`, and the
  session goes on with the new version.
- `Q3`: the items that wait for you, only while the work has a queue for you.
- `N2`: the open notes, as a link that opens them.
- `S4`: the specification issues up to the step in work: trace errors, suspects and what no requirement needs; a link
  to them in the cockpit.
- `I2 W1 E0 C0`: the open information, warnings, errors and criticals. Each is a link to its list. A part of SE that
  does not run properly is a critical.
- What is in work: the project, the iteration and the step, or a short text the agent sets when it starts other work.
- `[?]` at the right border of the second line, under `[+]`: a link that shows `/se:help <question>` and the link to the documentation.

A session with several repositories starts in the folder above them. There the counts are the sum over the projects one
folder down. The state names its project, and goes to the next one every 10 seconds.

The bar always has two lines; `[+]` opens the list under them. The status bar rests on spike SP6. If SP6 fails, the start report and `se check` stay.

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
# expect: while the requirement has no example, it is a warning: the status bar's W count goes up
```
The language server and the monitors keep the list of open findings current. The status bar's counts link to it, and
the list takes the filter language.

### Correct SE when it gets something wrong
```session
call it a test rig, not a test bench
# expect: uses "test rig" for the rest of the session
# expect: notes the correction; the next retro lists the note and decides whether it becomes a rule
```
There is no `se correct` command. A rule must justify its existence: a correction does not change the rules by
itself, also not for a forbidden word.

### You or your agent push straight to the default branch with git
```shell
git push origin main
# expect: refused while an error or a critical finding is open; says how many of each are open
# expect: with none open, the push goes through
```
```session
push it
# expect: the agent calls `se push` once, with no script around it
# expect: a raw `git push` by the agent is refused and names `se push`
```
SE's Git hook applies the same rules to every push in a managed folder, by a person or an agent (F26.d). `se push` is
a tool for the agent only, answered by the Work queue (DEC-U24); the shell has no `se push`.

### Read what SE says
Every answer ends with "Needs you:" and one thing, or "Needs you: nothing".

### Your agent's tokens run out for the day
```shell
se next
se status
git push
# expect: the same results as through the agent
```

### Work on the first chapters with SE
```session
let's write the vision
# expect: asks what it lacks and shows the text; step 1.1 waits for your yes, and nothing is committed
good, take it
# expect: ends step 1.1, and keeps your words with the time and the session
```
You press nothing: your words end the step. SE finds them in what you typed, so the word of the agent is not enough. The agent
decides whether they mean yes, and you find them in `docs/gates/decided/1.1.md`. The setting `process.with-person` names the last chapter whose every step is done so,
4 by default.
