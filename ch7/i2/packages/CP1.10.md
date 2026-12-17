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

## Open

- P1: the token permission "Variables: read and write". → mb-89/SE#2764
- The integrator's and the dispatcher's rule "fewer than the limit in se:build" reads the variable from now on.
  → no issue: L5 puts it in the agent block, which every agent reads
