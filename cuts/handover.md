# The handover note that SE writes, and gives to the agent after a compaction

- **Goes:** the writing of `.se/handover.md` at a clear and at a compaction, its marks (`sum`, `state`, `shown`), the text of a person that SE
  carried from one note to the next, and the note's text in the start of a session (`se/internal/state/handover.go`). In the daemon the turn of the
  hook events goes with it, for no event waits for the note of the one before. 195 lines of program less, and 70 more in `internal/app`.
- **Level:** 3, "Handover and look back after a compaction" in `features.yaml`.
- **Who loses what:** an agent after a clear or a compaction. It still gets the state of the steps, but no note of what the session before did.
- **Stays:** no commit takes a handover file (`git.handover`, HND1). A note that a person or an agent writes into `.se/handover.md` is never
  touched by SE, and `se next` names it as long as it is there (until the next checkpoint when its front matter has `head: <commit>`). The state of the steps comes at the start after a compaction.
- **Sentences that no longer hold:** F5 (a handover before a clear and a compaction), the half of F6 on the last handover, Q5 on the parts of a
  note, S2.r5b.
- **Comes back:** `git revert` of this commit.
