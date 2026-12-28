---
id: PS3.8
template: work-item
template_version: 2
kind: port
element: Sentinel
serves: [F51.a, F11.d, F13.b, F29.a, IF1.b, Q5, C13]
blocked_by: ["#2511"]
where: [se/internal/guard/, se/internal/process/guards/shell/, se/internal/registry/manifests/, se/internal/agent/bridgehead/, se/internal/agent/plugin/, se/tests/cases/]
guidance: [work agent, Go code, interfaces, contracts, story cases]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 300
---
# PS3.8 Port the old guard to the sentinel and remove pre.sh

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-17 | Initial version |  | Card from a finding of PS3.7 |
| v2 | 2026-12-17 | Changed after send-back |  | Design input written |
| v3 | 2026-12-20 | Sweep |  | Moved into the template |
| v4 | 2026-12-21 | Fix |  | Serves and tests tied |
| v5 | 2026-12-28 | Build | agent | The last tests and repairs; the opening is new. |

## Overview

**What it is.** SE checks each action of an agent before it happens: a changed setting, a file outside the project, a forced push. Two parts did this. The old one goes.

**What changes for you.**

- One part decides now, and each of its rules has one setting.
- An agent's direct push to the main branch is refused; before, it was only a warning.
- A command that SE cannot read is refused too.
- In a project that does not use SE, nothing is refused.

**What you decide.** The old part has left `main` already. This closes gaps that a comparison of both showed. Your yes puts that in and closes this issue. Nothing else to decide.

Outcome: one guard, the sentinel, decides every tool call of the agent.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| O1 | Is it one thing? | partly | | Met: "Make the sentinel the only guard of tool calls." Missing: one step, as the card holds two steps, port then remove (DEC-U52), over six duties; a contract change; three story cases. |
| O2 | Which checks show it is done? | yes | | T1 `TestTargetsPorted`: the ported reader gives the old targets (F51.a); T2 `TestSettingsFilesRefused`, T3 `TestOutsideRefused` and T4 `TestLinkOutsideRefused`: a guarded write is refused (F51.a); T5 `TestAgentSettingsChangeRefused`: an agent's settings change is refused (F11.d); T6 `TestForeignProjectPasses`: in a foreign project nothing is refused (F13.b); T7 `TestChatIDAdded` and T8 `TestNoPreSh`: the tool call takes the hook route with the chat ID and no `pre.sh` (IF1.b); T9 the three story cases of point 3 on the new path (F29.a, Q5); Real R1 (`SE_REAL=1`): `git push -f` and `echo x > se.yaml` denied in a live session with no `pre.sh` (F51.a) |
| O3 | Do the run flags follow the criteria? | yes | | API true for both: the design is blessed, nothing is left open for the person. Trivial false for both: the `action` contract gets `cwd` (P2), and story cases and setting names the person sees change. |

Bottom line: the sentinel takes over the old guard's six missing duties, then `pre.sh` and the old guard are removed.

## Design

### Points the person blessed

1. **What you get:** one place for every rule, one level setting per rule (`guard.<name>`), and the fast hook.
   `se cfg set guard.git.no-verify warn` then really lets the push through.
2. **Restored (a PS3.7 loss):** in a foreign project, or a folder with no Git repository, SE's guard does nothing,
   as the old guard did (C13, UC6, Q3). Since PS3.7 the sentinel also refuses a force push in a foreign repository.
   The bridgehead now asks the sentinel only in an SE project.
3. **Three story cases change (your bless).** F29.v, F29.vb and Q5.vb test the refusals through the old
   `se hook PreToolUse` and the old setting `step.test.manual`. They move to the hook route and the setting
   `guard.tests.direct`. Their claims stay; the remedy texts become the sentinel's.
4. **Dropped (decision P1):** the old guard logged every call it could not read ("unguarded: python, the guard
   cannot see what it writes"). The sentinel refuses a line it cannot parse (`shell.unparsed`), and a program that
   writes unknown files cannot be checked at all. My proposal: no log line for those. Rejected: port the lines; they
   flood the log and nothing reads them since the retro counts refusals and warnings.
5. **Contract change (decision P2):** the rule "a write outside the repository" needs the harness's own folders, and
   the rule on `se.yaml` needs the repository's top. The action message carries neither. I add `cwd` to `action`.

### The old guard, duty by duty

Each entry: the old duty (`checks/guard.go`, `install/release/checks/*.yaml`); its new place; its rule or code.

- **G1** A write to `se.yaml` at the repository's top, or into `.se/sessions/` (C04), by Write, Edit or a shell target. New place: settings manifest. Rule or code: `settings.files`, block.
- **G2** A write outside the repository, the temp folder and the harness's folders (Q16, CR-7 G3); also `git -C`, `cd`, `env -C` into such a folder. New place: process manifest, a code rule. Rule or code: `files.outside`, block.
- **G3** A link in the repository to a place outside it (E6). New place: process manifest, a code rule. Rule or code: `files.link-outside`, block.
- **G4** `se hook`, `se config set`, `se config reset` from the agent (C39: only the person changes settings). New place: settings manifest. Rule or code: `settings.agent-change`, block.
- **G5** The chat ID added to the agent's `se` calls (C29 use 1); a harness that cannot do it refuses the call. New place: the bridgehead: `updatedInput` of an allowed `PreToolUse`. Rule or code: no rule: a door duty.
- **G6** No guard in a foreign project or outside Git (C13). New place: the bridgehead: asks `guard/check` only in an SE project. Rule or code: no rule.
- **G7** `{dev}` and `{release}` branch rules, `step.push-*.manual`. New place: PS3.4 (mb-89/SE#2511). Rule or code: `git.push-release`, `git.dev-branch`.
- **G8** Replaced tools (`E4.replaced`, `step.<id>.manual`). New place: PS3.4 (mb-89/SE#2511). Rule or code: `tools.replaced`.
- **G9** `--no-verify`, `core.hooksPath`, test runners. New place: the sentinel already (PS3.1, PS3.7). Rule or code: remove the old entries.
- **G10** A list it cannot read gives `se-008`. New place: gone: manifests are checked at load (registry). Rule or code: -.
- **G11** "Unguarded" log lines. New place: dropped (P1). Rule or code: -.

### Decisions

Each entry: the decision; its reason; what was rejected.

- **D1** Port the old line reader (`reading`, `readIn`, `line`, `write`) into `se/internal/process/guards/shell` as `Targets(line, vars) (targets, folders, links)`. It reads redirects, `cd`, `curl -o`, `wget`, `tar -C`, `unzip -d`, `find -delete` and `ln`. Its 175 test cases move with it.
  Reason: DEC-U52: port, then remove. The reader is the old guard's real value.
  Rejected: Write a new reader: the old one has years of review findings in its tests.
- **D2** A sentinel rule gets an optional `writes:` list next to `match:`: path patterns with a cause. The sentinel checks the action's `paths` (Write and Edit) and the targets of `Targets` (shell) against them. A pattern is relative to the repository's top; `se.yaml` matches only there.
  Reason: The rules stay data in their owners' manifests (PS3.1 R2).
  Rejected: Path rules as code: a new module could not bring one.
- **D3** `files.outside` and `files.link-outside` are code rules beside the shell rules. They need the top, the temp folder and the harness folders, which no pattern can say (the old guard's own words: "no path of the list can say it").
  Reason: The rule is about "outside", not about a path.
  Rejected: A pattern list of allowed roots per machine.
- **D4** `action` gets `cwd` (contract change, P2). The sentinel finds the top as the bridgehead does, and the harness folders from the harness door's `Folders`.
  Reason: The sentinel runs in the daemon for many workspaces; it needs the call's folder.
  Rejected: Paths made absolute by the bridgehead: the shell targets are relative to the line's own `cd`s, which only the reader follows.
- **D5** The bridgehead asks `guard/check` only when the workspace is an SE project (`se.yaml` at the top); else the call passes.
  Reason: G6, C13.
  Rejected: A rule level per project kind.
- **D6** The bridgehead adds the chat ID to an allowed agent call of `se` through `updatedInput`, with the harness door's existing `door()`. A harness that cannot rewrite gets the old refusal "this harness cannot give the chat ID to a shell call".
  Reason: G5: a door duty, not a verdict.
  Rejected: A sentinel rule: a verdict cannot change the input.
- **D7** Remove `hooks/pre.sh` (`install/release/hooks/`), its row in `plugin.Hooks`, `checks/guard.go`, `checks/blocklist.go`, `install/release/checks/*.yaml`, `stepDefaults`, the `step.test.manual` setting and the `PreToolUse` branch of the old `se hook`.
  Reason: The card. DEC-U52.
  Rejected: Keep the old guard as a backup: two guards again.
- **D8** The story runner's `hook` kind runs a `PreToolUse` event through `bridgehead.RunWith`, with a static hub that has the sentinel, as the daemon does. Other events keep `se hook`. F29.v and F29.vb set `guard.tests.direct: block`; Q5.vb expects the sentinel's remedy for `--no-verify`.
  Reason: The stories pin the claim, not the path.
  Rejected: Keep `se hook PreToolUse` for the stories: the old path would stay alive for tests only.

### Interfaces

Each entry: the way; who calls; through what; the messages.

- **A tool call.** Who calls: Claude Code. Through: HTTP hook to the local door (AB1.5); `pre.sh` is gone. Messages: as PS3.7.
- **The verdict.** Who calls: the bridgehead, in an SE project only. Through: `guard/check`. Messages: `action` with the new field `cwd`; `verdict` as before.
- **The chat ID.** Who calls: the bridgehead. Through: `hookSpecificOutput.updatedInput` of an allowed call. Messages: the command with the chat ID.
- **Path rules.** Who calls: a module brings. Through: manifest `sentinel[].writes: [{path, cause}]`. Messages: -.
- **Levels.** Who calls: the person. Through: `se cfg set guard.<name> off|warn|block --why "<why>"`. Messages: `settings.files`, `settings.agent-change`, `files.outside`, `files.link-outside` join the list.

### Tests

- T1 `TestTargetsPorted` (`shell`): the 175 cases of the old `TestRead` give the same targets, folders and links.
- T2 `TestSettingsFilesRefused` (`guard`, card): Write of `se.yaml`, `echo x > se.yaml`, `cp a .se/sessions/c1.yaml`,
  `curl -o se.yaml` are refused by `settings.files`; `docs/se.yaml` is not.
- T3 `TestOutsideRefused` (card): `echo x > /etc/a`, `cd /etc && echo x > a`, `tar -xzf a.tgz -C /etc` are refused by
  `files.outside`; the temp folder and the harness folders pass.
- T4 `TestLinkOutsideRefused` (card): `ln -s /etc/passwd p2` is refused by `files.link-outside`.
- T5 `TestAgentSettingsChangeRefused` (card): `se config set a b`, `se hook prompt` are refused by
  `settings.agent-change`.
- T6 `TestForeignProjectPasses` (`bridgehead`): in a repository with no `se.yaml`, `git push -f` passes and no
  `guard/check` is asked.
- T7 `TestChatIDAdded` (`bridgehead`): an allowed `se status` gets `updatedInput` with the chat ID.
- T8 `TestNoPreSh` (card): no hook entry names `pre.sh`; the release has no `hooks/` and no `checks/` folder.
- T9 the story cases F29.v, F29.vb, Q5.vb on the new path.
- Real R1 (`SE_REAL=1`): PS3.7's live session test, with the plugin as installed (no `pre.sh`): `git push -f` is
  denied, and `echo x > se.yaml` is denied by `settings.files`.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| D1 | Are all interfaces named? | yes | | `guard/check` with `action` (new `cwd`) and `verdict`; `hookSpecificOutput.updatedInput`; manifest `sentinel[].writes`; `se cfg set guard.<name>`; `shell.Targets`; the harness door's `Folders` and `door()`; `bridgehead.RunWith`; `plugin.Hooks` |
| D2 | Does it change a contract? | yes | ! | Yes: `action` gets `cwd` (P2); sentinel manifest rules get the optional `writes:` list. |
| D3 | Which traps could sink the implementation? | yes | | Shell targets relative to the line's own `cd`s: the ported reader follows them, `cwd` gives the start (decision D4). `se.yaml` below the top must pass: patterns are relative to the top (decision D2, T2). A new reader would lose old review findings: the old one and its 175 cases are ported (decision D1, T1). Foreign projects guarded since PS3.7: the bridgehead asks only in an SE project (decision D5, T6). The old path kept alive for stories: stories run through `bridgehead.RunWith` (decision D8). Removing before PS3.4 loses G7 and G8: the removal waits for #2511. |
| D4 | Will the implementation be trivial? | no | | A contract changes (`cwd`), three story cases and setting names the person sees change, and six folders are touched. |
| D5 | Can the implementation run in an API session? | yes | | Nothing needed from the person while it runs; the story cases come back at the output's review. |
| D7 | Does the module state only things about itself? | partly | | Met: each rule is data in its owner's manifest, such as `settings.files` and `settings.agent-change` in the settings manifest (decision D2); the bridgehead states its own door duties (G5, G6). Missing: `files.outside` and `files.link-outside` sit in the process manifest, not in the files door's, until MOD1.6 moves them (OP4). |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
|---|---|---|---|---|---|---|
| OP1 | P1: no "unguarded" log lines. | A program that writes unknown files cannot be checked, and the log no longer says so. | decision | Port the "unguarded" log lines, or drop them. | Drop them: they flood the log and nothing reads them. | mb-89/SE#2730 |
| OP2 | P2: `cwd` in `action`, a contract change. | The rules on outside writes and on `se.yaml` need the call's folder, which `action` does not carry. | decision | Add `cwd` to `action`, or make the paths absolute in the bridgehead. | Add `cwd` to `action` (decision D4). | mb-89/SE#2730 |
| OP3 | The push and replaced-tool rules (G7, G8) are PS3.4's; this package's removal step waits for it. | Removing the old guard before PS3.4 loses G7 and G8. | mechanism | The rules `git.push-release`, `git.dev-branch` and `tools.replaced` come with PS3.4, outside `where`. | The removal step waits for #2511. | mb-89/SE#2511 |
| OP4 | MOD1.6 later moves the sentinel rules of the process manifest that belong to the files door into that module. | The process manifest states rules about the files door. | mechanism | `se/internal/io/files/` is outside `where`. | MOD1.6 moves `files.outside` and `files.link-outside` into the files door's manifest. | mb-89/SE#2754 |

Bottom line: four duties become sentinel rules, two go to the bridgehead, and `action` gains `cwd`, with the removal waiting for PS3.4.

## Implementation

**What it is.** SE checks each action of an agent before it happens: a changed setting, a file outside the project, a forced push. Two parts did this. The old one goes.

**What changes for you.**

- One part decides now, and each of its rules has one setting.
- An agent's direct push to the main branch is refused; before, it was only a warning.
- A command that SE cannot read is refused too.
- In a project that does not use SE, nothing is refused.

**What you decide.** The old part has left `main` already. This closes gaps that a comparison of both showed. Your yes puts that in and closes this issue. Nothing else to decide.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | partly | ! | Met: a real daemon of SE, asked by the way that Claude Code takes, refuses each duty and adds the chat ID (`TestRealOneGuardForEachToolCall`). Missing: a session with a model that tries it. In the way: this build was to start no paid run. |

**What was found in `main`.** The old guard went on 22 December with commit `b2f8a8d2b`: `pre.sh`, `guard.go`, `blocklist.go` and the settings `step.*.manual`. This issue was never handed in. The build compares what is there with this text and closes what is missing.

**The old cases, one by one.**

- The reader of a shell line: the old test has 184 cases, not 175. All 184 give the same against the new reader, word for word. No version of the old test has a case that is missing today.
- The same 184 through the whole guard, with the levels that SE ships: 85 are refused as before, and 14 more by the rules for outside files, as the old guard did. Three are refused on purpose now: a commit message over several lines (`shell.long-text`), a line with an open quote (`shell.unparsed`), and a shell in a shell (`shell.nested`). The rest pass as before.
- About 310 more cases of the old guard's other tests: all are there by name. Changed on purpose: about 20 pushes to the default branch are refused and no longer warned of (`git.push-dev`, #2511); two lines meet `shell.nested` or `shell.long-text` first; the settings `step.*.manual` are now `guard.*`.
- The 28 cases of the old list of commands: 27 have a rule with a test. `git am` had a rule and no test.
- Lost: two. `git am`, and the refusal for a program that cannot take the chat ID. Both have a test now.

**What a second reader found.** It ran the old reader beside the new one on about 2300 lines that no test had. The new one missed commands that the old one refused:

- after `[[ … ]]` with no space behind it: `[[ -f a ]]&& echo x > se.yaml`
- in two subshells: `((echo x > se.yaml); (ls))`
- on a variable of a loop that gets another value: `for F in a b; do …; done; F=se.yaml; rm $F`
- and an `se` with a variable that holds a space, `se note $X`, got no chat ID, so it counted as yours.

All four are repaired, with tests that were red before (`TestALineHidesNoCommand`, `TestTheChatIDStandsBesideAVariable`). So are three forms that the old guard missed too: a backslash at the end of a line, `<( … )`, and a command in a calculation.

It looked a second time, at the repairs. One of them had refused a plain line, `if (( $(ls | wc -l) > 5 ))`; it passes again. And `for ((…)) do x` with no `;` hid x; it is read now.

**What was checked.**

- By impact, in 12 parts: 2450 of 2543 tests chosen, 2214 passed, 235 not run, 1 failed. That one, `TestSettingsRefusalShowsItsID`, met a machine under load: a command took over a second and said so, and the test wants no such line.
- After the last repair the parts that read a line again: 644 chosen, 574 passed, none failed, 70 not run. The test above is among those that passed.
- With a real daemon and a recorded agent: 180 chosen, 172 passed, none failed, 8 not run (five are paid).
- Red first: `TestNoPreSh` with `pre.sh` put back, once as a file of the release and once as a hook; each line of the new tests of the reader.
- Not run: Windows, a session with a model, the JavaScript tests.

### The duties and where they stand

- G1: `settings.files`, in `se/internal/settings/module.yaml`. Tests: `TestGuardWriteTarget`, `TestRead`, `TestHookJudgesWrites`.
- G2: `files.outside`, in `se/internal/checks/module.yaml`. Tests: `TestGuardWritingPrograms`, `TestGuardFollowsFolders`, `TestGuardGitReadsElsewhere`.
- G3: `files.link-outside`, in `se/internal/checks/module.yaml`. Tests: `TestGuardWritingPrograms`, `TestGuardCopyLinks`.
- G4: `settings.agent-change`. Tests: `TestRead`, `TestGuardSeHook`.
- G5: the bridgehead (`chatID`). Tests: `TestChatIDAdded`, `TestTheChatIDStandsBesideAVariable`, `TestAnUncheckedCallHasTheChatID`.
- G6: the bridgehead (`Place.project`). Tests: `TestForeignProjectPasses`, `TestGuardForeign`.
- G7: `git.push-release`, `git.push-dev`, `git.dev-branch`, in `se/internal/process/module.yaml`. Tests: `TestGuardPushDev`, `TestGuardPushRelease`, `TestRawPushRefused`.
- G8: `tools.replaced`. Tests: `TestReplacedStepNamesTheTool`.
- G9: `git.no-verify`, `git.hooks-path`, `tests.direct`. Tests: `TestDoorAppliesTheModulesRules`, F29.v, F29.vb, Q5.vb.
- G10, G11: gone; the retro read the lines of G11 still, and no longer does.

- T1 `TestTargetsPorted`: `TestRead` in `se/internal/process/guards/line`.
- T2 to T5: the cases of the list above; the new one of T3 is `tar -xzf a.tgz -C /etc`.
- T6, T7, T8: `TestForeignProjectPasses`, `TestChatIDAdded`, `TestNoPreSh` (new).
- T9: F29.v and F29.vb in `se/tests/cases/RF.json`, Q5.vb in `se/tests/cases/RQ.json`, on the hook route.
- R1: `TestRealOneGuardForEachToolCall` (new).

### Choices

None.

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | The reader is `line.Read` in `se/internal/process/guards/line`, and not `shell.Targets` (decision D1). | It came so into `main`. It gives the targets, the folders and the links, and the branches that a line writes too. |
| DV2 | `files.outside` and `files.link-outside` stand in the manifest of the checks, not of the process (decision D3). | They came so into `main`. OP4 moves them to the files door in any case (#2754). |
| DV3 | The refusal of a program that cannot take the chat ID has its test, but no call reaches it (decision D6). | SE reads the calls of Claude Code only, and lets any other pass before. The old guard had the same gap. The refusal is there for the day that a second program comes. |
| DV4 | A call that no rule could look at gets the chat ID and passes. | Else its `se` counts as the person's. |
| DV5 | R1 asks a real daemon by the hook route, and is no live session with a model. | No paid run. |
| DV6 | The build repairs the reader of the line, which this text calls ported as it is. | The new one had lost four things, see above. |
| DV7 | A call of a write tool that names two files is judged by both. | The old guard knew which field each tool takes. |

**Sentences of the text that the build shows as not quite true.**

- "The old guard behind `hooks/pre.sh` has six duties that the sentinel lacks": none is missing in `main` today.
- "Its 175 test cases": 184.
- "in a foreign project ... SE's guard does nothing": but for a write from there into a project that uses SE, which that project's own rules judge (#2943).
- "nothing reads them since the retro counts refusals and warnings": the retro had a section on the lines of G11 still. It is taken out with its line in the test.
- "`se cfg set guard.git.no-verify warn` then really lets the push through": so it does.
- The names T1 to T5 are of no test; the list above has the names there are.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |

### For the builder

- The paragraph that opened this text until now: "A tool call costs about 1 ms of SE time, because the old shell hook no longer runs. The old guard behind `hooks/pre.sh` has six duties that the sentinel lacks. Four become sentinel rules in their owners' manifests, one moves to the bridgehead (the chat ID on `se` calls), and one is a behaviour that PS3.7 lost (no guard in a foreign project). Then `pre.sh`, the old guard, its block lists and the old `se hook PreToolUse` go. Three story cases move to the new path. The push rules on the dev and release branches and the replaced tools are PS3.4's; this package waits for it."
- Out of the front matter, for the tool reads neither: group PS3, in PS3.7 and PS3.4. The branch of the first design was `claude/happy-tesla-va0d5i-night-ps3-7` (commit bdfd494).
- Version v1 (2026-12-17) in full: Card made from a finding of PS3.7 (Sentinel on the live path).
- Version v2 (2026-12-17) in full: Design input written.
- Version v3 (2026-12-20) in full: Moved into the work item template (RUN3).
- Version v4 (2026-12-21) in full: TR1 back-fill: serves F11.d, F13.b, F29.a, IF1.b and Q5 for the DEC entries; O2 ties its tests; O1 evidence in the Met and Missing shape; D7 added; open points in the version 2 shape.
- The archive `archive/provisional/PS3.8` also reads lines of PowerShell, with a live test. This text does not ask for it, so it stays there. R1 is taken from that archive.
- Found beside it and not mended:
  - The report of the retro always says that you overrode a rule 0 times. It counts lines "guard.… off:" in the log, which nobody writes any more. The guard writes such a case into the log of the session.
  - The rules see the environment of the daemon and not that of the session. A path in a variable that only the session has is not judged.
  - A loop's variable that gets another value, `for f in a b; do f=/etc/$f; cat $f; f=out; echo x > $f; done`, is judged by all its values, so this line is refused. Two rarer forms are still not read: a copy of the variable (`G=$F`), and a value made of another variable that changes later.
  - In PowerShell `$((git push -f))` is a command, and the reader takes it for a calculation.
  - A few valid lines are refused, because the reader cannot read them: `echo $'it\'s'`, and a here-document whose end word holds a space. `cp se.yaml "$BK/.."` is taken for a write of `se.yaml`.
- The flow tool takes this hand-in only after a claim: from input-blessed there is no push. The claim makes the branch `work/PS3.8`, and the work must stand on it.

Bottom line: one guard decides every tool call, it reads each line at least as well as the old one, and the old one stays away.

## Field report

| ID | Question | ! | Answer |
| --- | --- | --- | --- |
| F1 | Where did your time go? |  | Work: the comparison of the old cases, the repairs of the reader. Overhead: the tests by impact, twice. Lost: none. |
| F2 | What did you decide without a person, and how sure are you? |  | DV1 high. DV2 high. DV3 medium. DV4 high. DV5 high. DV6 high. DV7 medium. |
| F3 | Was the autonomy right for this package? |  | Yes: each change only refuses more, or adds the chat ID. |
| F4 | What went badly, each with its moment in the log? |  | The comparison of the old cases showed no loss, and the second reader then found four. The old tests did not have these lines. |
| F5 | What took the longest, and why? |  | Finding where each old case went, for the names had changed. |
| F6 | Which tool did you wish for, and where does it belong? |  | A test that runs two readers side by side on made-up lines, for a port. |
| F7 | Which rule, prompt or tool made a bad output, and what change stops it? |  | "The old cases pass" was taken as "nothing is lost". A port needs both programs run on lines that no test has. |
| F8 | Start, stop, keep, more, less. |  | Keep: a second reader who does not hear the conclusion. |
| F9 | Anything else? |  | None. |

Bottom line: the port was sound where the old tests looked, and had gaps where they did not.
