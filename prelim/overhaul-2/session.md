# One session, one contest: how to lead the entries of a group

**In one line:** you start one agent for each letter of your brief, you keep them apart, and you hand in their branches. You decide no winner.

1. **Read** `play.md` and your brief. Each entry is one agent of yours with a clone of its own in your temp folder. Give it the two pages, its letter and its folder, and nothing else.
   Start all letters at the same time. Never tell one what another does, and give no hints. Write no entry yourself.
2. **One machine for all.** The entries share 4 cores and 15 GB. Two full runs never go at the same time: take turns with a lock (`flock <temp folder>/full.lock se test --all`).
   Small tests may run side by side. Each entry has its own `HOME` for se, so that no two share a hub. Watch the free space: below 10 GB, delete old build caches that you made.
3. **Each entry pushes its own branch,** `provisional/ovh-<group>-<stage>-<letter>`, at least once in 30 minutes. No force, no other branch. Nothing goes to main,
   `provisional/dev`, `provisional/contest-start` or `provisional/contest-wins`. No issue, comment, pull request or check on GitHub.
4. **The end of an entry:** its time is over, or two tries in a row bring less than 1 % and a try of another way did too. Then the full run at its last commit must be green, and
   `judge.py measure` gives its numbers. When nothing is won with no loss, say so: that is a result too.
5. **Hand in once,** with one message to the session that started you: for each letter the branch, the head, code or tests before and after, reach before and after, what the full
   run said in its own words, and what the owner would miss. Name what was not tested. Then wait: the judge may send one review for the winner. Pass it to that agent.
6. **When a hook or a permission check refuses something,** do not go around it. Leave it out and tell the session that started you.

Each commit message ends with these two lines:

```
Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01HPuFoJJtg1f3XuzLBcnzPz
```

**Files that others change now,** so stay out of them where you can: the ports in `se/internal/io/io.go`, `se/internal/land`, `se/internal/testsel`, `se/internal/checks`, `se/internal/app`.
When you must touch one, name it when you hand in. One session renames packages for the reach (`reach.md`, cuts 1 and 2) at the same time: it moves names out of `io/vcs`, `cli`, `api` and `work/state`.
