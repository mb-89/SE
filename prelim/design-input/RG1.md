---
id: RG1
title: The tool registry - one source for the command line and MCP
status: preliminary
element: Process steps (owner to confirm in the black-box walk)
serves: [C5, IF4.b, Q20, Q15, F33, F8.b, DEC-3a]
in: [MSG1]
review: person
---
# RG1 The tool registry: one source for the command line and MCP

## Bottom line

SE's 22 tool manifests (`se/internal/app/registry/*.toml`) already generate the CLI, `se --list` and the MCP tools.
This package moves them to YAML items (C10). It adds what C5 asks (purpose and the manual steps each tool replaces) and
an input schema per tool. It makes the registry the one source the harness plugin (AB1) and the pages read. Each
entry declares its places: shell, session skill, agent tool (DEC-U2). A tool goes only where it declares something;
only the commands the stories use are ported, and the rest are listed as dropped.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | One YAML file per tool, `se/registry/<name>.yaml`, template `tool/2`. Its fields are name, kind, owner element, purpose and replaces (the manual steps). The other fields are places (shell, session, agent tool; DEC-U2), inputs (a CUE schema reference), outputs and needs | C5; C10 (YAML for data people and agents edit) | Keep TOML manifests |
| D2 | The CLI's flags and the MCP tool's input schema are both generated from the tool's input schema (PS2 templates). Help texts come from the schema's field help | One source, two doors (IF4.b, IF1.a); generated, never hand-written (DEC-3a) | Hand-written flag parsing per command |
| D3 | Input correction (F33) sits in the generated parser. A value with exactly one close match (edit distance 1, or a unique prefix) is corrected and reported with the answer. Two matches are refused with both named | Kept from today's `correct` and `cli.Closest`; one place for every tool | Each tool corrects its own input |
| D4 | Progress (Q15): any tool call over 1 s* reports progress at least once a minute through the answer stream. The generated wrapper starts the reporter, the tool only names its steps | One rule everywhere; today's `cli/progress.go` already does it for some tools | Each tool reports by itself |

## Open points

1. **Which element owns the registry.** Problem: 5.5 did not name an owner; the registry lists tools of every
   element. Risk: medium. Confidence: medium. Proposal: Process steps owns it, because each step names its tools
   (F8.b, "tools first"); confirm in the black-box walk.
2. **Step tools from chapters 4 to 7** (HANDOVER "port or drop": pugh, step 4.x, trace, check62, matrix, waves).
   Proposal: each ported script becomes one registry entry when its package ports it. This package moves only the
   existing tools that a story uses, and lists the dropped ones (DEC-U2).

## What this package covers

Declared: `tool/2` template, the generated CLI parser and MCP tool list. Reused: today's `app/registry.go`,
`app/mcp.go`, `cli/closest.go`, `cli/progress.go`; templates (PS2) for input schemas.

## Settled inputs

C5, F33, F8.b, IF4.b, Q15, Q20, DEC-3a, the 22 manifests and their `format = "component/1"` fields (name, kind,
group, help, inputs, outputs, needs).

## Story

An agent calls the MCP tool `se_checkpoint` with `step: "3.02"`. The generated parser finds one step `3.2`, corrects
the input, and the answer starts with "corrected step 3.02 to 3.2". The person types `se checkpoint --step 3.02` in a
terminal and gets the same correction.

## Example

```yaml
# se/registry/checkpoint.yaml
template: tool/2
name: checkpoint
kind: tool
owner: Version control
purpose: record a finished step as one commit with its handover
replaces: [git add of the step's files, git commit with the step's trailers, writing the handover by hand]
inputs: { step: { type: step-id, help: "the step whose output is done" } }
outputs: [a commit on the work branch]
needs: [git]
```

## Goals and non-goals

- G1: each tool a story uses is in the registry with purpose, replaces and places. Each is reachable in each place it
  declares, with the same inputs. Each existing tool not ported is listed as dropped.
- G2: a near-miss input is corrected and reported; an input with two corrections is refused naming both.
- G3: an operation over a second reports progress at least once a minute.
- Non-goals: new tools; the harness plugin (AB1).

## How

Convert the manifests (one-time script, then deleted); `se/internal/registry/` replaces `app/registry.go`; the CLI and
`se mcp` read it.

## Test plan

G1: a test lists the registry and calls each tool in each place it declares, with its sample input. G2: table of near-miss
and ambiguous inputs. G3: a slow fake tool with the fake clock.

## Builds on

- **quack5 src/modules/mcp (one tool per registry action), src/failure (every refusal has a remedy).** One registry, the command line and MCP both derived; the failure registry for remedies.
- **se1 internal/app/registry (22 TOML manifests).** The manifest list as the first content.

## Sources

C5, F33, F8.b, IF4.b, Q15, Q20, DEC-3a, `se/internal/app/registry/`, `registry.go`, `mcp.go`, `se/internal/cli/`.
