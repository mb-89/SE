---
id: AT1.5
title: Boundary import check
group: AT1
serves: [Q11.d]
in: [AT1.2, VC1.3]
where: [se/internal/checks/boundary/]
estimate_min: 120
---
# AT1.5 Boundary import check

**Bottom line: design input reworked after the send-back, ready for bless.** A static check of SE's Go source, run
by `go test`, keeps the outside world in the door modules. Its rules are fixed in the check, with no list of old
offenders. Today one file breaks the rules; I propose to fix it in this package.

For the person:

- Answer to your note: you are right on both points. (1) No grandfathering: the list of old offenders is gone. The
  rules are fixed in the check: what counts as the outside world (B2), which folders are doors (B3) and which code
  is test support (B4). (2) It is static code analysis already. "Import" meant the import lines it reads, not the
  time it runs. It parses the source with Go's own parser and reads import lines and calls; no code runs. Against
  oversight, a small parser is enough; ready-made linters fit worse (B8).
- What SE does: `go test ./...` in `se/` fails with one error finding per break: file, line, what it touches and the
  door to use. Code outside the doors may not import `os`, `os/exec`, `net`, `syscall`, `golang.org/x/sys`, a Git
  library or a model client, and may not read the clock (`time.Now`, `time.Sleep`, ...). Durations are fine.
- The doors: `internal/io/**`, the hub `internal/hub/**` (it starts module processes and holds the bus, DEC-U46),
  and every `package main` (mains wire the real doors, `se serve <element>` included). Test support (`tests/**`,
  `internal/testkit/**`, `_test.go`) is outside the rule: the sandbox, Cachegrind and the benchmark meet the world
  on purpose.
- Today's offenders, by my scan: 34 breaks in 15 files under the old wording. With the rules above, 1 break is
  left: `internal/pages/frame/frame.go` (PG1.1) imports `os` to write its temporary vault and builds its own real
  programs door. Proposal: fix it in this package (the vault goes through the files door, `Real()` moves to the
  mains). Your choice: fix here (+30 min, in the estimate), or one blocking finding that PG1.4 must fix.
- Your choice: is the whole hub a door? I say yes: DEC-U46 makes the hub the one way out. The other way names the
  hub's files one by one, which is the old list in a new form.
- Rejected: depguard plus forbidigo, alone or through golangci-lint (B8); SE's own parser wins on fit, not on
  features.

## Changes at send-back

The person's note: "'the list may only shrink': no. the list is fixed by whoever implements the check. we dont
grandfather in. Its not clear to me why we do it at import. why not static code ana? we guard against oversight,
not malice."

- B4 (named old offenders, "only shrinks") is gone. B3 now gives the doors as folder rules, not as named files.
  B4 is new: test support is out of scope, as a rule.
- B9 is new: today's offenders are counted (one), with a proposal to fix them here.
- B8 is new: the comparison with depguard, forbidigo and golangci-lint.
- B1 has no `doors` argument any more: the rules are in the check, not in a caller's list.
- Tests: I-4 (named offender still needed) is gone; I-6 expects no finding at all; I-9 and I-10 are new.
- DEC-U46 ("Everything through the hub, checked") calls this check the module linter: module code may not use
  files, network, programs or system calls directly. This check is that linter.

## Hub decision

Changed by DEC-U46. DEC-U44 kept the door rule by construction inside WebAssembly; DEC-U46 drops that, so this
check alone keeps the rule (the hub Pugh, criterion "doors"). The hub is a door folder (B3): its transport, its
detached start and its module supervisor (process start, one-copy lock, job object). The module entry point
`se serve <element>` is a `package main` and only wires doors (B3). The lock and job object calls come through
`syscall` or `golang.org/x/sys`, already in B2. Tests I-7 and I-8 cover this.

## Interfaces

| Way | Who | Through what | Messages |
|---|---|---|---|
| Run the check | person, agent | `go test ./internal/checks/boundary/` in `se/` (also part of `go test ./...`); the test `TestTodaysTree` | the test fails with each finding's text; no message on the bus |
| Call the check | another Go test (later: a module repository's own test, DEC-U46) | Go call `boundary.Imports(fsys fs.FS) ([]msg.Finding, error)`, `fsys` the module's top folder | gives `msg.Finding` values: `id` (`boundary.import@<path>:<line>`), `rule` `boundary.import`, `severity` `error`, `path`, `line`, `cause` (what it touches), `expectation`, `remedy` (the door to use), `link` (`se help boundary.import`); an error only when a file does not parse |
| Read why | person, agent | `se help boundary.import` | help entry of kind `rule` |

No hub subject, no MCP tool, no `se check` command: the rule is about SE's own code (B7).

## What the package does

It extends VC1.3's Git boundary check and PR1's process-start scan to every outside thing. It parses each non-test
Go file of the module with `go/parser` and reports each import or call that reaches the outside world outside the
doors. It is static analysis: it reads the source text as a syntax tree and runs nothing.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | `se/internal/checks/boundary/imports.go`: `Imports(fsys) ([]msg.Finding, error)`, rule `boundary.import`. The same parse rules as VC1.3 G1 (`go/parser`, every file whatever its build tag, no `testdata`, `vendor` or hidden folders) and the same finding form (G5). The rules are constants of the check. | Reuse of a merged pattern. The person: the implementer fixes the rules. | A rules list the caller passes in: a caller could add exceptions. |
| B2 | The outside world: an import of `os`, `os/exec`, `os/signal`, `os/user`, `net` and below, `syscall`, `golang.org/x/sys` and below, a Git library (VC1.3 G2), a model client (an import path with `anthropic` or `openai`); a call of `time.Now`, `Since`, `Until`, `Sleep`, `After`, `AfterFunc`, `Tick`, `NewTicker`, `NewTimer`. An import of `time` for durations is fine. | IT29: file system, Git, programs, network, time, a model client. Time is the clock port's (CL1). | Forbid the `time` import: every timeout value would break the rule. |
| B3 | The doors: `internal/io/**`, `internal/hub/**`, and every file of `package main`. | Doors meet the world; the hub is the one way out of a module (DEC-U46); mains build the real doors. A folder rule, so no file list to keep. | Named door files (PR1 P2 style): a list that grows with each file is the old list again. |
| B4 | Out of scope: `_test.go` files, `tests/**`, `internal/testkit/**`. | Test support meets the world on purpose: the sandbox, Cachegrind, the benchmark's clock (brief: only the benchmark measures time). | Check them too: the benchmark would need an exception. |
| B5 | Each folder of `internal/io/` maps to one outside thing of `ports.yaml` (`git` to `git`, `clock` to `clock`, ...). A door with no outside thing, or an outside thing with no door, is an error finding. The map is a table in the check, with the reason for each pair. | IT29: each boundary module has a contract. | Name matching: `logfile` and `statedir` share `state-folder`. |
| B6 | VC1.3's Git check stays; the import check leaves Git program starts to it, so a Git call is reported once. | One rule per thing. | Two reports for one call. |
| B7 | It runs as a Go test over SE's own module (VC1.3 G6), not in `se check` for projects. | The rule is about SE's code. A module in its own repository later calls `Imports` from its own test. | A new `se check` rule for projects: projects have no doors. |
| B8 | SE's own parser, not a ready-made linter. See "Ready-made analyzers". | It runs in `go test`, reads Windows files on Linux, gives SE findings, adds no dependency. Simple is enough against oversight. | depguard, forbidigo, golangci-lint. |
| B9 | Today's one offender, `internal/pages/frame/frame.go`, is fixed in this package: the temporary vault goes through `sio.Files`, the real programs door is built in the mains. The person may choose instead: one blocking finding that PG1.4 fixes. | No grandfathering. One file, small change; the check is green when it lands. | A finding that blocks every package until PG1.4 lands. |

## Ready-made analyzers

The question: why not a ready-made static analyzer? Both kinds are static analysis; the difference is fit.

| Criterion | depguard v2.3.0 | forbidigo v2.3.1 | golangci-lint v2.16.0 (both) | SE's own parser |
|---|---|---|---|---|
| What it checks | forbidden imports only | forbidden calls only (regex, `time.Now`) | both | both |
| Installs through Go only (CK4.1) | `go install .../cmd/depguard@v2.3.0`; needs Go 1.26 (SE: 1.24), Go fetches it | `go install github.com/ashanbrown/forbidigo/v2@v2.3.1` | `go install` builds, but its makers advise a release download; a large build | nothing to install |
| Runs in `go test` | no, own command; as a library it adds `golang.org/x/tools` and Go 1.26 to `se/go.mod` | no, own command | no, own command | yes |
| Per-folder allow rules for the doors | yes, file globs per rule list | no, only "tests on or off" | yes, path exclusions | yes, in code |
| Windows-only files on Linux | no: loads packages for one OS | no | no | yes: reads every file |
| Finding text | "import 'os' is not allowed from list ..." | "use of `time.Now` forbidden by pattern ..." | the linters' text | `msg.Finding` with cause, door to use, `se help` link |
| Effort | config, plus a second tool for calls | config, plus a second tool for imports | config; a new tool in every setup | about 150 lines, the pattern of VC1.3's Git check |

Two of three need a second tool for the other half, none runs in `go test`, and none sees `detach_windows.go` on
Linux. Against oversight, the syntax tree is enough: the check does not chase renamed imports through other
packages, `unsafe` or cgo.

## Today's offenders

A scan of SE's module (non-test files, the B2 list) found 34 breaks in 15 files outside `internal/io/` and `cmd/`.
After B3 and B4:

| Where | Breaks | After the rules |
|---|---|---|
| `internal/hub/` (daemon, real, start, static, detach, fakehub) | 19 | door (B3) |
| `internal/testkit/cost/` | 9 | test support (B4) |
| `tests/` mains and `tests/runner/judge.go` | 4 | `package main` (B3) or test support (B4) |
| `internal/guard/shell/cmd/se-shell-hook/main.go` | 1 | `package main` (B3) |
| `internal/pages/frame/frame.go` | 1 (import `os`) | offender: fixed here (B9) |

## Ports and message types

None on the bus. It reads Go source through an `fs.FS` and gives `msg.Finding` values. The fix of B9 uses
`sio.Files` and `sio.Programs`, which PG1.1's frame already takes through its `Runner` field.

## Tests

`se/internal/checks/boundary/imports_test.go` (`fstest.MapFS`, and the tree test on `os.DirFS` of the module):

- I-1 `TestPlantedOsImportIsError` (the card): a planted module outside the doors that imports `os` gives one
  error with its path and line.
- I-2 `TestEachOutsideKind`: `os/exec`, `net/http`, `syscall`, `golang.org/x/sys/unix`, a model client import and
  `time.Now()` each give one; `time.Second` gives none.
- I-3 `TestDoorsMayTouch`: the same code in `internal/io/`, `internal/hub/` and a `package main` gives none.
- I-5 `TestEachDoorHasAnOutsideThing`.
- I-6 `TestTodaysTree`: SE's module gives no finding at all.
- I-7 `TestElementPackageWithLockIsError` (DEC-U46): a planted element package that calls `syscall.Flock` gives one
  error; the same call in `internal/hub/` gives none.
- I-8 `TestServeEntryMayWireDoors`: a planted `cmd/se/serve.go` that imports `os` gives none.
- I-9 `TestTestSupportIsOutOfScope`: the same code in `tests/`, `internal/testkit/` and a `_test.go` file gives none.
- I-10 `TestOtherOSFileIsRead`: a planted `x_windows.go` outside the doors that imports `syscall` gives one, on any
  OS.
- PG1.1's frame tests stay green after the fix of B9.
