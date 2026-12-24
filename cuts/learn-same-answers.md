# Parts of the retro that are written in a simpler way, with the same answers

A user would not notice any of these. Each line says what the old code was for, and why nothing is lost.

- **The findings by class** (`retro/findings.go`): one helper, `each`, in place of a loop for each class. The order, the limits and the words are the same.
- **The tables** (`retro/report.go`): one helper, `rows`. The chapters stand in `Vault` one after the other, so a new chapter is one more line there.
- **The groups and the shares** (`retro/work.go`): `ranked`, `of` and `working` in place of four ways to count by name. See also `learn-ties.md`.
- **The time of a step** (`retro/measure.go`): one pass, and no list of runs beside it. A step that comes back still counts a second run.
- **The times of a session**: `Chat.Start`, `Chat.End`, `Again.Verb` and `Report.Window` went, for nothing read them.
- **When a retro is due** (`Pushes.RetroDue`): it asks for the newest record alone. Before, it read back to the last overhaul, up to three files, each time the
  status bar asked. It uses the time of the newest record that can be read, as before.
- **The settings** (`setting`): the answer goes straight into a number or a text. A value of a wrong type leaves the default, as before.
- **An answer or a judged finding** (`renew`): both write the record first, then the chapters, then the page. The chapter of the notes is now written again with each
  answer, and not only when one closes a note. Its text comes from the record, so it is the same.
- **The count of the open notes** (`notes/add.go`): a store that cannot list its notes gets a list beside it (`counted`), so there is one way to write `notes/open`.
  The store of SE lists its notes and takes the same way as before. Only for a store that cannot list, a failed count no longer refuses a note that is kept.
- **The live tests** (`live/live.go`): one pass finds the server, the tool and the answers of the hooks.

**Proof:** the tests of the folder, and the 60 random reports of `learn-ties.md`. **How it comes back:** each part from `2af93f6e3`; none needs another.
