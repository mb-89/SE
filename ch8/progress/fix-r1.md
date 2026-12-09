## fix-r1 (review r2 findings 1, 2, 14; 13 parked)
- The shell door applies the installed lists `checks/<module>.toml` (blocklist/1) of files, git, programs and harness
  (`internal/checks/blocklist.go`); `replaced.json`, `rules`, `landings` and the settings-path constants are gone.
  `install.File` gives an installed file, or this build's release file with no SE installed (work tree, tests).
  A missing or unreadable list blocks nothing and gives se-008 (critical) in the answer; the other lists still apply.
- Match form (header of `checks/git.toml`): program, first word = first non-option (git: the subcommand), later words
  in order; `*`, long-option starts, `-c <key>` for git settings, `{dev}`/`{release}` (the branch a git command
  writes), `{args}` in cause/remedy. Files list: a path, a folder when it ends in "/".
- Kept in code (no list can say it): a write outside the repository/temp/harness folders and a link to outside it
  (Q16, logged as module=files); the Copilot "no rewrite" refusal (C29 u11); the step defaults (`stepDefaults`, C04);
  the project tools' commands (E4.replaced, module=tools).
- Op log: `refused|warned  module=<m>  entry=<match>`. The retro still counts only "refused" lines.
- #13 parked: C32.u1 and S5.r1c run `se push release` as the agent and want the release's own des-004 refusal.
