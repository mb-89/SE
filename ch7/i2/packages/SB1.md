---
id: SB1
title: Sandbox repository
group: SB1
kind: tool
serves: [F57.d, IF6.b]
in: [MSG1.2]
where: [se/tests/sandbox/]
---
# SB1 Sandbox repository

## What the package does

It gives the spikes and the inner-loop packages one repository to try SE on. The package holds a fixed seed project
and one command that resets the sandbox to that seed. A guard wraps the version control port. It refuses each
exchange with a repository other than the sandbox. So a test or a spike that uses the sandbox cannot push to a real
project.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | The package is `se/tests/sandbox` (Go). `Reset(Options)` seeds and resets; `Guard` wraps `sio.VersionControl`; `Seed()` gives the seed. | The card's `where`. A library lets later packages (WE1.1, SP4, AT1.1) reset the sandbox in their own tests. | A shell script: the brief says Go only. |
| S2 | The seed is a Go map in `seed.go`: `se.toml` with no keys (as `se new` writes it), `README.md`, `docs/F1.md`. No local path of C41. | Exact and in memory. No file under `se/` that a walk of other packages could find. | Embedded seed files: a `se.toml` and Markdown files in the tree could change other packages' scans. |
| S3 | A reset is a forward commit. It fetches the sandbox, moves to its `main` (detached), makes the tracked files equal the seed and commits "sandbox: reset to the seed". Then `main` moves there and is pushed. With no difference, nothing is committed or pushed. | The version control port has no force push. A plain push needs no special right on the host. The history keeps what a run did. | A force push of one seed commit: history lost, a protected branch refuses it, and the port would need a new op. |
| S4 | An empty sandbox (no `main` on the remote) is seeded by the same path from the unborn branch. | One command for seed and reset. | A separate seed command. |
| S5 | `Guard` checks every `Fetch`, `Push` and `PushWithLease`: the remote, by name or as a URL, must lead to the sandbox URL. Otherwise it refuses with Q5 and calls nothing. `New` gives a guarded port. Reads are local and pass. | The card: "no call reaches another repository". Only the exchange ops leave the machine. | A check only at the start of `Reset`: a later call through the port would not be guarded. |
| S6 | `Reset` checks first that `origin` leads to the sandbox URL. Else it refuses before it changes anything. | A clone of a real project with a wrong URL must stay as it is. | Rewrite `origin`: the port has no op for it, and a silent change hides the mistake. |
| S7 | Two URLs are the same repository when they are equal after this cleanup: a GitHub SSH or HTTPS form becomes `github.com/<owner>/<name>`, the host in lower case, no `.git`, no trailing slash. Other URLs are compared as cleaned paths. | A person names the sandbox in one form; a clone may hold the other. | Exact text: `git@github.com:o/r.git` and `https://github.com/o/r` would differ. |
| S8 | Each reset sends one `log/append` as instance `vc` (wiring `vc.log`): kind `operation`, text `sandbox: reset <url> to the seed at <id>` or `sandbox: <url> is at the seed`. A refused `log/append` gives a warning; the reset stays done. | The contract tests of the card (`log/append` 2). The same rule as IT1.1 I9. | No log: the two contract tests would test nothing. |
| S9 | The command is `go run ./tests/sandbox/reset -url <url> [-dir <clone>]` in `se/`, or the URL in `SE_SANDBOX_URL`. It uses the real git and files doors. No URL: it refuses. It has no hub, so it prints the log line. | "Reset by one command". No sandbox URL in the code: the repository is the person's. | A default URL: it would name the person's account in the repository. |
| S10 | Only `main` and its tracked files are reset. Other branches, tags and issues are not. | The card's test is about a planted change on the seed. The port cannot delete a remote branch. Issues have no port yet (VC3.1). | A remote branch delete op in the port: a change to the version control contract. |
| S11 | The seed files are written with no element name. The clone's files door has no owner table, so each path is the person's. | The sandbox is a test project, not an SE element's area. `files.Real{Root: dir}` with no rules takes such a write. | An owner of its own in `files.Default()`: it would add a test tool to SE's owner table. |

## Ports and message types

- Uses `sio.VersionControl` (the git door, fake in tests) and `sio.Files` (the clone's working tree).
- Calls `log/append` (`log` → `answer`) on `sio.HubPort` as instance `vc`, when the caller gives a port.
- Types: `msg.Log`, `msg.Answer`, `msg.Refusal`.

## Tests

Element (`se/tests/sandbox/sandbox_test.go`, git fake, files fake, fake hub as instance `vc`):

- B1 `TestResetAfterAPlantedChange` (the card): a seeded sandbox gets a changed, a new and a deleted file on `main`,
  pushed from the clone. An untracked file stays in the clone. After `Reset`, the sandbox's `main` holds the seed, file by file.
- B2 `TestResetSeedsAnEmptySandbox`: a sandbox with no commit gets the seed on `main`.
- B3 `TestResetAtTheSeedChangesNothing`: a second reset makes no commit and no push.
- B4 `TestNoCallReachesAnotherRepository` (the card): a world with the sandbox and a "real project". A reset
  leaves the real project as it was. Through `Guard`, a fetch, a push and a lease push to the other remote, by name
  and by URL, are each refused with Q5, and the real project is unchanged.
- B5 `TestResetRefusesAWrongOrigin`: a clone whose `origin` is the real project is refused; nothing changes.
- B6 `TestSameRepository`: the SSH, HTTPS, `.git` and case forms of one GitHub repository are the same; another
  owner or name is not.
- B7 `TestContractLogAppend` (contract test 1, "Sends within assume"): the reset sends one `log` with session, kind
  `operation` and text. The ask decodes as a `log` (`#Log`), as in IT1.1 T3.
- B8 `TestContractLogAppend` (contract test 2, "Takes the answer of example 'an operation'"): the scripted answer
  comes back and the reset does not fail. A refused `log/append` gives a warning, not an error.

Door (`se/tests/sandbox/real_test.go`, only with `SE_REAL=1`; no network):

- R1 `TestRealResetAfterAPlantedChange`: real git, a bare sandbox in a temp folder, two clones. The same steps as
  B1 through `Real`, the command's code path.

## Red

The tests ran first against stubs: `Reset` gave "not built", `Same` gave false, `Real` gave no options.

- B1, B2, B3, B4: `Reset: not built` (B4 stops at its first reset; its guard half did not run in red).
- B5: `Reset with origin on the real project: not built; want a refusal with cause, expectation and remedy (Q5)`.
- B6: `Same("https://github.com/acme/se-sandbox", "git@github.com:acme/se-sandbox.git") is false; want true`, and
  the three other "same" pairs. The four "other" pairs passed in red (the stub says false to all).
- B7 and B8: `Reset: not built, {ID: Changed:false Line: Warning:}; want no error and no warning`.
- R1 (`SE_REAL=1`): `Reset: not built`.

Mutation check after green: with the guard's check off in `Push`, B4 fails: `push to the remote real: To
https://github.com/acme/real-project` (the push reached the real project).

Two first-build failures were in the tests, not the code. The kit check against `log/an-operation.yaml` failed: the
fixture carries `step` and `tokens`, which a reset does not have (see Findings). A push by the `.git` URL form failed
in the git fake, which knows a bare repository only by its exact URL. The test now pushes by the exact URL; B6
covers the forms.

## Design output

**Built.**

- `se/tests/sandbox/sandbox.go`: `Seed()`, `Options`, `Result`, `Reset(Options)`, `Real(dir, url, env...)`,
  `Same(a, b)`, `Guard` and `NewGuard(v, url)`.
- `se/tests/sandbox/reset/main.go`: the one command, `go run ./tests/sandbox/reset -url <url> [-dir <clone>]`.
- Tests: `se/tests/sandbox/sandbox_test.go` (B1 to B8), `se/tests/sandbox/real_test.go` (R1).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, before and after the merge of the night branch.
`SE_REAL=1 go test ./tests/sandbox/ ./internal/io/git/` passes. A manual run of the command on a local bare
repository seeded it, then answered "is at the seed", then refused a wrong URL and a missing URL.

**Differences from the design input.** S11 is new: the files door refused the seed writes under an element name.
B1 plants through the same clone, not a second one: two git fakes cannot share a bare repository. R1 uses a second
real clone.

**Findings for later packages.**

- **SP4, VC3.1, IS1.1 (issues).** No issue call is guarded yet. Wrap the issue port with the same rule: `Same(url,
  sandbox)` on the repository of each call. The reset does not touch issues (S10).
- **WE1.1, AT1.1.** Use `sandbox.Reset` with a git fake and `NewGuard` in tests; with `SE_REAL=1`, a bare
  repository in a temp folder, as R1 does. No test needs the GitHub sandbox.
- **The kit fixture `log/an-operation.yaml`** carries `step` and `tokens`, which the contract example does not. A
  caller with no step cannot pass `kit.Sends` against it. IT1.1 and SB1 check `#Log` by hand. A fixture without
  the two fields would let callers use the kit (MSG1 owner).
- **The git fake** knows a bare repository only by its exact URL. A guard that accepts the `.git` form cannot be
  tested end to end on the fake.
- **No hub in the command.** As for LOG1.1: nothing starts a hub for a tool, so the command prints its line.

## Open

1. **The private GitHub repository itself.** This package does not create it. A new repository on the person's
   account is outward and hard to undo, and no record answers it. Question for the person: create a private
   repository (a name such as `se-sandbox`), clone it, and run `go run ./tests/sandbox/reset -url <its URL> -dir
   <clone>` once? Until then, SP4 has no GitHub sandbox; every test of this package runs without it.
2. **Private is not checked.** Git cannot see whether a GitHub repository is private. The issue port (VC3.1) can.
   Question: should the reset refuse a public sandbox once that port exists?
