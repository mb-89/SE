# The operation log is a package of its own

- **What is different:** `se/internal/learn/oplog` holds what the parts below the retro need of Learn: the operation log (it was `learn/oplog.go`) and `IsFile`,
  which knows the file of a retro (it was in `learn/retro/report.go`). `state` and `checks` import this package, and no longer the retro.
- **For whom:** nobody who uses SE. A developer writes `oplog.Log` for `learn.Log`, `oplog.LogCall` for `learn.LogCall`, `oplog.IsFile` for `retro.IsFile`,
  and `oplog.TranscriptDetail + p` for `learn.TranscriptDetail(p)`.
- **The harm that the old place prevented:** none. The retro and the log stood in one package because both are E9.
- **The one rule:** who writes the log needs the log and not the retro.
- **What is lost:** nothing. The format, the owner and the lines of the log are the same. The two tests moved with the code:
  `TestLogFormatLineOnce` to `oplog/oplog_test.go`, and `TestIsFile` from `retro/report_test.go` to `oplog/file_test.go`.
- **How it comes back:** move the two files back, and turn the names round.
- **The lists:** `between.yaml` has the new package for `sentinel` and `settings` in place of the old one. For `shell` it is one line more, as `app` needs both.
  `pending.yaml` names it for the hook in place of `learn`.
