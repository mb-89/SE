# For the morning: what is found and not repaired

## The choice of tests misses tests that read files of other folders

**What happened.** On 28 December `TestNoReaderCutsAFrontMatterItself` was red on `provisional/all`, and the run by what changed did not name it. The test reads all Go files of SE. SE knows only the folder of the test as its input, so a change in another folder does not choose it.

**Why.** A test that reads files outside its own folder says so in a comment line that begins with `se: reads`. Nothing asks for this line. 67 test files have none; the ones for the real programs are not counted.

**How they were found.** All test files that name a path beginning with `..`, less those with a line `se: reads`:

    git grep -lE '"\.\.(/|")' -- 'se/*_test.go'

Not each of them is a fault: some only build a program or read a file of a neighbour that never changes. It misses a test that makes such a path in another way.

**What would close it.**

1. Each of the files gets its line, or loses the path.
2. A new test refuses a test file that names a path outside its folder and has no such line.

**Until then.** Each join runs these files by name on its end state. On the first join, with the repair: 424 tests, 372 passed, none failed, 52 did not run.

- `se/cmd/se/main_test.go`
- `se/cmd/se/offers_test.go`
- `se/cmd/se/reached_test.go`
- `se/internal/agent/bridgehead/missed_test.go`
- `se/internal/agent/bridgehead/typed_test.go`
- `se/internal/agent/doors/contract_test.go`
- `se/internal/agent/start/identify_test.go`
- `se/internal/app/doors_test.go`
- `se/internal/app/gate_test.go`
- `se/internal/app/gatepage_test.go`
- `se/internal/app/remedies_test.go`
- `se/internal/checks/boundary/git_test.go`
- `se/internal/checks/check_test.go`
- `se/internal/checks/datalang/datalang_test.go`
- `se/internal/checks/deps/deps_test.go`
- `se/internal/checks/errshape/tree_test.go`
- `se/internal/guard/calls_test.go`
- `se/internal/guard/hook_test.go`
- `se/internal/guard/outside_test.go`
- `se/internal/install/install_test.go`
- `se/internal/install/plugin_test.go`
- `se/internal/io/files/contract_test.go`
- `se/internal/io/files/folder_test.go`
- `se/internal/io/files/glance_test.go`
- `se/internal/io/harness/contract_test.go`
- `se/internal/io/harness/work_test.go`
- `se/internal/io/home_test.go`
- `se/internal/io/osdoor/contract_test.go`
- `se/internal/io/programs/scan_test.go`
- `se/internal/io/programs/tool_test.go`
- `se/internal/io/statedir/suite_test.go`
- `se/internal/io/vcs/contract_test.go`
- `se/internal/io/vcs/kept_test.go`
- `se/internal/io/vcs/shared_test.go`
- `se/internal/keep/keep_test.go`
- `se/internal/log/append_test.go`
- `se/internal/log/notes_test.go`
- `se/internal/log/read_test.go`
- `se/internal/msg/contract/openpoint_test.go`
- `se/internal/msg/gen_test.go`
- `se/internal/pages/frame/frame_test.go`
- `se/internal/pages/review/comments/comments_test.go`
- `se/internal/pages/view/view_test.go`
- `se/internal/process/files_test.go`
- `se/internal/process/guards/line/read_test.go`
- `se/internal/process/guidance_test.go`
- `se/internal/resolve/modules_test.go`
- `se/internal/resolve/names_test.go`
- `se/internal/settings/components_test.go`
- `se/internal/settings/contract_test.go`
- `se/internal/settings/notoml_test.go`
- `se/internal/settings/notomlread_test.go`
- `se/internal/settings/record_test.go`
- `se/internal/testsel/inputs_test.go`
- `se/internal/testsel/mutate_test.go`
- `se/internal/work/module_test.go`
- `se/internal/work/recover_test.go`
- `se/process/prose_review_test.go`
- `se/tests/paid_test.go`
- `se/tests/stories/flow_test.go`
- `se/tests/stories/machine_test.go`
- `se/tests/stories/replay_test.go`
- `se/tests/stories/standin_test.go`
- `se/tests/stories/walk_test.go`
- `se/tests/suite_test.go`
- `se/tests/walltime_test.go`
- `se/tools/benchmark/replay/replay_test.go`
