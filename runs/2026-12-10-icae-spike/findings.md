# Findings: SE breakage in the ICAE-Bench spike (10 Dec 2026)

SE 7.2.0, commit 7784d2c (tag iteration-1), as it is. Task realcode@015. Arm `se-foreign` (renamed from `se`: the workspace was no SE project). One line each.

1. `RUNME setup install` exits with code 1: after the install it starts `claude --agent se`, which stops with "Input must be provided either through stdin or as a prompt argument when using --print" when there is no terminal. SE is installed and registered all the same. Where: `logs/realcode_015-se-foreign-install.log`. Part: install, session start after install.
2. SessionStart reports "mode: foreign project": the ICAE workspace has no Git and no SE project. The agent ran no `se` command. Where: first `hook_response` in `transcripts/realcode_015-se-foreign.jsonl`. Part: SessionStart hook, agent `se`.
3. After the work was done, the agent `se` ended its turn with five open assumptions as questions. The adapter sent them to the Oracle twice (2 of the 16 questions); the Oracle answered with its fallback both times. Where: `logs/realcode_015-se-foreign.log`, "person turn". Part: agent `se`, "ask the person".
4. `--agent se` runs headless with `claude -p` to the end: no refusals, no hook errors.
