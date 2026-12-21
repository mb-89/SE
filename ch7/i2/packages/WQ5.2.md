---
id: WQ5.2
title: A findings wire for the Work queue
group: WQ5
kind: feature
serves: [F10.a]
in: [WQ5.1, MS1.6, MOD1.4]
where: [se/internal/work/, ch6/i2/contracts/]
estimate_min: 75
---
# WQ5.2 A findings wire for the Work queue

Outcome: the Work queue reports its problems as findings. These are work.item.problem for a waiting item that
fails the cockpit's checks, and work.forge.no-token when no token is found. They show in the band's counts and in `se
status`.

Bottom line: the Work queue writes its own member of the findings family, `findings/work`, in each SE project, after
each refresh. So I, W, E and C are numbers, not "??", in each SE project; this unblocks HUB1.9.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The Work module gets the port `problems: out finding` on `findings/work`, in both copies (module.yaml and the chapter 6 record). | A member of the family findings/* (MOD1.4); every reader counts it. | A machine finding (findings/hub), as MS1.6 had: a token is per machine, but an item problem is per project. |
| D2 | The queue part writes the list after each refresh in an SE project, also when it is empty. A failed read of the forge keeps the last list. | An empty list is a known zero: the counts become numbers (HUB1.9). | Writing only when there is a finding: the counts stay "??". |
| D3 | `work.forge.no-token` (ID = rule) takes the cause and remedy of `forge.NoToken`. It replaces MS1.6's machine finding `forge.token.none`. | One finding, in the module that needs the token. | Both: the person would see the same cause twice. |
| D4 | `work.item.problem@<ID>`, one per waiting package that Refresh leaves out of Q. The cause names the problems; the remedy names the fix per problem ("keep one state label on …", "add estimate_min to …"). | The ER1 shape: ID, description, remedy. The ID follows `rule@place`, as `install.version@se.yaml`. | A finding for each open package with a problem: the card asks for waiting items only. |
| D5 | Severity: warning for both. | SE works on; only the count Q is not complete. | |

## Red

- Before the build: the live `se status` in a project with no queue showed `I ? W ? E ? C ?`; no Work finding
  existed.

## Design output

### For the person

- In each SE project, the band's I, W, E and C counts are numbers.
- With no GitHub token, `se status W` shows `work.forge.no-token` and what to set.
- A waiting item that fails the cockpit's checks shows as `work.item.problem@<ID>`, with the fix.

### What was built

- `se/internal/work/queue.go`: `Refresh` gives the packages it left out (`Left`); `Findings`, `FindingsName`,
  `RuleItemProblem`, `RuleNoToken`.
- `se/internal/work/part.go`: `Source` (`sourceOf`) and `Queuer`, which writes `findings/work`. The machine finding
  of MS1.6 is gone.
- `se/internal/work/module.yaml` and `examples.cue`: the port and an example. The chapter 6 record holds the value
  `findings/work`, the port and the wiring (the readers agent, shell and pages; work reads the other members).
  WQ5.1 in packages.yaml owns the name.
- Goldens: the wiring golden and the manifest fixture (by hand, see Findings), the generated contract cases, and
  the counts in `TestRealWiringLoads` and `TestFamilyReaderCases`. `TestListEqualsContracts63` keeps the lines of a
  member that a family reader writes itself.
- Tests: T1 `TestItemProblemIsAFinding` (two state labels give the finding; one label clears it); T2
  `TestQueuePartFindsALaterToken` (no token gives `work.forge.no-token`; a later token clears it).

### Differences from the design input

- None.

### Findings

- The guard refuses `go test`. So I wrote the wiring golden and the manifest fixture by hand. The hash is the
  first 12 hex digits of the file's SHA-256, as resolve computes it. `se test` passes them. → no issue: the integrator
  runs `go test ./...` on night
- Two cards have the ID WQ5.2: this GitHub card and "Input bless" in ch6/i2/packages.yaml. → new card: one ID for
  each card of WQ5
- The Work part reads the forge with its own door (night's MOD1.9.2), while the Work manifest says `io: []`, the forge
  being vc's (MSG1.9). → new card: the Work part reads issues through host/issues

### Checks

- gofmt clean; `go vet ./...` ok on Linux and Windows; contracts63 0 errors; verify65 errors 0.
- `se test`: 98 selected; all pass but `TestNoDaemonStillTakes` and `TestElementSuitesHubOff`, which fail in this
  session since the restart (see CI1.3).

### Decided without a person

- D1 to D5.

### Live check

- This build's daemon, own hub folder, a project with no origin: `se status` gave `Q ? N ? S ? I 0 W 0 E 0 C 0`.
- This repository with GH_TOKEN and GITHUB_TOKEN removed: `se status W` gave
  `work.forge.no-token  work; remedy: set GH_TOKEN to a GitHub token, or log in with gh auth login`.
- This repository with the tokens: after the first read of the plan (about 5 minutes), `se status` gave
  `Q 45 … I 0 W 0 E 0 C 0`. `se status W` gave no findings: no waiting item fails the checks today.

### Time

estimate_min: 75 (my guess at design time). I did not measure the time.
