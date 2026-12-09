# Wave 5 review

Scope: `git diff bf0ca65c HEAD -- se/ ':!se/tests/cases'` (fix-J and fix-K, against the 17 findings of [review-w4.md](review-w4.md) and [CR-8](../changes/CR-8.md)), and the ready cases of UC4, UC5 and UC7 with the code they run. All suites pass. `go vet ./...` is clean. `go test ./...` passes. `SE_REAL=1 go test ./internal/io/...` passes. `go test ./tests/` in memory: 179 ready cases, 176 pass, 0 fail, 3 real-mode only (C19.u1, C19.u2, E8.b3); TestCases takes 0.08 s (0.3 s wall). `SE_MODE=real go test ./tests/`: 179 pass, 0 fail, 51 s. Reproductions used the built binary (`go build -o <scratch>/se ./cmd/se`) on scratch repositories under the scratchpad, with git 2.43.0 and a real Vale 3.9.1 (release download). The guard runs used a `HOME` outside the temp folder, because the temp folder is allowed.

Checked and found right:
- Wave 4 findings 1, 3 to 17 are fixed as they were stated. Finding 2 is fixed for every form it named (`~`, `~user`, `env -C`, `env --chdir`, `sudo -D`, `git -C`, `cd` with no folder). Other forms remain: see finding 1.
- Finding 1: a chat `rule.se-007.on false` or `level info` no longer hides se-007 from `se release`. `se check --all --release` ignores the chat too. A rule switched off in a chat, with a violation landed, gives no tag (E8 behaviour).
- Finding 3 and CR-8 H1: `se 6.1` is "run" with no checkpoint and while kickoff is not done ("not done: kickoff"). It is "up to date" only after a checkpoint with `SE-Inputs`. A changed input makes it "run" again.
- Finding 4: a checkpoint refuses `cli/main.go` and `.vale.ini`, and commits `AGENTS.md` and `docs/decisions/` (CR-7 G8).
- Findings 5, 6, 7, 12 and CR-8 H2: `se new` writes `.vale.ini`, and `se new` in an SE project writes only what is missing. With real Vale, a missing `.vale.ini` gives a one-line se-001 with the remedy `se new`. A broken `.vale.ini` gives "fix .vale.ini as Vale says". The spelling and repetition remedies match Vale 3.9.1. A PostToolUse Write of a Markdown file gives the Vale findings (0.45 s).
- Findings 8, 9, 11, 13, 14 and 17: a post-tool event logs nothing. Only the root `se.toml` and `.se/sessions/` are settings. The foreign session start matches C25 use 3. A subshell's `cd` ends with it. A refused `se raid close` makes no folder. The retro warns when Copilot chats are left out and names the harness versions (CR-8 H4).
- UC4.f1: a des-004 error after a Write reaches the agent as additional context, and the hook exits 0.
- UC5: `/se-config set` for the chat and for the project (with reason, committed with `SE-Setting`), a bad value and an unclear key are refused, `show` gives the value and its scope, and the session start lists a project change with its date and reason (C33).
- UC7: `se release` with a bare remote. It reports as C32 shows, tags on yes, pushes the tag, and lists project settings off their defaults and the landings under chat settings.

## Findings

1. **critical.** The guard still allows some writes outside the repository and logs nothing. Where: `se/internal/checks/guard.go:51` (`gitKnown` reads `init` and `config` as known, but no argument of them is a target), `:831` (`gitFolder` follows only `-C`, not `--work-tree` or `--git-dir`), `:523` (`writers`: for sed only `-i` is a target), and `se/internal/checks/shell.go:168` (`expand` resolves `~` only at the start of a word). Reference: C29 "A write outside the repository -> allowed when it is in the harness's own folders ... or the temp folder; else refused". E6 principle: "A target outside the repository is refused". What the code does: with `HOME=/home/nohome`, a PreToolUse Bash call of each of these lines exits 0 and adds no op-log line: `git init /etc/newrepo`, `git init ~/newrepo`, `git --work-tree=/etc checkout -- .`, `git --git-dir=/etc/g init`, `git config --global user.name x` (writes `~/.gitconfig`), `git config --file /etc/x a.b c`, `sed -n 'w /etc/x' a.txt`, `sed 's/a/b/w /etc/y' a.txt` and `dd if=a of=~/x`. Bash expands `~` after `of=`: `HOME=<dir> bash -c 'dd if=/dev/null of=~/x'` makes `<dir>/x`. The forms of wave 4 finding 2 are refused now (`echo x > ~/.ssh/x`, `env -C /etc touch x`, `git -C /etc init`). Route: next-wave item.

2. **error.** The agent's `se new` makes a foreign project an SE project. Where: `se/internal/state/new.go:59` (`here` checks neither the mode nor the caller) and `se/internal/checks/guard.go:904` (the guard reads `se` as a program that checks its own writes). `se mcp` offers `new` as a tool. Reference: C29 "In a foreign project every write in the repository is refused (E6)". E6 behaviour "foreign project -> refuse every write". C25 use 3 (CR-8): "SE refuses the agent's writes here until se new". F13: the house rules win in a foreign project. What the code does: in a plain Git repository, the guard allows `se new` (exit 0, nothing logged). `SE_CHAT_ID=c1 se new` then writes `se.toml`, `.gitignore` and `.vale.ini`, and `se mode` answers "SE". A `tools/call` of `new` over `se mcp` does the same ("SE project: wrote se.toml, .gitignore, .vale.ini; commit them", `isError` false). The agent's writes are refused there, and SE's guardrails then fire in a project the person kept foreign. Route: next-wave item.

3. **warning.** Writes of whole folders reach the settings area with no refusal and no log line. Where: `se/internal/checks/guard.go:732` (`settings` checks a folder only for `find -delete`) and `se/internal/checks/programs.go:187` and `:238` (`tar` and `unzip` give the folder `.`, which is no settings path). Reference: C04 error 3: "Any other write to `se.toml` or `.se/sessions/` (shell, Write, Edit) -> refused by the hook guard (C29)". E6 behaviour "a write to `se.toml` or `.se/sessions/` outside `se config` -> refuse". What the code does: `rm -rf .se`, `mv .se /tmp/old`, `rsync -a --delete /tmp/empty/ .se/`, `tar xf a.tar`, `unzip -o a.zip` and `wget -r http://x/` exit 0 and log nothing. Before fix-K, tar and unzip were logged as unguarded. With a real `a.tar` that holds `se.toml`, `tar xf a.tar` replaces the settings. Only the hash check catches it afterwards (se-004 critical at the next session start). `find . -delete` and `find .se -name '*.toml' -delete` are refused, so the guard reads the same risk for find only. Route: next-wave item.

4. **warning.** `cp` makes a link in the repository to a file outside it, and the guard allows it. Where: `se/internal/checks/programs.go:342` (`linked` reads only `ln`). Reference: E6 principle: "A link to outside ... refused (A8)". What the code does: `cp -s /etc/passwd p4`, `cp --symbolic-link /etc/hosts p6` and `cp -l /etc/passwd p5` exit 0 and log nothing. The same links made with `ln` are refused (`ln -s /etc/passwd p2`, `ln /etc/passwd hp`). Route: next-wave item.

5. **warning.** The component manifest reader is not TOML 1.0. A valid manifest is left out or read wrong without a word. Where: `se/internal/state/setting.go:363` (`scan`) and `:415` (`settings`), called through `TOML` at `:434` from `se/internal/app/registry.go:74`. Reference: C28 use 5 (CR-8 H5): "A component manifest ... is TOML 1.0, read by the same TOML reader as `se.toml`". What the code does: `registry/q.toml` with the quoted keys `"format" = "component/1"` and `"name" = "q"` is left out with "no format line", and `se q` is "unknown command". `registry/lint.toml` with `help = """` on one line and the text on the next is listed with an empty help line, and no warning is given. Trailing comments, literal strings and multi-line arrays are read right. Route: next-wave item.

6. **warning.** Test defect: UC5.v2 and UC5.f3 set a key that does not exist. They pass on the error text. Where: `se/tests/cases/UC5.json` (UC5.v2 and UC5.f3 setup: `rule.doc-003 = "off"`). Reference: C04 keys `rule.<id>.on` (true or false) and `rule.<id>.level`. C33 uses 3 and 4. What the code does: with that setup, `/se-config show` answers "rule.doc-003 = off (project; no setting rule.doc-003; closest: rule.doc-003.level or rule.doc-003.on)". The session start answers "project settings changed: rule.doc-003 = off (no setting rule.doc-003; ...)". Both contain "doc-003" and "project", so the cases pass on the refusal of a bad key. With `rule.doc-003.on = false` committed with its `SE-Setting` trailer (as in UC7.v1), the code answers right: "rule.doc-003.on = false (project; default true)", and the session start shows "(since 9 Dec, by the person: reason half-built)". Route: test defect.

7. **info.** `git -C <dir>` refuses git commands that only read when the folder is outside the repository. Where: `se/internal/checks/guard.go:849` (`gitWritesIn`: only status, log, diff, show, rev-parse, ls-files, blame and grep read). Reference: C29: each refusal is logged so the retro can count the false ones. E6 principle: "git subcommands". What the code does: `git -C /opt/other branch`, `git -C /opt/other remote -v`, `git -C /opt/other config --get user.name`, `git -C /opt/other tag -l` and `git -C /opt/other stash list` are refused with "/opt/other is outside the repository". These are false refusals. Route: next-wave item.

8. **info.** `/se-config reset` is not built and answers with the name of the hook. Where: `se/internal/state/config.go:50`. Reference: C33 crosses: "The person's typed command (set, show or reset ...)". C43: one line of cause and remedy. What the code does: `/se-config reset work.max_workers` gives "se: not implemented: hook prompt", exit 3, and the chat setting stays. No case covers reset. Route: next-wave item. Also a test defect: no case for the reset of C33.

## Counts

| Severity | Count |
|---|---|
| critical | 1 |
| error | 1 |
| warning | 4 |
| info | 2 |
| total | 8 |

| Route | Count |
|---|---|
| next-wave item | 7 (findings 1 to 5, 7, 8) |
| test defect | 1 (finding 6) |

Finding 8 also carries a test defect, which is not counted above.

## Routing (integrator)

- fix-L (next-wave item): findings 1, 2, 3, 4, 5, 7, 8.
  - 2: the design decides it. A foreign project refuses every write of the agent (E6, C29), and `se new` writes. The guard refuses the agent's `se new` in a foreign project, and `se mcp` refuses the `new` tool there (every `se mcp` call is the agent's). The person's own `se new` (no chat) still works, as fix-K built it.
  - 5: read manifests and `se.toml` with one TOML 1.0 library (a maintained Go module that passes the toml-test suite). The settings findings stay as they are.
  - 8: a package test for `/se-config reset`. No case covers it; a case waits for the gate (C33 names reset only among its crosses).
- Test defect, fixed by the integrator: finding 6. UC5.v2 and UC5.f3 now set `rule.doc-003.on = false` with its `SE-Setting` trailer (as UC7.v1), and they want no "no setting" in the answer. Both pass in memory and in real mode.
