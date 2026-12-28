---
name: glossary
description: "Glossary (all chapters)"
kind: rule
---

# Glossary (all chapters)

- Monitor: a background check that reports findings.
- Finding: a monitor's report, with a severity: info, warning, error or critical.
- Guard: a check that stops work, for example a push while an error is open. Each has a level in the settings; an override is logged.
- Action: one tool call of an agent.
- Dev branch: `main`, the default branch; work is merged into it through pull requests (C1.b).
- Release: a tagged version of the repository and its artifacts, prepared on the branch `release`.
- Release suite: the tests a release runs: every suite-only test, and every test without a passing result.
- Marker file: the file that makes a repository an SE project. Without it, the project is foreign.
- Private check: removes from anything that leaves a session what is on the private list.
- Field report: what a session reports when it ends, from its notes.
- Review notes: what a gate review writes for the review of a later chapter.
- Affected test: a test that a change is proven to reach.
- Contract: the tests that state what a part's users need from it.
- Region: a marked part of a file that implements one design element. Glue belongs to what it connects.
- Harness: the program that runs the agent, such as Claude Code.
- Project state: where each item stands in the process: which steps are green, out of date or unknown, and what is blessed, frozen or backlogged. Derived from the repository, never stored.
- Checkpoint: the recorded end of a step, from which a step counts as green.
- The plan: the order of the work packages, made in 6.7; the queue follows it.
- Bless: a person's approval of a work item's design input or output. A blessed input is frozen.
- Tab: one part of a work item's page that a person can send back with a note.
- Pool: the waiting actions of one role.
- Registry: the one list of SE's commands, tools and steps; the shell commands, session commands and agent tools are generated from it, each where its command declares a place.
- Operation log: the one log of what SE did, with timestamps (Q14).
- Private list: what the private check removes.
- Autonomy: what an actor may decide alone, on rungs from lowest: blocked, mechanical, operational, tactical, strategic, ideation. A reserved act needs the top rung (F64).
- Stream: a group of work packages that runs in parallel with others, with sync points (F58).
- Named value: a value defined once and used by name (F63).
- Reference machine: the cloud box; absolute times hold there (Methods: Timing budgets).
- Worker: see C1.
- Hub: the one message bus every SE function talks through (DEC17, CR-15 in changes/CR-15.md).
- Door: a function that touches the outside (the person, the agent, Git, the installation, colleagues, the benchmark).
- Fixed block: a part every candidate keeps as given, such as the hub or the RUNME script.
- Warm index: SE's in-memory picture of the project, read from memory and updated on change (Q21).
- ACP: the Agent Client Protocol, through which an editor drives a coding agent.
- APM: the Agent Package Manager, which installs one package into several harnesses.
