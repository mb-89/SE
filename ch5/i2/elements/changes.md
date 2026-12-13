# Decision DSM: checked changes

the fresh check against the first decision DSM (both drafts are in git history, commit 3ba794bd; the result is `decisions-dsm-agreed.json`). Reading: "x gains y" means a change to y may force a change to x. Rule applied: a row depends on the shared record (message type, outside format) and not on the decision that produces it, unless the row relies on that decision's mechanism.

## Producer instead of record (replaced)

- 10c drops 10b, gains T.finding: the scrub reads findings; how the close step decides to write a report does not change it.
- 2e drops 2a, gains T.page: tickets link to pages; the page's build (Go template, file) does not matter to the link.
- 2e drops 6d: the "waiting for you" filter reads open work from T.state, already listed; how the worklist is computed does not change the rail.
- 6c drops 4a, gains T.item: the hashes are taken over the input items, however they are read.
- 6d drops 6c: out-of-date marks come in T.state, already listed.
- 8b drops 8d: the editor shows the gate's findings (T.finding, listed), not the monitor daemon's.
- 8e drops 4a: trace is derived from items (T.item, listed) and code, not from the index that holds them.

## Wrong dependencies (removed or swapped)

- 2b drops T.answer, gains T.page: the saved answers are the person's form in the returned file (T.page); T.answer is SE's reply to a request.
- 8f drops X.git: Go's test cache keys on file content and build inputs, not on Git.

## Missing dependencies (added)

- 3a gains 6e: skills are generated from the same registry that tags a step's guidance.
- 3a gains 7b: the package registers the compaction and resume hooks.
- 3a gains 10a: the package ships the /se-note command.
- 3c gains T.action, T.verdict: SE answers the agent's ACP permission requests, which carry actions and verdicts.
- 3d gains 7d: "no gateway, no cage" rests on the pre-tool hook seeing native calls; the cage was rejected because D1 would guard nothing.
- 3e gains 3b: platform-started sessions feed the log through the hook client.
- 3e gains T.action: the observed tool calls are actions.
- 7a gains 7c: a person changes a setting by a reserved act on the page or CLI.
- 7a gains 7d: settings paths sit on the doors' block list in the pre-tool hook.
- 7a gains 8d: the watcher flags a settings change that did not come through the page.
- 7b gains 3b: SE learns of a compaction or resume through the PreCompact and SessionStart hooks.
- 7c gains 2b: a reserved act can come back in a saved or downloaded page file.
- 7e gains 7d: the block list stops `--no-verify`, so the push guard holds only while the pre-tool guard does.
- 7f gains T.log: each override is logged.
- 10a gains T.request: a person's note comes as `se note` or /se-note, a request.
- 10b gains T.session: the close step runs on the session's end event.
- 10f gains T.package: findings enter the plan as ordinary packages.
- 2b gains T.item: SE reads the answers back into the item.
- 2d gains T.page: comments are an island inside the page file.
- 2e gains T.package: the rail is the queue of packages in plan order, with ages.
- 6c gains T.state: a changed hash marks the step out of date in the state.
- 6d gains T.request, T.answer: the worklist is computed per ask and returned as an answer.
- 8a gains X.cue: templates are written in CUE.
- 8b gains X.cue, T.item: the language server parses CUE and items' Markdown front matter.
- 4c gains X.git: the handover reaches other machines by pushing the branch.
- 4d gains 7e: jj is limited to undo so the tracked push guard is not bypassed.
- 9a gains 7e: landing pushes through the tracked pre-push hook, which is the same gate.
- 9a gains T.package: landing is a package's last state.
- 9b gains X.git: the output hash is Git's subtree hash.
- 9b gains T.request: the bless that gets bound arrives as a request.
- 9c gains T.package: a claim marks the package taken.
- 9d gains 3c: the dispatcher starts agents the way SE starts every agent, over ACP.
- 9d gains 9e: what counts as ready and when to start follows the drum rule.
- 9e gains T.package: the buffer holds packages waiting for the person.
- 10g gains T.action: replay sends the recorded tool calls through SE's hooks and checks again.
- 6f gains T.step: a resolved value's origin (template, parent, step, use) comes with the resolved step.

## Checked and kept

- 10a on 3e: notes ride the same tap as observation; a different tap moves the note reader with it.
- 10e and 10g on 10d: 10d decides where old logs are kept (private per-session artifacts, local otherwise); the retro and the replay read them there. No message type covers the store.
- 4c on 4b, 6c on 4b: the checkpoint's form (a commit) is 4b's; no message type covers it.
- 9a on 9b: merging onto a moved dev branch works only because the bless binds to the output hash.
- 9e on 9d: the drum is enforced by the dispatcher's start rule.
- The remaining rows are unchanged.
