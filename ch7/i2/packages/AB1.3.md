---
id: AB1.3
title: Identify at start
group: AB1
serves: [F1.b]
in: [AB1.2]
where: [se/internal/agent/start/identify.go]
---
# AB1.3 Identify at start

For the person:

- When a session starts, you see one line from SE before anything else: "SE 0.4.1 · help: se help · docs: <the
  documentation's address>". It shows that SE runs, which version, and where its documentation is.
- The agent gets the same facts, so its first answer can say that it works as an SE agent.
- When SE cannot read its version, the line says "SE (version unknown)" and the session still starts; nothing blocks
  the agent.
- The status bar, when it exists (SP6, AB5), will show the version too; this line does not wait for it.
- Rejected: a start report of several lines (DEC-U4 replaced it with the status bar).

## What the package does

On the harness's session start, AB1.2's hook client answers with one line for the person and a short context for
the agent: SE's name, its version and where its documentation is.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| I1 | `start.Identify(install) (line, context string)` in `se/internal/agent/start/identify.go`. AB1.2's client calls it on SessionStart (sources `startup`, `clear`, `resume`, `compact`) and puts `line` into the hook answer's `systemMessage` (shown to the person) and `context` into `additionalContext` (seen by the model). | F1.b: the first message shows both. Claude Code shows a hook's `systemMessage` to the person. | Ask the model to say it: a model turn and no guarantee. |
| I2 | The version comes from `install/record` (the agent instance reads it, port `install`): `fields.version`. With no record or no answer within AB1.2's wait, "version unknown". | One home of the version. | The binary's build string: the install record is what the person installed. |
| I3 | Where the documentation is: `se help` (works with no network), and the documentation's address from the install record's `docs` field when present, else from the clone's `origin` remote (README, DEC-U11's remote rule). | F1.b names where the documentation is; the address comes from the remote, never written in code (story 1). | A fixed URL in the code: it would name an account. |
| I4 | The context for the model is three short lines: "You are working with SE <version>.", "Use SE's tools for the parts they cover; `se help <words>` explains a term or command.", "Documentation: <address>". | F8.b; short, so it costs few tokens on every start. | The whole agent file: the plugin (AB1.1) carries it. |
| I5 | On `resume` and `compact`, the line for the person is not shown again; the context for the model is. | The person needs it once; the model loses it at a compaction. | Show it on every start event. |

## Ports and message types

- Reads `install/record` (`item`) as the instance `agent`, through AB1.2's client.
- The harness door's answer (`sio.Answer`) with `systemMessage` and `additionalContext`.
- No contract row for AB1.3.

## Tests

`se/internal/agent/start/identify_test.go` and cases in `se/cmd/se-hook/`:

- I-1 `TestFirstMessageShowsVersionAndDocs` (the card): a SessionStart with the example install record gives a
  `systemMessage` with the version and the documentation's address.
- I-2 `TestVersionUnknownStillStarts`.
- I-3 `TestDocsFromRemoteWhenRecordHasNone`.
- I-4 `TestResumeGivesContextOnly`.
- I-5 `TestContextIsShort`: at most three lines.
