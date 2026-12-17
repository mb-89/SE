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

- A short trial: can SE keep the work plan of at least 500 packages in GitHub issues and check them every minute at no cost to the rate limit?
- Read probes run on this project's repository, read only. Write probes run only on the throwaway sandbox `mb-89/se-sandbox`.
- It measures how large our real design inputs and outputs are against the issue size limit, and confirms the limit by a write.
- It also checks whether SE can tell a comment written by an agent from one the person wrote.
- Risk: the rate numbers come from this session's token and may differ from yours.

## Changes at bless

The person blessed the design input with three changes.

1. **Scale.** The plan must hold at least 500 work packages, not 50. The current plan has about 240. The spike
   measures polling cost, staleness and listing for 500 issues. This changes the claim, D2 and question 5.
2. **Body size.** Measure the real limit of an issue body by a write (GitHub documents 65,536 characters). Measure
   our largest design input with its output against it. The person guessed about 5,000 characters; the note gives
   the real number. This changes D4.
3. **Writes.** For this spike, a throwaway sandbox repository on GitHub is allowed. This changes DEC-U40 for spikes
   that probe GitHub's write side. The sandbox is `mb-89/se-sandbox`; the person creates it. Read probes run on
   `mb-89/SE`, read only. Write probes (blocked-by links, bodies up to the limit, conditional write) run only on the
   sandbox. Nothing writes to `mb-89/SE` or another repository. This changes D1, D3, D5 and D8.

## What it does

It tests the claim of the preliminary design input (`prelim/design-input/SP4.md`), scaled at the bless: through the
REST API alone, SE keeps a plan of at least 500 packages in issues, polls it every minute with conditional requests
that cost nothing when nothing changed, and holds a design input with its output in one issue body. The note
`ch5/i2/spikes/github-issues/README.md` answers each prediction with a call count, a size, or held/failed. VC3.1,
IS1.1 and WQ2 build on it.

## Decisions

| # | Decision | Because | Rejected |
|---|---|---|---|
| D1 | Write probes run on the throwaway sandbox `mb-89/se-sandbox` only. The write script refuses every other repository. No write to `mb-89/SE`. | Change at bless 3: the person allows a sandbox for spikes that probe GitHub's write side. DEC-U40 stands for every other test. | No writes at all (the design input before the bless). |
| D2 | Read probes on `mb-89/SE` through `gh api`: the list with `If-None-Match`, the full list of 500 and more, the `since=` read, the dependency summary and link read. Each probe notes `X-RateLimit-Used`. The test load for 500 is the repository's own 2,434 issues and pull requests. | Change at bless 1. Real issues, written by the old SE, give real sizes and links at more than 500. | Make 500 issues in the sandbox: the existing ones answer the read side at no write. |
| D3 | The write side (blocked-by links, bodies at the limit, a stale `If-Match`, the delay from a write to a changed ETag) runs on the sandbox. Until it runs, the note marks each answer "not run" and gives what the documentation says. | Change at bless 3. | Mark them held: nothing ran. |
| D4 | Body size is measured locally on every file in `ch7/i2/packages/` (design input with output), and on each spike's file with its note. The limit is confirmed by writing 65,536 and 65,537 characters, ASCII and 2-byte. | Change at bless 2. The files are the real shapes; the write confirms the limit and whether it counts characters or bytes. | Trust the documented number. |
| D5 | Write once: the probe sends a write with a stale `If-Match`. If GitHub ignores it, the note gives the smallest safe order: read with ETag, work, read again, write on a 304, else merge first. It names the open window. | The design needs to know whether the race can be closed or only made small. | |
| D6 | The rate numbers come from this session's token, which goes through the session's proxy and is shared with the other sessions of the run. The note says so. | Honest numbers. | |
| D7 | The quackitect comparison is a short paragraph from reading quack5's `src/ticket` and `the-cloud-runs-itself.md`, with the cost of `git ls-remote` and a fetch on this repository. | The preliminary input names it as its open point. | A second probe on quackitect's repository. |
| D8 | Throw-away probes are shell scripts on `gh api` beside the note. No code in `se/`. | `gh` carries the session's GitHub access through the proxy; a Go probe would need a token in its own process. A spike's code may be thrown away (brief). | A Go probe, as the design input first said. |

## Questions the note answers

1. Does a repeated list read with `If-None-Match` give 304, and does it leave the rate unchanged? (Run.)
2. Can blocked-by links be read through REST? Can they be set? (Read run; set on the sandbox.)
3. How large is the largest design input with its output, against the body limit? What is the limit? (Measured;
   limit by a write on the sandbox.)
4. Can a write be made conditional? If not, how small is the window? (Sandbox.)
5. What does a poll of 500 packages cost with nothing changed and with one change? How large is a full listing?
   (Run.)
6. How stale can a poll be? (Poll interval run; GitHub's delay on the sandbox.)

## Ports and messages

None in SE. The spike informs VC3.1 (the issue port), IS1.1 (the plan in issues) and WQ2 (the dispatcher).

## Checks

Per question: held, failed, or "not run", with the call count, `X-RateLimit-Used` before and after, and the sizes.

## Red

No red step: the spike has no tests of its own (brief: spikes are different).

## Design output

The note: [`ch5/i2/spikes/github-issues/README.md`](../../../ch5/i2/spikes/github-issues/README.md), with
`results.txt`, `read-probes.sh` and `write-probes.sh`.

- **Held (run).** 24 conditional reads gave 304 and left `X-RateLimit-Used` unchanged. A poll of 500 packages costs
  1 call and 0 points when nothing changed, and 2 points after a change: a head probe (`per_page=1`, sorted by
  update) and one `since=` read. A full listing of 500 costs 5 points, 6.5 s and 3.7 MB at the old SE's body sizes.
- **Held (run).** The list carries each issue's dependency summary. Its `blocked_by` counts open blockers only, so
  the dispatcher sees "ready" with no link read.
- **Held (run, sandbox).** A blocked-by link is set with one call (201) and removed with one. The summary in the
  issue shows it after up to 1.6 s.
- **Held (run, sandbox).** The real body limit is 262,144 characters, not 65,536, and counts characters, not bytes.
  Above it GitHub cuts the body silently; the write's reply still shows the full length. Largest design input with
  output: IT1.1, 16,717 characters (6 %). Largest spike with its note: SP2, 19,364. Median 10,129. The person's
  guess of about 5,000 is low by a factor of more than three; it fits with much room.
- **Failed (run, sandbox).** No conditional write: `If-Match` on the issue update gives 400, stale or fresh. SE
  reads again just before it writes; a window of one round trip (about 0.5 s) stays open.
- **Run (sandbox).** Staleness: a poll saw a write after 7.7 s once and under 0.5 s twice, plus the poll interval.
- **Run (sandbox), asked by the integrator for CP1 and DEC-U22.** A comment from this session has the person's
  login (`mb-89`) and `performed_via_github_app` set to the Claude app. A write with the person's own token has no
  app. But no app is not proof of a person: the old SE wrote machine comments with the person's token and no app.

Differences from the design input: the probes are shell scripts, not Go (D8). The test load for 500 is the
repository's own issue list (D2). One probe was added at the integrator's request: who wrote a comment (W5).

Findings for later packages (in the note): the shared rate pool; a rule for a body above the limit (IS1.1, IS1.2);
"ready" from the list (WQ2); weak and strong ETags in VC3.1's fake; keep the file in the repository and copy it to
the body (VC3.3); no local HTTP cache in VC3.1; no conditional write (VC3.1); the dependency summary lags
(WQ2); a missing app is not proof of a person (CP1, DEC-U22).

## Open

- Proof of a person (DEC-U22): the app field tells the Claude app from the person's token, not the person from a
  local agent with the person's token. Question for the person: should SE's own local writes use an app or bot
  account, so that a write with the person's token and no app counts as the person?
