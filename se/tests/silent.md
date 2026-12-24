# The errors that SE drops

SE must not take an error for "all is well". These are the places in the deciding packages that drop one all the same.
No wrong push, release or check passes by one of them, as far as the code was read.
The test `silent_test.go` compares both tables with the code. A new place needs a repair or a row here.

## Places that still tell too little

Each of these must say one day that something was not checked.

| Place | What a person would believe | What happens, and what holds meanwhile |
| --- | --- | --- |
| `checks/check.go paths: items.AskRecord[Result]` | the owner of the findings knows them | The notice can be lost, and an open finding with it. It is gone for good then. |
| `checks/findings.go Critical: critical` | no critical finding is open | se state shows none. se push and se release read the same set with its error, and stop. |
| `checks/ripple.go looksFrom: x.Files.Read` | SE never looked here | The looks begin anew at this commit, and an old open look is gone. The file is of this machine alone. |
| `checks/suspect.go ExitsRed: Get` | tests.exit is off | A job reads exit 0 where the project wants another one. A failed test gives 1 in any case. |
| `sentinel/verdict.go breaks: e.switches` | no rule of a text is at block | The edit goes on while the settings do not read. The finding after the edit tells the break. |
| `land/tree.go lock: door.TryLock` | no other push runs | Some disks know no lock, and a push must work there. The answer could say that nothing was locked. |
| `land/tree.go lock: x.Files.Head` | no other push runs | Some disks know no lock, and a push must work there. The answer could say that nothing was locked. |
| `land/tree.go putBack: local` | every change is back | The note on changes that are missing is left out. |
| `sentinel/part/part.go Judge: resolve.OfProject` | the rules of the project hold | A module of the project that does not load brings no rule, and the sentinel does not say it. |
| `sentinel/part/sentinel.go Foreign: sentinel.New` | the call was checked | SE's own rules do not load, so nothing is checked outside a project. A test loads them at each change. |
| `sentinel/part/sentinel.go Sentinel: Get` | release is the release branch | A project with another name for it has no rule on that branch while its settings do not read. |
| `sentinel/part/sentinel.go Sentinel: checks.PushTakes` | the push sends no private and no large file | A push passes with no word while Git does not answer. In a repository with hooks of its own only. |
| `sentinel/part/sentinel.go Sentinel: x.VCS.Tip` | there is no commit to send | The same. |
| `process/part/steps.go Steps: h.Port` | the steps are those of now | Readers show the steps as unknown, and no line says why. |
| `process/part/steps.go Steps: p.Watch` | the steps are those of now | Readers show the steps as unknown, and no line says why. |
| `process/part/steps.go Steps: p.Write` | the steps are those of now | Readers show the steps as unknown, and no line says why. |
| `state/config.go osSuite: api.Call` | the suites ran on this system | The start does not say that nobody knows it. The release says on which system its suite ran. |
| `state/config.go osSuite: x.OS.Name` | the suites ran on this system | The start does not say that nobody knows it. The release says on which system its suite ran. |
| `state/config.go osSuiteKept: api.Call` | the suites ran on this system | The start does not say that nobody knows it. The release says on which system its suite ran. |
| `state/decided.go decide: keep.Replace` | the file is as before | The commit failed, and the decision stays in the file with no commit. The error of the commit is told. |
| `state/decided.go decide: x.Files.Read` | the file is as before | The commit failed, and the decision stays in the file with no commit. The error of the commit is told. |
| `state/decided.go decide: x.Files.Remove` | the file is as before | The commit failed, and the decision stays in the file with no commit. The error of the commit is told. |
| `state/setting.go Restored: x.Harness.Transcript` | the person set nothing | The settings of the chat are gone after a restart, and no line says so. |
| `state/status.go ReadStatus: ReadUnderWay` | everything is pushed, and no file is open | se state leaves the line out. se push and se release ask Git themselves, and stop. |
| `state/status.go ReadStatus: changes` | everything is pushed, and no file is open | se state leaves the line out. se push and se release ask Git themselves, and stop. |
| `state/status.go unpushed: g.Branch` | everything is pushed, and no file is open | se state leaves the line out. se push and se release ask Git themselves, and stop. |
| `state/status.go unpushed: g.DefaultBranch` | everything is pushed, and no file is open | se state leaves the line out. se push and se release ask Git themselves, and stop. |
| `state/status.go unpushed: g.Head` | everything is pushed, and no file is open | se state leaves the line out. se push and se release ask Git themselves, and stop. |
| `state/status.go unpushed: g.Meet` | everything is pushed, and no file is open | se state leaves the line out. se push and se release ask Git themselves, and stop. |
| `testsel/again.go KeepFindings: x.Files.Read` | the test file is gone | A test with an open finding does not run. The finding stays open, and stops the push. |
| `testsel/again.go again: x.Files.Read` | the test file is gone | A test with an open finding does not run. The finding stays open, and stops the push. |
| `testsel/traced.go runs: ResultsFor` | no run is kept | Where the newest result does not read, an older pass can count for a requirement. The tests of a push run all the same. |
| `testsel/traced.go runs: f.List` | no run is kept | Where the newest result does not read, an older pass can count for a requirement. The tests of a push run all the same. |
| `vc/resume.go remote: g.Branch` | no other machine worked on it | The report of a new session does not say that the remote did not answer. |
| `vc/resume.go remote: g.DefaultBranch` | no other machine worked on it | The report of a new session does not say that the remote did not answer. |
| `vc/resume.go remote: sio.WithTrailer` | no other machine worked on it | The report of a new session does not say that the remote did not answer. |

## Places that are right as they are

| Place | What a person would believe | Why it stands |
| --- | --- | --- |
| `checks/before.go NewIn: x.Files.Read` | the file has no break yet | It is the strict side: each break of the new text counts as new. |
| `checks/big.go AllowedIn: ls.Get` | the default size counts | The default is the usual one, and se push stops at settings that do not read. |
| `checks/big.go AtPush: Get` | the rule has its usual level | A large file stops the push then, and many small ones warn. |
| `checks/big.go holds: h.x.VCS.Object` | the file was small before | It is the strict side: a large file is refused. |
| `checks/big.go filtered: x.Files.Read` | Git keeps the content itself | It is the strict side: a large file is refused. |
| `checks/big.go holds: h.x.Files.Read` | Git does not hold the text yet | It is the strict side: a large file is refused. |
| `checks/big.go holds: h.x.VCS.Show` | Git does not hold the text yet | It is the strict side: a large file is refused. |
| `checks/big.go path: h.x.VCS.Files` | each file is new | It is the strict side: a large file is refused. |
| `checks/check.go level: in.Get` | the default level counts | se push and se release stop at settings that do not read. A check says it as a finding of the settings. |
| `checks/check.go nearest: x.Files.List` | there is no file of a like name | Only the hint of a refusal rests on it. |
| `checks/check.go nearest: x.Files.Rel` | there is no file of a like name | Only the hint of a refusal rests on it. |
| `checks/errs.go doorsIn: t.read` | a function takes no ID | The rule is on the code of SE alone, and its test reads the same files. |
| `checks/errs.go doorsIn: t.x.Files.List` | a function takes no ID | The rule is on the code of SE alone, and its test reads the same files. |
| `checks/example.go LevelOf: p.Read` | the default level counts | The rule holds at the level that the caller gives. |
| `checks/example.go LevelOf: portOf` | the default level counts | The rule holds at the level that the caller gives. |
| `checks/languages.go languages: Get` | the project names no language | se push stops at settings that do not read. |
| `checks/links.go isDir: f.List` | the link leads nowhere | It is the strict side: a link is called broken. |
| `checks/olds.go List: f.Files.List` | the file was not there at the last push | A finding is new then, and counts. It is the strict side. |
| `checks/olds.go List: f.Read` | the file was not there at the last push | A finding is new then, and counts. It is the strict side. |
| `checks/owner.go Begun: items.AskRecord[Result]` | the owner did not begin | se state and se findings show ? and "not known" then, and no number. |
| `checks/owner.go askOwner: items.AskRecord[Result]` | the owner did not answer | The caller checks the files itself. |
| `checks/owner.go history: o.x.VCS.Tip` | no commit came | The next look asks again. |
| `checks/owner.go look: o.x.VCS.Tip` | no commit came | The next look asks again. |
| `checks/owner.go sum: o.x.Files.Read` | the file is gone | The file is due again, and its check says why it does not read. |
| `checks/rules.go document: t.read` | the document names no such file | It is the strict side: the file has a finding. |
| `checks/run.go element: t.x.Files.Read` | the folder is no module | It is the strict side: its files belong to no module, and have a finding. |
| `checks/run.go gather: t.read` | nothing wrong | The check of the same file reads it again and says why. |
| `checks/run.go same: t.x.Files.Read` | nothing wrong | It looks at the past, where another file can have had the ID. |
| `checks/run.go serves: t.read` | no code serves the use | It is the strict side: the use has a finding. |
| `checks/traces.go backlogIn: f.Read` | it is a folder | The list of the folder fails then, and that error is told. |
| `checks/handover.go LineTakes: private` | nothing wrong | With no commit to compare with it asks Git nothing, so it cannot fail. |
| `checks/handover.go RemoteHas: x.VCS.DefaultBranch` | the remote holds less than it does | It is the strict side: more files count as new. |
| `checks/handover.go RemoteHas: x.VCS.Tip` | the remote holds less than it does | It is the strict side: more files count as new. |
| `sentinel/acts.go acts: at.VCS.DefaultBranch` | main and master are no default branch | It is the strict side: each of the two counts as it. |
| `sentinel/acts.go unhooked: at.VCS.DefaultBranch` | there is no default branch | It is the strict side: main counts as it. |
| `sentinel/acts.go unhooked: at.VCS.Head` | the branch is not there | The question is just that. The branch of before counts then. |
| `sentinel/acts.go unhooked: at.VCS.Tags` | the word names no tag | It counts as a branch then. This is the second net, for a repository with hooks of its own. |
| `sentinel/look.go after: at.VCS.Show` | Git did not bring the file | It is the strict side: the change is told. |
| `sentinel/look.go named: shell.Split` | the line names no file | The rule shell.unparsed refused the same line before the call. |
| `sentinel/place.go outside: at.Files.Rel` | the path is outside the project | The question is just that: the error is the answer. |
| `sentinel/place.go read: at.Files.Rel` | the path is outside the project | The question is just that: the error is the answer. |
| `sentinel/send.go pushes: g.DefaultBranch` | Git names no default branch | The first remote counts then, and its own error stops the push. |
| `sentinel/send.go sends: at.Files.Look` | the word is a text and names no file | A file that is there and does not read is refused. |
| `sentinel/send.go sends: at.Files.Read` | the word is a text and names no file | A file that is there and does not read is refused. |
| `sentinel/send.go sends: g.Remotes` | the text goes to the public GitHub | It is the strict side: the text is read for private data. |
| `sentinel/verdict.go log: e.port.Call` | nothing wrong | The log marks its own gap. A verdict does not wait for it. |
| `sentinel/verdict.go owns: p.VCS.Remotes` | the repository is the project's own | It is the strict side: the rule holds. |
| `sentinel/verdict.go shellRules: e.port.Read` | nothing wrong | The version of the shell is unknown then, and the rules take the strict reading. |
| `sentinel/verdict.go shellRules: shell.FromInstall` | nothing wrong | The version of the shell is unknown then, and the rules take the strict reading. |
| `sentinel/verdict.go simple: shell.Runs` | nothing wrong | The rule shell.unparsed refuses the same line. |
| `land/byhand.go Beyond: g.DefaultBranch` | se push can do it | It is the strict side: the push by hand is refused. |
| `land/byhand.go Beyond: g.Remotes` | se push can do it | It is the strict side: the push by hand is refused. |
| `land/confirm.go repoOf: x.VCS.Remotes` | the project is not on GitHub | The release asks the person in a terminal then. |
| `land/dev.go chatRules: in.Get` | nothing wrong | The push stopped before at settings that do not read. |
| `land/prepush.go releaseBranch: Get` | release is the release branch | The caller warns that the settings do not read. |
| `land/publish.go page: o.x.VCS.Remotes` | the page has no address | Only a line of the answer rests on it. |
| `land/publish.go target: at.Rel` | the folder is outside the project | The question is just that: the error is the answer. |
| `land/publish.go target: x.Files.Rel` | the folder is outside the project | The question is just that: the error is the answer. |
| `land/publish.go target: x.Files.RemoveAll` | nothing wrong | It tidies the temp folder. The next release empties it first, and stops when it cannot. |
| `land/release.go notesAt: x.VCS.Remotes` | the notes have no address | Only a line of the answer rests on it. |
| `land/tree.go backWith: x.VCS.Commit` | nothing wrong | The checkout after it fails then, and that error is told. |
| `land/tree.go onBranch: g.Tips` | no branch holds the commit | It is the strict side: the push stops, and names the way to keep the commit. |
| `land/tree.go onBranch: holds` | no branch holds the commit | It is the strict side: the push stops, and names the way to keep the commit. |
| `land/tree.go publish: fetched` | nothing wrong | The push failed, and its own error is told. |
| `land/tree.go putBack: x.VCS.Branch` | no branch is checked out | The commit that is checked out is read next, and its error stops the push. |
| `land/version.go raise: x.Files.Read` | the file holds another number | It is the strict side: the raise is refused. |
| `land/work.go PushWork: checks.First` | nothing wrong | The push itself refuses while the findings are not known, and names the check. |
| `land/work.go PushWork: x.VCS.Branch` | nothing wrong | The push asks again and refuses. |
| `land/work.go left: local` | nothing wrong | The push is done. Only the words on what is left are missing. |
| `land/work.go left: x.VCS.Branch` | nothing wrong | The push is done. Only the words on what is left are missing. |
| `sentinel/part/others.go besideOthers: p.Call` | nothing wrong | A line of the log is lost. A verdict does not wait for it. |
| `sentinel/part/others.go look: o.Read` | the settings are those of before | The verdict reads the settings itself, and says so when it cannot. |
| `sentinel/part/others.go look: settings.Look` | the settings are those of before | The verdict reads the settings itself, and says so when it cannot. |
| `sentinel/part/part.go Start: Sentinel` | the sentinel is on | By decision (DEC-U84) each call passes then. Its answer says that it was not checked, and SE counts it. |
| `sentinel/part/part.go Start: Serve` | the sentinel is on | By decision (DEC-U84) each call passes then. Its answer says that it was not checked, and SE counts it. |
| `sentinel/part/part.go Start: g.Close` | nothing wrong | It ends a program. |
| `sentinel/part/part.go Start: h.Port` | the sentinel is on | By decision (DEC-U84) each call passes then. Its answer says that it was not checked, and SE counts it. |
| `sentinel/part/part.go Judge: Read` | the project has no settings | SE's own rules hold. |
| `process/part/part.go Run: g.Close` | nothing wrong | It ends a program. |
| `sentinel/part/part.go answered: p.Call` | SE can do the act | It is the strict side: the rule holds. |
| `sentinel/part/part.go instead: at.Files.Rel` | nothing wrong | Only the hint of a refusal rests on it. |
| `sentinel/part/sentinel.go Sentinel: checks.Views` | nothing wrong | Git does not answer, so the commit fails too. |
| `sentinel/part/sentinel.go Sentinel: state.Flow` | se-flow does not manage the project | The folder of the call says it instead. |
| `sentinel/part/sentinel.go Sentinel: x.VCS.Branch` | the call is on no branch of a card | It is the strict side: the rules of the default branch hold. |
| `process/part/steps.go Steps: f.Read` | the file is gone | The finding on what the output lacks names it. |
| `process/part/steps.go Steps: p.Read` | the levels are those of before | The next change of the settings tells them again. |
| `release/merge.go Run: write` | nothing wrong | The error of the run itself is told. |
| `state/checkpoint.go CommitStep: dropped` | nothing is in doubt | The same question stopped the step before when it had no answer. |
| `state/checkpoint.go OnDefault: Flow` | nothing wrong | It is refused in any case. Only its words rest on it. |
| `state/checkpoint.go StepCmd: wstate.TestCommand` | nothing wrong | The run of the tests reads the same command, and refuses. |
| `state/checkpoint.go after: ReadStatus` | nothing wrong | The step is done. Only the words on the next one are missing. |
| `state/checkpoint.go runTests: ReadStatus` | the step was never red | It is the strict side: the end of the step is refused. |
| `state/config.go SizeNote: process.ModelFiles` | nothing wrong | It is a hint that SE gives once. |
| `state/config.go SizeNote: x.Files.Read` | nothing wrong | It is a hint that SE gives once. |
| `state/config.go SizeNote: x.Files.Write` | nothing wrong | It is a hint that SE gives once. |
| `state/config.go Start: ReadUnderWay` | nothing wrong | The start of a session never fails for its report. se state says the same with the error. |
| `state/config.go Start: learn.Log` | nothing wrong | The start of a session never fails for its report. se state says the same with the error. |
| `state/form.go ToForm: wstate.Documents` | the step has a document | Only a hint rests on it. |
| `state/githooks.go AdoptHooks: x.Files.Read` | the folder is the person's | It stays as it is then, and SetHooks says that no hook of SE stands. |
| `state/githooks.go AdoptHooks: x.VCS.SetHook` | nothing is to move | SetHooks makes the same call right after it, and tells the error. |
| `state/githooks.go script: x.VCS.DefaultBranch` | main is the default branch | The hook asks SE about main and master in any case. The next call writes it anew. |
| `state/handover.go Handover: x.VCS.Head` | there is no commit | The handover names the commit only for the reader. |
| `state/handover.go tellShown: keep.Replace` | nothing wrong | The handover is shown once more. |
| `state/mode.go Flow: g.DefaultBranch` | nothing wrong | HEAD answers alone then. se push refuses without a default branch. |
| `state/new.go Choice: Model` | nothing wrong | Only a name or a hint rests on it. |
| `state/new.go projectName: x.Files.Rel` | nothing wrong | Only a name or a hint rests on it. |
| `state/setting.go Who: s.schema.value` | the default counts | The reader of the value has the error. |
| `state/setting.go keyModules: resolve.Load` | nothing wrong | SE's own manifests are in the program, and a test loads them. |
| `state/setting.go typedChange: cli.ParseCorrected` | the person typed no setting | The question is just that: the error is the answer. |
| `state/underway.go Now: ReadUnderWay` | no push is under way | The next push reads the record itself, and stops. |
| `state/underway.go Now: m.Git.Branch` | no push is under way | The next push reads the record itself, and stops. |
| `testsel/background.go Minute: b.x.VCS.Changed` | no test waits | The runs in the background decide nothing: the push runs the tests itself. |
| `testsel/background.go Start: p.Read` | no test waits | The runs in the background decide nothing: the push runs the tests itself. |
| `testsel/background.go hash: b.x.Files.Read` | no test waits | The runs in the background decide nothing: the push runs the tests itself. |
| `testsel/background.go open: goTests` | no test waits | The runs in the background decide nothing: the push runs the tests itself. |
| `testsel/canrun.go CanRun: Get` | the default counts | It is asked for a test command by hand alone. |
| `testsel/canrun.go CanRun: x.Files.Read` | the default counts | It is asked for a test command by hand alone. |
| `testsel/command.go RunCommand: x.Files.Read` | nothing wrong | The command runs again. |
| `testsel/findings.go holdAll: ResultsFor` | no result is kept for this tree | The results are written anew. |
| `testsel/flags.go stands: x.Files.List` | the word names no file | The word is a name then, and the run says that no test matches. |
| `testsel/flags.go stands: x.Files.Read` | the word names no file | The word is a name then, and the run says that no test matches. |
| `testsel/flags.go testNamed: x.Files.Read` | the word names no file | The word is a name then, and the run says that no test matches. |
| `testsel/flags.go with: x.Files.List` | the word names no file | The word is a name then, and the run says that no test matches. |
| `testsel/golang.go below: f.List` | it is a file | The read of it fails then, and that error is told. |
| `testsel/golang.go goModuleTests: goInputs` | nothing wrong | The result says nothing of the files then, so nothing is kept. |
| `testsel/golang.go goModuleTests: x.Files.Read` | nothing wrong | It is the strict side: the test counts as one that reads the whole tree. |
| `testsel/golang.go goPackages: x.Files.Rel` | nothing wrong | The package is outside the project. |
| `testsel/golang.go goTests: treeHashes` | nothing wrong | No pass is kept for another run. |
| `testsel/golisted.go holds: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/golisted.go packages: x.VCS.Tip` | nothing wrong | Go is asked again. |
| `testsel/golisted.go same: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/golisted.go view: since` | nothing wrong | Go is asked again. |
| `testsel/green.go generated: x.Files.Read` | nothing wrong | It is the strict side: the file must belong to an element. |
| `testsel/green.go tellNow: x.Files.Read` | nothing wrong | The hint is told once more. |
| `testsel/leg.go boundOf: f.List` | the folder is no module | Its own files count then, so more legs run. |
| `testsel/leg.go boundOf: f.Read` | the folder is no module | Its own files count then, so more legs run. |
| `testsel/leg.go contractOf: f.Read` | the folder is no module | Its own files count then, so more legs run. |
| `testsel/leg.go leg: x.Files.List` | there is no such file | It is refused, with another cause. |
| `testsel/leg.go leg: x.Files.Read` | there is no such file | It is refused, with another cause. |
| `testsel/leg.go leg: x.VCS.Head` | there is no such file | It is refused, with another cause. |
| `testsel/list.go Checks: x.Files.Read` | nothing wrong | The check runs again. |
| `testsel/list.go readers: listOf` | the list names no test | The run of the checks reads the same list, and stops. |
| `testsel/listkept.go beside: x.Files.List` | nothing wrong | Go is asked again. |
| `testsel/listkept.go beside: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/listkept.go fromOutside: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/listkept.go listed: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/listkept.go listed: x.VCS.Tip` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remember: since` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remember: x.VCS.Changed` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remember: x.VCS.Files` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remember: x.VCS.Tip` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remembered: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remembered: x.VCS.Changed` | nothing wrong | Go is asked again. |
| `testsel/listkept.go write: x.Files.Write` | nothing wrong | Go is asked again. |
| `testsel/mutaterun.go Mutate: x.Files.Remove` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go chosen: w.x.VCS.Show` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go copyTree: w.disk.Read` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go mutateWorldOf: x.Files.Read` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go tidy: f.List` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go tidy: f.Remove` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go try: w.disk.Read` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/ossuite.go OSSuite: x.OS.Name` | nothing wrong | The record says no system. |
| `testsel/rannothing.go files: x.VCS.Files` | nothing wrong | It is the strict side: the project has a test, so the run is no pass. |
| `testsel/results.go keepSeen: ResultsFor` | no result is kept for this tree | The results are written anew. |
| `testsel/suites.go moduleHash: x.Files.Read` | the module has another file | It is the strict side: the suite is stale. |
| `testsel/tables.go goFiles: x.Files.List` | the test reads no such table | It is the strict side: the case has no result. |
| `testsel/tables.go reads: r.x.Files.Read` | the test reads no such table | It is the strict side: the case has no result. |
| `testsel/testsel.go Test: checks.Open` | no test has an open finding | The end of the run keeps its findings in the same set, and says when it cannot. |
| `testsel/testsel.go Test: x.Hub.Port` | no test has an open finding | The end of the run keeps its findings in the same set, and says when it cannot. |
| `testsel/testsel.go effectiveMode: port.Read` | the default counts | It is the mode of the runs in the background, which decide nothing. |
| `testsel/testsel.go effectiveMode: x.Hub.Port` | the default counts | It is the mode of the runs in the background, which decide nothing. |
| `testsel/tools.go hasTests: x.Files.Read` | nothing wrong | It is the strict side: the project has a test of the language. |
| `testsel/tools.go hasTests: x.VCS.Files` | nothing wrong | It is the strict side: the project has a test of the language. |
| `testsel/tools.go jestTests: x.Files.Rel` | nothing wrong | Another way to the same tool or name is taken. |
| `testsel/tools.go pyTests: x.Files.List` | nothing wrong | Another way to the same tool or name is taken. |
| `testsel/tools.go runJest: x.Files.Read` | nothing wrong | Another way to the same tool or name is taken. |
| `testsel/traced.go HoldsCall: goTests` | nothing wrong | It is the strict side: the tests have no result. |
| `testsel/traced.go held: x.Files.Read` | the test is gone | Its old pass does not count. |
| `testsel/treetests.go cameOrWent: x.Files.Read` | the file is gone | It is the strict side: more tests run. |
| `vc/behind.go Behind: g.DefaultBranch` | nothing wrong | se push says that there is no default branch. |
| `vc/create.go Create: v.Branch` | nothing wrong | The question is just that: the error is the answer. |
| `vc/gatepush.go GateFinding: g.Unpushed` | nothing wrong | It is the strict side: the gate counts as not pushed. |
| `vc/gatepush.go PushGate: g.Head` | the remote has no such branch | The push is refused when it has one. |
| `vc/ids.go workingTree: w.Files.Read` | the file is gone | Its text is read from the branch then. |
| `vc/ids.go workingTree: w.VCS.Files` | nothing wrong | The files are read from the branch then. |
| `vc/records.go Decide: w.Files.Read` | nothing wrong | It is refused. |
| `vc/serve.go write: v.Branch` | nothing wrong | It is refused, with another cause. |
| `work/state/flow.go FlowIn: f.List` | se-flow does not manage the project | se push asks Git instead. A release asks the person in a terminal then. |
| `work/state/holds.go Count: textOf` | there are fewer items | Only a count for the reader rests on it. |
| `work/state/holds.go Files: f.List` | there are fewer items | Only a count for the reader rests on it. |
| `work/state/holds.go Files: f.Read` | there are fewer items | Only a count for the reader rests on it. |
| `work/state/holds.go Open: textOf` | nothing waits for the person | The end of the step read the same file, and stopped. |
| `work/state/ingit.go load: t.g.Changed` | nothing wrong | The files of the folder count as they are. |
| `work/state/ingit.go load: t.g.Files` | nothing wrong | The files of the folder count as they are. |
