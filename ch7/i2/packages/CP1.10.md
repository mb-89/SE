---
id: CP1.10
title: Worker limit where agents can read it
group: CP1
kind: fix
serves: [F57.c, DEC18]
in: [CP1.9]
where: [tools/cockpit/cockpit.html, tools/cockpit/test/run.cjs, tools/cockpit/README.md]
estimate_min: 60
---

# CP1.10 Worker limit where agents can read it

Outcome: the person sets the limit of agents that build at the same time once, in the cockpit, and every agent
and the integrator read the same number with one API call.

Bottom line: the limit becomes a repository variable on GitHub, `SE_MAX_WORKERS`, in each plan repository. The
cockpit shows and edits it in its settings; agents read it with `gh api`. The browser-storage setting goes. The
person's token needs one more permission.

## For the person

1. **Where the number lives:** a GitHub repository variable, `SE_MAX_WORKERS`, one per repository of the cockpit.
   Default 4 when it is not set, as today. Rejected: a key in `se.yaml`. The cockpit would have to commit to the
   default branch, past the merge rule (DEC26), and an agent on another branch would read an old value. Rejected: a
   file in the repository, for the same reason. Rejected: an issue or a label, which is text that anyone edits.
2. **Your token (decision P1):** the cockpit's fine-grained token needs the repository permission "Variables: read
   and write". The cockpit's help says so. Without it, the cockpit shows the number but cannot change it, and says
   why.
3. **More than one repository:** each repository has its own limit, shown per repository in the settings. Rejected:
   one global number, which has no place that agents of every repository can read.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | The limit is the repository variable `SE_MAX_WORKERS` (Actions variables API: `GET`/`PATCH`/`POST repos/{owner}/{repo}/actions/variables/SE_MAX_WORKERS`). A whole number of at least 1. Not set: 4. | One value, no commit, readable by any agent with the repository's token. | `se.yaml`, a file, an issue (see For the person 1). |
| L2 | The cockpit reads it at start and with each full read ("Read everything again"), with its ETag like the other reads. | The limit changes rarely; no extra polling. | A read per poll. |
| L3 | The settings show one field per repository. A save writes the variable (`PATCH`, or `POST` when it is not set). A refused write (403) leaves the old value and shows the cause and the remedy "give the token Variables: read and write". | ER1 shape; the person sees why. | Fail silently. |
| L4 | Remove `KEY.workers`, `maxWorkers()`, `DEFAULT_WORKERS` from browser storage, and the field `#s-workers`. | DEC-U52. CP1.9 removed the page's last use. | Keep both. |
| L5 | The agent block in the page (`#for-agents`) says: "Read the limit with `gh api repos/{owner}/{repo}/actions/variables/SE_MAX_WORKERS --jq .value`; not set means 4. Start a build only while fewer items than that are in se:build." | Agents learn the rule where they learn the protocol. | A separate document. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Read the limit | an agent, the integrator | `gh api repos/{owner}/{repo}/actions/variables/SE_MAX_WORKERS` | - | `{name, value}`; 404: not set, take 4 |
| Read the limit | the cockpit | the same route, with ETag | - | the value per repository |
| Set the limit | the person | cockpit settings, one field per repository | `PATCH` (or `POST`) `{name: "SE_MAX_WORKERS", value: "<n>"}` | 204/201; 403 shows the token remedy |

## Tests

In `tools/cockpit/test/run.cjs`, on the fake GitHub API (which gains the variables routes), no network:

- T72 `the person sets the limit; an agent reads it` (card): the person types 3 and saves; the fake API holds
  `SE_MAX_WORKERS = "3"`; a plain `fetch` of the route, as an agent would make it, gives 3.
- T73 `not set means 4`: with no variable, the field shows 4 and no write happens until the person saves.
- T74 `a token without the permission`: a 403 on save keeps the old value and shows the remedy.
- T75 `per repository`: two repositories, two fields, two variables.
- T76 `no browser storage`: after a save, `localStorage` holds no worker key.

## Changes at bless

None. The integrator blessed the design input as it stands (DEC-U76); P1 stays the person's step.

## Red

Run on the fake API before the build (`node tools/cockpit/test/run.cjs CP1.10`):

- T72: `page.inputValue: Timeout 30000ms exceeded.` (no field per repository)
- T73: `assert: the page reads the variable at start`
- T74: `page.fill: Timeout 30000ms exceeded.` (no field per repository)
- T75: `page.inputValue: Timeout 30000ms exceeded.` (no field per repository)
- T76: `page.inputValue: Timeout 30000ms exceeded.` (no field per repository)

## Open

- P1: the token permission "Variables: read and write". → mb-89/SE#2764
- The integrator's and the dispatcher's rule "fewer than the limit in se:build" reads the variable from now on.
  → no issue: L5 puts it in the agent block, which every agent reads

## Design output

### For the person

1. **Outcome not reached on the live path:** not checked, because this run has no GitHub access. On the fake
   GitHub API it is reached (T72). On real GitHub, the token also needs "Variables: read and write" (P1).
   → mb-89/SE#2764
2. **Built as blessed:** the settings show one worker field per repository. A save writes the repository variable
   `SE_MAX_WORKERS`. Not set shows 4 and writes nothing.
3. **Agents:** the agent block in the page tells them to read the limit with one `gh api` call.
4. **Refused write:** the old value stays, the settings stay open, and a line names the repository and the remedy.
5. **Gone:** the worker field in browser storage. An old key in a browser is left as it is (DEC-U66).

### What was built

- `tools/cockpit/cockpit.html`: `readLimit`, `writeLimit`, `drawLimits`, `saveLimits`. The read runs with the
  calibration read, at a full read and at a cache start, with its ETag. The help, chapter 1, names the permission
  "Variables". The agent block, "Workers", has the L5 text. Page version 1.8, so open cockpits show the star.
- `tools/cockpit/test/fake-github.cjs`: the variables routes (`GET`, `PATCH`, `POST`), and a read-only set for 403.
- `tools/cockpit/test/run.cjs`: T72 to T76. T30 and T43 lost their steps on the old field; T72 to T76 replace them.
- `tools/cockpit/README.md`: a section "Worker limit"; the test range is T1 to T11 and T13 to T76.

### Differences from the design input

- A refused write shows the remedy on a 404 too, not only on a 403. GitHub answers 404 to some tokens that lack a
  permission. A refused read shows the cause next to the field.
- A save writes only the repositories whose number changed (T75).

### Tests

`node tools/cockpit/test/run.cjs`: 74 passed, 0 failed (T12 is the real-GitHub probe, not in the suite). In `se/`:
`gofmt -l` lists nothing and `go vet ./...` passes. `se test --all` selected no test for these files; the Go suite
was not run, because no Go file changed.

### Findings

- The value of the variable is text. A value that is not a whole number of at least 1 shows as 4 in the page, but
  an agent reads the text as it is. → no issue: only the cockpit writes it, and it writes whole numbers only.
- The runner has no Playwright, so the cockpit suite cannot run there as it is. This run installed it outside the
  checkout. → new card: Card runner: Playwright for the cockpit tests
- `se test --all` selects no test for a change in `tools/cockpit/`. → new card: se test: run the cockpit suite for
  changes in tools/cockpit
- The integrator's and the dispatcher's rule reads the variable from now on. → no issue: L5 puts it in the agent
  block, which every agent reads

### Time

- **Work:** 35 min: tests, page, fake API, README, this file.
- **Overhead:** 15 min: reading in, installing Playwright and its browser, the Go checks, the report.
- **Lost:** 3 min: two commands the SE hook refused (inline `node -e`, `go test` by hand).


---
_Generated by [Claude Code](https://claude.ai/code)_
