---
kind: use-case
id: UC2
title: "Work on a project"
traces: [Story 2, Story 3]
---

# UC2 Work on a project

Main path: drop into a project, work, and drop out. SE runs its tools for routine steps and tracks the progress in the project's repository, so you can stop at any point.
Variations: start a new project from a problem; continue one, on any machine; stop without finishing. No agent, or no tokens left: go on from the command line, and SE still checks the work.
Failures: the repository cannot be created, or its state is incomplete or conflicting: SE says what is wrong, and how to recover. Something you did breaks the work: SE says what broke and how to go back to the last good state.
From: stories 2, 3; recovery (day 2).
Relies on: DEP1.
Touches: You, Agent, Version control and its host.
