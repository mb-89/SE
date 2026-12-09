# i9-suite (the release suite: agent runs and judged tests)

- Built: a runner fix only (se/tests/real_test.go `withHarness`). A run with an agent step now gives all its steps
  the case's scratch HOME and the real harness (`claude`, linked into .fakebin), so `RUNME setup install` registers
  SE in the home the agent's harness reads. Before, the install ran with the host's HOME and found no harness.
- Stuck: in real mode `RUNME setup install` answers "not implemented": `releases.Real` (SE, Package) and
  `osdoor.Real.Packages` are stand-ins (I/O modules, not in my paths). So every case that installs SE first is
  "not built yet": F19.v, Q2.vb, Q2.v, S2.r1b, S2.r2c, S2.r4b, S3.1.r4c, S3.r3, S3.r3b, S3.r3c, S3.r4b, S4.r1d,
  S5.r2, UC6.v1, UC6.f1, F8.vb, F32.vb.
- Green (real, SE_SUITE=1): _smoke.agent, _smoke.judged, F10.v, Q2.vc. Red: Q11.v, Q4.vb (no `release` branch on
  the remote yet); Q15.v (took 130 s for a 65 s test, want within 120, and no "se: progress:" line).
- Harness facts (Claude Code 2.1.341, probed): the worker tool is recorded as `"name":"Agent"`; "Task" is only an
  alias in the init tool list, so the want `"name":"Task"` (F19.v, S3.r3c) cannot match. `claude -p` does not
  exit until its background Bash jobs end, and the runner times the whole process: F19.v fails `within 60` when
  the agent backgrounds `sleep 600` with Bash (seen in the first run).
- Next worker: once the real install runs, run the install cases one by one first; Vale on PATH comes from
  `GOBIN=<scratch>/gobin go install github.com/vale-cli/vale/v3/cmd/vale@latest`.
