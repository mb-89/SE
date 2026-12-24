# Why the work began anew: process against progress

A record from the head of the old board, saved before the board goes.

In two weeks of multi-agent SE, sessions spent most of their time on the process: tests, gates, reports and retros. The work itself got less
of it. Every failure added more process, which slowed the work and caused more failures. quack, an earlier version of the system, failed the
same way. The ideas are good in principle, but too heavy in practice. The board held a concept book for a lighter system. It was written
chapter by chapter, with no implementation.

## The trap: organizational scar tissue

The trap is a circle, seen twice: in quack, then in SE.

1. A session hits a problem. That is a finding.
2. A retro turns it into a new rule, gate or check, and so adds process.
3. Every session does more process and runs more tests, which costs time.
4. Less real work gets done, and changes collide and reach the dev branch late. That gives more failures, and step 1 begins again.

> "Policies are organizational scar tissue. They are codified overreactions to situations that are unlikely to happen again."

Jason Fried and David Heinemeier Hansson, *Rework* (2010), "Don't scar on the first cut".

## Evidence

The numbers are of the two weeks before the new start. The cost of the sessions stood there too, and is left out: it is private.

| What | Amount |
|---|---|
| Major releases of SE | v5 to v24 in 7 days |
| Issues filed on SE | 369 |
| Pull requests for each merged change | 2 |
| Tests in the suite of SE | 4,000 to 5,000 |
| Lines added and deleted in SE | 252k and 133k |
| Code of SE then, Go and Python | 100k and 96k |
| Open issues that are product work | 3 of 139 |

## The open question of then

"What happens to the 139 open issues?" The proposal on the board: freeze them, and file again only what the new design needs.
