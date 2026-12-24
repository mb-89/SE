# Recorded hook inputs of SP7

Each file is one line of a hook log of the spike SP7 (`ch5/i2/spikes/typed-commands/results/`), as Claude Code
sent it to the hook.

- `t1.expansion.json`: the `UserPromptExpansion` input of case t1, the person's typed
  `/se:cfg set sentinel.tests off --project --why probe`.
- `t11.cron.json`: the `PreToolUse` input of case t11, a `CronCreate` call whose prompt is a `/se:cfg` line.
