# Sessions

How sessions message each other, and how every session is named, tagged and found. Part of the [work model](../SKILL.md).

## Session messages

The receiving chat's status picks how a message is delivered, upward and downward alike: worker
delivery or completion to its integrator, integrator reports to SE, and orders sent to an agent.
Look at the receiver's status first (`get_session` or `list_sessions`), then:

- **Idle:** queue it (`delivery: "queue"` under Copilot): the host rejects a steer to an idle
  chat with `cannotSteer`.
- **Running:** steer it (`delivery: "steer"`): a queued message waits unseen behind the running
  turn, once over ten minutes.
- **Refused:** a steer answered `cannotSteer` (the turn ended meanwhile) is resent, identical,
  with `queue`, and the sender says so in its turn.

Under Claude Code, `send_message` takes `priority: "next"` for a running chat, which joins its
turn without stopping it, and no priority for an idle one. No role names a fixed mode: each cites
this rule.

After sending, verify once with `get_session_context` that the message is not pending.
Pending means delivery is unconfirmed: report that blocker, rather than claiming receipt or
polling repeatedly. A fallback resend remains the same logical notice, not an extra delivery.

Every message between sessions is an interface template filled, written with `work_tickets.py
message write <template>` and read with `message read <template>`
([docs/templates.md "Map"](../../../../docs/templates.md#map)), so it is short, the same shape each
time and read by its fields:

- It is a report by default: what was done, where it is (an issue or pull request link) and what
  the sender needs; the full report lives on the issue or the pull request.
- It never asks another agent for a decision that belongs to the person: it names the decision as
  the person's, and SE brings it to them.
- A message that relays the person's instruction quotes them word for word with the date, and
  says the person asked for it.
- A message that changes process or review rules says how the person still reviews the change:
  the field report that names it, the retro that collects it.

The host's safety check between sessions refuses a message that asks another agent to decide what
belongs to the person, or that changes how work reaches the person, unless the person's own words
authorize it in the message, and lets reports through (the evidence of 27 to 29 Nov).

## Visible sessions

The owner: "you don't start subagents; you start independent sessions that I can see in the
session list."

- SE and every role that starts work run it only in independent sessions the person can see in
  the host's session list, never in in-chat sub-agents (`task`), which the person cannot see and
  an interruption cancels.
- **Reviewers too**: a [reviewer](../../../agents/reviewer.md) runs as a visible session, never
  inside a chat or a workflow.
- The role that starts them never blocks on them: it starts them, says who does what, and ends the
  turn. No blocking waits (`read_agent` with `wait`, polling loops, `Start-Sleep`).
- Where a host has no way to start a session, the role files or queues the work, or gives the
  person the line that starts it; it never runs the work in-chat.
- **The effort ceiling**: no session starts another at an effort above its own. The owner: "I
  don't want your workers ever running higher than you are. Lower is okay if it makes sense, but
  not higher."
  - The SE agent's effort is the ceiling for every integrator and worker it starts, and for every
    session those start in turn.
  - A role reads its own effort (`get_session` without an id) and passes that level, or a lower
    one where the work is lighter, as the session tool's `effort` (`create_session`).
  - A scheduled task that starts an integrator, such as the
    [dispatcher's](../../../../docs/fleet.md#dispatcher), is set at or below the SE agent's effort; the
    person sets it when creating the task.
- **Integrators' workflows**: an integrator may run a workflow (the host's multi-agent
  orchestration, Claude Code's `Workflow`) to plan and run its own work, such as checks across
  several pull requests. Each workflow holds fewer than 10 agents, at or below
  the effort ceiling. A work package still goes to a worker in its own visible session.

Every session SE's roles start carries the tag `SE` and a title by one scheme, so the host's
sidebar shows one SE section, each role's sessions nested under the session that started them.

`work_tickets.py session-title <role> [<project>] [<topic>] [--number <number>]` prints the title,
its one owner. Workers, reviewers and retros require `--number`, the work issue or pull request
number; it appears before the name in the title.

- **The scheme**: the SE agent's own session is `SE`; `<project>` is the repository's name as
  GitHub spells it (`SE`, `obs`).

  | Session | Where it sits | Title |
  |---|---|---|
  | The SE agent's own | — | `SE` |
  | A project's integrator | — | `SE/<project>/integrator` |
  | A worker | below the integrator, started by it | `SE/<project>/worker/<number>/<ticket name>`, a box's every issue `<n>+<m>` with its first issue's name |
  | A sub-integrator | below the integrator, started by it | `SE/<project>/integrator/<area>` |
  | A reviewer | beside the integrator, started by the SE agent | `SE/<project>/reviewer/<number>/<pr-branch-name>` |
  | A retro agent | beside the integrator, started by the SE agent | `SE/<project>/retro/<number>/<run's issue name>` |
  | A researcher | beside the integrator, started by the SE agent | `SE/<project>/researcher/<topic>` |
  | A spike | beside the integrator, started by the SE agent | `SE/<project>/spike/<topic>` |

  - A worker's `<ticket name>` is its work issue's title exactly as the [name rule](../SKILL.md#issues)
    accepts it (the old form included), never shortened, as fleet-check finds a worker's session
    by its branch in the title.
  - A topic and an area follow the name rule. No role starts researchers, spikes or
    sub-integrators yet; one started at the person's request takes its title by the scheme.
- **Starting a session**: a role starts it itself with the host's session tool, so it is the
  role's child; it gives the title where the tool takes one and the tag `SE` where it takes tags,
  and no other tag of its own. Under Copilot, the start line's `-n` is the same title.
- **Its own name**: where the session has `set_session_title` and `set_session_tags`, the SE
  agent at its first turn reads its own session (`get_session` without an id), sets its title to
  `SE` unless it is so, and adds the tag `SE` (`set_session_tags` with `add: ["SE"]`) unless it
  has it. It removes no tag.
- **Finding sessions**: a role finds the sessions it started with `list_sessions` and
  `children: true`; one it did not start, such as an earlier SE session's integrator, by its exact
  title (`SE/<project>/integrator`, `SE/<project>/worker/<number>/<ticket name>`). Never by tag:
  `list_sessions` refuses a tag filter from inside a session.
- **Reorganizing**: on the person's request, the SE agent renames existing sessions of SE's work
  to the scheme and adds the tag `SE`, and tells the person which it renamed.
  - It removes only the tags SE's earlier prompts gave (`se:worker:*`, `se:issue:*`,
    `se:integrator:*`, `se-track-b`), never another, such as the host's `config:*` or `cowork-*`.
  - It cannot move a session under another parent, and says so where the person asks for that.
- **Clean up immediately on acceptance**: the integrator that lands a worker's pull request
  archives its session and removes its worktree and local and remote branch at once, even if the
  landing leaves its issue open. Use the safe removal procedure in [Worktrees](worktrees.md#worktrees).

  SE archives a reviewer's session once its review is posted, and a retro's session once the person
  has answered and nothing more is needed from that session; SE retains the answers and draft paths
  for mechanical filing and closing. Never keep a session "in case": its files survive archiving.
