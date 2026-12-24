# The package learn keeps only what others need

- **Different:** `se/internal/learn` has the log, the settings, the private list, when a retro is due, and `IsFile`. All else is in `learn/retro`:
  the run, the answers, the overhaul, the bench, the notes part, the register of risks. The documents of the retros are read in one place (`learn.Retros`).
- **For whom:** a later developer. A user notices nothing.
- **New names:** `learn.Decide` is `retro.TakeAnswers`, `learn.Decisions` is `retro.Newest`, `learn.Noted` is `retro.NewestNotes`, and
  `retro.IsFile` is `learn.IsFile`. The other names keep their word: `learn.RunRetro` is `retro.RunRetro`.
- **The harm:** each change of the report reached the state, the checks and the push, for they read one line of the log or one name.
- **The one rule:** what many import is a small package, and the retro is imported by the command alone.
- **What is lost:** nothing. One corner is better: a document of a retro whose decisions do not read still says when the retro ran, so the
  status bar no longer calls a retro due because of it. The next retro names that document as before.
- **Tests:** they moved with their code. `TestIsFile` is in `learn/due_test.go`, and `TestBench` in `learn/retro/bench_test.go`. No case went.
- **Back:** revert the commit.
- **Follows elsewhere:** `integration.yaml` names two tests of IT4 by their new package, and the list of who reads the history names the new files. No list of the
  imports between modules grew.
