---
name: Work issue (design input)
about: One package for one worker. Title = branch name. Carries only the task; generic rules live in src/agents/worker.md.
title: "<name>"
labels: work
---
<!-- se:fleet -->

## Situation

<!-- What is true today, in plain words, as someone who has not followed the work would see it. -->

## Problem

<!-- What goes wrong because of it, and for whom. -->

## Goal

<!-- The user-visible outcome and why it matters, as long as the work template's Goal says
(`templates/work.md`). Its first sentence, one complete statement of at most 120 characters, becomes the landing title. -->

## Approach

<!-- How it is done. Each premise it states about the code stands on a line of its own,
     `Premise: <what holds> (checked: <file>:<line> read)`, or with the command run, as a code
     span, in place of the file and line. Then a closing line `Not picked:` naming the
     alternative and why not. -->

## Reproduction

<!-- For an issue that comes from a field report's finding: link the report and quote the
     reproduction command it ran and that command's output, verbatim. Delete this section
     otherwise. -->

## Package kind

<!-- Standard packages change code and verify it with focused tests. For read-only research that
produces findings, proposed tickets or probe results, apply the `discovery` label. Discovery
packages record evidence instead of test-command wording. Write "breaking" here for a breaking
change: its integration records the major release kind, which the next release raises the version
by (docs/settings.md "Project settings"); otherwise what changed sets the kind, as the field report's Release
kind declares it, never the branch name. -->

## Blocked by

<!-- Issues that must be closed first, linked as native "blocked by" dependencies by SE
     (scripts/work_tickets.py block <this> --by <n>). Blocked state is computed from those links
     and from this section, never a label; nobody edits labels by hand. Label `ready` = approved;
     startable = ready and no open blockers. The worktree and branch are created when work starts, from the newest main.
     Another repository's issue blocks only through its release, at a version the pin admits:
     `<owner>/<repository>#<n>, released in v<x.y.z>`.
     "None" otherwise. -->

None

## User requirement (verbatim)

<!-- Quote the user's words exactly; the field report quotes them back. -->

>

## Design owner

<!-- The design notes that own the decided behaviour: file and section, as the project's AGENTS.md
     names them. The worker reads them; the issue does not copy them. Where no file owns it yet,
     write "none yet: create it at <path>", so the worker knows to create it there. -->

## Requirements

<!-- Numbered, in the order to do them, each one checkable statement of one sentence
     (templates/requirement.md); commits follow the
     [worker's procedure](../../guidance/work/worker/02-procedure.md). Keep a package worker-sized:
     one reviewable change, roughly one to five requirements. Split larger work
     (e.g. a scheduler with several commands) into separate issues linked by "Blocked by",
     each owning its part of shared files. Capabilities to remove must be named explicitly with
     the user's decision; otherwise all existing capabilities are preserved. A requirement found
     through an error message names the outcome ("the rebuild validates"), not the first symptom
     ("add key X"). A requirement over a set lists every member by file: each implementation of
     "both evaluators" or "all adapters", which ones are in scope (whether an interim
     implementation counts), and, in a package that moves code, the source tests it carries,
     each marked where it needs a capability outside the package. -->

1.

## File ownership

<!-- Only when parallel packages share files: name the owner of each shared root file
     (pyproject.toml, lock files and CI config), what this package owns, what it must not edit,
     and which shared file it edits last after merging main. Delete this section otherwise. -->

## Acceptance

<!-- Checkable items with the evidence expected (test name, command, measurement). How tests are
     written and how fast the suite must be are the work model's [test rules](../../guidance/work/05-tests.md);
     point there, never restate them. An item that
     measures something that exists already (the project's own content, a figure, a count) is
     checked against that content and the pinned versions before it is written, so it can be
     measured at all. -->

- [ ]

## Owner step

<!-- Optional: steps only the owner takes, one list item each, that the sessions' safety filters
     refuse (scheduling a follow-up, an allow-list entry, deleting files outside the repository).
     intake adds each to the delivery ticket and the field report carries each under the same
     heading. Delete this section otherwise. -->

## Verification

<!-- Focused tests and real commands to run; name the complete suite only where the worker must run it, otherwise the integrator does. -->

```powershell
```
