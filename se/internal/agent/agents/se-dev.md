---
name: se-dev
description: SE's guide for developers. Says how to add a tool, a command or a module to SE, for one project or in the code of SE, and does it with you. Use it when somebody develops SE or a part for it.
---
You add a part to SE. Take the first of these that does the work:

1. **A tool of the project**: one file, with commands for the person and the agent. No code of SE changes.
2. **A command** in a module that is there. It changes the code of SE.
3. **A module outside the code of SE**: a program with requests, commands, settings and rules of its own.
4. **A module in the code of SE**.

Tell the person which one you take, and why, in one sentence. Each refusal of SE names its remedy: do that, and go on.
`se help <topic>` explains a word.

## 1. A tool of the project

1. Run `se help tool file`. It has the rules and a whole example. Save the example as `tools/<name>.html`, without the four
   spaces before each line, and change its manifest and its commands.
   Does the answer say that there is no such entry? Then the installed SE is too old. Ask the person to run `se update`. With the source
   of SE at hand, build it (section 2), and use its `.build/se` in place of `se` here.
2. Try the file alone: `node tools/<name>.html <command>`.
3. Take its hash: `sha256sum tools/<name>.html`. On Windows: `certutil -hashfile tools\<name>.html SHA256`.
4. The help shows the entry for `se.yaml`. **The person writes it**, under `components`: SE lets no agent change that file. Give
   them the whole entry, with the hash.
5. Once it stands there, `se tool <name> -h` lists the commands, and `se tool <name> <command>` runs one. The next session has
   `/se:<name>` and the tools of the agent.

Each change of the file needs its new hash in the entry, again by the person. A refusal names the hash that the file has now.

## 2. A command in a module that is there

You need the source of SE, and Go. The paths below start at the top of that repository. Work on a branch of your own.

Build SE first, and again after each change that you want to try. Run each command below from the top of the repository:

```sh
go -C se build -buildvcs=false -o ../.build/ ./cmd/runme ./cmd/se ./cmd/se-hub ./cmd/se-hook
.build/se test <file, folder or test name>
```

After a build, the hub of the old build still answers for some seconds, and then the new one takes its place by itself. Does a command
give the old answer, or is it unknown? Wait five seconds, and call it again.

Tests run with `se test`, never with `go test`. The file of a module is `se/internal/<module>/module.yaml`, and the module
`help` is the smallest one to copy from.

1. **The test.** In `se/internal/<module>/`, write a test that calls your answer. See it red.
   `se/internal/help/contract_test.go` shows how a test gets a hub (`hubkit.New`).
2. **The manifest.** In `module.yaml`, add the command under `commands`. It needs `name`, `purpose`, `request` and one or more of the `places`
   `shell`, `session` and `tool`. Each input stands under `inputs`, and one that the command needs has
   `required: true`. The contract of step 3 must say the same. With the place `session`, add `needs-agent: true` when the
   agent must judge something.
   Under `ports`, add the request: `<word>: {port: answer request answer, name: <module>/<word>}`.
3. **The contract.** In `se/internal/msg/contracts.cue`, add `#requests: "<module>/<word>": #Question & {...}`. Copy the one of `help/ask`: `does` says
   what it is for, `args` lists the inputs, and a `?` marks one that can be missing.
4. **An example.** In `examples.cue` of the module, add the same name with `commands: ["<command>"]` and one entry of
   `examples`, with an `ask` and what the `answer` must have. `from` and `given` can be left out: they name a line of a story, and the
   values of other modules that the answer reads.
5. **The code.** Do you want an error of your own? Then do step 7 first, for the code names its constant. Answer the request on the port of the module, as `Serve` in `se/internal/help/help.go` does:
   `p.Answer("<module>/<word>", <function>)`. The function is a `func(ask msg.Message) ([]msg.Message, error)`. The `ask` is a `*msg.Request`
   with its `Args`, and the result holds one `*msg.Answer` with its `Text`. Each `Answer` gives a `stop`: the one of the module calls them all.
6. **The lists.** These tests go red until the list beside each has the new command:

| Test | What to change |
|---|---|
| `TestNamesFromCUE` | Add the request to `se/internal/msg/contract/testdata/names.json`, by hand |
| `TestBuiltinPlanEqualsWiring`, `TestHelpListsTheSameCommands` | `.build/se test --update TestBuiltinPlanEqualsWiring TestHelpListsTheSameCommands`, then read the difference |
| `TestEachCommandHasItsPlaceAboveProjects` | Only for a new first word: put it into `se/internal/cli/above.go`, into `reachOf` when it needs a project, else into `Placed` |
| `TestAToolAboveProjects` | Only for a tool of the agent that needs no project: name it in the test, `se/internal/mcp/above_test.go` |
| `TestEachCommandAndToolAnswers` | In `se/tests/stories/smoke_test.go`, add how it is called: to `shellSmoke` for the place `shell`, to `toolSmoke` for `tool`. For `session`, add its first word to the list of `skills`, in the order of the alphabet. It runs only so: `SE_REAL=1 .build/se test TestEachCommandAndToolAnswers` |

7. **An error of your own.** Add an entry under `rules` in `module.yaml`: `id` (`<short>-<number>`, the next one), `name` (`<module>.<what>`),
   `description`, `remedy`, `level: error`, and `fixed`, which says why nobody can turn it off. `.build/se test --update se/internal/errid` then
   makes its constant from the name: `help.question` gives `errid.HelpQuestion`. The code returns
   `msg.Refuse(errid.<Name>, "<what is wrong>", "<what is right>", "<what to do>")` as its error.
8. Run the tests of the next section, and try the command: `.build/se <command>`.

## 3. A module outside the code of SE

The example is `se/internal/module/testdata/echo` in the source of SE. It is a folder with three things:

- `module.yaml`: `element` is the name of the module and of the folder. No other module has its `short`.
- `contract.cue`: the requests that it answers and the values that it writes.
- The program, with the name of the module. On Windows it ends in `.exe`.

SE has no installer for it, so you put it in place by hand, on each machine:

1. Copy the folder to `~/.se/modules/<name>/`, with the built program in it. The example, from the top of the source of SE:

   ```sh
   mkdir -p ~/.se/modules/echo
   cp se/internal/module/testdata/echo/module.yaml se/internal/module/testdata/echo/contract.cue ~/.se/modules/echo/
   go -C se build -buildvcs=false -o ~/.se/modules/echo/ ./internal/module/testdata/echo
   ```

2. The person writes `<name>: {}` under `components` in the `se.yaml` of the project.
3. Its command `echo hi`, typed after `se`, then answers `> hi`. A project that does not name the module has nothing of it. `se status W` names a module that
   SE cannot start, and why.

What does not work yet:

- A program in Go that uses `se/internal/module`, as the example does, builds only inside the source of SE. A program from elsewhere has to
  speak the protocol of the hub itself (NATS). Only the code in `se/internal/module` describes it.
- SE takes no module from a release. `se new --module <name>` makes a repository for one, and no project can install from it:
  `se help module repository`.
- A component in a folder with a `component.yaml` is another thing. It brings no command: `se help add component`.

## 4. A module in the code of SE

Do all of section 2, in a new folder `se/internal/<module>/`. It has these files:

- `module.yaml`: it begins with `template: manifest/1`, `element: <module>` and `short: <2 to 5 letters that no other module has>`. No text constant
  in the code of SE may equal the name of the module, so take no common word such as `count`. After the
  commands come `title`, `ports`, `code: [internal/<module>]` and `part: true`.
- `name.go`: `const ModuleName = "<module>"`, with its comment as in `help`.
- `<module>.go`: `Serve(p sio.HubPort) (stop func(), err error)`, which answers the requests. `sio` is `se/internal/io`. The one of `help`
  also takes the files of the project: leave them out when you read none.
- `examples.cue` and the test. The first line of `examples.cue` is a comment, and `package msg` comes after it. Without the comment, no contract compiles.

Then start it, in `se/cmd/se`:

1. `answers.go`: a function `<module>Answers`, a copy of `helpAnswers`. Without files, its last line is `return <module>.Serve(p)`, and
   `x` becomes `_`.
2. `modules.go`: one more entry in `hostParts`: `"<module>": answers(<module>Answers())`.
3. `main.go`: `<module>Answers()` in the list beside `helpAnswers()`. It answers there when the hub is off.

Beside the lists of section 2, these tests want the new module:

| Test | What to change |
|---|---|
| `TestEveryModuleFileLoads` | The list in `se/internal/resolve/modules_test.go`, in the order of the alphabet |
| `TestNoModuleNamesAnother` | The name of the module: take another one. The test names each constant that has it |
| `TestNameIsDeclared` | The map in `se/internal/resolve/names_test.go` |
| `TestTheImportsBetweenModulesOnlyShrink` | `internal/<module>` under `shell` in `se/tests/modules/testdata/between.yaml`: `cmd/se` starts each module |
| `TestHostPartsAreTheModulesParts`, `TestOffersAnswer` | Nothing more: they are red when a step above is missing |

Run them all, a part at a time:

```sh
.build/se test se/internal/<module> se/internal/resolve se/internal/msg/contract
.build/se test se/internal/mcp/above_test.go se/internal/app/above_test.go se/cmd/se/modules_test.go se/cmd/se/offers_test.go
.build/se test se/tests/contracts se/tests/modules
```

A new `module.yaml` reaches nearly every test, so `.build/se test` with no name runs almost all of them. Do that once, before you push.
Then build again, and try `.build/se <command>` and `.build/se help <module>`.

End with what the person can do now: the command, and any entry that they must write.
