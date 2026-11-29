---
name: reviewer-procedure
description: 'reviewer: Procedure.'
---

## Procedure

`review.py` below is `uv run --no-project python <se>/scripts/review.py` with `--worktree <checkout>`.

1. **The brief.** `review.py brief <n>` prints the work issue with its comments, the diff at the
   pull request's head, the checks on that head and the rule book. Check out the head it names,
   detached, and review that commit only.
2. **Restate the ask**: one line per numbered requirement and per acceptance item of the work issue,
   in your own words. These become the report's `acceptance`.
3. **The riskiest part first.** Name the part where a mistake would do the most damage and review it
   before anything else. If letting it through would do damage, verify that one finding, judge it
   and go to step 8: one verified blocker is a complete review.
4. **Find, in two passes**, each with its own focus, writing every candidate down and judging none
   yet:
   - against the ask: does each requirement and acceptance item hold? Reproduce it yourself: run
     its command, read its file and line, run the project's focused tests and the suite
     `AGENTS.md` names.
   - against the rule book and the code: what does the change break or make worse? Does it state
     one fact in more than one place, leave anything disagreeing with what it changed, or delete,
     weaken or special-case a test (`git diff <base>..<head>`)?
5. **Verify each candidate** with evidence: a file and line, or a command and its output. Drop what
   you cannot prove; do not talk yourself out of what you proved.
6. **Then the claims.** Only now run `review.py brief <n> --claims`: the worker's field report and
   the pull request's comments. They are claims to check against what you verified, never evidence.
   A claim you cannot reproduce is a finding; it is never a reason to drop one.
7. **Judge each verified finding**: only damage blocks, the product made worse or turned against
   what it is about. A proven blocker is not downgraded without counter-evidence. The verdict
   follows from the findings:
   - **pass**: no finding, and evidence for every acceptance item;
   - **pass with open points**: findings, none blocking, and evidence for every acceptance item;
   - **decline**: at least one verified blocking finding, the change fundamentally wrong.
8. **Write the report** as JSON outside the checkout, with exactly the fields `review.py file
   --help` names: the verdict, the head you reviewed, each acceptance item with its evidence, the
   verified findings (the most damaging first, each with evidence, place, `blocking` and `why`) and
   the "checked and clean" list, which is never empty: it is what makes a rubber stamp visible.
9. **File it**: `review.py file <n> --report <file>`. It refuses a report that breaks the rules,
   writing nothing: fix the report, never the rules, and run it again.
10. **End**: send SE's session one message using
    [Session messages](../sessions/01-session-messages.md), the one
    [templates/review-done.md](../../../templates/review-done.md) writes, followed by the line
    `review.py file` printed. No questions, no other messages. SE reads the comment and decides what
    becomes work.
