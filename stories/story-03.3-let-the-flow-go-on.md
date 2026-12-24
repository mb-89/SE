---
kind: story
id: Story 3.3
title: "let the flow go on with one sentence"
traces: [Efficiency]
---

# Story 3.3: let the flow go on with one sentence

**Want**

As a user, I want to open a new agent session and say only that we go on with a project. The goal is that the agents work, and that I see at once what waits for me.

| You do | SE does |
|---|---|
| Say it in the folder of a project that has a flow | Looks what agents can do now, and starts or wakes the integrator. It asks you nothing |
| Say it in a folder above several projects | Finds the flow of the project you named, and does the same |
| Say it when only you have something to do | Starts no integrator and wakes none. It says that agents have nothing to do, and what waits for you |
| Name two projects, of which one has work for agents | Starts the integrator of that one alone |
| Answer issues in the cockpit while a worker runs | The next report of a worker starts a round, and that round takes all your answers |
| Answer an issue while no worker runs | The integrator looks by its own timer, at most 45 minutes later, and starts what you answered. It looks at its workers too |
| Answer nothing for some hours | After four looks with no work and no worker the integrator closes itself. Your next "let's continue" starts a new one |
| Read the answer | A few lines: what runs, how many issues wait for you, the first ones, and the link to the cockpit |

## Usage

### Say it in the folder of a project that has a flow
```session
let's continue working on rig
# expect: starts the integrator of rig, with no question before it
# expect: names the issue that waits for you, with the link to the cockpit
```
You need no command and no name of a tool or an agent. The look comes first, then the start.

### Say it in a folder above several projects
```session
let's continue working on rig
# expect: the session start names the command that leads into the flow of rig
# expect: starts the integrator of rig, with no question before it
```

### Say it when only you have something to do
```session
let's continue working on SE
# expect: in the folder of SE: finds no work for agents, and starts and wakes nothing
# expect: in the folder above: finds no work for agents, and starts and wakes nothing
# expect: says that 157 issues wait for you, with the first ones and the link to the cockpit
```
An issue that waits for you is no work for an agent. A finished output that the merge left to you is none either, until it changes.

### Name two projects, of which one has work for agents
```session
let's continue working on SE and rig
# expect: in the folder above: starts the integrator of rig, and wakes the one of SE not
# expect: in the folder of SE: starts the integrator of rig, and wakes the one of SE not
```

### Answer issues in the cockpit while a worker runs
```session
# expect: the report of a worker starts a round: it takes the two issues you blessed and the one you sent back, with no word from you
```
The cockpit writes your answer on the issue, and wakes no agent.

### Answer an issue while no worker runs
```session
# expect: an integrator ends its turn with one timer to itself, of 45 minutes
# expect: when the timer rings it finds the issue you blessed, and starts a worker for it
# expect: when a worker has died without a word, the timer finds it, and a new worker gets the issue
```
You do not want to wait? Say "go on" to the agent you talk to. You want other times, more looks or none? Say it.

### Answer nothing for some hours
```session
# expect: after the fourth look with no work the integrator says so, and closes itself
let's continue working on SE
# expect: with work again, starts a new integrator, for the old one is closed
```

### Read the answer
No more than some lines, in simple technical English. The questions and the choices of each issue stand in the cockpit.
