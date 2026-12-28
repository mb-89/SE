# SE warns, it does not wall: what is built, and what the next pieces need

For whoever goes on with this branch. The design is in `change-request.md` and `refusals.md` of
`provisional/warn-not-wall-text`. R and W are the numbers there, P its provisional decisions.

## Built

**(1) Settings and undo**, up to de15fead2.

- `se/internal/settings/`: `cfg.go` sets for the person and for an agent. `record.go` keeps each change in
  `.se/sessions/changes.jsonl` and takes it back (`se cfg undo`). `walls.go` keeps the short list, with the values that have a
  yes in `.se/sessions/walls.json`.
- The list stands once: `reserved:` of `cfg set` in `se/internal/settings/module.yaml`. `#Walls` in `contracts.cue` has the same,
  and `TestOneListOfWalls` compares them.
- `se config` of `se/internal/state` writes the same records.

**(2) The levels.**

- A rule with no `level:` warns. A wall has `level: block` in its manifest. `TestTheShippedLevels` holds the whole list.
- `hides` in `se/internal/guard/verdict.go`: what nobody can read is refused when the hidden part has a word of the outside
  world, also with its rule off. It looks at the command with the hidden part, and not at the ones beside it.
- `lasting` there gives the first words "No undo for this".
- `se/internal/checks/landing.go` judges a landing: `Landing` for `se push --into`, `AsBefore` for that and for `se release`.
  `se/internal/settings/before.go` says what stood before an agent lowered a check.
- `se/internal/state/checkpoint.go`: a step that lacks something is committed with `SE-Unfinished:` and no `SE-Step:`.
- `se/internal/agent/typed/senders.go`: a sent line passes only when each line of it is on the list `harmless`.

## Left out of (2)

| What | Why |
| --- | --- |
| W18, the rule no-example that no code uses | the tests and fixtures of the settings use it as their example |
| W32, a notes report with empty entries; W33, a document or a risk with a wrong value | each needs a draft state of its own, more than a level |
| W4, W5, a copy of the old file | asked for last, and only if small |
| the judgement in the hook of a push, and with it two settings that leave the short list | needs #3030; it is the next commit |

## Limits

- It stops a mistake, no fraud: who writes the records or an entry "by: person" by hand is believed.
- `tests.command` set by an agent to a program that always passes closes the open test errors, and the landing goes through.
- The first push of a project, to a remote with no main, runs no tests. The handovers, the pages and the findings are checked.
- An agent that takes out a stricter level of the person, on another machine, is seen only while main has that level.
- `echo … | base64 -d | bash` and `git -c alias.p='push --force' p` pass.

## For (3), a warning that travels

- A rule on a call answers with that call already: `RunAt` in `se/internal/agent/bridgehead/bridgehead.go`.
- The daemon answers all hooks of a session, so what was told can be kept there, by session, rule and thing. After a
  compaction the agent forgot it: tell it whole again.
- What nobody tells today: a finding that the watcher makes between two calls, and a setting that somebody changed by hand
  (`notice` in `record.go` puts it on record and says nothing).
- Nothing may wake an agent or stop the end of a turn.

## For (4), the log and the retro

- `Element.log` in `se/internal/guard/verdict.go` writes `finding`, or `override`, with the rule and the whole call. There is no
  thing, no number of the call and no end yet.
- The retro always says "overrode 0 times" today. Mend it there: `Guards` in `se/internal/learn/retro/work.go`.

## For (5), the texts

- `se/internal/agent/agents/se.md` says that only the person changes a setting. When the permission check of Claude Code refuses a
  change of that file, stop and report its words.
- The table of requirements, decisions and stories is part 5 of the change request. Story 3.1 is partly done, in (1).

## The pieces after it

- **#2902** is on `provisional/2902-now`. It stands on (2).
- **#2734** (9022f9274, not pushed) needs three repairs. `publishTrace` must take only the findings of the rule `TraceNothing`.
  The owner must run `leave()` before `look()`, and reset `o.trace`. Tests are missing for a file with a broken link, for an open
  look beside the orphans, and for `se check --all` after the first item comes or the last one goes.
