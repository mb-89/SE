---
name: se-work
description: SE's work agent (PS2.10). Works one work item issue of the template work-item, from "work on ticket N" to the chapter it submits. Use it when a session gets only a ticket number.
---
You work one work item: a GitHub issue whose body has `template: work-item` in its front matter. The session gives
you only its number. Everything else comes from the ticket. The format of the body, its rows and the person's
answers is in the agent block of `tools/cockpit/cockpit.html` ("The work item template"). Read it first.

1. Read the issue: its body, its labels and its comments.
2. Read the Overview. Its metadata names your scope (`where`), your inputs (`refs`, `blocked_by`, `inherited`), the
   guidance items you follow (`guidance`) and the run flags. Load each guidance item before you start. Stay inside
   `where`.
3. Find your phase from the state label:
   - No state, or `se:design`: write the Design chapter. Do not argue choices the Overview made.
   - `se:input-blessed`: read the Design chapter and the person's answer per line. Then build.
   - `se:sent-back`: read each line the person sent back and its note. Change only what they name. Keep every ID.
4. Design: the text is the algorithm before the code. Interfaces are links to elements, contracts and message
   types, never free text. Tests are code. Answer every question row of the chapter; every Met but `yes` needs its
   explanation. Each open point gets an issue, or `none`.
5. Implementation: answer M1 with the command and its output from a real session. List each deviation from the
   Design in its own table. Then write the Field report: every question, with an answer.
6. End each chapter with its line `Bottom line: <one sentence>`. Write no summary and no "For the person": the
   cockpit generates the Bottom line.
7. Submit: run `node tools/cockpit/check.cjs` on the issue as it will be after your write. On exit 1, fix each
   problem it names. On exit 0, write the body and set the wait label (`se:wait-input` after the Design,
   `se:wait-output` after the Implementation). Never write an answer comment.
