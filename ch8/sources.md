---
title: "Chapter 8 method: sources"
date: 2026-12-08
---

# Chapter 8 method: sources

Online search on 8 Dec 2026, for the chapter 8 method (the build, also unattended). Each source with what it gave the method.

## Long-running agent work

| Source | What it gave | Link |
|---|---|---|
| Anthropic, "Effective harnesses for long-running agents" (J. Young, 26 Nov 2025) | Four failure modes and their fixes. The agent does too much at once: one feature per session. It declares the job done too early: a feature list, all "failing" at the start, where the agent may change only the pass field ("It is unacceptable to remove or edit tests"); JSON, because the model changes it less than Markdown. It leaves bugs and no notes: each session starts by reading the progress file and the git log and running a basic end-to-end test; it ends with a commit and a progress note. It marks a feature done without a real test: test as a user would. | https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents |
| Anthropic, "Harness design for long-running application development" (24 Mar 2026) | Separate the agent that does the work from the agent that judges it: "out of the box, Claude is a poor QA agent"; it found issues, then talked itself into approving. Before each chunk, builder and evaluator agree a contract of what "done" means and how it is tested. A planner keeps the builder from under-scoping. With a stronger model, fewer structures are needed; the evaluator pays where the task is beyond what the model does reliably alone. | https://www.anthropic.com/engineering/harness-design-long-running-apps |
| Practitioner reports on unattended Claude Code runs (2026) | Hard limits: tool allowlists, caps on turns, time and cost, worktree isolation, protected files, a kill switch. A stop hook that lets the agent finish only when machine-checkable criteria pass ("the gate decides whether the task is done, not the model"). Before the run: commit a rollback point, branch, write the success conditions, and a "write a TODO and go on" rule for a block. Review stays, but asynchronous. Secondary sources. | https://stevekinney.com/courses/agentic-engineering-playbook/patterns-for-running-unattended-work ; https://dev.to/yurukusa/i-let-claude-code-run-unattended-for-108-hours-heres-every-accident-that-happened-51cm |

## Building and integrating (any engineering field)

| Source | What it gave | Link |
|---|---|---|
| ISO/IEC/IEEE 15288:2023, Implementation (6.4.7) and Integration (6.4.8) processes | Implementation realizes a system element to its design; integration assembles the elements, checks the interfaces, and has a strategy (an order). Purposes and outcomes are normative; activities support them. | https://en.wikipedia.org/wiki/ISO/IEC_15288 |
| "Not rocket science" rule (G. Hoare, bors) | Keep a branch that always passes all tests: merge first, test the merged tree, then move the branch. Already chosen in DEC8 (K7.4). | https://graydon2.dreamwidth.org/1597.html (not read: the site refuses automated reads; known from DEC8) |
| Test-driven development (K. Beck); outside-in, double-loop TDD (Freeman and Pryce) | Red, green, refactor; the outer loop is the acceptance test, the inner loop the unit. In chapter 8 the tests exist (chapter 7); the build makes them green and refactors under them. | https://martinfowler.com/bliki/TestDrivenDevelopment.html |
