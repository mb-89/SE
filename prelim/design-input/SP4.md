---
id: SP4
title: GitHub issues as the plan
status: preliminary
element: Work queue
serves: [IF6.b, DEC-9d, DEC18]
in: []
review: SE agent
---
# SP4 GitHub issues as the plan

Step 5.2 spike. 9d puts the plan in GitHub issues: one issue per package, blocked-by links for the order, the
assignee for whose turn it is, design input and output in the issue body. A worker reads its issue once and writes
once; the dispatcher polls with conditional requests. DEC18's tripwire is GitHub's limits and the body size.

## Claim

Through the REST API alone, SE can keep a plan of 50 packages in issues, poll it every minute with conditional
requests that cost nothing when nothing changed, and hold a real design input and output in one issue body.

## Prediction

1. Conditional requests: a repeated `GET /repos/{o}/{r}/issues?labels=...` with `If-None-Match` returns 304 and
   does not lower `X-RateLimit-Remaining`.
2. Order: blocked-by links (issue dependencies) can be set and read through REST; where they cannot, a task list
   in the body or a label scheme works, and the spike names which.
3. Body size: a design input of the shape in `prelim/README.md` plus its output report fits the 65,536-character
   body limit with room; the spike measures the largest design input written so far and the largest review page of the earlier local flow.
4. Write once: a worker reads, works, re-reads with `If-None-Match`, and writes only if the issue is unchanged;
   a change made in between is detected and merged first.
5. Cost: one dispatcher poll of 50 packages with nothing changed costs 0 points; with one change, 2 requests.

## What refutes it

- 304s that still count against the limit.
- Bodies that cannot hold a design input with its output; then the body holds a link to a file in the repository.

## Budget

One child session, about two hours, on a sandbox repository the person names (no real project's issues).

## Builds on

- **seold work-queue, delegation (se issues), snap.** The queue as a pure function over issues and pull requests, intake and refresh, a GitHub snapshot through a token.
- **quack5 spec/design_input/the-cloud-runs-itself.md, src/ticket, src/pull.** The opposite answer, tried at scale; tickets are files on main and the dispatch opens no issue. **Open point:** Our pick keeps the plan in issues. The spike reads both and measures traffic and staleness against tickets on main.

## Sources

- IF6.b, DEC-9d, DEC18, the memory of the person's instruction: read an issue once, write once.
- GitHub REST: conditional requests, issue dependencies, rate limits.
