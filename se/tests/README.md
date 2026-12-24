# SE tests

These tests check SE from the outside, and are written before the build. No case needs a person. Each test is a case in a YAML table in `cases/`. The tests of
one part alone are Go tests beside its code, such as a test for a line of a contract.

| Tables | One for each |
|---|---|
| `cases/S2.yaml` | story |
| `cases/UC5.yaml` | use case |
| `cases/RF.yaml`, `RQ.yaml`, `RC.yaml` | kind of requirement: function, quality, constraint |
| `cases/C18.yaml` | contract, for the few cases that serve one of its lines |
| `cases/_smoke.yaml` | none: two cases that check the runner itself, and serve no unit |
| `cases/i2/story-*.yaml`, `cases/i2/integration.yaml` | story, and all integration tests; made from other files, as the next section says |

The library `runner` reads the tables and judges each run. The worlds that set a case up and run it are `memory_test.go` and
`real_test.go`.

## Cases made from the stories

| Source | Its case |
|---|---|
| A line `# expect:` in the usage of a story | `S2.u1.e2`: story 2, the usage of row 1, expect line 2 |
| A usage with no code block | `S2.u3` |
| A test of `ch6/i2/integration.yaml` | `IT1` |

A new case is pending: it runs the call `pending`, which SE does not have. Pending cases are not in the tables: each run makes them.
To write one:

1. Print it, in the folder `se/`: `go run ./tests/cases/casegen/write S2.u1.e2`.
2. Put it into its table, and write `setup`, `kind`, `run` and `want`. Keep `id`, `source`, `text` and `serves`.
3. Put the fault in once, and see the case turn red.

Do Go tests hold the line already? Then write `proof` in place of `setup`, `kind`, `run` and `want`, so that no test runs twice. It is a
list, and names Go tests (`internal/work::TestX`, or `../tools/call-listener::TestX` of a side tool) or cases of another table (`tests/cases/RF.yaml::F22.vd`). A proof that cannot
fail is refused, but the check sees only the plain cases. Put the fault in once here too, and see the proof turn red.

`go run ./tests/cases/casegen/write` brings the tables up to date, and `se test se/tests/cases/casegen` fails when one is not:

- A case stays while its `text` is the same, also when the line moved and gives it a new `id`.
- A changed line makes its case pending again. A line that is gone removes its case.

A pending case is red once every package that it needs is merged. `ch6/i2/plan.md` and the `needs:` of `ch6/i2/integration.yaml` name
the packages. A merged package has its record in `ch7/i2/packages/`, or its name in `archived.txt` there.

## The stories on the installed program

`stories` walks a story on the program as a person installs it: a clean home, the line of the README, an empty folder. A
case with the kind `installed` looks at a walk, and the runner of the tables skips it. Its `run` has these keys:

- `story`: the walk. One walk serves all its cases, and a story can have more than one.
- `look`: what the case looks at. The type `Look` in `stories/walk_test.go` has the forms.
- `at`: when it looks: `start`, the number of a turn, or nothing for the end.

The agent is a recorded stand-in, which plays Claude Code. `stories/walks/<walk>.yaml` holds its words and those of the person. It runs the
hooks, the MCP server and the tools as the installed plugin declares them. So a case about the words of the agent proves
the agent only in a walk with the real one.

- `SE_REAL=1 SE_AGENT=recorded se test se/tests/stories` runs the walks with the stand-in. Without `SE_REAL=1` there is no
  Git, and the walks are skipped.
- `SE_REAL=1 SE_PAID=1`, with `claude` on `PATH`, takes the real agent, which costs model calls. `SE_AGENT=recorded` keeps the stand-in here too. `SE_REAL_MODEL` names its model.
- Give each of these runs a flag too, such as `-- -timeout 60m`: "Runs" says why.
- `SE_TRANSCRIPTS=<folder>` keeps what the agent did.
- `SE_REAL_NAMES=<name,...>` gives names that no file of story 2 may hold.

`stories/smoke_test.go` runs each shell command and each tool of the agent once. A new one needs an entry there.

## Faults that no test sees

Run it one call at a time. `se test --mutate` breaks each function that differs from HEAD, one break at a time, and runs the tests that reach it. `se test
--mutate <file, folder or file::Func>...` breaks the named ones. A function gives nothing, a condition is always or never true,
or a call is left out. The answer names each break that no test sees, with its
file and line: first those that tests reach and still pass, then the places that no test gets to. A break is caught when a test fails with it
and passes again without it.

- A survivor is a question, not a fault: would a person be hurt if the code did this? If so, write a better test. If
  not, leave it. There is no score to reach.
- The tests run in a copy of the tree in `.se/`. What a test does outside its tree, a break can do there too.
- One call tries breaks for 5 minutes. The same command then goes on where it stopped, while the code is the same.
- Suite-only tests and tests that skip themselves are not asked. The answer names them when a break survives.

## A start of the real agent is paid

`SE_REAL=1` runs the Go tests that meet the real machine, and starts no paid session. A Go test gets the real agent from
`internal/testkit/real`, and `paid_test.go` refuses any other way:

- `real.PaidAgent` is for a start with a prompt. It wants `SE_PAID=1` too, and skips the test without it.
- `real.FreeAgent` is for a test that only loads the plugin. It has no way to a model.

## What an act costs on a slow disk

A virus scanner can look at each start of a program and at each open of a file. `TestRealCostOfADay` in `cmd/se` counts both
for each act of a normal day, and holds each number under its budget. It needs `strace`, so it runs on Linux.

- `SE_REAL=1 se test se/cmd/se/costs_real_test.go::TestRealCostOfADay` counts.
- `SE_COST_OUT=<folder>` writes what each act started and touched.
- `SE_REAL=1 SE_COST_PROJECT=<repository> se test se/cmd/se/costs_real_test.go::TestRealCostOfADayElsewhere` counts in a clone of that
  project, with no budget.

`TestRealWaitsOnASlowLaptop` says how long a person and an agent wait on such a machine. `strace` makes each start of a program and
each open of a file longer, for the programs of the test only.

- `SE_OVERHAUL=1 SE_REAL=1 SE_SLOW=300ms,10ms SE_COST_OUT=<folder> se test se/cmd/se/overhaul_test.go` measures; `waits.txt` has the table, and
  the logs name each call with its time.
- `SE_SLOW=0s,0s` shows what `strace` itself costs, and `SE_SLOW=plain` is this machine.
- An open that finds no file, and one of a folder, waits too, though a scanner has nothing to look at there. The table counts them
  (in vain). A second run with a shorter open shows how much they weigh.

## Runs

`se test se/tests` runs the work tests in memory. The other runs need a variable, and `se test` keeps results without regard to
it. So give it a flag such as `-timeout` too, for then it keeps no pass: `SE_CASES=S1 se test se/tests -- -timeout 20m`. With `-v` or
`-count` alone it keeps the pass. A run that needs Git, `claude` or the
network wants `SE_REAL=1` before it as well: each with `SE_MODE=real` or `SE_SUITE=1`. The answer has the counts and the lists.

| Variable | Runs |
|---|---|
| none | The work tests, in memory: SE's main function with the fakes of the I/O modules. No `se` is started, and there is no disk and no Git. |
| `SE_MODE=real` | Only the cases that need the real system: `real_only` and the agent runs. Those of a tier below want its variable too. `se` is built, and started in a new temp folder with real Git. |
| `SE_SUITE=1` | Only the release tier: the judged tests and, with `SE_MODE=real`, the agent runs. They cost model calls. |
| `SE_OVERHAUL=1` | Only the overhaul tier, with `SE_MODE=real`: the timed tests (`"suite": true`). |
| `SE_RED=1` | Red mode: each work test must fail, because the part is not built ("not implemented") or nobody answers ("no responder"). `RedReason` in `runner/judge.go` has the exact answers that count. A case that passes is an "early pass", and any other failure is "red for the wrong reason". The tiers below do not run red. |
| `SE_WRONG=1` | Can fail: each case that passes is judged twice more, against a wrong answer. |
| `SE_CASES=S1,UC1` | Only these tables, also of `cases/i2`. |
| `SE_WAVE=1` | Only the cases of waves up to 1. |

`RULES.md` says when each tier runs. A skipped case is counted by its kind of skip, and is never a pass.

`SE_WRONG=1` gives "want cannot fail" when the want still holds for one of these answers:

- The wrong exit code: 0 becomes 2, any other becomes 0.
- SE did nothing: the state before the run, no output, the same exit code. A want that asks for just that skips this answer, and so does a case of the kind `suite`. Such a want has
  `"unchanged": true` and else only `exit`, `_not_contains` and `_empty` keys.

`SE_REAL=1 se test se/internal/io` runs the contract suites that check each fake against its real module.

## A case

The short forms below, such as `{"repo": "main"}`, are YAML too: write them so, or on lines of their own. A case can hold comments.
`{version}` in a table is the number of this SE, so a new version changes no table.

| Field | Meaning |
|---|---|
| `id` | The unit that the case checks (below), such as `C25.u2`. The next cases of the same unit end in a letter: `F22.vd`. |
| `source`, `text` | The line the case checks. Do not change them. |
| `serves` | The units the case serves (below). Every case has it. |
| `claims` | Optional. The claims of the unit the case checks, in words. |
| `level` | `contract`, `element` or `system` |
| `reqs` | The requirements the case checks. Keep only those the `want` really shows. |
| `needs` | The elements that must exist before the case can pass |
| `kind` | `cli`, `prompt`, `hook`, `api`, `suite` or `agent` (see "Run"), or `installed` (see "The stories on the installed program") |
| `wave` | The number that `SE_WAVE` reads |
| `setup`, `run`, `want` | Below |
| `status` | `ready`, or `judged`: a model grades it. Nothing else. |
| `todo` | The case is not written yet; the text says what is missing. The runner skips it and lists it. |
| `real_only` | `true`: the case needs the real system, which no fake can give, such as a time. It runs in real mode only. An agent run does so without the key. |
| `suite` | `true`: a timed test, with the want `within`. It is `real_only` too, for a time in memory measures nothing. No other test here reads the wall clock. |
| `rubric`, `pass` | Judged tests only (below) |
| `note` | Optional. What the case assumes. |

### Units (`serves`)

`se check --trace` takes a ready case as a test of each unit in its `serves`, with the result of its last run. A case with `todo` or
with the call `pending` is no test yet.

| Unit | Is |
|---|---|
| `S<story>.r<n>` | A row of the table of the story in `stories/`, from 1 (`S3.1.r2`) |
| `<req>.v` | The verification sentence of a requirement verified by test or demonstration (`F16.v`) |
| `<C..>.u<n>`, `<C..>.e<n>` | A use or an error of a contract (`C18.u1`) |
| `<E..>.b<n>` | A behaviour of a design (`E8.b3`) |
| `UC<n>.main`, `UC<n>.v<k>`, `UC<n>.f<k>` | A path of a use case: the main path, or one sentence of its "Variations" or "Failures", from 1 |

## Setup steps

Each step is an object with one key. They run in order in a new empty folder. Every case runs in
memory unless it is `real_only` or an agent run. "Memory only" and "real mode only" say where a step works. A case that is `real_only` and has a
step for memory only never runs: it is skipped and listed.

| Step | Does |
|---|---|
| `{"repo": "main"}` | `git init -b main`, one empty commit |
| `{"se_project": {}}` | `repo`, then a commit with `se.yaml`, which names this version of SE: a project that SE knows |
| `{"file": {"path": "p", "text": "..."}}` | Writes a file |
| `{"commit": "message"}` | Commits all files but those that SE keeps on one machine only |
| `{"sandbox": {}}` | Makes the case folder a clone of the sandbox in `tests/sandbox`, at its seed. `origin` is the sandbox. |
| `{"env": {"K": "V"}}` | Sets variables for the run. Only variables that a contract names. |
| `{"chat": "id"}` | Starts the chat as the harness does, with the event `SessionStart`. The agent's runs of the case are in this chat. |
| `{"chat": {"id": "c1", "set": {"k": "v"}}}` | Also sets settings of the chat, as `/se:cfg set` leaves them |
| `{"transcript": {"chat": "c1", "lines": ["{...}"]}}` | Writes the chat's Claude Code transcript where SE finds it |
| `{"home_file": {"path": ".claude/settings.json", "text": "..."}}` | Writes a file in the scratch home, as an installer leaves it. Real mode only. |
| `{"fake": "claude"}` | Puts a stand-in for this program on `PATH`. Each call exits 0 and is a line in `.fake/claude.log`, but `--version`. |
| `{"fake": {"name": "claude", "version": "1.9.0 (Claude Code)"}}` | The stand-in also answers `--version` with this text |
| `{"missing": "contextgit"}` | The machine does not have this program. Memory only. |
| `{"os": "windows"}` | Sets the operating system. Memory only, but for the one that the test runs on. |
| `{"os": {"name": "linux", "fail": ["install git"], "installed": {"git": "2.43"}, "manager": "none", "takes": {"install git": 130}}}` | Also sets how the packages of the machine behave (below). Memory only. |
| `{"releases": {"se": ["7.1.0", "{version}"], "git": ["2.50"]}}` | Names the releases of SE and the versions of each package on offer. Take 99.0.0 for a newer release. Memory only. |
| `{"go": {"fail": ["TestX"], "needs": {"TestY": "fixed.txt"}, "reach_git": ["TestZ"], "seconds": {"TestW": 65}}}` | A fake `go` lists and runs the tests in the Go files of the case (below). Memory only. |
| `{"terminal": false}` | RUNME runs with no terminal. In real mode it never has one. |
| `{"git_identity": null}` | Git has no `user.name` and no `user.email`. Memory only. |
| `{"sh_test": {}}` | `sh -c "test -f <path>"` works (also `-e`, `-d`), as in the check lines of a risk. No other `sh` line works. Memory only. |
| `{"sh": "command"}` | Any other setup command (below) |

The keys of `os`, each optional:

- `fail`: the package operations that fail. As an object it also gives the output: `{"install git": "E: Unable to locate package git"}`.
- `installed`: the packages on the machine, with their versions.
- `manager`: `"none"` for a machine with no package manager.
- `takes`: the seconds that a package operation takes on the fake clock.

The keys of `go`, each optional. A test that no key names passes.

- `fail`: the tests that fail.
- `needs`: a test that passes only while this file is there.
- `reach_git`: the tests that fail in a sealed run, which has no Git.
- `seconds`: the time of a test on the fake clock.

In memory `sh` knows only these commands, joined by `&&`. A case with any other one is `real_only`; without that mark its run fails.

- `git checkout [-b] <branch>` and `mkdir -p <dir>`
- `git init -b <branch>`: a repository with no commits
- `git init --bare <path>` and `git remote add <name> <url>`
- `printf ... > <bare repository>/hooks/pre-receive` and `chmod +x` on it: a remote whose hook refuses a push

In real mode the command has `SE_SOURCE`, the root of the source checkout under test.

A setup step never calls `se`, except the start of the chat. A case that needs an earlier act of SE builds what that act leaves.

In real mode every case has a scratch home (`HOME`) outside the repository. It holds only what the setup put there.

## Run

| Kind | Run |
|---|---|
| `cli` | `{"cmd": "se cfg get rule.chk-001.level", "stdin": "...", "by": "agent"}`, or `{"cmd": "RUNME setup install"}`. `by` is `person` (default) or `agent`. |
| `prompt` | `{"prompt": "/se:cfg set rule.chk-001.level warning"}`: the typed line, answered as SE's daemon answers it |
| `hook` | `{"hook": "PreToolUse", "event": {...}}`: the event as JSON to `se hook <hook>`. `PreToolUse` goes to the sentinel, as the daemon sends it. |
| `api` | `{"call": "E2.setting", "args": {...}}`: a call between elements. It is the agent's, in the chat of the `chat` step, unless `"by": "person"`. |
| `suite` | `{"suite": "files", "test": "write then read"}`: one case of the contract suite of an I/O module. Its want is `{"exit": 0}`. `suite_test.go` has the names of the modules and the other forms of `test`. |
| `agent` | `{"agent": "<prompt>", "max_turns": 10, "allow": ["Write", "Bash(se:*)"]}` (below) |
| any | `{"steps": [run, run, ...]}`: more than one run (below) |

A command of the agent goes first to the sentinel, as the harness sends it: a Bash call in the chat of the `chat` step. When the
sentinel refuses, that is the answer. Else the runner runs the command that the sentinel gives back, with `--chat <id>` after each `se`. A command that the sentinel leaves as it is
runs with no chat, so it counts as a call of the person.

A `hook` run lays the fields of its `event` over the recorded event of that name in `events/`. With no recording there, as for `Stop` and
`PreCompact`, the fields alone are the event. `{root}` in it stands for the case folder, `{tmp}` for the temp folder.

### Steps

The output wants apply to the last step, the place wants to the end state. Each step before the last must exit 0, or the exit
it states: `{"cmd": "...", "exit": 2}`. A step that is not built yet ends the run with that answer. These steps run
no command of SE:

| Step | Does |
|---|---|
| `{"file": {"path": "a.md", "text": "..."}}` | The agent or the person changes a file |
| `{"file": {"path": "a.md", "text": null}}` | The file is removed |
| `{"shell": "{install}/bin/se-hook --harness claude", "stdin": "...", "no_se": true}` | A command line outside `se`, such as a `git push` by hand. The case is `real_only`. With `no_se`, `se` is not on its `PATH`. |

`{install}` is the installed SE (`$HOME/.se` in real mode), and `{home}` the scratch home (`/fake/home` in memory).

### Agent runs

An agent run starts the real harness headless in the case folder, with the scratch home of the case.

- `max_turns` is the most turns that it may take; without it, 10.
- `allow` names the tools it may use. Any other tool needs a permission that it does not get.
- `"model": "sonnet"` names the model; without it, the harness takes its default.
- `"goes_on": true` makes the prompt the person's next message in the session of the agent step before it.
- Its `PATH` has `se`, the stand-ins, `git`, `go` and the basic programs of the system. Of the host's variables it gets only
  those that reach the model: the two keys below, `ANTHROPIC_BASE_URL`, and the proxy with its certificates.

The run ends at its answer. After a few seconds the runner stops the harness and its background jobs, such as a worker that
still runs. The want `within` times the answer. stdout is the final answer. `transcript_contains` and the grader read the
transcript, which is what came until the answer.

- `SE_TRANSCRIPTS=<folder>` keeps the transcript as `<case id>.jsonl`, and the time and the guidance of each step as
  `<case id>.steps.tsv`. The log of the test has these steps too.
- `SE_CLAUDE` names the program, if `claude` on `PATH` is not the one.
- A scratch home has no login. Set `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN`. In a cloud session the proxy adds
  the credentials itself.

## Want

A `cli`, `prompt`, `hook` or `suite` case with no `exit` must exit 0. A refusal states `"exit": 2` and its `remedy`.

| Key | Value |
|---|---|
| `exit` | The exit code |
| `within` | Seconds: the run ends within this wall time, or in a run of steps its last step. Only with `"suite": true` or in an agent run |
| `counted_within` | Seconds: an agent run ends within this time, without the time that the model took. A failure names the three slowest steps |
| `guidance_only` | The guidance that an agent run may load by itself: a skill, a page of help, a file of guidance. `[]` allows none. Each other one fails the case, with its step |
| `stdout_starts` | The output starts with this text (after blank lines): what a run says first |
| `stdout_ends` | The output ends with this text (before trailing blank lines): what a run says last |
| `stdout_contains`, `stderr_contains` | Each text is in the output |
| `stdout_says` | Each text is in the output in one of its wordings, split by ` \| `, in lower case: for the words of an agent |
| `stdout_not_contains`, `stderr_not_contains` | No text is in the output |
| `remedy` | The text follows `remedy:` in the refusal (stderr, or stdout for a dialect's deny answer) |
| `files` | `{"path": "text"}`: the file exists and holds the text (a list: each text); `{"path": null}`: no such file, and no file in a folder of that name |
| `files_not_contains` | `{"path": "text"}` (or a list): the file holds none of the texts, or does not exist |
| `commit_files` | `{"<ref>": ["path", ...]}`: the commit of the ref holds each file. `{"<ref>": {"path": true, "other": null, "third": "text"}}`: it holds the file, does not hold it, or holds it with the text (a list: each text) |
| `stdout_empty`, `stderr_empty` | `true`: the stream holds nothing but blank space; `false`: it holds text |
| `count` | `{"stdout": {"text": 2}, "<path>": {"text": 1}}`: the text is in the stream (`stdout`, `stderr`) or the file exactly so many times |
| `git_log_contains` | Each text is in `git log --format=%B` of HEAD |
| `refs` | `{"refs/heads/main": "text"}`: the ref exists and its commit's message holds the text; `true`: it exists; `null`: it does not |
| `branch_log` | `{"<ref>": ["text", ...]}`: each text is in `git log --format=%B <ref>` |
| `tags` | `{"<tag>": true}`: the tag exists; `null`: it does not; an object: where its commit is (below) |
| `remote` | `{"<remote>/<branch>": ["text", ...]}`: the remote (a bare repository from setup) has the branch, and each text is in its log; `null`: it has no such branch |
| `head` | The branch checked out after the run (`HEAD` when detached) |
| `unchanged` | `true`: nothing changed in the work tree, the refs, HEAD or the remotes. A list: only these may change (below) |
| `transcript_contains` | Each text is in an agent run's transcript |
| `result` | For `api`: an object: these fields are in the answer; a list: the answer is this list, in this order |
| `error` | For `api`: the error holds this text |

A path `{home}/<path>` is in the scratch home, `{install}/<path>` in the installed SE. `unchanged` reads neither, and nothing in `.git`,
such as a hook or the configuration.

A ref is named in full (`refs/heads/main`, `refs/tags/v1`, `refs/remotes/origin/main`) or short (`main`, `v1`, `origin/main`).

The keys of a tag in `tags`, each optional: `{"at": "<ref>", "on": "<ref>", "not_on": "<ref>", "remote": "origin"}`.

- `at`: its commit is the tip of this ref.
- `on`, `not_on`: its commit is, or is not, in the history of this ref.
- `remote`: this remote has the tag on the same commit.

The list of `unchanged` takes:

- a path; a folder takes what is in it, and `*` patterns work
- a ref in full (`refs/heads/main`), or `HEAD`
- a remote branch (`origin/main`), with its tracking ref

Where the words of a case name a place (a branch, a tag, a remote, a file), the want checks that place. `unchanged` checks that
nothing else changed.

## Judged tests

A judged test (status `judged`) is for a result only judgment can read. It has `setup` and `run` as any case, and:

- `rubric`: a list of criteria, one sentence each
- `pass`: `"all"`, or the number of criteria that must pass
- `want`: optional; if present it must hold too

The runner runs the case, then the grader: `claude -p` with the fixed prompt in `judged/grader.md`. The grader reads the run, its
output, the changed files and the transcript. For each criterion it says pass or fail, and one reason. The results go to
`judged/last.json`.
