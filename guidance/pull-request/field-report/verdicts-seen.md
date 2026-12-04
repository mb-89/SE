---
name: verdicts-seen
description: 'A field report or delivery notice names a check as passed only where its sender saw that verdict, on the text and tree it reports. Read it before you write "passed" in a report or a notice.'
---

A report names only a check whose verdict it actually saw: the command, the input it checked
(the published pull request description, not a local draft) and the tree. Right: run `guard`
against the description as published and quote its result. Wrong: a notice saying "guard passed"
while the published description still left eight removed sentences unnamed; the integrator then
had to find them and finish the record itself.
