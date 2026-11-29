---
name: scheduling-expectations-between-modules
description: 'scheduling: Expectations between modules.'
---

## Expectations between modules

A module that reads a name another module provides states what it expects of it
in kern's expectation files: the expectations pool by name, and the modules loaded together claim
and meet them. The reader does not own the provider, so its
need is an input to the provider's design, never an order: the person's decision of 22 Nov,
after Pact's pending pacts.

- **Planned:** SE's design package names, for each module, the names it reads and what it expects
  of them ([decision skill](../../decision/00-decision.md), "Interfaces"). The providing module's work
  is filed first, and the reader's work issue is blocked by it through GitHub's native link
  (`file --blocked-by`, `block`).
- **Gated:** the suite every landing runs reads the expectations against the integration branch,
  so `integrate` refuses a branch whose own expectation is still pending, naming the claimer that
  must meet it and the expectation, as it refuses a failing test; once the claimer's own work
  meets it, the branch lands.
- **Found mid-work:** a worker that needs behaviour another module does not provide yet stops at
  its box's edge.
  - It adds no expectation the provider does not meet yet, and it never changes the provider.
  - Under "Not delivered" it writes one item opening with `Expectation:`, naming the name, the
    providing module, what it needs and why, with a drafted ticket for that module: a proposal,
    never an order.
  - The integrator escalates it to SE and does not decide it. SE owns the designs and decides:
    declined, the reader's issue is re-scoped; accepted, SE files the provider's work and blocks
    the reader's issue by it; a design change goes to the person as a deck.
- **Counted:** `retro.py collect` counts each `Expectation:` item as a planning miss, since the
  design should have named the interface before the work started.
