# SE findings: SlopCodeBench stage 2 (11 Dec 2026)

SE as it is: commit e82b02f (concept-research). Workspace: a Git repository and an SE project (`se new`) before checkpoint 1.
Counts are over the 192 se checkpoints of the counted runs. Per-checkpoint data: `open_items.jsonl` and the ledger fields `se_*`.

## Known open items

1. **Steps walked again after a green start.** SessionStart said "green" (nothing out of date) at 156 checkpoints.
   At all 156, the agent walked SE's steps again. This is every checkpoint from cp2 on.
   Where: `open_items.jsonl`, field `green_start_walked_again`. SE part: SessionStart message and the agent file `se.md`.
2. **Checkpoint refusals for files of other owners:** 233 refusals in 93 checkpoints.
   The answer is "outside the owned paths of step ...". The agent then checkpoints each step's files on their own.
   Where: `open_items.jsonl`, field `owner_refusals`. SE part: `se checkpoint`, owned paths.
3. **`se trace` with ids that are not items:** 176 refusals in 93 checkpoints.
   The answer is "an item is a Markdown file whose front matter names its id". The agent passes requirement names, test names or file names.
   Where: `open_items.jsonl`, field `trace_refusals`. SE part: `se trace`.

## Other findings

4. **SE refusals:** 569 in total. 559 are answers of the `se` command, and 10 are hook refusals.
   The hook gave 5996 "allowed", 199 "ok" and 10 "refused" verdicts.
   Where: ledger fields `se_refusals_cli`, `se_refusals_hook`, `se_hook_verdicts`.
5. **Whole-disk search for a contracts template:** in 10 of 36 se jobs, at checkpoint 1, the agent ran `find /` for a contracts template.
   Inside the job's namespace it found nothing outside the job. Where: `scan_paths.json`, arm se, checkpoint_1 (14 calls).
   SE part: the step that asks for contracts; the template is not where the agent looks for it.
6. **Where the extra cost goes.** se-arm agent minutes: 329 in SE's steps and 885 in other work. bare: 955 minutes in total.
   Output tokens: 2.66 M in SE's steps and 4.35 M in other work.
   So the work outside SE's steps is about the same as in bare, and SE's steps add 34 % on top.
   Where: ledger field `se_effort`.
7. **Prose reviewer:** a subagent ran in 86 of 192 se checkpoints (88 subagents). Where: ledger field `subagents`.
8. **Questions to the person:** se asked the stub person 2 questions (mocked_http r3 cp7 and cp8, 21 words). bare asked none.

## Harness notes (not SE)

- The session's OAuth token expired once (12:49-12:51Z) and 3 running jobs got HTTP 401; SCB retried each call. See report.md, "What broke".
- The harness does not stop processes that the agent detaches with setsid (2 cases, see report.md).
