# SE tests

Chapter 7 writes these tests before the build, from the outside. They come from story rows, use case paths and
verification sentences (CR-14: contract lines and design behaviours are Go tests next to the code). Each test is a case in a table
in `cases/`: one file per story (`S2.yaml`), use case (`UC5.yaml`) and kind of requirement (`RF.yaml`, `RQ.yaml`,
`RC.yaml`). A few cases that also serve a contract line keep their contract's file (`C18.yaml`). The Go runner
(`go test ./tests/`) runs them. No case needs a person.

The tables of iteration 2's stories and integration tests are generated (AT1.2), in `cases/i2/`: one table per
story (`story-02-start-a-project.yaml`) and `integration.yaml`. Each `# expect:` line of a story's usage block gives
one case (`S2.u1.e2`: story 2, the usage of row 1, expect line 2). A row with a prose usage gives one (`S2.u3`), and
each test of `ch6/i2/integration.yaml` gives one (`IT1`). `go run ./tests/cases/casegen/write` writes them;
`go test ./tests/cases/casegen/` fails when a table is not current. A new case is pending: it runs the call
`pending`, which no element registers. So it is red for the right reason ("not implemented") and, in normal mode,
not built yet. The tables hold the written cases only: each run makes the pending ones from their lines. The package that
turns the line green prints its case (`go run ./tests/cases/casegen/write S2.u1.e2`) and puts it into the table. It writes
`setup`, `kind`, `run` and `want`, and keeps `id`, `source`, `text` and `serves`. Where Go tests hold the line already, the
case names them in `proof` (`internal/work::TestX`, or `../tools/call-listener::TestX` of a side tool), or a case of another table (`tests/cases/RF.yaml::F22.vd`), and has none of the four.
The runner does not get it, so no test runs twice. A test that cannot fail is refused: put the fault in once, and see it turn red. The generator keeps a written case while its `text` is the same (under a new id if
the line moved). A changed line puts it back to pending; a line that is gone removes it. A case that is not built yet
is red once every package it needs is merged. `ch6/i2/plan.md` and the `needs:` of `ch6/i2/integration.yaml` name the
packages. A merged package has its design record in
`ch7/i2/packages/`, or its name in `archived.txt` there. `SE_CASES` with the table
names of `cases/i2` runs only these cases.

The runner is the library `tests/runner` (AT1.1): the case types, the want check, the red and can-fail modes, the
loader and the report. It reads no clock. The worlds that set a case up and run it (`memory_test.go`,
`real_test.go`) stay in this folder.

## The stories on the installed program

`tests/stories` walks a user story on the program as a person installs it: a clean home, the line of the README, an empty
folder. A case of `cases/i2` with the kind `installed` says what it looks at (`run.look`) and when (`run.at`: `start`, the
number of a turn, or nothing for the end). One walk serves all the cases of its story that name it in `run.story`; the runner of the
tables skips them. Story 16 has two walks: one with no SE, and one in an SE project.

The agent is a recorded stand-in (`walks/<story>.yaml`) that plays Claude Code. It runs the hooks, the MCP server and
the tools as the installed plugin declares them. What the person says is recorded there too. With `SE_REAL=1`, `SE_PAID=1` and
`claude` on `PATH` the agent is the real one, and it costs model calls. A case about the words of the agent proves the
agent only in a real walk. Run the recorded walks with `SE_REAL=1 SE_AGENT=recorded se test se/tests/stories`: a sealed
run has no Git and skips them. The variables:

- `SE_AGENT=recorded` keeps the stand-in.
- `SE_REAL_MODEL` names a model.
- `SE_TRANSCRIPTS=<folder>` keeps what the agent did.
- `SE_REAL_NAMES=<name,...>` gives names that no file of story 2 may hold.

`smoke_test.go` runs each shell command and each tool of the agent once. A command that nobody answers has `waits-for` in
its manifest, and SE offers it nowhere.

## Three tiers

- **Work tests**: every ready case that needs no model and no wall clock. `go test ./tests/` runs them; they run
  at every change and at gates.
- **Release tier**: the judged tests (a model judges the result against a rubric) and the agent runs (the real
  harness, headless). `SE_SUITE=1` runs them, and only them, at releases.
- **Overhaul tier**: the timed tests (`"suite": true`, below), the measurements of the real system. `SE_OVERHAUL=1`
  runs them, and only them, at overhauls (CR-13 #837). They are measurements of the real system (`real_only`): a time
  in memory measures nothing.

Neither of the last two runs during work or at gates. Without its variable a case of those tiers is skipped and
counted, never passed.

## Faults that no test sees

`se test --mutate` breaks each function that differs from HEAD, one break at a time. It runs only the tests that
reach the break. `se test --mutate <file, folder or file::Func>...` breaks the named ones. There are three
kinds: a function gives nothing, a condition is always or never true, or a call is left out. The answer names each break that no test sees,
with its file and line. First come those that tests reach and still pass, then the places that no test gets to.

- One build holds every break of a package behind a switch. The tests run in a copy of the tree in `.se/`, because a
  break of a rule can write and delete files. What a test does outside its tree, a break can do there too.
- A break is caught when a test fails with it, and passes again without it.
- One call tries breaks for 5 minutes, one call at a time. The tries are kept by the content they build from, so the
  same command goes on.
- Suite-only tests and tests that skip themselves say nothing. The answer names them when a break survives.
- A survivor is a question, not a fault: would a person be hurt if the code did this? If so, write a better test. If
  not, leave it. There is no score to reach.

## A start of the real agent is paid

`SE_REAL=1` runs the tests that meet the real machine, and starts no paid session. A test that starts the real agent with a
prompt takes it from `real.PaidAgent` (`internal/testkit/real`), and that wants `SE_PAID=1` too. Without it the test says so
and is not run. A test that only loads the plugin takes `real.FreeAgent`, which has no way to a model. `paid_test.go` holds
that no other test finds the agent by itself.

## What an act costs on a slow disk

A virus scanner can look at each start of a program and at each open of a file. `TestRealCostOfADay` in `cmd/se` counts both
for each act of a normal day, and holds each number under its budget. `strace` counts them, so it runs on Linux.

- `SE_REAL=1 se test se/cmd/se/costs_real_test.go::TestRealCostOfADay` counts.
- `SE_COST_OUT=<folder>` writes what each act started and touched.
- `SE_COST_PROJECT=<repository>` counts in a clone of that project too, with no budget.

`TestRealWaitsOnASlowLaptop` says how long a person and an agent wait on such a machine. `strace` makes each start of a program and
each open of a file longer, for the programs of the test only.

- `SE_OVERHAUL=1 SE_REAL=1 SE_SLOW=300ms,10ms SE_COST_OUT=<folder> se test se/cmd/se/overhaul_test.go` measures; `waits.txt` has the table, and
  the logs name each call with its time.
- `SE_SLOW=0s,0s` shows what `strace` itself costs, and `SE_SLOW=plain` is this machine.
- An open that finds no file, and one of a folder, waits too, though a scanner has nothing to look at there. The table counts them
  (in vain). A second run with a shorter open shows how much they weigh.

## Runs

| Command | Runs |
|---|---|
| `go test ./tests/` | In memory (default): SE's main function (`internal/app.Run`) with the fakes of the I/O modules (`internal/io/*`). No spawned binary, no disk, no git. |
| `SE_MODE=real go test ./tests/` | Real: builds `se` and runs the real-mode cases only, each in a new temp folder with real git and the spawned binary. These are the agent runs (a real model) and the measurements of the real system (`real_only`). Every other case runs in memory only, with the fakes, also in the release suite. Real mode skips and counts them (CR-13 #836). The I/O suites (`SE_REAL=1 go test ./internal/io/...`) check each fake against its real module once (C9). |
| `SE_RED=1` | Red mode (7.4, DEC-U36): every case must fail, and only for a red reason. "not implemented": exit 3 with `se: not implemented`, `ErrNotImplemented`, or a refusal "not built yet". "no responder": the hub's refusal "no responder answers <request>". A pass is an early pass; any other failure is red for the wrong reason. The release and overhaul tiers are not red-run. |
| `SE_WRONG=1` | Can fail (7.4 step 3): each passing case is checked twice more. Check (a) uses the wrong exit code (0 becomes 2, any other becomes 0). Check (b) acts as if SE did nothing (the state before the run, no output, the same exit code). Its want must fail both. A want that still holds is the finding "want cannot fail". A want may have words that ask that SE says and changes nothing. It has `"unchanged": true` and only `exit`, `_not_contains` and `_empty` keys: a guardrail that does not fire in a foreign project. Such a want skips (b). So does a `suite` case (its checks are in the suite case; only its result can be wrong). |
| `SE_SUITE=1` | Runs only the release tier: the judged tests, graded (below), and, in real mode, the agent runs (`claude -p`, headless). They cost model calls. |
| `SE_OVERHAUL=1` | Runs only the overhaul tier: the timed tests (`"suite": true`), measurements of the real system (`real_only`, so with `SE_MODE=real`). They cost wall time (CR-13 #837). |
| `SE_CASES=S1,UC1` | Only these case files. |
| `SE_WAVE=1` | Only the cases of waves up to 1 (7.3). |

Add `-v` to see the counts and the lists. At the end the runner reports pass, fail and not built yet. It also reports each kind
of skip by name (todo, real-mode only, memory only, release tier, overhaul tier), so a skip is never silent.

## A case

A table is a list of cases in YAML (C10), so a case can hold comments. The short forms below, such as
`{"repo": "main"}`, are YAML too: write them so, or on lines of their own.

| Field | Meaning |
|---|---|
| `id` | `C04.u2` (contract use 2), `C04.e1` (contract error 1), `E2.b7` (design behaviour 7), `UC5.f1` (use case failure 1) |
| `source`, `text` | The line the case checks. Do not change them. |
| `serves` | The units the case serves (below). Every case has it. |
| `claims` | Optional. The claims of the unit the case checks, in words. |
| `level` | `contract`, `element` or `system` (7.1) |
| `reqs` | The requirements the case checks. Keep only those the `want` really shows. |
| `needs` | The elements that must exist before the case can pass (7.3 uses it for the waves) |
| `kind` | `cli` (`se ...`), `prompt` (a typed slash command), `hook` (a harness event), `api` (a call between elements), `suite` (a case of an I/O module's contract suite), `agent` (the real harness, headless). `installed`: a look at a walk of a story, above |
| `wave` | Set in 7.3 |
| `setup`, `run`, `want` | Below |
| `status` | `ready` (the runner runs it) or `judged` (a judged test: a model grades it; release suite). Nothing else. |
| `todo` | The case is not written yet; the text says what is missing. The runner skips it and lists it. It does not count in the matrix or the claim check. |
| `real_only` | `true`: the case measures the real system, which no fake can give (the wall time of SE's own suite, of a real install). It runs in real mode only; in memory it is skipped and listed. An agent run is real mode only without the key. Every other case runs in memory (CR-13 #836); a setup step with no fake in such a case is an error. |
| `suite` | `true`: a timed test (C6: a work test reads no wall clock), with the want `within`. It is `real_only` too (a time in memory measures nothing) and runs only with `SE_MODE=real SE_OVERHAUL=1`. Otherwise it is skipped and listed with the overhaul tier (CR-13 #837). |
| `rubric`, `pass` | Judged tests only (below) |
| `note` | Optional. What the case assumes. |

### Units (`serves`)

`se check --trace` reads these cases: a ready case is a test of each requirement that it names, with the result that its last
run gave it. A case whose run still calls `pending` is no test yet.

| Unit | Is |
|---|---|
| `S<story>.r<n>` | A story row, numbered as `ch7/board-export.json` lists the rows of each story, from 1 (`S3.1.r2`) |
| `<req>.v` | The verification sentence of a requirement verified by test or demonstration (`F16.v`) |
| `<C..>.u<n>`, `<C..>.e<n>` | A use or an error of a contract (`C18.u1`) |
| `<E..>.b<n>` | A behaviour of a design (`E8.b3`) |
| `UC<n>.main`, `UC<n>.v<k>`, `UC<n>.f<k>` | A use case path: the main path, a variation, a failure (one sentence of the card's "Variations" or "Failures", from 1) |

## Setup steps

Each step is an object with one key. They run in order in a new empty folder. `{version}` in a table is the number of this
SE (`se/internal/io/releases/VERSION`), so a new version changes no table. A made-up newer release is 99.0.0.

| Step | Does |
|---|---|
| `{"repo": "main"}` | `git init -b main`, one empty commit |
| `{"se_project": {}}` | `repo`, then `se.toml` with no keys, as `se new` writes it (a project SE knows) |
| `{"file": {"path": "p", "text": "..."}}` | Writes a file |
| `{"commit": "message"}` | `git add -A` but the machine-local paths of C41, then `git commit` |
| `{"sandbox": {}}` | The case folder is a clone of the SB1 sandbox at its seed (`tests/sandbox`). It has the seed files on `main`, `origin` at the sandbox, and the sandbox's `main` at the reset commit. In memory on the git fake; in real mode a bare repository in a temp folder |
| `{"env": {"K": "V"}}` | Sets variables for the run. Only variables a contract names. |
| `{"chat": "id"}` | Starts the chat as the harness does: sends the session start event (`session_id` = the id) to `se hook SessionStart`. The agent's runs of the case are in this chat (`by: agent`, below). |
| `{"chat": {"id": "c1", "set": {"k": "v"}}}` | Also sets chat settings, as `/se:cfg set` leaves them |
| `{"transcript": {"chat": "c1", "lines": ["{...}"]}}` | Writes the chat's Claude Code transcript where the product finds it (in real mode under the scratch home) |
| `{"home_file": {"path": ".claude/settings.json", "text": "..."}}` | Writes a file in the scratch home (what an installer leaves there). Real mode only. |
| `{"fake": "claude"}` | Puts the harness stand-in on `PATH`; it records each call in `.fake/<name>.log`. `{"fake": {"name": "claude", "version": "1.9.0 (Claude Code)"}}`: it also answers `--version` with that text |
| `{"os": "windows"}`, `{"os": {"name": "linux", "fail": ["install git"], "installed": {"git": "2.43"}, "manager": "none", "takes": {"install git": 130}}}` | It sets the operating system the OS door's fake plays and the package operations it fails. It sets the packages already on the machine with their versions, and `"manager": "none"` for a machine with no package manager. It sets the output a failing operation gives (`"fail": {"install git": "E: Unable to locate package git"}`). It sets the fake seconds a package operation takes on the fake clock (C44 fake, C40). Memory only: in real mode a case that names another operating system, or any of these options, is skipped and listed |
| `{"releases": {"se": ["7.1.0", "{version}"], "git": ["2.50"], "bad_hash": ["git 2.50"], "builds": {"/tmp/se-dev": "7.5.0-dev"}}}` | The SE releases and package versions the fake source offers, each release tested on linux. The packages whose hash does not match the lock. The dev builds it offers in a folder (C22 fake). Memory only |
| `{"go": {"fail": ["TestX"], "needs": {"TestY": "fixed.txt"}, "reach_git": ["TestZ"], "seconds": {"TestW": 65}}}` | The programs fake answers `go list` and `go test -json` from the Go files of the fake tree, as the real `go` does (CR-13 #836). Each test passes, but those in `fail`. A test in `needs` passes only while that file of the repository exists. A test in `reach_git` fails when it runs sealed (C9). `seconds` is the time a test takes on the fake clock. That the real `go` answers in this form, and that SE's Go adapter reads it, is the programs suite (`TestRealGoJSON`, `TestRealGoAdapter`, `SE_REAL=1`). |
| `{"terminal": false}` | RUNME runs with no terminal (headless, as a benchmark runs it). In memory the programs fake answers so; a spawned program in real mode never has a terminal |
| `{"git_identity": null}` | Git has no identity (no `user.name`, no `user.email`). Memory only |
| `{"sh_test": {}}` | The programs fake answers `sh -c "test -f <path>"` (also `-e`, `-d`) from the fake files: the RAID check lines (F22, CR-13 #836). Any other `sh` line is not taught. |
| `{"sh": "command"}` | Any other setup command. In memory only these have a fake: `git checkout [-b] <branch>`, `mkdir -p <dir>`, `git init -b <branch>` (a repository with no commits), `git init --bare <path>`, `git remote add <name> <url>`, a `pre-receive` hook that refuses, joined by `&&`. Any other needs the case marked `real_only` (CR-13 #836). In real mode the command has `SE_SOURCE`: the root of the source checkout under test (CR-13 #823). |

A setup step never calls `se`, except the session start of the `chat` step. A case that needs an earlier SE
action builds what that action leaves.

In real mode every case has a scratch home (`HOME`), a folder outside the repository that holds only what its
setup put there.

## Run

| Kind | Run |
|---|---|
| `cli` | `{"cmd": "se cfg get rule.chk-001.level", "stdin": "...", "by": "agent"}`, or `{"cmd": "RUNME setup install"}` (C21: E1's own program). `by`: `person` (default) or `agent`. An agent's command goes first to the shell door as the harness sends it (`PreToolUse`). That is a Bash call with this command, in the chat of the `chat` step. If the door refuses, that is the answer. Else the runner runs the command the door gives back (`updatedInput`). The door puts `--chat <id>` after each `se` of the line (CR-13 #815, C29, C39). A command the door does not rewrite runs as it is: the person's call |
| `prompt` | `{"prompt": "/se:cfg set rule.chk-001.level warning"}`: the typed line, answered as SE's daemon answers it |
| `hook` | `{"hook": "PreToolUse", "event": {...}}`: the event as JSON to `se hook <hook>`; `PreToolUse` goes to the sentinel, as the daemon sends it. `{root}` stands for the case folder, `{tmp}` for the temp folder (C36). |
| `api` | `{"call": "E2.setting", "args": {...}}`, made as the agent unless `"by": "person"`. As the agent, the call has the chat that the door gives an agent's `se` call (`se --chat <id>`, CR-13 #819) |
| `suite` | `{"suite": "files", "test": "write then read"}`: one case of an I/O module's contract suite (`internal/io/<module>/contract_test.go`; modules `files`, `git`, `programs`, `harness`, `clock`, `os`). It runs in memory, against the fake (`TestFake/<test>`). The real module runs the same suite under `SE_REAL=1` (`TestReal/<test>`). A `test` that starts with `Test` names a test function or one of its cases (`TestFakeTold/windows: ...`), the same in both modes. `"test": "all"` is every case of the shared suite (`TestFake` in memory, `TestReal` in real mode). Exit 0: the suite case passed. Exit 1: it failed or does not exist. Exit 3 with "se: not implemented": the module is a stand-in (its suite case skips with "not implemented"). The want is `{"exit": 0}`; the suite case holds the checks. |
| `agent` | `{"agent": "<prompt>", "max_turns": 10, "allow": ["Write", "Bash(se:*)"]}` (below) |
| more than one | `{"steps": [run, run, ...]}`: the output wants apply to the last step, the place wants to the end state. Each step before the last must exit 0, or the exit it states (`{"cmd": "...", "exit": 2}`). A step that answers "not implemented" ends the run with that answer (the later steps need what it did not build) |
| an edit between steps | `{"file": {"path": "a.md", "text": "..."}}` inside `steps`: the agent or the person changes a file between two commands. `{install}` is the installed SE (C01; in real mode `$HOME/.se`), `{home}` the scratch home (in memory `/fake/home` of the files fake) |
| a file removed between steps | `{"file": {"path": "{install}/checks/git.toml", "text": null}}` inside `steps`: the file is gone |
| outside `se` | `{"shell": "{install}/bin/se-hook --harness claude", "stdin": "...", "no_se": true}` inside `steps`: a command line the person or the harness runs outside `se` (the installed hook program, a hand `git push`), real mode only (mark the case `real_only`). `no_se`: `se` is not on its `PATH` (SE is down, C25.u2) |

### Agent runs

An agent run starts the real harness headless in the case folder: `claude -p <prompt> --max-turns N
--output-format stream-json --verbose`. Its home is the case's scratch home. It may use only the tools in `allow`
(`--allowedTools`). Other tools need a permission it does not get. A step with `"model": "sonnet"` runs that model
(`--model sonnet`, CR-13 #835); without it, the harness default. A step with `"goes_on": true` is the person's next
message in the session of the agent step before it (`--continue`). Its `PATH` is `se`, the stand-ins, `git`, `go`
and the system's basic programs. Of the host's variables it gets only those that reach the model
(`ANTHROPIC_API_KEY`, `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_BASE_URL`, the proxy and its certificates).

The run ends at its answer: when the harness writes its result event, it gets a few seconds to exit. Then it and its
background jobs are stopped, so a worker the agent left running does not hold the case. stdout is the final answer;
the transcript (what came until the answer) is kept for `transcript_contains` and for the grader. The want `within`
of an agent step times its answer. `SE_TRANSCRIPTS=<folder>` keeps each agent run's transcript there as `<case id>.jsonl`, and the time and the guidance of each step as `<case id>.steps.tsv`. The log of the test has these steps too. Agent runs
belong to the release suite: they need real mode and `SE_SUITE=1`; otherwise they are skipped and listed. `SE_CLAUDE` names the program, if `claude`
on `PATH` is not the one.

A scratch home has no login. The harness reaches the model through `ANTHROPIC_API_KEY` or
`CLAUDE_CODE_OAUTH_TOKEN`, or, in a cloud session, through the session's proxy, which adds the credentials itself.

## Want

A `cli`, `prompt` or `hook` case with no `exit` must exit 0. A refusal states `"exit": 2` and its `remedy`.

| Key | Value |
|---|---|
| `exit` | The exit code |
| `within` | Seconds: the run ends within this wall time. In a run of steps, its last step does (the steps before prepare it, such as an install). Only in a suite-only case (`"suite": true`, or an agent run) |
| `counted_within` | Seconds: an agent run ends within this time, without the time that the model took (Q2). A failure names the three slowest steps |
| `guidance_only` | The guidance that an agent run may load by itself: a skill, a page of help, a file of guidance. `[]` allows none. Each other one fails the case, with its step |
| `stdout_starts` | The output starts with this text (after blank lines): what a run says first |
| `stdout_ends` | The output ends with this text (before trailing blank lines): what a run says last |
| `stdout_contains`, `stderr_contains` | Each text is in the output |
| `stdout_says` | Each text is in the output in one of its wordings, split by ` \| `, in lower case: for the words of an agent |
| `stdout_not_contains`, `stderr_not_contains` | No text is in the output |
| `remedy` | The text follows `remedy:` in the refusal (stderr, or stdout for a dialect's deny answer) |
| `files` | `{"path": "text"}`: the file exists and holds the text (a list: each text); `{"path": null}`: no such file, and no file in a folder of that name. A path `{home}/<path>` is in the scratch home (what an installer writes there), `{install}/<path>` in the installed SE (C01); `unchanged` reads neither |
| `files_not_contains` | `{"path": "text"}` (or a list): the file holds none of the texts, or does not exist |
| `commit_files` | `{"<ref>": ["path", ...]}`: the commit the ref names holds each file (`git ls-tree -r`); `{"<ref>": {"path": true, "other": null, "third": "text"}}`: holds it, does not hold it, or holds it with the text (a list: each text) |
| `stdout_empty`, `stderr_empty` | `true`: the stream holds nothing but blank space; `false`: it holds text |
| `count` | `{"stdout": {"text": 2}, "<path>": {"text": 1}}`: the text is in the stream (`stdout`, `stderr`) or the file exactly so many times |
| `git_log_contains` | Each text is in `git log --format=%B` of HEAD |
| `refs` | `{"refs/heads/main": "text"}`: the ref exists and its commit's message holds the text; `true`: it exists; `null`: it does not |
| `branch_log` | `{"<ref>": ["text", ...]}`: each text is in `git log --format=%B <ref>` |
| `tags` | `{"<tag>": {"at": "<ref>", "on": "<ref>", "not_on": "<ref>", "remote": "origin"}}`: the tag exists. Its commit is the tip of `at`, is in the history of `on` and not in the history of `not_on`. The remote has the tag on the same commit (each optional). `true`: it exists. `null`: it does not |
| `remote` | `{"<remote>/<branch>": ["text", ...]}`: the remote (a bare repository from setup) has the branch, and each text is in its log; `null`: it has no such branch |
| `head` | The branch checked out after the run (`HEAD` when detached) |
| `unchanged` | `true`: nothing changed in the work tree, the refs, HEAD or the remotes. A list: only these may change: paths (a folder takes what is in it; `*` patterns work), refs (`refs/heads/main`), `HEAD`, remote branches (`origin/main`, with its tracking ref `refs/remotes/origin/main`) |
| `transcript_contains` | Each text is in an agent run's transcript |
| `result` | For `api`: an object: these fields are in the answer; a list: the answer is this list, in this order |
| `error` | For `api`: the error holds this text |

A ref is named in full (`refs/heads/main`, `refs/tags/v1`, `refs/remotes/origin/main`) or short (`main`, `v1`,
`origin/main`). The runner takes the state of the world before and after the run; `unchanged` compares the two.
The work tree leaves out `.git` (and, in real mode, `.fakebin`, the runner's own folder).

Where the words of a case name a place (a branch, a tag, a remote, a file), the want checks that place. Also,
`unchanged` checks that nothing else changed.

## Judged tests

A judged test (status `judged`) is for a result only judgment can read. It has `setup` and `run` as any case, and:

- `rubric`: a list of criteria, one sentence each
- `pass`: `"all"`, or the number of criteria that must pass
- `want`: optional; if present it must hold too

With `SE_SUITE=1` the runner runs the case, then the grader (`claude -p`, the fixed prompt in `judged/grader.md`) reads
the run, its output, the changed files and the transcript. It answers one verdict (pass or fail) and one reason per
criterion. The case passes by its `pass` rule. The results go to `judged/last.json`. Without `SE_SUITE=1` judged tests
are skipped and counted.

## Stand-ins and fakes

- `internal/app`: SE's main function. A command that is not built answers `se: not implemented: <args>`, exit 3 (C43 use 6).
- `internal/runme`, `cmd/runme`: the program behind `RUNME` (C21): `RUNME setup` is E1 (`internal/install`), every other RUNME command goes to `se`.
- `internal/api`: the call registry. A call that is not built answers `not implemented`.
- `internal/io/*`: the I/O modules, each with its real module, its fake and one contract suite. The suite runs
  against the fake always, and against the real module with `SE_REAL=1`. A table case of kind `suite` names the
  suite case that checks its contract line. The real release source (`internal/io/releases`, C22)
  offers only the release this build carries: it does not list the releases on GitHub yet. What the runner reads from git in memory
  (refs by their full names, the remotes' far side) is in the git fake and its suite.
- A missing program in memory: a case that needs a program missing says so with the setup step `{"missing": "contextgit"}` (any program; memory only). SE checks its prose rules itself, with no program (CR-13 #829).
- `tests/fake`: the harness stand-in for real mode (`claude`, `copilot`). In memory the `fake` step teaches the
  programs fake the same: every call answers exit 0 and is recorded in `.fake/<name>.log`. The exception is `--version`, which is answered and not recorded.
- `tests/events/`: hook events recorded from the real harnesses. `Stop` and `PreCompact` of Claude Code are not recorded yet (open, chapter 9). A hook's input is the recorded event of
  that kind with the case's fields over it.
- `cases/_smoke.yaml`: two cases that check the runner itself (an agent run, a judged test). They serve no unit.
