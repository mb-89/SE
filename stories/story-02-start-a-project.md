---
kind: story
id: Story 2
title: "start a project"
traces: [Guidance, Guardrails, Lean output, Efficiency]
---

# Story 2: start a project

**Want**

As a user, I want to hand SE an engineering problem in my own words. The goal is that it leads me to good design input and output.

| You do | SE does |
|---|---|
| Start a new session in your harness and pick SE as the agent | Boots and identifies itself, so you see it is running |
| Describe your problem freely | Loads only the guidance and tools the work needs, so the session is not filled with the rest. For something new, it creates a Git repository for the project |
| Answer its questions and make the decisions it asks for | Guides you with its guidance and produces outputs, kept lean: no code or prose that no requirement needs. While you work, it warns where an output breaks a guardrail, but does not stop. Work reaches the default branch only while no error is open |
| Ask how SE works, at any point | Explains the guidance it is following |
| Stop whenever you like | Drops nothing: the work stays in the project's folder, and each finished step is committed |

Assumes: your harness can load SE as an agent; today Claude Code.

## Usage

### Start a new session in your harness and pick SE as the agent
```shell
claude --agent se
# expect: the status bar shows "SE 0", no findings, "no project here yet" and "?"
```
Outside an SE project, `--agent se` picks SE; inside one, a plain `claude` does (Story 3). Without SP6, a start
report says the same.

### Describe your problem freely
```session
I need a test rig for brake pads, about 200 bar
# expect: the agent proposes the name "brake-test-rig" and, after your yes, calls `se new brake-test-rig`
# expect: the folder is a Git repository with SE's marker and settings file `se.yaml`
# expect: the status bar shows "brake-test-rig · iteration 1 · step 1.1"; only step 1.1's guidance loads
```
`se new` is a tool for the agent and a shell command; a person in a session says it in words.

### Answer its questions and make the decisions it asks for
```session
use the 300 bar pump; the 200 bar one has no margin
# expect: the agent records the design decision with its options and its reason (F8.d)
# expect: an output that breaks a guardrail is a warning with cause and remedy; the status bar's W count goes up, and the work goes on
```
The push check is shown in Story 3.

Where a step has a form, you can fill it in yourself:
```session
let me fill in the comparison myself
# expect: the agent gives a link; the form opens in the browser on your computer (IF4.h, UC21)
# expect: after you press Save the answers are in the document, and the agent goes on without a word from you
# expect: in a cloud session, a file in place of the link; you fill it in, press Save, and put it into the chat
```

### Ask how SE works, at any point
```session
/se:help how does a step work?
# expect: explains a step, the guidance it follows and its book section; runs nothing
```

### Stop whenever you like
```shell
git status --porcelain
# expect: after the session ends, lists what changed since the last commit; nothing is dropped
git log --oneline -1
# expect: the checkpoint commit of the last finished step
```
Ending a session drops no data; it does not mean that all is committed. SE commits a checkpoint after each step
(DEC3), so the work is committed often. The next session resumes from the folder as it is.
