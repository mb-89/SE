# The errors that SE drops

SE must not take an error for "all is well". These are the places in the deciding packages that drop one all the same, each with
the reason why it stands. No wrong push, release or check passes by one of them, as far as the code was read.
The test `silent_test.go` compares the table with the code. A new place needs a repair or a row here.

| Place | What a person would believe | Why it stands |
| --- | --- | --- |
| `checks/ahead.go ahead: t.x.Files.Read` | it was not read ahead | The check of the file reads it in its turn, and tells the error. |
| `checks/before.go NewIn: x.Files.Read` | the file has no break yet | It is the strict side: each break of the new text counts as new. |
| `checks/big.go AllowedIn: ls.Get, 2 times` | the default size counts | The default is the usual one, and se push stops at settings that do not read. |
| `checks/big.go AtPush: Get` | the rule has its usual level | A large file stops the push then, and many small ones warn. |
| `checks/big.go filtered: x.Files.Read` | Git keeps the content itself | It is the strict side: a large file is refused. |
| `checks/big.go holds: h.x.Files.Look` | Git does not hold the text yet | It is the strict side: a large file is refused. |
| `checks/big.go holds: h.x.Files.Read` | Git does not hold the text yet | It is the strict side: a large file is refused. |
| `checks/big.go holds: h.x.VCS.Object` | Git does not hold the text yet | It is the strict side: a large file is refused. |
| `checks/big.go holds: h.x.VCS.Show` | Git does not hold the text yet | It is the strict side: a large file is refused. |
| `checks/big.go path: h.x.VCS.Files` | each file is new | It is the strict side: a large file is refused. |
| `checks/check.go Check: x.Files.Read` | the file is there | The check of the file says why it does not read. |
| `checks/check.go exists: f.Read` | the file is there | It is the strict side: it is checked, and the check says why it does not read. |
| `checks/check.go gone: x.Files.Read` | the file is there | It is the strict side: its findings stay open. |
| `checks/check.go Late: Open` | what the look found is told | It was open a moment before. |
| `checks/check.go level: in.Get` | the default level counts | se push and se release stop at settings that do not read. A check says it as a finding of the settings. |
| `checks/check.go nearest: x.Files.List` | there is no file of a like name | Only the hint of a refusal rests on it. |
| `checks/check.go nearest: x.Files.Rel` | there is no file of a like name | Only the hint of a refusal rests on it. |
| `checks/errs.go doorsIn: t.read` | a function takes no ID | The rule is on the code of SE alone, and its test reads the same files. |
| `checks/errs.go doorsIn: t.x.Files.List` | a function takes no ID | The rule is on the code of SE alone, and its test reads the same files. |
| `checks/findings.go Blocking: x.Files.Read` | the file is there | It is the strict side: its findings stop the push. |
| `checks/findings.go WrongDocuments: x.VCS.Tip` | there is a commit | It asks only why the list of the files failed. Unless no commit is there yet, that first error is told. |
| `checks/handover.go LineTakes: private, 2 times` | the last commit does not hold the file | It is the strict side: each file counts as new. The second ask needs no Git, so it cannot fail. |
| `checks/example.go LevelsOf: p.Read` | the default level counts | The rule holds at the level that the caller gives. |
| `checks/example.go LevelsOf: portOf` | the default level counts | The rule holds at the level that the caller gives. |
| `checks/languages.go languages: Get` | the project names no language | se push stops at settings that do not read. |
| `checks/links.go isDir: f.List` | the link leads nowhere | It is the strict side: a link is called broken. |
| `checks/lost.go RemoteName: x.VCS.Remotes` | the address names no remote of this clone | What a new branch loses is not told then. The private check and the rules of the push go on, and need no name. |
| `checks/olds.go List: f.Files.List` | the file was not there at the last push | A finding is new then, and counts. It is the strict side. |
| `checks/olds.go List: f.Read` | the file was not there at the last push | A finding is new then, and counts. It is the strict side. |
| `checks/olds.go old: run.read` | the place is new | It is the strict side: a new place has the level of the rule. |
| `checks/owner.go Begun: items.AskRecord[Result]` | the owner did not begin | se state and se findings show ? and "not known" then, and no number. |
| `checks/owner.go askOwner: items.AskRecord[Result]` | the owner did not answer | The caller checks the files itself. |
| `checks/owner.go history: o.x.VCS.Tip` | no commit came | The next look asks again. |
| `checks/owner.go look: o.x.VCS.Tip` | no commit came | The next look asks again. |
| `checks/owner.go sum: o.x.Files.Read` | the file is gone | The file is due again, and its check says why it does not read. |
| `checks/owner.go tell: Apply` | the owner said it | It is tried again with the next change. |
| `checks/rules.go document: t.read` | the document names no such file | It is the strict side: the file has a finding. |
| `checks/run.go element: t.x.Files.Read` | the folder is no module | It is the strict side: its files belong to no module, and have a finding. |
| `checks/run.go gather: t.read` | nothing wrong | The check of the same file reads it again and says why. |
| `checks/run.go same: t.x.Files.Read` | nothing wrong | It looks at the past, where another file can have had the ID. |
| `checks/run.go serves: t.read` | no code serves the use | It is the strict side: the use has a finding. |
| `checks/suspect.go ExitsRed: Get` | tests.exit is on | It is the strict side: a red run gives a red exit. |
| `items/index/bare.go bareFiles: c.o.Tree.Look` | the file is there | Only a file that is not there is gone: a link reaches one that nobody can read. |
| `items/index/bare.go named: b.ask` | the link reaches the file | Nobody knows then whether the file is there. The push of the page reads the files of Git again. |
| `items/index/derive.go derivedList: x.valueAt` | the item has no such value | The rule itm-014 or itm-015 names the value and what stops it. |
| `items/index/findings.go NewReporter: p.Watch` | the levels are those of before | The next change of an item or a level writes them again. |
| `items/index/findings.go NewReporter: r.write` | the levels are those of before | The next change of an item or a level writes them again. |
| `items/index/findings.go write: r.port.Read` | the levels are those of before | The next change of an item or a level writes them again. |
| `items/index/item.go merge: setKey` | nothing wrong | The value is a text that SE wrote, and each such text is YAML. |
| `items/index/item.go put: s.rep.Index` | nothing wrong | The search has its answer. Only the findings of the items wait for the next change. |
| `items/index/keep.go open: src.Close` | nothing wrong | It ends a watch. |
| `items/index/query.go Query: run.Match` | the item does not match | The query was read before, and each item has the same fields. |
| `items/index/values.go usesOf: x.valueAt` | the link shows no value | The rule itm-014 or itm-015 names the value and what stops it. |
| `items/index/watch.go Fresh: src.Mark` | the index knows each change | The index reads the disk then, or tells it with the next change. |
| `items/index/watch.go Watch: o.Reporter.Index` | the index knows each change | The index reads the disk then, or tells it with the next change. |
| `items/index/watch.go flush: tree.Read` | the index knows each change | The index reads the disk then, or tells it with the next change. |
| `items/index/watch.go opened: open` | nothing is watched | It is tried again after a wait, and each ask reads the disk meanwhile. |
| `items/index/watch.go run: src.Close` | nothing wrong | It ends a watch. |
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
| `land/send.go unproven: x.VCS.DefaultBranch` | the whole history goes out | It is the strict side: SE looks at each yes of the branch. |
| `land/send.go unproven: x.VCS.Tip` | the whole history goes out | It is the strict side: SE looks at each yes of the branch. |
| `land/tree.go onBranch: g.Tips` | no branch holds the commit | It is the strict side: the push stops, and names the way to keep the commit. |
| `land/tree.go onBranch: holds` | no branch holds the commit | It is the strict side: the push stops, and names the way to keep the commit. |
| `land/tree.go publish: fetched` | nothing wrong | The push failed, and its own error is told. |
| `land/tree.go putBack: x.VCS.Branch` | no branch is checked out | The commit that is checked out is read next, and its error stops the push. |
| `land/tree.go putBack: x.VCS.Checkout` | nothing wrong | The other way back is taken then, and its error is told. |
| `land/version.go raise: x.Files.Read` | the file holds another number | It is the strict side: the raise is refused. |
| `land/work.go PushWork: checks.First` | nothing wrong | The push itself refuses while the findings are not known, and names the check. |
| `land/work.go PushWork: x.VCS.Branch` | nothing wrong | The push asks again and refuses. |
| `land/work.go left: local` | nothing wrong | The push is done. Only the words on what is left are missing. |
| `land/work.go left: x.VCS.Branch` | nothing wrong | The push is done. Only the words on what is left are missing. |
| `process/part/part.go Run: g.Close` | nothing wrong | It ends a program. |
| `process/part/steps.go Steps: f.Read` | the file is gone | The finding on what the output lacks names it. |
| `process/part/steps.go Steps: h.Port` | the steps are those of now | The hub of the project is going then. A reader shows the steps as unknown, and never as done. |
| `process/part/steps.go Steps: p.Read` | the levels are those of before | The next change of the settings tells them again. |
| `process/part/steps.go Steps: p.Watch, 3 times` | the steps are those of now | The hub of the project is going then. A reader shows the steps as unknown, and never as done. |
| `process/part/steps.go Steps: p.Write, 3 times` | the steps are those of now | The hub of the project is going then. A reader shows the steps as unknown, and never as done. |
| `release/place.go Send: b.Git.Fetch` | nothing wrong | The error of the push is told. |
| `release/place.go commit: b.Git.Tip` | nothing wrong | It is refused, with the cause of the commit. |
| `sentinel/acts.go acts: at.VCS.DefaultBranch` | main and master are no default branch | It is the strict side: each of the two counts as it. |
| `sentinel/acts.go unhooked: at.VCS.DefaultBranch` | there is no default branch | It is the strict side: main counts as it. |
| `sentinel/acts.go unhooked: at.VCS.Head` | the branch is not there | The question is just that. The branch of before counts then. |
| `sentinel/acts.go unhooked: at.VCS.Tags` | the word names no tag | It counts as a branch then. This is the second net, for a repository with hooks of its own. |
| `sentinel/gone.go kept: at.VCS.DefaultBranch` | main and master are no default branch | It is the strict side: each of the two counts as it. |
| `sentinel/gone.go unhookedDeletes: at.VCS.Meet` | the branch is not merged | It is the strict side: the push stops. |
| `sentinel/gone.go unhookedDeletes: at.VCS.Tip` | the branch is not merged | It is the strict side: the push stops. |
| `sentinel/look.go hold: e.ask` | nothing wrong | Nobody keeps the text then, and the look after the call tells the change, and puts nothing back. |
| `sentinel/look.go after: at.VCS.Show` | Git did not bring the file | It is the strict side: the change is told. |
| `sentinel/look.go named: shell.Split` | the line names no file | The rule shell.unparsed refused the same line before the call. |
| `sentinel/look.go texts: f.List` | the file is not there | Only a file that is not there counts as that. SE cannot say whether an unreadable file changed, and says nothing here. Each command that reads the settings says why they do not read. |
| `sentinel/look.go texts: f.Read` | the file is not there | Only a file that is not there counts as that. SE cannot say whether an unreadable file changed, and says nothing here. Each command that reads the settings says why they do not read. |
| `sentinel/look.go committed: g.Show` | the last commit has no se.yaml | Only a commit with no such file counts as that. Any other error says that nobody knows the text, and SE tells the change. |
| `sentinel/look.go committed: g.Tip` | there is no commit | Only a repository with no commit counts as that. Any other error says that nobody knows the text, and SE tells the change. |
| `sentinel/look.go linked: at.Files.Look` | a link stands there | It is the strict side: a file that has no size is no plain file, and the look after the call compares it. |
| `sentinel/look.go share: at.Files.Read` | the project has no se.yaml | Nobody keeps the text then. The look after the call tells a change then, and puts nothing back. |
| `sentinel/look.go share: at.VCS.Tip` | there is no commit | It is a part of the key alone: the text is kept once more. |
| `sentinel/look.go share: e.ask` | nothing wrong | Nobody keeps the text then. The look after the call tells a change then, and puts nothing back. |
| `sentinel/look.go share: e.switches` | the rule has its usual level | It is the strict side: the usual level blocks, so the text is kept. |
| `sentinel/look.go unnamed: at.Files.Read` | the file changed | It is the strict side: the owner of the settings looks at it, and says what it finds. |
| `sentinel/part/others.go besideOthers: p.Call` | nothing wrong | A line of the log is lost. A verdict does not wait for it. |
| `sentinel/part/others.go look: o.Read` | the settings are those of before | The verdict reads the settings itself, and says so when it cannot. |
| `sentinel/part/others.go look: settings.Look` | the settings are those of before | The verdict reads the settings itself, and says so when it cannot. |
| `sentinel/part/part.go Judge: Read` | the project has no settings | SE's own rules hold. |
| `sentinel/part/part.go Judge: resolve.OfProject` | the rules of the project hold | Only SE's own rules can fail here. They are in the program, and a test loads them. |
| `sentinel/part/part.go Start: Sentinel` | the sentinel is on | By decision (DEC-U84) each call passes then. Its answer says that it was not checked, and SE counts it. |
| `sentinel/part/part.go Start: Serve` | the sentinel is on | By decision (DEC-U84) each call passes then. Its answer says that it was not checked, and SE counts it. |
| `sentinel/part/part.go Start: g.Close` | nothing wrong | It ends a program. |
| `sentinel/part/part.go Start: h.Port` | the sentinel is on | By decision (DEC-U84) each call passes then. Its answer says that it was not checked, and SE counts it. |
| `sentinel/part/part.go Start: state.Flow` | nothing wrong | It warms the memory of Git. Each call asks again. |
| `sentinel/part/part.go answered: p.Call` | SE can do the act | It is the strict side: the rule holds. |
| `sentinel/part/part.go instead: at.Files.Rel` | nothing wrong | Only the hint of a refusal rests on it. |
| `sentinel/part/sentinel.go Foreign: sentinel.New` | the call was checked | Only SE's own rules can fail here. They are in the program, and a test loads them. |
| `sentinel/part/sentinel.go Sentinel: Get, 2 times` | release is the release branch | Settings that do not read have a finding of their own, and stop se push and se release. |
| `sentinel/part/sentinel.go Sentinel: checks.Views` | nothing wrong | Git does not answer, so the commit fails too. |
| `sentinel/part/sentinel.go Sentinel: state.Flow` | se-flow does not manage the project | The folder of the call says it instead. |
| `sentinel/part/sentinel.go Sentinel: uncommitted` | nothing wrong | The rule of the commit says that it was not checked. |
| `sentinel/part/sentinel.go Sentinel: x.VCS.Branch` | the call is on no branch of a card | It is the strict side: the rules of the default branch hold. |
| `sentinel/place.go outside: at.Files.Rel, 2 times` | the path is outside the project | The question is just that: the error is the answer. |
| `sentinel/place.go read: at.Files.Rel` | the path is outside the project | The question is just that: the error is the answer. |
| `sentinel/send.go matched: at.Files.List` | no file fits the pattern | The pattern stands for the file then. It does not read, so the call is refused. |
| `sentinel/send.go pushes: g.Branch` | no branch is checked out | The push counts for origin then, as Git does it. |
| `sentinel/send.go sends: g.Remotes` | the text goes to the public GitHub | It is the strict side: the text is read for private data. |
| `sentinel/send.go given: at.Files.Look, 2 times` | the word is a text and names no file | A file that is there and does not read is refused. |
| `sentinel/send.go given: at.Files.Read` | the word is a text and names no file | A file that is there and does not read is refused. |
| `sentinel/send.go sends: at.Files.Read` | the file is not there | Only a file that is not there counts as that. One that is there and does not read is refused. |
| `sentinel/shows.go Shows: shell.Split` | the line looked at something | In doubt SE says nothing on the words of the agent. The rule shell.unparsed refuses such a line before the call. |
| `sentinel/verdict.go breaks: at.Files.Rel` | the path is outside the project | The question is just that: the error is the answer. |
| `sentinel/verdict.go breaks: e.switches` | no rule of a text is at block | The edit goes on while the settings do not read. The finding after the edit tells the break. |
| `sentinel/verdict.go log: e.port.Call` | nothing wrong | The log marks its own gap. A verdict does not wait for it. |
| `sentinel/verdict.go owns: p.VCS.Remotes` | the repository is the project's own | It is the strict side: the rule holds. |
| `sentinel/verdict.go shellRules: e.port.Read` | nothing wrong | The version of the shell is unknown then, and the rules take the strict reading. |
| `sentinel/verdict.go shellRules: shell.FromInstall` | nothing wrong | The version of the shell is unknown then, and the rules take the strict reading. |
| `sentinel/verdict.go simple: shell.Runs` | nothing wrong | The rule shell.unparsed refuses the same line. |
| `state/change.go Change: ReadStatus` | the next step is not known | Only the hint of a refusal rests on it. |
| `state/change.go readChange: f.List` | there is no request of a like name | Only the hint of a refusal rests on it. |
| `state/checkpoint.go CommitStep: dropped` | nothing is in doubt | The same question stopped the step before when it had no answer. |
| `state/checkpoint.go OnDefault: Flow` | nothing wrong | It is refused in any case. Only its words rest on it. |
| `state/checkpoint.go StepCmd: wstate.TestCommand` | nothing wrong | The run of the tests reads the same command, and refuses. |
| `state/checkpoint.go after: ReadStatus` | nothing wrong | The step is done. Only the words on the next one are missing. |
| `state/checkpoint.go changes: g.Head` | there is a commit | The next question to Git fails too, and is told. |
| `state/checkpoint.go runTests: ReadStatus` | the step was never red | It is the strict side: the end of the step is refused. |
| `state/config.go SizeNote: process.ModelFiles` | nothing wrong | It is a hint that SE gives once. |
| `state/config.go SizeNote: x.Files.Read` | nothing wrong | It is a hint that SE gives once. |
| `state/config.go SizeNote: x.Files.Write` | nothing wrong | It is a hint that SE gives once. |
| `state/config.go Start: ReadUnderWay` | nothing wrong | The start of a session never fails for its report. se state says the same with the error. |
| `state/config.go Start: oplog.Log` | nothing wrong | The start of a session never fails for its report. se state says the same with the error. |
| `state/config.go agentShell: x.Harness.Path` | nothing wrong | It says at the start that se is not on the PATH of the agent. |
| `state/config.go osSuite: api.Call` | the suites ran on this system | Nothing is kept, so the next start runs them again. A session never waits for them. |
| `state/config.go osSuite: x.OS.Name` | the suites ran on this system | Nothing is kept, so the next start runs them again. A session never waits for them. |
| `state/config.go osSuiteKept: api.Call` | the suites ran on this system | Nothing is kept, so the next start runs them again. A session never waits for them. |
| `state/form.go ToForm: wstate.Documents` | the step has a document | Only a hint rests on it. |
| `state/githooks.go adopt: x.Files.List` | the folder is the person's | It stays as it is then, and SetHooks says that no hook of SE stands. |
| `state/githooks.go adopt: x.Files.Read` | the folder is the person's | It stays as it is then, and SetHooks says that no hook of SE stands. |
| `state/githooks.go adopt: x.VCS.SetConfig, 2 times` | nothing is to move | The folder stays the one that Git asks, and SetHooks says that no hook of SE stands. |
| `state/githooks.go script: x.VCS.DefaultBranch` | main is the default branch | The hook asks SE about main and master in any case. The next call writes it anew. |
| `state/handover.go Handover: x.VCS.Head` | there is no commit | The handover names the commit only for the reader. |
| `state/handover.go tellShown: keep.Replace` | nothing wrong | The handover is shown once more. |
| `state/mode.go Flow: g.DefaultBranch` | nothing wrong | HEAD answers alone then. se push refuses without a default branch. |
| `state/mode.go InRepo: g.Branch` | the folder is in a repository | It is the strict side: the rules of a project hold. |
| `state/new.go Choice: Model` | nothing wrong | Only a name or a hint rests on it. |
| `state/new.go empty: f.List` | nothing wrong | Only a name or a hint rests on it. |
| `state/new.go projectName: x.Files.Rel` | nothing wrong | Only a name or a hint rests on it. |
| `state/renew.go On: Get` | the project names no version of SE | A se.yaml that does not read is an error of its own at each start, and nothing moves in it. |
| `state/new.go withHooks: Get` | release is the release branch | The next command of the person, or the next session, writes the hook again with the branch of the settings. |
| `state/setting.go Restored: x.Files.Read` | the settings of the chat are there | Their reader says why they do not read. |
| `state/setting.go Who: s.schema.value` | the default counts | The reader of the value has the error. |
| `state/setting.go keyModules: resolve.Load` | nothing wrong | SE's own manifests are in the program, and a test loads them. |
| `state/setting.go typedChange: cli.ParseCorrected` | the person typed no setting | The question is just that: the error is the answer. |
| `state/status.go ReadStatus: g.Head` | nothing wrong | se push says that there is no branch, or the next question to Git fails and is told. |
| `state/status.go unpushed: g.Branch` | nothing wrong | se push says that there is no branch, or the next question to Git fails and is told. |
| `state/status.go unpushed: g.DefaultBranch` | nothing wrong | se push says that there is no branch, or the next question to Git fails and is told. |
| `state/underway.go Now: ReadUnderWay` | no push is under way | The next push reads the record itself, and stops. |
| `state/underway.go Now: m.Git.Branch` | no push is under way | The next push reads the record itself, and stops. |
| `testsel/again.go KeepFindings: x.Files.Read, 2 times` | the test is there | It is the strict side: it runs again, or its finding stays open. |
| `testsel/again.go again: x.Files.Read` | the test is there | It is the strict side: it runs again, or its finding stays open. |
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
| `testsel/golang.go goModuleTests: x.Files.Read` | the file is there | It is the strict side: go reads it itself, and says why it cannot. |
| `testsel/golang.go goModules: x.Files.Read` | the file is there | It is the strict side: go reads it itself, and says why it cannot. |
| `testsel/golang.go goPackages: x.Files.Rel` | nothing wrong | The package is outside the project. |
| `testsel/golang.go goTests: treeHashes` | nothing wrong | No pass is kept for another run. |
| `testsel/golang.go goneFiles: x.Files.Read` | the file is there | It is the strict side: go reads it itself, and says why it cannot. |
| `testsel/golang.go testdata: x.Files.Read` | the file is there | The hash of the inputs reads it again, and says why it cannot. |
| `testsel/golisted.go Ahead: k.settings` | nothing wrong | The first edit asks go again, and says what is wrong. |
| `testsel/golisted.go Ahead: x.Files.List` | the project has no module of Go | The first edit asks go for its settings then. |
| `testsel/golisted.go Ahead: x.Files.Read` | the folder is no module of Go | The first edit asks go for its settings then. |
| `testsel/golisted.go settings: h.set.state` | the held answer is old | Go is asked again. |
| `testsel/golisted.go settings: set.state` | nothing wrong | The answer is not held, and go is asked once more after the list. |
| `testsel/golisted.go holds: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/golang.go testdata: x.Files.List` | nothing wrong | The folder testdata itself is asked for, and its error is told. |
| `testsel/golisted.go packages: x.VCS.Tip` | nothing wrong | Go is asked again. |
| `testsel/golisted.go same: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/golisted.go view: since` | nothing wrong | Go is asked again. |
| `testsel/green.go generated: x.Files.Read` | nothing wrong | It is the strict side: the file must belong to an element. |
| `testsel/green.go tellNow: x.Files.Read` | nothing wrong | The hint is told once more. |
| `testsel/green.go there: x.Files.Read` | the test is there | It is the strict side: the code is compared with the elements. |
| `testsel/leg.go boundOf: f.List` | the folder is no module | Its own files count then, so more legs run. |
| `testsel/leg.go boundOf: f.Read` | the folder is no module | Its own files count then, so more legs run. |
| `testsel/leg.go contractOf: f.Read` | the folder is no module | Its own files count then, so more legs run. |
| `testsel/leg.go leg: x.Files.List` | there is no such file | It is refused, with another cause. |
| `testsel/leg.go leg: x.Files.Read` | there is no such file | It is refused, with another cause. |
| `testsel/leg.go leg: x.VCS.Head` | there is no such file | It is refused, with another cause. |
| `testsel/list.go Checks: x.Files.Read` | nothing wrong | The check runs again. |
| `testsel/list.go readers: listOf` | the list names no test | The run of the checks reads the same list, and stops. |
| `testsel/listkept.go fromOutside: moduleDirs` | the module names a folder outside | It is the strict side: go is asked. |
| `testsel/listkept.go fromOutside: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/listkept.go listed: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/listkept.go listed: s.beside, 2 times` | nothing wrong | Go is asked again, and its answer is not kept. |
| `testsel/listkept.go listed: treeHashes` | nothing wrong | The answer of go is not kept. |
| `testsel/listkept.go listed: x.VCS.Tip` | nothing wrong | Go is asked again. |
| `testsel/listkept.go others: x.Files.Read` | nothing wrong | The file counts as changed, and go is asked. |
| `testsel/listkept.go remember: since` | nothing wrong | Go is asked again. |
| `testsel/listkept.go sums: x.Files.Read` | the file has no hash | Git tells of its change, as it did before there was a hash. |
| `testsel/listkept.go remember: x.VCS.Changed` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remember: x.VCS.Files` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remember: x.VCS.Tip` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remembered: x.Files.Read` | nothing wrong | Go is asked again. |
| `testsel/listkept.go remembered: differ` | nothing wrong | Go is asked again. |
| `testsel/listkept.go write: x.Files.Write` | nothing wrong | Go is asked again. |
| `testsel/golisted.go told: x.Files.Read` | the file says something else | It is the strict side: go is asked. |
| `testsel/listkept.go listed: goSettings` | the settings are others | It is the strict side: go is asked. |
| `testsel/listkept.go listed: listReads` | go would read something else | It is the strict side: go is asked. |
| `testsel/listkept.go same: goSettings` | nobody knows the settings any more | No push takes the list then: go is asked. |
| `testsel/listkept.go same: w.set.state` | nobody knows the settings any more | No push takes the list then: go is asked. |
| `testsel/listkept.go watchBy: settings` | nobody knows the settings | No push takes the list then: go is asked. |
| `testsel/listkept.go watchBy: listReads` | nobody knows what go read | No push takes the list then: go is asked. |
| `testsel/listreads.go agrees: x.Files.List` | the list is not that of the folder | It is the strict side: go is asked. |
| `testsel/listreads.go goSettings: x.Files.Rel` | the go.work is outside | It is the strict side: go is asked. |
| `testsel/listreads.go one: r.x.Files.List, 2 times` | it is no folder | It is read as a file then, and an error of that is told. |
| `testsel/listreads.go one: r.x.Files.Look` | it is no plain file | It is read as a folder, then as a file, and an error of that is told. |
| `testsel/listreads.go one: r.x.Files.Read` | it is no plain file | The disk is asked what it is. |
| `testsel/listreads.go still: x.Files.Stamp` | nobody can tell whether it changed | No push takes the list then: go is asked. |
| `testsel/mutaterun.go Mutate: x.Files.Remove` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go chosen: w.x.VCS.Show` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go copyTree: w.disk.Read` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go mutateWorldOf: x.Files.Read` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go tidy: f.List` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go tidy: f.Remove, 2 times` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/mutaterun.go try: w.disk.Read` | nothing wrong | It breaks a copy of the code to find weak tests. It decides nothing. |
| `testsel/ossuite.go OSSuite: x.OS.Name` | nothing wrong | The record says no system. |
| `testsel/rannothing.go files: inTree` | nothing wrong | It is the strict side: the project has a test, so the run is no pass. |
| `testsel/rannothing.go testFile: x.Files.Read` | nothing wrong | It is the strict side: the project has a test, so the run is no pass. |
| `testsel/results.go keepSeen: ResultsFor` | no result is kept for this tree | The results are written anew. |
| `testsel/suites.go moduleHash: x.Files.Read` | the module has another file | It is the strict side: the suite is stale. |
| `testsel/tables.go goFiles: x.Files.List` | the test reads no such table | It is the strict side: the case has no result. |
| `testsel/tables.go reads: r.x.Files.Read` | the test reads no such table | It is the strict side: the case has no result. |
| `testsel/testsel.go AfterChange: k.afterChange` | no line on the tests | A tree in the middle of an edit often does not list. It only tells the agent early: se push runs the tests itself. |
| `testsel/testsel.go Test: checks.Open` | no test has an open finding | The end of the run keeps its findings in the same set, and says when it cannot. |
| `testsel/testsel.go Test: x.Hub.Port` | no test has an open finding | The end of the run keeps its findings in the same set, and says when it cannot. |
| `testsel/testsel.go Test: x.VCS.Tip` | there is a commit | It is refused, with the error of the question before. |
| `testsel/testsel.go added: x.VCS.Show` | the test is an old one | It is the strict side: the test counts as not run. |
| `testsel/testsel.go effectiveMode: port.Read` | the default counts | It is the mode of the runs in the background, which decide nothing. |
| `testsel/testsel.go effectiveMode: x.Hub.Port` | the default counts | It is the mode of the runs in the background, which decide nothing. |
| `testsel/tools.go hasTests: x.Files.Read` | nothing wrong | It is the strict side: the project has a test of the language. |
| `testsel/tools.go hasTests: inTree` | nothing wrong | It is the strict side: the project has a test of the language. |
| `testsel/tools.go jestTests: x.Files.Rel` | nothing wrong | Another way to the same tool or name is taken. |
| `testsel/tools.go pyTests: x.Files.List` | nothing wrong | Another way to the same tool or name is taken. |
| `testsel/tools.go runJest: x.Files.Read` | nothing wrong | Another way to the same tool or name is taken. |
| `testsel/traced.go HoldsCall: goTests` | nothing wrong | It is the strict side: the tests have no result. |
| `testsel/traced.go held: x.Files.Read` | the test is gone | Its old pass does not count. |
| `testsel/traced.go runs: ResultsFor` | no run is kept | An older pass counts for the same code alone. The finding of a test that failed stays open, and stops the push. |
| `testsel/traced.go runs: f.List` | no run is kept | An older pass counts for the same code alone. The finding of a test that failed stays open, and stops the push. |
| `testsel/treetests.go cameOrWent: x.Files.Read` | the file is gone | It is the strict side: more tests run. |
| `vc/behind.go Behind: g.DefaultBranch` | nothing wrong | se push says that there is no default branch. |
| `vc/behind.go Behind: g.Head` | nothing wrong | se push says that there is no default branch. |
| `vc/create.go Create: v.Branch` | nothing wrong | The question is just that: the error is the answer. |
| `vc/gatepush.go GateFinding: g.Unpushed` | nothing wrong | It is the strict side: the gate counts as not pushed. |
| `vc/gatepush.go PushGate: g.Head, 2 times` | the remote has no such branch | The push is refused when it has one. |
| `vc/ids.go workingTree: w.Files.Read` | the file is gone | Its text is read from the branch then. |
| `vc/ids.go workingTree: w.VCS.Files` | nothing wrong | The files are read from the branch then. |
| `vc/records.go Decide: w.Files.Read` | nothing wrong | It is refused. |
| `vc/resume.go remote: g.Branch` | nothing wrong | With no default branch or no branch there is nothing to compare. |
| `vc/resume.go remote: g.DefaultBranch` | nothing wrong | With no default branch or no branch there is nothing to compare. |
| `vc/serve.go read: v.Head` | nothing wrong | It is refused, with another cause. |
| `vc/serve.go write: v.Branch` | nothing wrong | It is refused, with another cause. |
| `work/state/flow.go FlowIn: f.List` | se-flow does not manage the project | se push asks Git instead. A release asks the person in a terminal then. |
| `work/state/holds.go Count: textOf` | there are fewer items | Only a count for the reader rests on it. |
| `work/state/holds.go Files: f.List` | there are fewer items | Only a count for the reader rests on it. |
| `work/state/holds.go Files: f.Read` | there are fewer items | Only a count for the reader rests on it. |
| `work/state/holds.go Open: textOf` | nothing waits for the person | The end of the step read the same file, and stopped. |
| `work/state/ingit.go load: t.g.Changed` | nothing wrong | The files of the folder count as they are. |
| `work/state/ingit.go load: t.g.Files` | nothing wrong | The files of the folder count as they are. |
