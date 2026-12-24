---
kind: story
id: Story 7
title: "SE learns from its own work"
traces: [Guardrails, Tools]
---

# Story 7: SE learns from its own work

**Want**
As a user, I want SE to learn from its own work, so that steps we repeat become tools and the work gets faster.

| You do | SE does |
|---|---|
| Work as usual | Logs every step with its time and the commands it ran |
| Say "make a note of this", at any time | Writes the note in your words, with where it came from, and goes on |
| Let a worker finish its package | Wraps the worker's notes into a field report. Both pass the private check first, so nothing private leaves the session. The notes of your own sessions stay private, in a notes artifact or on your machine, until a gate or a retro collects them |
| Read the retro, which comes every few iterations, or when you ask for it | Shows where the time went, what repeated, which rules of the sentinel were overridden, and the notes and field reports since the last retro. Proposes tools and changes for the costliest steps |
| Answer the decisions of the retro on its issue | Writes one issue for each decision that you bless, and that waits for your bless. Then it builds the tool and runs that step through it from then on |
| Every few retros, read the overhaul at the start of the retro | Runs the overhaul first, and the retro report includes it: guidance, tools or guardrails to switch off |

## Usage

### Work as usual
SE logs each step with its time and the commands it ran. There is no `se log`: the retro reads the log, and the
agent answers a question about it.

### Say "make a note of this", at any time
```session
/se:note writing the examples took longer than the requirement
# expect: says "noted"; the note keeps your words and where it came from; the status bar's N count goes up
```

### Let a worker finish its package
A worker writes its field report when its work is done, after the private check. There is no `se reports`: the retro reads them, and it collects the open notes of the local sessions.

### Read the retro, which comes every few iterations, or when you ask for it
```session
/se:retro
# expect: writes the retro report: where the time went, what repeated, which rules of the sentinel were overridden, the notes and
# expect: field reports since the last retro, and proposals for the costliest steps; gives the link to the report
```
The retro is agent-led, so it has no shell form.

### Answer the decisions of the retro on its issue
```session
I answered the retro on its issue
# expect: the report shows "Blessed." with your words from the issue; one issue of it waits for your bless, and once it is built the step runs through the tool
```

### Every few retros, read the overhaul at the start of the retro
```session
/se:retro
# expect: an overhaul is due: runs it first, then the retro; the retro report includes the overhaul
# expect: proposes guidance, tools or guardrails to switch off, each with its evidence
```
There is no `/se:overhaul`: the retro checks whether an overhaul is due before it starts.
