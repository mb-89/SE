---
id: WQ1.6
title: Work state knows the project
group: WQ1
serves: [MS1, F10.a]
in: [WQ1.1, WQ1.2]
where: [se/internal/work/module.go, se/internal/app/work.go, se/internal/registry/manifests/work.yaml]
estimate_min: 45
---
# WQ1.6 Work state knows the project

Outcome: the work state names its project and iteration, and a foreign project derives no states.

Bottom line: the Work module now fills `project` and `iteration` from `settings/effective`, and `foreign` when the
repository has no `se.yaml`. Two new settings, `project.name` and `project.iteration`, carry the values. In this
repository `se status` now starts with "SE, iteration 2".

## For the person

- New settings in `se.yaml`: `project.name` (text) and `project.iteration` (number). This repository sets `SE` and
  `2`.
- In a repository with no `se.yaml`, the Work module derives no step states and asks no version control. It writes
  `foreign: <folder name>` instead.
- Choice: the name is a setting the person writes. Rejected: the folder name, because a clone can have any folder
  name, and the remote's name, because it needs version control and a network.
- Risk: until the settings element runs in the hub, `se mcp` and `se next` write `settings/effective` themselves, as
  they already write `steps/resolved` (WQ1.2).

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Settings in | the Work module, at each refresh and when it changes | hub port of `work`, `Read` and `Watch` of `settings/effective` | - | `#Settings` messages; keys `project.name` (text) and `project.iteration` (int) |
| Foreign check | the Work module, at each refresh | files port `Read("se.yaml")` | - | not found: foreign |
| Status out | the Work module | hub `Write("work/state")` | - | `#State` kind `status`, `values.project`, `values.iteration`, or `values.foreign` with no `steps` |
| Settings host | `se mcp` and `se next` (`app.serveNext`), until the settings element runs | hub port of `settings`, `Write("settings/effective")` | the built-in manifests and `se.yaml` | the resolved settings |
| Settings | the person or an agent | file `se.yaml`: `project: {name: <text>, iteration: <int>}` | - | - |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | Register `project.name` (text, default "") and `project.iteration` (int, default 0) in the `work` manifest. | The card says "from settings/effective"; a key there must be registered, else SE refuses it. The Work queue owns `work/state`. | A free `project` key in `se.yaml`: refused as unknown. |
| W2 | Foreign is "no `se.yaml` at the top" (DEC-U13), read through the Work module's files port. The name is the base name of the call's folder. | `settings/effective` has no foreign mark. `se mcp` starts in the project's top folder. | The hub's workspace name: it has a hash suffix. A Git call for the top folder in the module: one more door. |
| W3 | In a foreign project the module skips the derivation and writes `foreign` only. | The card's test; the writer already leaves the steps out with `Foreign`. | Derive and drop: it reads version control for nothing. |
| W4 | `settings/effective` changes write `work/state` again, with no new derivation. | The name changes nothing in the step states. | Derive again: a version control read for a name change. |
| W5 | `app.writeSettings` resolves the built-in manifests with `se.yaml` and writes `settings/effective`, next to `writeSteps`. | Nothing writes `settings/effective` live. WQ1.2 set the pattern for a temporary host. | Wait for the settings element: the Outcome would not reach the live path. |

## Tests

- P1 `TestWorkStateNamesTheProject` (work): `settings/effective` with `brake-test-rig` and 2; `work/state` has both
  and the three step states, and no `foreign`.
- P2 `TestProjectNameFollowsTheSettings` (work): a later write of `settings/effective` changes `project`.
- P3 `TestForeignProjectDerivesNoStates` (work): no `se.yaml`; `foreign` is the folder name; no `steps`, `step`,
  `out_of_date`, `project` or `iteration`; no `vc/read` call.
- A1 `TestStatusNamesTheProject` (app): `se.yaml` names the project; after `se next`, `se status` starts with
  `brake-test-rig, iteration 2`.
- A2 `TestStatusSaysForeign` (app): no `se.yaml`, folder `their-repo`; `work/state` has `foreign: their-repo`.
- MS1.1 P1 now checks that this repository's `se.yaml` resolves with no refusal and names `SE`.
- The Work rig of WQ1.2 now has an `se.yaml`, so its project is an SE project.

## Red

- P1: `work/state project <nil>, iteration <nil>; want brake-test-rig and 2 from settings/effective`.
- P2: `project <nil> after settings/effective changed; want se`.
- P3: `work/state foreign <nil>; want their-repo`, `work/state steps map[3.1:green 3.2:green 3.3:green] in a foreign
  project; want none`, `the module called vc/read 8 times in a foreign project; want none`.
- A1: `se status: 0 "Q ? N ? S ? I ? W ? E ? C ?\n" ""; want the line to start with brake-test-rig, iteration 2`.
- A2: `work/state foreign this repository; want their-repo`.

## Design output

### For the person

- **Outcome reached on the live path.** After `RUNME setup install` and with `se mcp` running, as in a session:
  `se status` here prints `SE, iteration 2: Q ? N ? S ? I ? W ? E ? C ?`. The band's feed holds
  `"step":"iteration 2; out of date: kickoff, 6.1, 6.2, 6.3, notes"`.
- In a new repository with no `se.yaml`, `work/state` holds `foreign` and no steps (A2). `se status` there prints
  only the counts; it does not show `foreign` (finding 1).
- Built as designed (W1 to W5).

### What was built

- `se/internal/work/module.go`: `Module.Folder`; `foreign()`, `project()`; `Refresh` writes `foreign` and skips the
  derivation in a foreign project, else fills `Project` and `Iteration`; `Run` watches `settings/effective`.
- `se/internal/app/work.go`: `writeSettings`; `serveNext` passes `Folder`.
- `se/internal/registry/manifests/work.yaml`: `project.name`, `project.iteration`. The fixtures
  `item/manifests-built-into-se.yaml` and `settings/all-defaults-from-manifests.yaml` written again with `-update`.
- `se.yaml`: `project: {name: SE, iteration: 2}`.

### Differences from the design input

- None.

### Findings

1. `se status` prints `project`, `iteration` and `step`, but not `foreign`. In a foreign repository it shows only
   `?` counts. → mb-89/SE#2605
2. `writeSettings` is a temporary host, as `writeSteps` is. It goes when the settings element writes
   `settings/effective` in the hub. → mb-89/SE#2678
3. `next/get` in a foreign project answers "the step states are not derived yet", not "foreign project". → new card:
   se next names a foreign project
4. The foreign name is the call folder's base name; from a subfolder it names the subfolder. → no issue: `se mcp`
   starts at the project's top; a Git top lookup can come with finding 2.

### Decided without a person

- W1, the two setting names. Sure: medium. They follow the `work/state` field names.
- W2, the folder name for a foreign project. Sure: medium.
- This repository's iteration is 2, from the `ch*/i2` folders. Sure: high.

### Time

- **Work:** 35 min (tests, module, host, manifest, live check).
- **Overhead:** 15 min (merge of night, reading WQ1.2 and the settings code, full test runs, this file).
- **Lost:** 3 min (a fake-files owner on `Remove`; a test path that needed the fixtures written again).
