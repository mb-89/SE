# 5.2 Spikes

## Spike 1: nested subagents (C1 three tiers on harness subagents)
- Claim: in Claude Code, a subagent can start its own subagent, so the SE agent → integrator → worker tiers of C1 run on harness subagents (K4.2), as L1, L2 and L4 assume.
- Why it can change the decision: if false, every candidate built on K4.2 breaks C1 (a veto), and only L0 (own worker sessions) is left.
- Prediction: a subagent with the full tool set starts one subagent; that subagent writes `ch5/spike1/worker.txt`.
- Refuted when: the subagent has no agent tool, or the call fails, or the file does not appear.
- Budget: 2 minutes, about 30k tokens. Copilot: a web check of its docs, no run.
- Run 1 (this cloud session, general-purpose subagent): no agent tool. Cause: the environment sets `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH=1`.
- Run 2 (`claude -p`, Claude Code 2.1.337, depth set to 3): main → subagent → subagent → worker; levels 0 to 2 had the Agent tool; the worker wrote `spike1/worker.txt`. About 2 minutes.
- Copilot, by its docs (not run): the CLI allows nesting, `COPILOT_SUBAGENT_MAX_DEPTH` default 4 (docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference); VS Code has it off by default (`chat.subagents.allowInvocationsFromSubagents`).
- Result: **survived**, with a condition. The three tiers need a spawn depth of at least 2 below the SE agent; a harness or environment can set it lower (this cloud environment sets 1). New assumption for the RAID register: SE's install sets or checks the depth setting in both harnesses. Delegation marks stay; no veto.
