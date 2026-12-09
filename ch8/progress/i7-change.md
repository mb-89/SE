# i7-change (C34: change requests; S3.2.r1, r3, r4, r4b, r5, UC11.v2, f1, f2)

- Built: `se change add "<idea>" --enters <step>` writes `docs/changes/CR-<n>.md` (change/1, state open, next free
  number) and commits nothing; `se change drop <CR> --reason <why>` sets state closed and a `reason:` line, the file
  stays; `se change suspects <CR>` and `se change gates <CR>` read the trace data (C30) of the owned paths of the
  process model. Code: `state/change.go` (E2), `checks/traces.go` (E6 `checks.Items`, handed to `state.Change` by app).
- Choices: rework = an item that traces to a changed item; check = an item that traces to a rework item, not followed
  further (E2 design evidence, iteration 2). Only steps after the `enters` step count. "not reached" names the later
  steps that are no gate and hold no suspect (a gate is reviewed by `se change gates`, so it is no chapter here).
  Gates: full review where the change names a decision of that gate (`gate: G3`); else delta review when the change or
  its suspects touch a requirement, interface, budget or decision (one set for the whole change, not per gate); else
  tools only. Trace data is Markdown front matter only; the `traces:` comment line of code files (C30) is not read yet.
- Package tests (red before): state TestChangeAdd, TestChangeDrop, TestChangeNewerFormat, TestChangeSuspects; checks
  TestItems. app TestHelp no longer lists change as not built.
- Counts (memory, whole runner): pass 37 -> 44, fail 48 -> 48 (the same ids, other items), not built 72 -> 65.
  The 8 cases of the item pass in memory and in real mode; S3.2.r5 passed before.
- Next worker: `state.FrontMatter` and `state.List` read simple front matter (key: value, [a, b]); `se trace` (C30)
  can reuse `checks.Items`.
