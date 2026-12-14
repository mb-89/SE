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

## Ports and message types

- Uses `sio.VersionControl` (the git door, fake in tests) and `sio.Files` (the clone's working tree).
- Calls `log/append` (`log` → `answer`) on `sio.HubPort` as instance `vc`, when the caller gives a port.
- Types: `msg.Log`, `msg.Answer`, `msg.Refusal`.

## Tests

Element (`se/tests/sandbox/sandbox_test.go`, git fake, files fake, fake hub as instance `vc`):

- B1 `TestResetAfterAPlantedChange` (the card): a seeded sandbox gets a changed, a new and a deleted file on `main`
  from a second clone. After `Reset`, the sandbox's `main` holds the seed, file by file.
- B2 `TestResetSeedsAnEmptySandbox`: a sandbox with no commit gets the seed on `main`.
- B3 `TestResetAtTheSeedChangesNothing`: a second reset makes no commit and no push.
- B4 `TestNoCallReachesAnotherRepository` (the card): a world with the sandbox and a "real project". A reset
  leaves the real project as it was. Through `Guard`, a fetch, a push and a lease push to the other remote, by name
  and by URL, are each refused with Q5, and the real project is unchanged.
- B5 `TestResetRefusesAWrongOrigin`: a clone whose `origin` is the real project is refused; nothing changes.
- B6 `TestSameRepository`: the SSH, HTTPS, `.git` and case forms of one GitHub repository are the same; another
  owner or name is not.
- B7 `TestContractLogAppend` (contract test 1, "Sends within assume"): the reset sends one `log` with session, kind
  `operation` and text, and it meets the kit against `log/an-operation.yaml`.
- B8 `TestContractLogAppend` (contract test 2, "Takes the answer of example 'an operation'"): the scripted answer
  comes back and the reset does not fail. A refused `log/append` gives a warning, not an error.

Door (`se/tests/sandbox/real_test.go`, only with `SE_REAL=1`; no network):

- R1 `TestRealResetAfterAPlantedChange`: real git, a bare sandbox in a temp folder, two clones. The same steps as
  B1 through the command's code path.
