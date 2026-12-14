---
title: SP4 GitHub issues spike, note
---
# SP4 GitHub issues as the plan: note

Card: `ch6/i2/packages.yaml` SP4. Design input: [`ch7/i2/packages/SP4.md`](../../../../ch7/i2/packages/SP4.md).
Raw numbers: [`results.txt`](results.txt). Probes: [`read-probes.sh`](read-probes.sh) (run),
[`write-probes.sh`](write-probes.sh) (run on the throwaway sandbox `mb-89/se-sandbox` only).

## Bottom line

The read side holds at 500 packages. A poll with nothing changed costs 0 points; a poll after a change costs 2 points.
The real body limit is 262,144 characters, four times the documented 65,536. Our largest design input with its
output uses 6 % of it. Above the limit GitHub cuts the body silently. The issue update takes no conditional write.
A comment from an agent session carries the Claude app; a comment without it is not proof of a person.

## The claim, after the bless

Through the REST API alone, SE keeps a plan of at least 500 packages in issues. It polls every minute at no cost
when nothing changed. One issue body holds a design input with its output.

## Answers

| # | Question | Answer | Status |
|---|---|---|---|
| 1 | Does a repeated read with `If-None-Match` give 304, at no cost? | Yes. 24 conditional reads gave 304, and `X-RateLimit-Used` did not move. Each 200 before and after added 1. | Held (run) |
| 2a | Can blocked-by links be read through REST? | Yes. The list gives each issue `issue_dependencies_summary`. Its `blocked_by` counts the open blockers only, so "ready" needs no extra call. `GET .../dependencies/blocked_by` gives the linked issues, 1 point each. | Held (run) |
| 2b | Can blocked-by links be set through REST? | Yes. `POST .../issues/{n}/dependencies/blocked_by` with the blocker's `issue_id` gives 201, 1 point. The link read shows it at once. The summary in the issue shows it after up to 1.6 s. Closing the blocker sets `blocked_by` to 0. `DELETE` removes the link. | Held (run) |
| 3 | Does the largest design input with its output fit the body? What is the limit? | Yes. Largest: IT1.1, 16,717 characters. Largest spike with its note: SP2, 19,364. Median: 10,129. The limit is 262,144 characters, not bytes. | Held (run) |
| 4 | Can a write be conditional? | No. `If-Match` on the issue update gives 400, stale or fresh: "Conditional request headers are not allowed in unsafe requests". | Failed (run) |
| 5 | What does a poll of 500 packages cost? | See "Polling 500 packages". | Held (run) |
| 6 | Staleness: how soon does a poll see a write? | At most one poll interval (60 s) plus GitHub's delay. The delay was 7.7 s once and under 0.5 s twice. | Held (run) |
| 7 | Can SE tell an agent's comment from the person's? | Partly. See "Who wrote it". | Run |

## Polling 500 packages

The test load is this repository's own issue list: 2,434 issues and pull requests, written by the old SE. Its first
500 items stand for a plan of 500 packages.

| Way | Nothing changed | One change | Time | Bytes |
|---|---|---|---|---|
| Head probe: `per_page=1`, sorted by update, label filter, with `If-None-Match`; on a 200, one `since=` read | 1 call, 0 points | 2 calls, 2 points | 0.5 s a call | a few KB |
| Every page: 5 pages of 100, sorted by creation, each with its ETag | 5 calls, 0 points | 5 calls, 1 point | 6.1 s | one page, about 0.75 MB |
| Full list each minute | 5 calls, 5 points | 5 calls, 5 points | 6.5 s | 3.7 MB |

The head probe is the choice. Its ETag changes when any issue under the label changes, because the newest
update is always on the first row. The `since=` read then returns only the changed issues, with their dependency
summaries. At 60 polls an hour and, for example, 30 changes, the dispatcher spends about 60 points an hour. A
personal token has 5,000. A full read at start costs 5 points for 500 issues.

The every-page way costs 5 calls a minute and still re-reads a full page for one change. The full list costs 300
points an hour and 220 MB of transfer, and grows with the body size.

The label matters: `/issues` returns pull requests too. Without a label filter, every pull request opens a `since=`
read.

## Body size

The write probe found the real limit: 262,144 characters. A body of 262,145 or 1,000,000 characters is accepted, and
the reply gives its full length. A read then gives 262,144: GitHub cuts the body silently. The limit counts
characters, not bytes: 262,145 two-byte characters read back as 262,144. The session's proxy refuses a body of
4,000,000 characters.

| What | Characters | Of 262,144 | Of 65,536 (documented) |
|---|---|---|---|
| Largest package file of this run (IT1.1, design input with output) | 16,717 | 6 % | 26 % |
| Largest spike, package file with its note (SP2) | 19,364 | 7 % | 30 % |
| Median package file (47 files, 46 with output) | 10,129 | 4 % | 15 % |
| Largest issue body of the old SE on `mb-89/SE` | 58,858 | 22 % | 90 % |
| Largest pull request body of the old SE | 62,373 | 24 % | 95 % |

The person guessed about 5,000 characters. The real largest is 16,717, more than three times that. It fits with
much room. A body above the limit is not refused, so the writer must check the length itself (finding 2).

## Write once

The issue update supports no conditional write. `If-Match` gives 400, with a stale and with a fresh ETag. The
smallest safe order is: read with the ETag, work, read again with `If-None-Match`, write on a 304, else merge first.
A window stays open between the second read and the write: one round trip, about 0.5 s here. Two writers to one
issue in that window lose one write. In the plan one worker owns one issue, so the window only matters for the
dispatcher's own writes (assignee, labels). Labels and assignees have their own add and remove calls, which do not
overwrite the body.

## Who wrote it

A comment written from this session has `user.login` of the person's account (`mb-89`) and
`performed_via_github_app` set to the Claude app (`slug: claude`, owner `anthropics`). The issue it opened has the
same. So a write through the Claude GitHub app is always marked.

A write with the person's own token has no app: `performed_via_github_app` is null. But null is not proof of a
person. On `mb-89/SE`, 94 of the last 100 comments have no app, and many are machine text of the old SE ("Landed on
main in ... through ..."). Any program with the person's token writes as the person, with no app.

So SE can tell "written through the Claude app" from "written with the person's token". It cannot tell the person
from a local agent or script that uses the person's token. Proof of a person (DEC-U22) needs more: for example, the
cockpit accepts a person's comment only with no app and only from a login SE does not use for its own writes. That
needs SE's local writes to go through an app or a bot account, not the person's token. Not decided here.

The session's proxy also appends a "Generated by Claude Code" footer to bodies sent as form fields. It is a marker
of this harness only; SE must not rely on it.

## Against tickets as files (quackitect)

Quackitect keeps 1,465 tickets as files on `main`. Its dispatch reads them with Git, hourly. A `git ls-remote` of
this repository took 0.41 s for 1,847 refs, and a fetch with no change took 0.35 s. Neither costs a REST point.
A ticket change is seen only when its branch is pushed or merged, so staleness is up to one dispatch period plus the
time to the push. Issues are seen within one minute of the write, at 0 to 2 points a minute. Both cost little; issues
give the person a page to read and comment on without a checkout, which is IF6.b's point.

## Findings

1. **The rate pool is shared.** This session's token has 15,000 points an hour and is shared with every session of
   the run: other calls fell between this spike's calls. A personal token has 5,000. The plan needs about 60 an hour.
2. **Above the limit.** GitHub cuts a body above 262,144 characters with no error, and the reply hides it. VC3.1
   must refuse a body above the limit before it writes, and read the length back. IS1.2 needs a rule for a body that
   does not fit: for example, the body links the file. Not decided here.
3. **Ready without a link read.** `blocked_by` in the list counts open blockers. WQ2 reads "ready" from the list
   and reads links only to check the cut (IS1.1).
4. **Weak and strong ETags.** A 200 gives a weak ETag (`W/"..."`); a 304 gives the strong form of the same value.
   Both match. VC3.1's fake must accept both.
5. **VC3.3 and bodies.** If the design input and output live only in issue bodies, the repository does not read
   without the issues. VC3.1 and IS1.2 should keep the file in the repository and copy it to the body.
6. **Cache hint.** The list answers with `Cache-Control: max-age=60`. A client with an HTTP cache can serve a 60 s old
   list. VC3.1 must send its conditional requests without a local cache.
7. **No conditional write.** VC3.1 cannot use `If-Match`; it reads again before it writes (see "Write once").
8. **Dependency summary lags.** The summary in the issue showed a new link after up to 1.6 s; the link read showed it
   at once. WQ2 must not take a missing count right after a link write as final.
9. **Who wrote it.** `performed_via_github_app` marks writes through the Claude app. A null app means the person's
   token, not the person. CP1 and DEC-U22 need a way to tell SE's own local writes apart (see "Who wrote it").

## Sandbox

The sandbox `mb-89/se-sandbox` now holds issues #1 to #4 and one comment from these probes. `write-probes.sh`
refuses every other repository.
