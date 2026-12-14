---
title: SP4 GitHub issues spike, note
---
# SP4 GitHub issues as the plan: note

Card: `ch6/i2/packages.yaml` SP4. Design input: [`ch7/i2/packages/SP4.md`](../../../../ch7/i2/packages/SP4.md).
Raw numbers: [`results.txt`](results.txt). Probes: [`read-probes.sh`](read-probes.sh) (run),
[`write-probes.sh`](write-probes.sh) (not run).

## Bottom line

The read side holds at 500 packages. A poll with nothing changed costs 0 points; a poll after a change costs 2 points.
The body holds our largest design input with its output at 26 % of the documented limit.
The write side is not run: the sandbox repository `mb-89/se-sandbox` is not attached to this session.

## The claim, after the bless

Through the REST API alone, SE keeps a plan of at least 500 packages in issues. It polls every minute at no cost
when nothing changed. One issue body holds a design input with its output.

## Answers

| # | Question | Answer | Status |
|---|---|---|---|
| 1 | Does a repeated read with `If-None-Match` give 304, at no cost? | Yes. 24 conditional reads gave 304, and `X-RateLimit-Used` did not move. Each 200 before and after added 1. | Held (run) |
| 2a | Can blocked-by links be read through REST? | Yes. The list gives each issue `issue_dependencies_summary`. Its `blocked_by` counts the open blockers only, so "ready" needs no extra call. `GET .../dependencies/blocked_by` gives the linked issues, 1 point each. | Held (run) |
| 2b | Can blocked-by links be set through REST? | GitHub documents `POST .../issues/{n}/dependencies/blocked_by` with the blocker's `issue_id`. The old SE set 247 links on `mb-89/SE`, so the write exists. | Not run; waits for the sandbox |
| 3 | Does the largest design input with its output fit the body? | Yes. Largest: IT1.1, 16,717 characters. Largest spike with its note: SP2, 19,364. Median: 10,129. Documented limit: 65,536. | Measured; the limit itself waits for the sandbox |
| 4 | Can a write be conditional? | GitHub documents no `If-Match` on the issue update. The probe sends one with a stale ETag. | Not run; waits for the sandbox |
| 5 | What does a poll of 500 packages cost? | See "Polling 500 packages". | Held (run) |
| 6 | Staleness: how soon does a poll see a write? | At most one poll interval (60 s) plus GitHub's own delay. The delay needs a write. | Partly; waits for the sandbox |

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

| What | Characters | Of 65,536 |
|---|---|---|
| Largest package file of this run (IT1.1, design input with output) | 16,717 | 26 % |
| Largest spike, package file with its note (SP2) | 19,364 | 30 % |
| Median package file (47 files, 46 with output) | 10,129 | 15 % |
| Largest issue body of the old SE on `mb-89/SE` | 58,858 | 90 % |
| Largest pull request body of the old SE | 62,373 | 95 % |

The person guessed about 5,000 characters. The real largest is 16,717, more than three times that. It fits with
room. The old SE came close to the limit, so the rule must still say what happens above it (finding 2).
Our files are nearly all ASCII: characters and bytes differ by 10 at most. The write probe says whether GitHub counts
characters or bytes.

## Write once

The probe has not run. From the documentation: the issue update takes no `If-Match`, so a write cannot be refused on
a stale read. The smallest safe order is: read with the ETag, work, read again with `If-None-Match`, write on a 304,
else merge first. A window stays open between the second read and the write: one round trip, about 0.5 s here. Two
writers to one issue in that window lose one write. In the plan, one worker owns one issue, so the window only
matters for the dispatcher's own writes (assignee, labels).

## Against tickets as files (quackitect)

Quackitect keeps 1,465 tickets as files on `main`. Its dispatch reads them with Git, hourly. A `git ls-remote` of
this repository took 0.41 s for 1,847 refs, and a fetch with no change took 0.35 s. Neither costs a REST point.
A ticket change is seen only when its branch is pushed or merged, so staleness is up to one dispatch period plus the
time to the push. Issues are seen within one minute of the write, at 0 to 2 points a minute. Both cost little; issues
give the person a page to read and comment on without a checkout, which is IF6.b's point.

## Findings

1. **The rate pool is shared.** This session's token has 15,000 points an hour and is shared with every session of
   the run: other calls fell between this spike's calls. A personal token has 5,000. The plan needs about 60 an hour.
2. **Above the limit.** The old SE wrote bodies up to 62,373 characters. IS1.1 and IS1.2 need a rule for a body that
   does not fit: for example, the body holds the design input and links the output file. Not decided here.
3. **Ready without a link read.** `blocked_by` in the list counts open blockers. WQ2 reads "ready" from the list
   and reads links only to check the cut (IS1.1).
4. **Weak and strong ETags.** A 200 gives a weak ETag (`W/"..."`); a 304 gives the strong form of the same value.
   Both match. VC3.1's fake must accept both.
5. **VC3.3 and bodies.** If the design input and output live only in issue bodies, the repository does not read
   without the issues. VC3.1 and IS1.2 should keep the file in the repository and copy it to the body.
6. **Cache hint.** The list answers with `Cache-Control: max-age=60`. A client with an HTTP cache can serve a 60 s old
   list. VC3.1 must send its conditional requests without a local cache.

## Not run: waits for the sandbox

`write-probes.sh mb-89/se-sandbox` runs W1 to W4: set and clear a blocked-by link, bodies of 65,536 and 65,537
characters (ASCII and 2-byte), a write with a stale `If-Match`, and the seconds from a write to a changed head ETag.
It refuses every other repository.
