---
title: "5.1 Pugh matrix: SE architecture, iteration 2"
obs: {bless: pending}
---

# Which architecture SE is built on

## Current situation

Old SE is a command-line toolset with a Claude Code plugin. A RUNME script installs it, a session hook starts it, shell hook
scripts guard the agent's tool calls, and guidance is chosen by tags. Reserved acts are typed by the person in a
terminal command. An integrator agent lands each change after a local verdict, and a rewind benchmark measures it
against a plain agent. Its author uses it on one project at a time. Chapter 4 fixed one block for every candidate:
an embedded hub per machine that all parts talk through, one workspace per project.

## The problem

The benchmark (stage 2, ICAE-Bench and SlopCodeBench) shows old SE costs 24% to 92% more than a plain agent for the
same pass rate. Every SE run hit friction: 248 refusals in 72 ICAE runs. Its process redoes its steps at every
change (156 of 156 checkpoints) and ends before the code is checked. It has no way for a colleague to take work, no
second front (design ahead while blessed work is built), and the person answers by pasting files back. Chapter 3
holds the requirements a new architecture must meet.

## What others do

- Spec Kit and OpenSpec keep a spec and a task list as Markdown in the repository; agent commands walk the steps, and
  done is a ticked box, so resuming starts at the first open box
  ([spec-kit-implement](https://skills.sh/ahgraber/skills/spec-kit-implement)).
- BMAD's `bmad-help` reads a catalog of workflows, finds which are done by the files in the output folders, and
  recommends the next one ([workflow map](https://docs.bmad-method.org/reference/workflow-map/)).
- beads keeps open work as a JSONL file in the repository with a merge driver; `bd ready` lists work with no open
  blockers and `bd update --claim` takes an item in one step ([beads](https://github.com/steveyegge/beads)).
- Taskmaster keeps tasks in `tasks.json` and ranks the next one by priority and dependencies
  ([claude-task-master](https://github.com/eyaltoledano/claude-task-master)).
