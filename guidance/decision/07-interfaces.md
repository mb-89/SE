---
name: decision-interfaces
description: 'decision: Interfaces.'
---

## Interfaces

A design that splits work between modules decides their interfaces before any work starts: for
each module, the names it reads from another module and what it expects of each.

The design package holds them in each work issue's `## Interfaces` (the work template's
`interfaces`), the providing module's issue filed first and the reader's blocked by it through
GitHub's native link (`file --blocked-by`, `block`).
A need found later is a planning miss, decided by the owner of the provider's design, never by
the reader ([Expectations between modules](../work/scheduling/03-expectations-between-modules.md)).
