---
id: SP4
title: GitHub issues spike
kind: spike
element: Work queue
serves: [IF6.b]
in: [SB1]
where: ch5/i2/spikes/github-issues/
---
# SP4 GitHub issues spike

For the person:

- A short trial: can SE keep the work plan in GitHub issues and check them every minute at no cost to the rate limit?
- No test repository is made and no issue is written (the record drops the GitHub sandbox). Only read calls on this project's repository.
- What needs a write (blocked-by links, writing a body, "write only if unchanged") is answered from GitHub's documentation, marked "not run".
- It measures how large our real design inputs and outputs are against the issue size limit.
- Risk: the rate numbers come from this session's token and may differ from yours.

## What it does

It tests the claim of the preliminary design input (`prelim/design-input/SP4.md`): through the REST API alone, SE
keeps a plan of 50 packages in issues, polls it every minute with conditional requests that cost nothing when
nothing changed, and holds a design input with its output in one issue body. The note
`ch5/i2/spikes/github-issues/README.md` answers each prediction with a call count, a size, or held/failed. VC3.1,
IS1.1 and WQ2 build on it.

## Decisions

| # | Decision | Because | Rejected |
|---|---|---|---|
| D1 | No sandbox repository and no write to any issue. DEC-U40 drops the GitHub sandbox; no test or agent run uses a repository on GitHub. | The record answers SB1's open point 1. | Create a sandbox repository: DEC-U40 says no. |
| D2 | Read-only probes on this project's repository (`mb-89/SE`) through `gh api`: the issue list with `If-None-Match` (prediction 1), the single issue read, and the dependency read endpoints (prediction 2, read side). Each probe notes `X-RateLimit-Remaining` before and after. | A read changes nothing on GitHub. It gives real numbers for the parts that need no write. | No calls at all: prediction 1 needs a real 304. |
| D3 | The write side (setting a blocked-by link, writing a body, the write-once check of prediction 4) is answered from GitHub's REST documentation, with the link and the date of each page. Each such answer is marked "from documentation, not run". | D1. The standing rule asks for a link and a date per source. | Mark them held: nothing ran. |
| D4 | Prediction 3 (body size) is measured locally: the size in characters of every design input with its output in `ch7/i2/packages/`, the largest and the median, against the documented limit of the issue body. | The files are the real shapes, and a count needs no call. | A write of a large body. |
| D5 | Prediction 4 (write once): the note checks whether the issue update accepts `If-Match` (from documentation). If it does not, the note gives the smallest safe order: read with ETag, work, read again with `If-None-Match`, write on a 304, else merge first. It names the window that stays open between the second read and the write. | The design needs to know whether the race can be closed or only made small. | |
| D6 | The rate numbers come from this session's token, which goes through the session's proxy. The note says so; the person's own token may count differently. | Honest numbers. | |
| D7 | The quackitect comparison of the preliminary input (tickets as files on main) is a short paragraph from reading quack5's `src/ticket` and `the-cloud-runs-itself.md`: requests per poll and staleness, issues against files. | The preliminary input names it as its open point. | A second probe: the files case needs no GitHub call. |
| D8 | Throw-away code (the probe script in Go) beside the note. No code in `se/`. SB1's guard is not used: no call writes. | A spike's code may be thrown away (brief). | |

## Questions the note answers

1. Does a repeated list read with `If-None-Match` give 304, and does it lower the remaining rate? (Run.)
2. Can blocked-by links be read through REST? Can they be set? (Read run; set from documentation.)
3. How large is the largest design input with its output, against the body limit? (Measured.)
4. Can a write be made conditional? If not, how small is the window? (Documentation.)
5. What does a poll of 50 packages cost with nothing changed and with one change? (From 1 and 2.)

## Ports and messages

None in SE. The spike informs VC3.1 (the issue port), IS1.1 (the plan in issues) and WQ2 (the dispatcher).

## Checks

Per question: held, failed, or "from documentation, not run", with the call count, the rate before and after,
and the sizes.
