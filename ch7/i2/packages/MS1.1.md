---
id: MS1.1
title: SE project file for this repository
group: MS1
serves: [MS1]
in: [AB5, AB1.5]
where: [se.yaml, .gitignore, se/tests/project_test.go]
estimate_min: 30
---
# MS1.1 SE project file for this repository

Outcome: The status bar shows real values here, not `??`; `se status` names the project.

Bottom line: `se.yaml` is at the top of mb-89/SE, so SE runs here in SE mode and writes the band's feed. The band now
shows SE's version. The counts and the project name still need a writer of `work/state`, which no live module runs.

## For the person

- The repository is now an SE project: an `se.yaml` with no keys, so every setting takes its default.
- `.gitignore` now ignores `se.local.yaml` too. The other machine-local files were already under `/.se/*`.
- Choice: an empty project file. Rejected: a `project: SE` key, because no element registers it, and SE refuses an
  unknown key.
- Risk: none. The file changes no setting and no test.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Project mode | every SE command, the hook route | file `se.yaml` at the top of the repository (DEC-U13) | - | present: SE mode; absent: foreign |
| Settings | the settings element | `settings.ReadProject` on `se.yaml` | - | the keys set (none) and the refusals (none) |
| Band feed | AB1.5's hook route, at SessionStart and each prompt | `statusbar.Refresh`, only in an SE project | the hook event | `.se/status.json`: `{v, version, counts, step}` |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| P1 | `se.yaml` holds two comment lines and no key. | `settings.Resolve` refuses a key that no element registers. An empty file is what `se new` writes (`state.missing`). | A name key: not registered. Settings copied from another project: none is needed today. |
| P2 | Write the file by hand. | `se new` is not built in this build ("no element of this build answers project/new"). | Wait for `se new`. |
| P3 | Add `se.local.yaml` to `.gitignore`. Keep `/.se/*` for the rest. | C41: each machine-local file is ignored. `/.se/*` already covers the `.se/` files and the band's feed. | Repeat each `.se/` path: no gain. |

## Tests

`se/tests/project_test.go`, reads two files of this repository, no network:

- P1 `TestThisRepositoryIsAnSEProject`: `se.yaml` exists at the top, parses with no refusal, and sets no key.
- P2 `TestMachineLocalFilesAreIgnored`: `.gitignore` covers each path of `files.Local()` and `statusbar.File`.

## Red

- P1: `se.yaml at the top of the repository: stat ../../se.yaml: no such file or directory; want the project file, so SE is in SE mode here`.
- P2: `se.local.yaml is not in .gitignore; want each machine-local file of C41 ignored`.

## Design output

### For the person

- **Outcome not reached: the seven counts still show `??`.** The rest is reached after WQ1.2 and WQ1.6: `se status`
  here prints `SE, iteration 2: Q ? N ? S ? I ? W ? E ? C ?`. The band shows SE's version and "iteration 2; out of
  date: kickoff, 6.1, 6.2, 6.3, notes". The counts wait for writers of their sources (finding 4).
- Built as designed: `se.yaml` with no key, and `se.local.yaml` in `.gitignore`.
- Live check, after `RUNME setup install` in this container: a SessionStart through the installed `se-hook` wrote
  `.se/status.json` = `{"v":1,"version":"7.2.0","counts":{}}`. Before `se.yaml`, the route wrote no feed here.
- `se status` prints `Q ? N ? S ? I ? W ? E ? C ?` and "no element writes work/state yet".

### After the merge of night with WQ1.2

- WQ1.2's Work module runs inside `se mcp`, so a real session now writes `work/state`. Live, with `se mcp` running:
  the feed is `{"v":1,"version":"7.2.0","counts":{},"step":"out of date: kickoff, 6.1, 6.2, 6.3, notes"}`. The band's
  second line shows real words here; without `se.yaml` it would show `??`.
- The seven counts are still `?`: no element writes `work/packages`, `notes/open`, `trace/current` or the findings
  values yet. `se status` still names no project. The Outcome stays not reached for these two parts.

### After WQ1.8

- The person removed the iteration (WQ1.8). `se.yaml` names only `project.name: SE`; `se status` prints
  `SE: Q ? N ? S ? I ? W ? E ? C ?`.

### After WQ1.6

- `se.yaml` now sets `project.name: SE` and `project.iteration: 2` (WQ1.6 registered both). P1 now checks that the
  file resolves with no refusal and names SE.
- Live, after the install and with `se mcp` running: `se status` prints `SE, iteration 2: Q ? N ? S ? I ? W ? E ?
  C ?`; the feed holds `"step":"iteration 2; out of date: kickoff, 6.1, 6.2, 6.3, notes"`.

### Live check on night 0fa14360 (the integrator's question)

- **Outcome not reached.** In a real session, the plugin starts `se mcp`, which runs the Work module, so
  `se status` names the project: `SE: Q ? N ? S ? I ? W ? E ? C ?`. With no `se mcp` (a plain shell, no session),
  nothing writes `work/state`, and `se status` says "no element writes work/state yet". The integrator saw that
  case.
- **I, W, E, C are real once a check has run in the daemon's life.** With `se mcp` running, `se check --changed`
  wrote `findings/checks`, and `se status` then printed `SE: Q ? N ? S ? I 0 W 1118 E 0 C 0` (1118 prose
  warnings in the changed files). At the start of a session no check runs, and the values are in memory only
  (DEC-U73), so a new daemon starts with `?` again.
- **A bug stopped even that, now fixed.** `se check --changed` failed with "two findings have the id
  doc-003@board-export/work.md#d26a0e34", and nothing was kept. `checks.ShapeAll` gave a second finding at one place
  a part from the hash of its cause only. Two such second findings with one cause, on two lines, then got the same
  id. The hash now covers the line and a counter (`se/internal/checks/finding.go`, test
  `TestShapeAllKeepsEachIDOnce`, red first with the live id).
- Who owns each missing count:
  - Q: `work/packages` has no code. → mb-89/SE#2592 (WQ5.1 The person's queue)
  - N: `notes/open`; the notes module is built but no program starts it. → mb-89/SE#2734 (AB5.6)
  - S: `trace/current`; the trace is built but its input, the items index, does not run live. → mb-89/SE#2734 (AB5.6)
  - I, W, E, C at the session start: no background check runs, and the values do not outlive the daemon.
    → mb-89/SE#2530 (CK3.3 background runs)
  - All need modules that the hub starts. → mb-89/SE#2678 (MOD1)

### What was built

- `se.yaml` (two comment lines at first; WQ1.6 adds the project's name and iteration), `.gitignore` (`se.local.yaml`), `se/tests/project_test.go` (P1, P2).
- No Go code changed.

### Differences from the design input

- None.

### Findings

1. At first no live module ran `work/state`'s `Writer`. WQ1.2, now merged in night, runs it inside `se mcp`; the
   band's step words come from it. → no issue: closed by the merge of WQ1.2 (mb-89/SE#2577).
2. `work/state` had no project name, so `se status` could not name the project. → no issue: closed by WQ1.6
   (mb-89/SE#2724) on this branch.
3. `se new` with no name is refused by the command line ("se new needs <name>"), though `state.New` supports it
   (CR-8 H2). With a name it says "not built yet". An agent cannot make an existing repository an SE project with
   SE itself today. PS6 builds `project/new`; its case "no name, in a repository" must keep CR-8 H2. → mb-89/SE#2520
4. The counts need writers of their sources: the findings of the background checks (I, W, E, C), the open notes
   (N), the trace (S) and the packages (Q). → mb-89/SE#2530 for the findings; → new card: Writers for the band's
   counts Q, N and S
5. The band's feed is written only through the hook route, and the route works only after `RUNME setup install` wrote
   `hook.json`. That is by design (AB1.5). → no issue: MS1.4 covers the install path.

### Decided without a person

- An empty `se.yaml` (P1) at first, then the project's name `SE` and iteration 2 (WQ1.6). Sure: high.
- The Outcome gap goes to WQ1.2 and WQ1.6, not into this card. Sure: high. A second writer of `work/state` here would
  break DEC-U17 (one producer).

### Time

- **Work:** 15 min (file, test, red and green, live check).
- **Overhead:** 25 min (reading AB5, AB1.3, the bridgehead and the writer; the install; the full test run).
- **Lost:** 5 min (`se new` is not built; the first hook call passed with no `hook.json` before the install).
