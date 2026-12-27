# Tests that walk whole folders of SE

List for a decision of the person (27 Dec 2026, provisional). These files hold tests that read a folder and not a file with a
name. Most of them check SE's own code against a rule. The selector cannot see what such a test reads. It selects
the test only when the code that the test uses changed. The release run runs all of them.

The list was made by hand, by a search for the calls that walk a folder. Some tests in these files read no folder; they
stand here because the file was counted whole. Together: 145 tests in 29 files, 48 seconds on this machine.

It happened on this branch already: a new line in the test of the clock broke the rule of `TestNoWallClockInNormalTests`. The
selector does not take that test for the change. It ran because it was asked for by name.

A second search found six more files that read a part of the repository by its folder. They are not in the count:
`se/tests/cases/casegen/casegen_test.go` and `needs_test.go`, `se/tests/runner_test.go`, `se/internal/app/gate_test.go`,
`se/internal/templates/workitem_test.go` and `se/internal/io/roles_test.go`.

| File | Tests |
|---|---|
| `se/cmd/se/main_test.go` | `TestAHookHasItsOwnTime`, `TestHubOffStartsNoHub`, `TestNoGlobalState`, `TestSubfolder` |
| `se/cmd/se/reached_test.go` | `TestEveryPartIsReached`, `TestUnreachedPartIsFound` |
| `se/internal/app/doors_test.go` | `TestFlowDoors`, `TestFlowDoorsAreAll`, `TestPushWithoutTheFlow` |
| `se/internal/app/remedies_test.go` | `TestEachCommandOfARemedyRuns`, `TestEachHelpLinkLeadsToItsEntry`, `TestSettingsRefusalShowsItsID`, `TestTheCommandsOfTheTextsExist`, `TestARemedyThatNeedsAnInstallNamesTheSetupCommand` |
| `se/internal/checks/boundary/git_test.go` | `TestBrokenFile`, `TestDoors`, `TestEachSign`, `TestGitOnTodaysTree`, `TestInsideThePortIsAllowed`, `TestNoFalseAlarm`, `TestPlantedGitCallIsAnError`, `TestSkippedFolders` |
| `se/internal/checks/boundary/imports_test.go` | `TestBrokenFileIsAnError`, `TestDoorsMayTouch`, `TestEachDoorHasAnOutsideThing`, `TestEachOutsideKind`, `TestHubIsNoDoor`, `TestImportRuleHasHelp`, `TestMainWiresDoors`, `TestOtherOSFileIsRead`, `TestPlantedOsImportIsError`, `TestTestSupportIsOutOfScope`, `TestTodaysTree` |
| `se/internal/checks/datalang/datalang_test.go` | `TestEachLanguage`, `TestLoadRefusesABadRow`, `TestPlantedTOMLIsAFinding`, `TestProtocolFilePasses`, `TestStaleRow`, `TestTOMLFrontMatter`, `TestTodaysTree` |
| `se/internal/checks/deps/deps_test.go` | `TestDuplicateIgnoresIndirectAndSingles`, `TestDuplicateJobFinding`, `TestNoOldYAML`, `TestTidyFailureAndNoGo`, `TestTidyLeavesNoChange`, `TestTidyMarksAndAdditions`, `TestTidyOneLineRequire`, `TestUnusedModuleFinding` |
| `se/internal/checks/errshape/tree_test.go` | `TestErrorsHaveTheirShape` |
| `se/internal/cli/line_test.go` | `TestCommandAppearsOnlyInItsPlaces`, `TestGroupsAndUnknownWords`, `TestNoToolUndo`, `TestNotBuiltPrintsHelpAndRefuses`, `TestParserIsGenerated`, `TestRefusedLineWithID`, `TestRefusedStartShowsEveryError`, `TestShellPassesOnTheRefusal`, `TestShellShowsAVerdict`, `TestShellShowsAWarning`, `TestShellTakesTheAnswer`, `TestShowNamesTheSetterItKnows`, `TestStatusFilter`, `TestStatusIsASlashCommand`, `TestStatusListsTheFindings`, `TestStatusQInAForeignProject`, `TestStatusReadsWorkState`, `TestStatusSaysHowOldQIs`, `TestStatusSaysThatItsCountIsNotWhole`, `TestStoryCommandsRunWithHelp`, `TestUnexpectedAtTheBoundary`, `TestWarningLine` |
| `se/internal/errid/errid_test.go` | `TestNoNumberIsGivenTwice`, `TestTheConstantsAreCurrent`, `TestTheNumberOfARemovedErrorStaysTaken`, `TestTheRegister` |
| `se/internal/io/home_test.go` | `TestHome`, `TestOnlyHomeReadsUserprofile` |
| `se/internal/io/osdoor/contract_test.go` | `TestFake`, `TestFakePackageLife`, `TestFakePackages`, `TestFakeTold`, `TestOnlyTheOSDoorDependsOnTheOS`, `TestReal` |
| `se/internal/io/programs/scan_test.go` | `TestNoProcessOutsidePrograms`, `TestScanSeesEachStart` |
| `se/internal/msg/gen_test.go` | `TestCatalogHoldsNoExample`, `TestGeneratedTypesAreCurrent`, `TestGeneratedTypesSeeANewField` |
| `se/internal/pages/view/view_test.go` | `TestBadSchemaRefused`, `TestBottomLineFirst`, `TestContentLivesOnlyInTheItemNote`, `TestEmbedIsBottomLineAndLink`, `TestEveryTemplateRendersInEachMode`, `TestFieldsInTemplateOrderWithHelp`, `TestNoHTMLInTheView`, `TestPageHasOneView`, `TestSameContentInEveryMode`, `TestSlugFromID`, `TestSnapshotHolds`, `TestTableColumnsChosenByHost`, `TestUnknownFieldsShown`, `TestWrongTypeShownAsText` |
| `se/internal/process/files_test.go` | `TestModelFiles`, `TestOneModelReader` |
| `se/internal/resolve/names_test.go` | `TestEachFolderOneModule`, `TestNameIsDeclared`, `TestNamesInSeesModuleName`, `TestNoModuleNamesAnother`, `TestScanFindsAPlantedName` |
| `se/internal/resolve/stories_test.go` | `TestContractCommandsAreDeclared`, `TestPlacesMatchThePorts`, `TestStoryCommandsAreInOneManifest`, `TestStoryParametersAreInOneManifest` |
| `se/internal/runme/start_test.go` | `TestGitKeepsTheStartFileExecutable`, `TestTheReadmeIsTheOwners`, `TestTheSectionStartsSE`, `TestTheStartFileIsKept` |
| `se/internal/settings/notoml_test.go` | `TestNoTOMLLibrary` |
| `se/internal/settings/notomlread_test.go` | `TestNoTOMLRead` |
| `se/process/chapters1to4_test.go` | `TestChapters1to4Resolve`, `TestKickoffDefinedOnce`, `TestOwnsDisjoint`, `TestStepModelRowsInOneStep`, `TestSuppliersAreInputs` |
| `se/process/prose_review_test.go` | `TestAgentCoversEachRule`, `TestChapter7HasProseReview`, `TestDefinedOncePerChapter`, `TestJudgedRulesRegistered`, `TestProseReviewResolves`, `TestReadsRequired` |
| `se/tests/contracts/gen_test.go` | `TestClaimedOncePassesTwiceIsError`, `TestContractCases`, `TestElementTestsImportNoOtherElement`, `TestFamilyReaderCases`, `TestListEqualsContracts63`, `TestTableIsCurrent`, `TestUnclaimedIsPending`, `TestUnmetRelianceFailsOneCase` |
| `se/tests/project_test.go` | `TestMachineLocalFilesAreIgnored`, `TestThisRepositoryIsAnSEProject` |
| `se/tests/red_test.go` | `TestRedRun` |
| `se/tests/walltime_test.go` | `TestNoWallClockInNormalTests`, `TestWallClockScanFindsThePlantedForms` |
| `se/tests/workflows_test.go` | `TestAnEmptyRunIsFound`, `TestEachRunOfTheWorkflowsHasItsTest` |
