# Half the code

Goal: production Go code in se/ goes from 52,778 lines to 26,389 lines or fewer.
The count excludes blank lines, comment lines, generated files, testdata and fixtures.

## Plan per package group

Each group must lose half of its lines. The targets add up to 26,373. This is below the goal of 26,389.
One agent works on each group, in its own work tree. The integrator merges each group after its gate is green.
The counts are from step 1.

| Group | Packages | Prod lines | Target |
|---|---|---|---|
| checks | internal/checks and sub-packages, internal/release, internal/land, internal/testsel and testsel/part | 7,405 | 3,703 |
| hub | internal/hub, internal/module, internal/testkit/*, internal/msg and sub-packages, internal/api, internal/mcp | 6,474 | 3,237 |
| items | internal/items and sub-packages, internal/templates, process/templates, internal/pages/*, internal/help | 8,493 | 4,247 |
| io | internal/io and sub-packages, internal/vc, internal/vc/worktree | 7,829 | 3,915 |
| state | internal/state, internal/settings, internal/resolve, internal/cli | 4,937 | 2,469 |
| app | internal/app, cmd/*, internal/runme, internal/install, internal/guard, internal/process and sub-packages, internal/guidance, internal/delegate, internal/tools | 5,058 | 2,529 |
| work | internal/issues, internal/work and sub-packages, internal/sedoc, internal/log, internal/private | 5,220 | 2,610 |
| learn | internal/learn and sub-packages, internal/agent and sub-packages, se/tests (non-test files), tools/benchmark, se/std, se/process | 7,326 | 3,663 |
| Sum | | 52,742 | 26,373 |

## How the work continues

Eight agents work in parallel, one per package group. Each agent works in its own git work tree under
.claude/worktrees and commits each green step on a local branch named half-<group>. The integrator merges these
branches into claude/happy-tesla-va0d5i-night-half about every 30 minutes, runs the gate on the result, adds one
row per merged step below, and pushes.
If this session stops: start from the last pushed commit, then cut one group at a time, in the order of the plan
table. The gate is: gofmt, go vet for Linux and Windows, se test --all before each commit, and verify65.py "errors 0".
Two tests fail already on the baseline in the cloud container: TestNoDaemonStillTakes and TestElementSuitesHubOff.

## Steps

| Step | What was removed or merged | Prod before | Prod after | Test before | Test after |
|---|---|---|---|---|---|
| 0 | Baseline on claude/happy-tesla-va0d5i-night. | 52,778 | 52,778 | 50,504 | 50,504 |
| 1 | Removed five functions that nothing calls, also no test: install.File, install.Installed, msg.sortedKeys, resolve.Owner, Benchmark.Advice. | 52,778 | 52,742 | 50,504 | 50,504 |
| 2 | Group app: one shared start package for se, se-hub, se-hook and runme (environment, home, own path, hub doors, daemon run); guard calls shell.Program instead of its copy; vale names its sentence struct once; guidance keeps one corrections struct. | 52,742 | 52,629 | 50,504 | 50,504 |
| 3 | Group learn: standard library sorts and contains instead of hand-written helpers; one JSON walk in agent/notes; one session-start source parse in bridgehead; statusbar.Refresh takes the notes (RefreshNotes gone); shared format, api-call and RAID readers in learn; shared aria helpers in tests/pages. | 52,629 | 52,531 | 50,504 | 50,504 |
| 4 | Group work: two helpers carry the lock, find and log of the fake issue host; work/plan uses the state labels of issues; one ask check in log; sedoc uses maps.Keys, a generic getter and the JSON Pointer reader; one commit reader in work; private uses slices and utf8. | 52,531 | 52,401 | 50,504 | 50,504 |
| 5 | Group state: one step lookup for checkpoints, steps and se change add; one layer merge in settings.Resolve; cli calls resolve.Distance; cli.Timer is an alias of resolve.Timer. | 52,401 | 52,376 | 50,504 | 50,504 |
| 6 | Reverted the shared start package of step 2. It used os outside a main, which the boundary rule (AT1.5 B10) refuses: TestTodaysTree failed. The step 2 gate did not select that tree-wide test; the gate now always runs it. | 52,376 | 52,460 | 50,504 | 50,504 |
| 7 | Group checks: one Go-file walker and one finding builder in boundary; standard library key sorts in verdict; one remedies helper in land; one change tracker and one state hash in testsel/background; land uses testsel.Brief. | 52,460 | 52,362 | 50,504 | 50,504 |
| 8 | Group io: one three-way merge and one commit reader in the vcs fake and real; one exit-code reader in programs; one lock helper in osdoor; one dialect for real and fake harness; statedir and logfile use files.Replace and files.Create; forge Get reads through the page cache; dead Taught and Writer.Err removed; shared lookups in vc. vc/worktree kept as before: os.DevNull breaks the boundary rule. | 52,362 | 52,159 | 50,504 | 50,504 |
| 9 | Group items: the Bases lexer places each token at once, so the second placing pass is gone; standard maps helpers and one Markdown path filter in items; one findings-union writer (templates.Union) for items and templates; one link replacer in items/values. | 52,159 | 52,025 | 50,504 | 50,504 |
| 10 | Group hub (steps 1 to 4 of the hub agent, still running): one in-memory router for the fake hub and the static router; one way to open a bus; one join of a module program; one NATS subscribe; one token rule for the daemon and the fake hub. | 52,025 | 51,889 | 50,504 | 50,504 |
