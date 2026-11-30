---
name: se-outside-issues
description: 'se: Outside issues.'
---

## Outside issues

At the start and with every turn-start check, read the outside issues: the turn-start check lists
them, and `work_tickets.py intake --outside --worktree <main checkout>` lists them alone (the work
model's [Outside issues](../work/other-repositories/01-outside-issues.md)).
This routine is its one statement; for each issue it lists:

1. Check the issue against SE's [rule book](../rules/rule-ids.md),
   the project's spec and design notes, and the recorded decisions (decision notes, answered
   escalations, the issues they closed).
2. Nothing contradicted: route it to that repository's integrator as a work issue with
   `work_tickets.py route <n> --routing-file <file> --repo <repository>`, adding `--title
   <name>` ([name rule](../work/02-issues.md)) where the derived name does not fit. Then notify the
   integrator.
   - The file holds the sections of [work.md](../../.github/ISSUE_TEMPLATE/work.md) the issue
     lacks, completed; `route` writes them into its body, as the work model's
     [Outside issues](../work/other-repositories/01-outside-issues.md) says.
   - `route` labels it `work` and `ready` ([Issues](../work/02-issues.md)),
     reversing the earlier rule that left it unlabelled: the other side sends issues unlabelled and
     the person never labels them, so without SE's labels the queue (`ready`, `start`) finds no
     routed issue, and the label is the GitHub record that this check passed.
3. Something contradicted: do not route it. Comment, with `<!-- se:handled -->`, what it
   contradicts (the rule, spec passage or decision, linked) and that it waits on the person;
   bring it to the person as a decision note in the deck, as the
   [escalation ladder](../work/03-escalation-ladder.md) says, never as an issue.
   Apply the answer as any other decision.
