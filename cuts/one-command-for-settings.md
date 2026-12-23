# One command for the settings: `se config` goes, `se cfg` stays

- **Goes:** `se config show|set|reset`, the typed `/se-config`, and the chat settings that SE built again from the transcript after a restart
  (`se/internal/state/config.go` and two thirds of `setting.go`). 530 lines of program less here, and 50 outside. The reader of the settings that the
  checks, the tests and the release use is written new in 190 lines: it reads the same files with the same rules.
- **Level:** none of `features.yaml`; it is the line "se config here and se cfg in settings do one thing" of the brief.
- **Who loses what:**
  - `/se:cfg set` and `se cfg set` set every key that a manifest declares. Nine keys have no manifest: `learn.retro_every`, the six
    `learn.overhaul_*`, `work.max_workers`, `rule.all.on`, and with them `rule.<id>.on`. A person writes these into `se.yaml` by hand; they are read as
    before. For `rule.<id>.on: false` there is `se cfg set rule.<id>.level off`.
  - `se config set --project` committed `se.yaml` with the reason. `se cfg set --project` keeps the reason in the file and leaves the commit to the person.
  - No `reset`: set the default, or start a new chat. After a restart of the machine the chat's settings are gone.
  - The record of a release names the reason of a setting, and no longer the day.
- **Stays, and is no weaker:** only the person changes a setting. The guard refuses `se cfg set` in a shell line of an agent now, as it did for
  `se config set`, and the command refuses it a second time by who asks. An agent still writes no settings file.
- **Sentences that no longer hold:** C04 and C33 on `se config` and `/se-config`, C04 error 4, C04 use 6 on the commit, F33 on the nearest key of a typed
  setting (se cfg names the nearest keys itself), S3.1.r1 to r4 in their old form; the cases of story 3.1 in `i2/` are the same for `se cfg`.
- **Comes back:** `git revert` of this commit.
