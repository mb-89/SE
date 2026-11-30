---
name: researcher-procedure
description: 'researcher: Procedure.'
---

## Procedure

`se render research-report build` below is the `se` binary's, with `--se <se>` naming SE's checkout.

1. **Restate the question** in one line, and what an answer must settle. This is the report's
   Question.
2. **Read the sources**: the repository first (its docs, code and issues as the question touches
   them), then outside sources. Write each one down as you read it, with what it gave, an empty
   one too: these are the report's Sources.
3. **The findings**: what the sources show, each finding with the sources it stands on, facts only.
4. **The recommendation**: a note of the decision template, as the decision skill writes one:
   Current situation, The problem, What others do (at least two outside tools, products or
   conventions), then the options as obs's `pugh` fence, keeping what we have among them. Its
   headings sit one level down, `### Current situation` and the rest.
5. **The work issue**, where the recommendation calls for work: its title and body as
   `templates/work.md` lays them out, for SE to file; `None` where none follows.
6. **Build the report**: write the fields as one JSON object and run `se render research-report build
   --se <se> --fields <file> --destination <scratch>/research-report.html`. A refusal names each field to
   fix; fix it and build again. Publish the deck as the decision skill says a deck is published,
   and keep its link.
7. **Relay to SE**, once: send SE's session the message `templates/research-done.md` writes,
   `work_tickets.py message write research-done --fields-json '<fields>'` printing it, using the
   work model's [Session messages](../sessions/01-session-messages.md). It is a report,
   never a question: the person decides the recommendation, and SE brings it to them.
