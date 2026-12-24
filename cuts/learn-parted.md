# Learn is parted by who needs what

**What is different:** the operation log, the register of risks, the private list and the question "is this a report of a retro" are packages of their own
below `se/internal/learn`: `oplog`, `raid`, `privacy`, `retro/tracked`. Before, the state of the steps, the push, the sentinel and `se check` each imported the
whole retro for one function.

**For whom:** a developer. A user notices nothing.

- **The harm it prevents:** a change of the retro makes half of SE be built and tested again.
- **The one rule:** who needs one word of Learn imports the package of that word.
- **What is lost:** nothing. The functions kept their names, but for `Transcript(x)`, which read the log again; `Transcripts(lines)` takes the lines.

**Fewer reads in one retro.** The operation log is read once and not three or four times. Git lists the files of the project once and not two or three times. An overhaul asks
Git once for the commits of the last 90 days, and not once for each command that nobody ran.

Git shows the file that brought a command once, and not once for each command of the file. The question whether a retro is due reads the newest record alone, and of
it the head: before, it read back to the last overhaul. So a newest record with a broken end counts here, where it did not before: that retro did run.

**The retros of the store** are read by one function (`records`), and the answers of a person and the judged findings are written by one (`save`). An error of the
store that stops `se retro` has the same words. The question whether a retro is due now names the folder `.se/retros` in its error, too.

**Three small things that somebody can see**

- The sessions of other machines stand in the order of their IDs. Before, it was the order of their whole address, so the order differs only when two addresses do.
- "The ad hoc scripts: not checked" comes whenever there are commits and Git cannot list the files. Before, it came only when one of these commits had brought a script.
- An answer that closes no note writes `notes.md` of the report anew, with the same content, when the retro has notes.

**In a list that others share:** `app/testdata/pending.yaml` names the packages that the command line may import. `learn/oplog` stands beside `learn` there now. It is the same
module and the same calls, and no new way into it.

**How it comes back:** revert this commit.

**Tests:** `raid_test.go` and `oplog_test.go` went with their code, and `TestIsFile` into `retro/tracked`. No case went. `project()` and the test of the bench are in `bench_test.go`.
