---
id: MSG1
title: The message types and their contract kit
status: preliminary
element: Hub (design rules)
serves: [Q11.c, Q11.d, Q17, DEC27, DEC28]
in: [SP1]
review: person
---
# MSG1 The message types and their contract kit

## Bottom line

The message types of 4.1, as 6.3 changed them (`ch6/i2/contracts/contracts.cue`), become Go types with a version each and one CUE schema per type. These are the design rules
every element is built against. A contract kit lets each element's own suite check what it sends and what it
expects (Q11.c). So an element can be swapped without touching the others (Q17).

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | Each element names its ports locally. A wiring file binds each port to a standard name (a hub subject). Each message type is one small record package. The start refuses an unbound input, a type mismatch or two writers on one name (CR-19, from quackitect's wiring) | Neither side knows the other, and an element is swapped in the wiring alone. Elements depend on the record, never on its producer (Scoring a structure, rule 1) | One Go package `msg` for every type: one package every element depends on. Types next to their producer: every user would then depend on the producer |
| D2 | Each type carries `type` and `v` (a version number); a reader refuses a newer major version with cause and remedy | A process of an older SE on the same hub must fail loudly, not misread (Q5, Q6) | Unversioned JSON: silent misreads after an update |
| D3 | The wire format is JSON (a protocol format, C10 allows it); schemas are written in CUE and generate the Go types' checks | CUE is SE's schema language (DEC-8a); JSON is what NATS clients in any language read | Protobuf: a second schema language and a build step |
| D4 | The contract kit is a Go test helper: `msgtest.Sends(t, element, fixture)` and `msgtest.Expects(t, element, fixture)` run against recorded fixtures per type | Users' expectations become each module's contract tests, run in its own suite and in the inner loop (Q11.c as fixed at Gate 3) | A central integration suite: slow, and it tests elements together |
| D5 | Subjects: `se.<workspace>.<name>`, one per standard name of 6.3, e.g. `se.w1.findings.checks`, `se.w1.cfg.set`; several names may carry one type (replaced in 6.3 by DEC-U16) | A name has one writer or one responder; a new element still only reads and writes names | Subjects per element: callers would name producers |

## Open points

1. **Which detail goes in the subject.** Problem: requests need a target (which element answers), but naming the
   element breaks D1. Why it matters: it decides whether a request can be answered by a replacement element.
   Risk: medium. Confidence in proposal: medium. Proposal: the subject names the kind of request
   (`request.settings`, `request.next`), never an element; one element subscribes per kind, checked at start.
   Settled in 6.3 (DEC-U16).
2. **`page` as a message type.** Problem: an HTML page is large and mostly a file. Risk: low. Confidence: medium.
   Proposal: the message carries the path and hash of the page file, not its bytes.

## What this package covers

| Type | Declared here | Carries (from 4.1) |
|---|---|---|
| request | yes | a person's or agent's request: command, question, bless, yes or no, override, note |
| answer | yes | the answer to a request, with whether the person is needed |
| session | yes | start, resume, compaction, end |
| action | yes | an action the agent is about to take |
| verdict | yes | allow, or refuse with cause, expectation, remedy |
| finding | yes | severity, cause, expectation, remedy, link (Q5) |
| item | yes | an item read or written: data fields and body, with its template version |
| state | yes | the derived project state: steps green, unknown, out of date; open work |
| settings | yes | effective settings, each with its source |
| step | yes | a resolved step: guidance, tools, parameters, template versions |
| trace | yes | links, orphans, suspects, clipped branches |
| result | yes | test results for their inputs |
| package | yes | a work package: taken, returned as a branch, pushed to dev |
| page | no | dropped in 6.3: obs serves pages as files; a returned form is a request (DEC-U20) |
| note | yes | a private note and its disposition (DEC-U9, DEC-U20) |
| log | yes | an operation, finding or override, with its timestamp |

Reused: `api.Finding` today has rule, path, line, severity, cause, remedy; the new `finding` adds expectation and
link (Q5) and replaces it.

## Settled inputs

- The 15 types and their meaning (4.1, `ch4/i2/v2/model.json`), the hub (DEC17, DEC27), ports and adapters (DEC28).
- Q5 shape for every stop and finding: cause, expectation, remedy, why/link.
- C10: JSON only where a protocol requires it.

## Story

The Checks element finds a broken link and publishes a `finding`. The Agent binding, which never heard of Checks,
receives it on `se.w1.finding` and passes it to the agent. Later the Checks element is rewritten; its suite runs the
kit's `Sends` for `finding` and still passes, so the Agent binding is not touched.

## Example

```json
{"type": "finding", "v": 1, "at": "2026-12-14T09:12:03.120Z", "source": "checks",
 "rule": "links.missing", "severity": "error", "path": "docs/plan.md", "line": 14,
 "cause": "link [[F99]] names no item", "expectation": "every link names an existing item",
 "remedy": "fix the link or add F99", "link": "se help links.missing"}
```

## Goals and non-goals

- G1: every type round-trips Go → JSON → Go unchanged, and its CUE schema accepts what the Go type writes.
- G2: a message with a newer major version is refused with cause, expectation and remedy.
- G3: the kit fails an element's suite when the element sends a field its type does not have. It also fails the suite
  when the element expects a field that the fixtures never carry.
- Non-goals: the hub itself (HUB1); any element's behaviour; a schema registry service.

## How

`se/internal/msg/` (types, versions, subjects), `se/internal/msg/schema/*.cue`, `se/internal/msg/msgtest/` (kit and
fixtures per type). Fixtures are YAML files (C10) beside the schemas.

## Test plan

- G1: a table test over all types with one fixture each; `cue vet` of each fixture against its schema.
- G2: a reader given `v: 2` for a `v: 1` type returns a refusal whose three parts are non-empty.
- G3: a deliberately wrong sample element in the kit's own tests fails both checks.

## Builds on

- **quack5 src/q (codec, stamp, typed messages, layers), src/doors/fake, qtest.** Typed messages with a checked stamp, a push naming its predecessor, chunks; each door's fake keeps a contract run by generic contract tests. Rename to our five bus types; keep the stamp and the contract kit as they are.
- **quack5 src/q/wiring.go, spec/rationales/modules-stay-local.md, spec/design_output/model.md "The wiring file".** Local ports only. A wiring file binds each port to a standard name. There is one record package per shared type. The start refuses an unbound input, a type mismatch or two writers on one name. A reader gets the built-in value, marked not provided, while no writer answers. A standard name is a hub subject, not a name in the in-process index.

## Sources

`ch4/i2/v2/model.json` (messages), hub card e1144, DEC27, DEC28, Q5, Q11.c, Q17, C10, `se/internal/api/api.go`.
