# Late ideas by command, and the search for what a dropped requirement leaves

- **Goes:** `se change add|enter|suspects|gates|drop` (`se/internal/state/change.go`), the refusal of a step whose output still names an item that
  an earlier step dropped (`dropped.go`), and the acceptance cases of both. 474 lines of program less.
- **Level:** 3, "Late ideas and backlog" in `features.yaml`.
- **Who loses what:** a person who names a late idea. The agent writes the file `docs/changes/CR-<n>.md` by hand now, with no check of its form, no
  number given and no step proposed from the items. SE does not forecast the review of each gate. `se trace <id>` names what rests on an item.
  Nobody hears at the end of a step that a test of a dropped requirement stayed; `se check --trace` still lists what no requirement needs.
- **Stays:** `se next` still names the open requests at their gate, and each request file that is there is read as before.
- **Sentences that no longer hold:** F37.b (the earliest chapter is found by SE), F37.c and F37.f (by `se trace`, read by the agent), the uses and
  errors of C34, UC11.v2, UC11.f1, UC11.f2, S3.2.r3 and S3.2.r4 as commands. F37.a and F37.g hold by hand.
- **Comes back:** `git revert` of this commit.
