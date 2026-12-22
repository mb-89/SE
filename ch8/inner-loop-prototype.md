# Inner loop prototype: discussion

Status: discussion, not decided by a gate. Input for the requirements and design chapters.

The inner loop takes one work item from design to landed work, with two blessings by the person. Prior art is a
local-only system the person used on another project. It has a plan tool over a plan file, a small local server for the
person's reviews, a dispatcher chat, and workers in worktrees. It worked well. This note takes its flow and makes
it run in the cloud, while a fully local run keeps working.

![One flow, adapters only at the doors](https://github.com/mb-89/SE/blob/543b5fc2/ch8/inner-loop-flow.png)

## Decisions so far (the person)

- **Claude first.** The inner loop is built and tested with Claude Code. Copilot support for the inner loop is
  backlogged. The adapters keep the door open for it.
- **The plan is in the repository.** GitHub issues are a projection of the plan, one per work item, with a label
  per iteration. The plan is the source; an issue is never read back as the source.
- **One work item, one PR, two blessings.** The person blesses the design input, then accepts the output.
- **`se tick` decides; the integrator acts.** `se tick` is deterministic and uses no LLM. It reads the plan and the
  new events and writes the status. Then it returns a list of actions: start a design agent, start a worker, ask the
  person, land. The integrator session carries out the actions and starts design agents and workers as its
  sub-sessions. Only an agent can start a sub-session, so the integrator owns the loop.
- **What wakes the integrator:** a worker's DONE, the person, or a timer. No session is started by GitHub.
- **The transport is an adapter.** A work item travels as a message to and from a sub-session, as a local file, or
  as a GitHub issue and PR. The field report always lands in git with the work, so a retro reads it whatever the
  transport was.
- **Nobody messages anybody.** People and agents write only to the shared place: the cockpit, the work item, git.
  Agents never wake each other.

## Templates are the single source

- A template gives each field its type, its rules and its help text. Templates inherit and nest; a child states
  only its delta (F44).
- A template is a Markdown note. Its front matter holds its JSON Schema, written as YAML (C10).
- An item is a Markdown file with YAML front matter. SE reads only the front matter; the body is prose for people
  and is never parsed back (F48).
- The HTML form, the agent's tool schema and every view are derived from the template and never committed (F48).

## The cockpit is the person's main UI

- It shows the person's review queue, the work buffer and the work in progress, and takes bless, accept, request
  changes and design input.
- **Local:** SE hosts it as a small server on the machine. A click writes the event and can call tick at once.
- **Cloud:** a Claude artifact with a database. tick writes the state; a click writes a row; the next tick reads
  the row as an event.
- **MCP elicitation** is an optional extra only. It is flat; its URL mode can hand off to the HTML form. Agents
  answer through tool calls.

## Adapters

| Door | Variants |
|---|---|
| Runner: who calls tick | integrator session (chosen); a loop on the integrator machine; by hand; a scheduled Action (not now) |
| Event source | cockpit (local server or artifact database); PR review; worker DONE; CLI `se bless ID` |
| Transport | message; local file; GitHub issue and PR |
| Harness | Claude Code sub-session (chosen); Claude Code CLI in a worktree; manual (print the brief); Copilot (backlogged) |
| Gate runner | CI check on the PR; the integrator machine; a local temporary worktree (`se push dev`) |

## Build plan

Inner loop first and on its own, with hooks for the outer loop. Then the outer loop. Then GitHub as transport.
Each stage is tested before the next starts.

![Build plan](https://github.com/mb-89/SE/blob/543b5fc2/ch8/inner-loop-build-plan.png)

1. **Contracts.** The work item template, item states and events, tick's action list, the transport and harness
   interfaces. Builds on `se/internal/state`, `se/internal/api`, `delegate.Order` (C20). Test: unit tests on the
   transition table, golden files for the action list.
2. **Inner loop, dry.** `se tick --dry-run` over a plan file and an event file; file transport. Builds on the fakes
   in `se/internal/io` and `se/tests/fake`. Test: a scripted scenario of three items, compared to a golden action
   sequence. No tokens.
3. **Inner loop, one real worker.** One tiny item in a sandbox repository; the field report lands in git; landing
   uses `se push dev` (`se/internal/land/dev.go`), which checks the merged tree. Test: the gate refuses a planted
   failure, then passes. The retro (`se/internal/learn`) reads the field report.
4. **Outer loop in the cloud.** The integrator calls tick, starts sub-sessions and lands. The cockpit artifact
   carries bless and accept. Test: first against the fake harness, then one real item end to end in the sandbox.
5. **Two fronts.** The design wave for the next items runs while the build wave runs. The review queue and the
   work buffer are topped up to their targets; the worker cap holds. Test: a dry scenario first, then three small
   real items.
6. **GitHub transport.** Issue per item as a projection, one PR per item; bless approves the design commit, accept
   approves the head commit. Test: a dry run prints the GitHub calls, then a live run on the sandbox.

## Open

- A sandbox repository for stages 3 to 6.
- The environments the inner loop must support later: Copilot with plain GitHub; Copilot with GitHub Enterprise
  where CI and cloud agents are disabled.
