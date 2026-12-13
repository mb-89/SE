---
kind: story
id: Story 7
title: "SE learns from its own work"
---

# Story 7: SE learns from its own work

**Want**
As a user, I want SE to learn from its own work, so that steps we repeat become tools and the work gets faster.

| You do | SE does |
|---|---|
| Work as usual | Logs every step with its time and the commands it ran |
| Say "make a note of this", at any time | Writes the note in your words, with where it came from, and goes on |
| Let a session end | Wraps its notes into a field report. Both pass the private check first, so nothing private leaves the session |
| Read the retro, which comes every few iterations, or when you ask for it | Shows where the time went, what repeated, which guards were overridden, and the notes and field reports since the last retro. Proposes tools and changes for the costliest steps |
| Accept a proposal | Builds the tool and runs that step through it from then on |
| Read the overhaul, which comes every few retros | Proposes guidance, tools or guardrails to switch off |

## Usage

### Work as usual
```shell
se log --last 5
# expect: the last five steps, each with its time and the commands it ran
```

### Say "make a note of this", at any time
```shell
se note "Writing the examples took longer than the requirement"
# expect: says "noted"; the note keeps your words and where it came from
```

### Let a session end
The session's end writes its field report.
```shell
se reports --last 1
# expect: the field report of the last session, after the private check
```

### Read the retro, which comes every few iterations, or when you ask for it
```shell
se retro
# expect: where the time went, what repeated, which guards were overridden, the notes and reports since the last retro
# expect: proposals, numbered, for the costliest steps
```

### Accept a proposal
```shell
se retro accept 2
# expect: builds the tool; the step runs through it from then on
```

### Read the overhaul, which comes every few retros
```shell
se overhaul
# expect: proposes guidance, tools or guardrails to switch off, each with its evidence
```
