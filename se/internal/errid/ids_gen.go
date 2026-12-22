// Code generated from the errors: lists of the module manifests by se test --update se/internal/errid. DO NOT EDIT.

package errid

var (
	// AgentArtifactAsk: The request for the notes artifact lacks a part, or asks for something that is not there.
	AgentArtifactAsk = ID{"agent.artifact.ask"}
	// AgentArtifactChanged: The note changed in the notes artifact since SE read it.
	AgentArtifactChanged = ID{"agent.artifact.changed"}
	// AgentArtifactNone: The session has no artifact tools, so it cannot keep notes in an artifact.
	AgentArtifactNone = ID{"agent.artifact.none"}
	// AgentArtifactUnread: SE deletes a note only after it read it in the notes artifact.
	AgentArtifactUnread = ID{"agent.artifact.unread"}
	// AgentArtifactUnseen: The session did not yet write or read the note in the notes artifact.
	AgentArtifactUnseen = ID{"agent.artifact.unseen"}
	// AgentCommandGroup: The word names a group of commands, not one command.
	AgentCommandGroup = ID{"agent.command.group"}
	// AgentCommandPlace: The command cannot be typed in a session.
	AgentCommandPlace = ID{"agent.command.place"}
	// AgentHookInvalid: An entry of SE's hook table is none that the harness takes, so SE writes no hooks.
	AgentHookInvalid = ID{"agent.hook.invalid"}
	// AgentStatusNewer: The status is of a newer SE than the one that reads it.
	AgentStatusNewer = ID{"agent.status.newer"}
	// AgentTranscriptHarness: SE reads the transcripts of Claude Code only.
	AgentTranscriptHarness = ID{"agent.transcript.harness"}
	// AgentVerdictNone: The check of a tool call gave no verdict, so the call passed unchecked.
	AgentVerdictNone = ID{"agent.verdict.none"}
	// AgentWorkspaceClosed: The hub does not open the project of the session, so SE checks no call of the agent there.
	AgentWorkspaceClosed = ID{"agent.workspace.closed"}
	// AppHook: The agent called SE, and SE could not read what the agent sent.
	AppHook = ID{"app.hook"}
	// AppReleasePlace: The background part of a release was started in a place where it cannot work.
	AppReleasePlace = ID{"app.release.place"}
	// AppShowcaseAgent: The showcase runs with an AI agent, and SE finds none on this machine.
	AppShowcaseAgent = ID{"app.showcase.agent"}
	// AppShowcaseFolder: SE cannot make the folder for the showcase.
	AppShowcaseFolder = ID{"app.showcase.folder"}
	// BenchmarkBadAsk: A part of SE asked for a benchmark in a form that does not work.
	BenchmarkBadAsk = ID{"benchmark.bad-ask"}
	// BenchmarkEmptySuite: The benchmark has no tasks.
	BenchmarkEmptySuite = ID{"benchmark.empty-suite"}
	// BenchmarkNoOutcomes: This copy of SE cannot tell whether a task was solved.
	BenchmarkNoOutcomes = ID{"benchmark.no-outcomes"}
	// BenchmarkNoSession: The benchmark could not start a session of the agent.
	BenchmarkNoSession = ID{"benchmark.no-session"}
	// BenchmarkRecording: The recording of a session is not complete, so SE cannot play it again.
	BenchmarkRecording = ID{"benchmark.recording"}
	// BenchmarkReplay: SE could not play the recording of a session.
	BenchmarkReplay = ID{"benchmark.replay"}
	// BenchmarkSuiteUnreadable: SE cannot read the tasks of the benchmark.
	BenchmarkSuiteUnreadable = ID{"benchmark.suite-unreadable"}
	// BenchmarkTaskChanged: A task changed while the benchmark ran, so its numbers mean nothing.
	BenchmarkTaskChanged = ID{"benchmark.task-changed"}
	// ChecksAsk: A part of SE asked for a check in a form that does not work.
	ChecksAsk = ID{"checks.ask"}
	// ChecksFailed: The checks could not run to their end.
	ChecksFailed = ID{"checks.failed"}
	// ChecksFileUnknown: The project has no file of this name.
	ChecksFileUnknown = ID{"checks.file.unknown"}
	// ChecksFindingClosed: A check of SE made a finding without a cause. This is a fault of SE.
	ChecksFindingClosed = ID{"checks.finding.closed"}
	// ChecksFindingRule: A check of SE made a finding without saying what it expects. This is a fault of SE.
	ChecksFindingRule = ID{"checks.finding.rule"}
	// ChecksFindingTwice: A check of SE made two findings with one name. This is a fault of SE.
	ChecksFindingTwice = ID{"checks.finding.twice"}
	// ChecksFindings: SE cannot read or keep the list of its findings.
	ChecksFindings = ID{"checks.findings"}
	// ChecksFitsNoReason: You say that something still fits, and others need to know why.
	ChecksFitsNoReason = ID{"checks.fits.no-reason"}
	// ChecksFitsNothingOpen: Nobody asked for a look at this item, so there is nothing to close.
	ChecksFitsNothingOpen = ID{"checks.fits.nothing-open"}
	// ChecksInput: A check lacks something that it needs, so it could not check.
	ChecksInput = ID{"checks.input"}
	// ChecksOutside: The file is not in this project, so SE does not check it.
	ChecksOutside = ID{"checks.outside"}
	// ChecksTraceUnknown: Nothing in the project has this ID.
	ChecksTraceUnknown = ID{"checks.trace.unknown"}
	// ChecksTraceUnread: SE cannot read which work rests on which requirement.
	ChecksTraceUnread = ID{"checks.trace.unread"}
	// CliCommandUnknown: SE has no command of this name.
	CliCommandUnknown = ID{"cli.command.unknown"}
	// CliDeclined: SE asked for a yes and did not get one, so nothing changed.
	CliDeclined = ID{"cli.declined"}
	// CliInputTwice: Two parts of the command want to read the same input, and it can be read only once.
	CliInputTwice = ID{"cli.input.twice"}
	// CliInputUnreadable: SE cannot read the text that you gave as a file or from another program.
	CliInputUnreadable = ID{"cli.input.unreadable"}
	// CliNotBuilt: The command is known, but this copy of SE does not have the part that does it.
	CliNotBuilt = ID{"cli.not-built"}
	// CliPlace: The command exists, but not in this place. Some commands work only in the shell, some only in the chat.
	CliPlace = ID{"cli.place"}
	// CliTerminal: Only a person may do this, and SE can ask you for your yes only in a terminal.
	CliTerminal = ID{"cli.terminal"}
	// CliUsage: SE does not understand the words after the command.
	CliUsage = ID{"cli.usage"}
	// DocAdapter: SE makes pages as html or as markdown, and you asked for something else.
	DocAdapter = ID{"doc.adapter"}
	// DocArgs: A part of the request for the document is missing or cannot be read.
	DocArgs = ID{"doc.args"}
	// DocCodeUntrusted: A module of the project brings code of its own, and nobody said yet that you trust it.
	DocCodeUntrusted = ID{"doc.code.untrusted"}
	// DocExists: There is a document at this path already, and SE does not write over it.
	DocExists = ID{"doc.exists"}
	// DocMissingHome: The project has no document at this path.
	DocMissingHome = ID{"doc.missing-home"}
	// DocPage: The file is not a page that SE made from a document.
	DocPage = ID{"doc.page"}
	// DocPatch: The change does not fit the document, so nothing changed.
	DocPatch = ID{"doc.patch"}
	// DocPath: A document has to be a .md file inside the project, and a page made from it another file beside it.
	DocPath = ID{"doc.path"}
	// DocPullPushonly: Changes on this kind of page cannot come back into the document.
	DocPullPushonly = ID{"doc.pull.pushonly"}
	// DocRefused: The document does not say everything that its form asks for, or says it in a wrong way.
	DocRefused = ID{"doc.refused"}
	// DocTemplate: SE cannot use the form that the document names.
	DocTemplate = ID{"doc.template"}
	// DocTemplateConflict: A form of your own contradicts the form that it builds on. It may only ask for more.
	DocTemplateConflict = ID{"doc.template.conflict"}
	// DocTrust: You trust a version of a module that the project does not use.
	DocTrust = ID{"doc.trust"}
	// DocWrite: SE cannot write the document or its history.
	DocWrite = ID{"doc.write"}
	// GuidanceBroken: SE cannot read the guidance that came with it.
	GuidanceBroken = ID{"guidance.broken"}
	// GuidanceNoStep: No step is open, so there is no guidance to explain.
	GuidanceNoStep = ID{"guidance.no-step"}
	// HelpQuestion: SE takes one question at a time.
	HelpQuestion = ID{"help.question"}
	// HelpTemplates: SE cannot read the forms of its documents, so it cannot explain their fields.
	HelpTemplates = ID{"help.templates"}
	// HubAskInvalid: A request to the hub lacks a field that it needs.
	HubAskInvalid = ID{"hub.ask.invalid"}
	// HubClaimUnanswered: The hub did not count the users of a resource.
	HubClaimUnanswered = ID{"hub.claim.unanswered"}
	// HubClaimUnknown: The hub cannot tell which workspace uses the resource.
	HubClaimUnknown = ID{"hub.claim.unknown"}
	// HubConnection: The connection to the hub failed.
	HubConnection = ID{"hub.connection"}
	// HubContractsNone: The hub was opened without the contracts of SE.
	HubContractsNone = ID{"hub.contracts.none"}
	// HubDefaultBroken: The start value of a name in the contracts of SE does not read.
	HubDefaultBroken = ID{"hub.default.broken"}
	// HubLeaves: The hub makes place for a new one.
	HubLeaves = ID{"hub.leaves"}
	// HubLock: The hub cannot take its lock in the runtime folder of SE.
	HubLock = ID{"hub.lock"}
	// HubMessageSize: The message is larger than the hub takes.
	HubMessageSize = ID{"hub.message.size"}
	// HubMessageType: A module sent a message of another type than the name carries.
	HubMessageType = ID{"hub.message.type"}
	// HubModuleBroken: The module failed three times within a minute, so the hub waits a minute.
	HubModuleBroken = ID{"hub.module.broken"}
	// HubModuleDisabled: The module is switched off.
	HubModuleDisabled = ID{"hub.module.disabled"}
	// HubModuleHello: The program of a module is of another version than the hub and the install record.
	HubModuleHello = ID{"hub.module.hello"}
	// HubModuleStart: The program of a module does not start.
	HubModuleStart = ID{"hub.module.start"}
	// HubModuleStarting: The module starts and cannot answer yet.
	HubModuleStarting = ID{"hub.module.starting"}
	// HubModuleStopped: The module stopped while it answered.
	HubModuleStopped = ID{"hub.module.stopped"}
	// HubModuleUnknown: The project has no module of this name.
	HubModuleUnknown = ID{"hub.module.unknown"}
	// HubModulesBroken: The install record of the workspace's own modules does not read.
	HubModulesBroken = ID{"hub.modules.broken"}
	// HubModulesNone: The folder with the workspace's own modules has no install record.
	HubModulesNone = ID{"hub.modules.none"}
	// HubNameFamily: A module wrote a whole family of values. It writes one member.
	HubNameFamily = ID{"hub.name.family"}
	// HubNameKind: The name is of another kind than the operation, such as a value that is called like a request.
	HubNameKind = ID{"hub.name.kind"}
	// HubNameLead: A module used a name that another module leads. Each name has one lead.
	HubNameLead = ID{"hub.name.lead"}
	// HubNameUnbound: A module used a name that no port of its module.yaml is bound to.
	HubNameUnbound = ID{"hub.name.unbound"}
	// HubNameUnknown: The contracts of SE define no value or request of this name.
	HubNameUnknown = ID{"hub.name.unknown"}
	// HubNone: The hub of this machine does not answer.
	HubNone = ID{"hub.none"}
	// HubPortConfig: The hooks of SE read their port from the file hook.json, which cannot be read.
	HubPortConfig = ID{"hub.port.config"}
	// HubPortNone: The hooks of SE reach it on one port of this machine. Every port of its range is in use.
	HubPortNone = ID{"hub.port.none"}
	// HubPortTaken: The hooks of SE reach it on one port of this machine. Another program holds the port, so the hooks do not run and SE does not check your work.
	HubPortTaken = ID{"hub.port.taken"}
	// HubRegister: The hub gave no token for this workspace.
	HubRegister = ID{"hub.register"}
	// HubReplyBroken: The programs of SE on the two sides of the hub do not read each other.
	HubReplyBroken = ID{"hub.reply.broken"}
	// HubResponderFailed: The module that answers the request failed.
	HubResponderFailed = ID{"hub.responder.failed"}
	// HubResponderTwice: Two responders answer one request.
	HubResponderTwice = ID{"hub.responder.twice"}
	// HubRuns: A hub runs on this machine already, and one is enough.
	HubRuns = ID{"hub.runs"}
	// HubSetGroup: A change gave a member of a group that it did not name.
	HubSetGroup = ID{"hub.set.group"}
	// HubSetWhole: The value has no groups, so it is read and written as a whole.
	HubSetWhole = ID{"hub.set.whole"}
	// HubStartClaim: SE cannot write in its runtime folder, so it starts no hub.
	HubStartClaim = ID{"hub.start.claim"}
	// HubStartFailed: The program of the hub did not start.
	HubStartFailed = ID{"hub.start.failed"}
	// HubStartLate: The hub started and did not answer in time.
	HubStartLate = ID{"hub.start.late"}
	// HubTokenNone: The program was started without the token of its workspace.
	HubTokenNone = ID{"hub.token.none"}
	// HubTokenUnknown: The hub does not know the token that the program has. The token is an old one.
	HubTokenUnknown = ID{"hub.token.unknown"}
	// HubUnanswered: No part of SE answered the request, or not in time. The part may still do the request.
	HubUnanswered = ID{"hub.unanswered"}
	// HubValuesBroken: The entry of the value does not read. Two versions of se may write it.
	HubValuesBroken = ID{"hub.values.broken"}
	// HubValuesClosed: The hub cannot open the values of the workspace.
	HubValuesClosed = ID{"hub.values.closed"}
	// HubValuesNone: The hub holds no entry of the value. A newer se may have reset the values.
	HubValuesNone = ID{"hub.values.none"}
	// HubValuesWrite: The hub refuses to take a value again and again, though nobody else writes it.
	HubValuesWrite = ID{"hub.values.write"}
	// HubWorkspaceInvalid: The variable SE_WORKSPACE holds a name that is no workspace.
	HubWorkspaceInvalid = ID{"hub.workspace.invalid"}
	// InstallComponentNone: This part of SE is not installed.
	InstallComponentNone = ID{"install.component.none"}
	// InstallComponentUnknown: SE has no part of this name.
	InstallComponentUnknown = ID{"install.component.unknown"}
	// InstallDoor: SE cannot write the file that tells the agent how to reach it.
	InstallDoor = ID{"install.door"}
	// InstallNone: SE is not installed on this machine.
	InstallNone = ID{"install.none"}
	// InstallPackageFailed: A program that SE needs did not install.
	InstallPackageFailed = ID{"install.package.failed"}
	// InstallPackageRefused: SE may not install this program for you.
	InstallPackageRefused = ID{"install.package.refused"}
	// InstallPackages: SE cannot see which programs are installed on this machine.
	InstallPackages = ID{"install.packages"}
	// InstallRecord: SE cannot read its record of what is installed.
	InstallRecord = ID{"install.record"}
	// InstallRegister: SE cannot add itself to the settings of your AI agent.
	InstallRegister = ID{"install.register"}
	// InstallReleaseUnknown: SE has no release of this number.
	InstallReleaseUnknown = ID{"install.release.unknown"}
	// InstallRemove: SE could not remove everything.
	InstallRemove = ID{"install.remove"}
	// InstallSource: SE cannot get its releases or its programs.
	InstallSource = ID{"install.source"}
	// InstallWrite: SE cannot write its files on this machine.
	InstallWrite = ID{"install.write"}
	// ItemsAsk: A part of SE asked for documents of the project in a form that does not work.
	ItemsAsk = ID{"items.ask"}
	// ItemsFilter: SE cannot read what you search for.
	ItemsFilter = ID{"items.filter"}
	// ItemsForm: You can answer on a page only in a form that SE made for it.
	ItemsForm = ID{"items.form"}
	// ItemsFrontMatter: The head of the document, between the two lines ---, is damaged.
	ItemsFrontMatter = ID{"items.front-matter"}
	// ItemsIndex: SE could not read the documents of the project.
	ItemsIndex = ID{"items.index"}
	// ItemsOwner: This document belongs to another part of SE, so it was not changed.
	ItemsOwner = ID{"items.owner"}
	// ItemsPath: A document of the project is a .md file inside the project.
	ItemsPath = ID{"items.path"}
	// ItemsStarting: SE reads the documents of the project for the first time. In a large project this takes a while.
	ItemsStarting = ID{"items.starting"}
	// ItemsUnknown: SE does not know a document at this path.
	ItemsUnknown = ID{"items.unknown"}
	// LandApart: Your branch and the one on the remote both have commits that the other lacks.
	LandApart = ID{"land.apart"}
	// LandBranchCard: This project works with cards, and the work of a card is pushed from its own branch.
	LandBranchCard = ID{"land.branch.card"}
	// LandBranchHeld: The branch cannot move, because another folder of yours has it open with changes.
	LandBranchHeld = ID{"land.branch.held"}
	// LandBusy: Another se push or se release works in this folder.
	LandBusy = ID{"land.busy"}
	// LandCheckout: A file that Git does not know stands where the other branch has a file of the same name.
	LandCheckout = ID{"land.checkout"}
	// LandHalfWay: An earlier se push or se release stopped half way. Your changes are safe.
	LandHalfWay = ID{"land.half-way"}
	// LandNothing: Your branch has nothing new to push.
	LandNothing = ID{"land.nothing"}
	// LandPushBlocked: More than one error stops the push. Nothing was pushed.
	LandPushBlocked = ID{"land.push.blocked"}
	// LandPutBack: SE could not give you back the files as they were before the push. They are safe in Git.
	LandPutBack = ID{"land.put-back"}
	// LandReleaseFailed: A step of the release failed, so nothing was released.
	LandReleaseFailed = ID{"land.release.failed"}
	// LandReleaseFindings: A release needs a clean project, and some findings are still open. Warnings count too.
	LandReleaseFindings = ID{"land.release.findings"}
	// LandReleaseNothing: Nothing changed since the last release.
	LandReleaseNothing = ID{"land.release.nothing"}
	// LandRemoteMoved: Somebody else pushed in the meantime, so the release was not pushed.
	LandRemoteMoved = ID{"land.remote.moved"}
	// LandRemoteNone: The project has no remote, so your work is on this machine only.
	LandRemoteNone = ID{"land.remote.none"}
	// LandRemoteRefused: The remote did not take the push. Nothing changed there.
	LandRemoteRefused = ID{"land.remote.refused"}
	// LandRemoteSilent: SE cannot read the project on its remote.
	LandRemoteSilent = ID{"land.remote.silent"}
	// LandUncommitted: You changed files and did not commit them. A release takes only what is committed and pushed.
	LandUncommitted = ID{"land.uncommitted"}
	// LearnBenchFailed: The benchmark could not time its task with the agent.
	LearnBenchFailed = ID{"learn.bench.failed"}
	// LearnRaidClosed: This entry of the list of risks is closed already.
	LearnRaidClosed = ID{"learn.raid.closed"}
	// LearnRaidEntry: The entry for the list of risks lacks something, or has a wrong value.
	LearnRaidEntry = ID{"learn.raid.entry"}
	// LearnRaidUnknown: The list of risks has no entry of this number.
	LearnRaidUnknown = ID{"learn.raid.unknown"}
	// LearnRetroFailed: The retro could not finish.
	LearnRetroFailed = ID{"learn.retro.failed"}
	// LogBadSession: The name of the session holds a character that no session has.
	LogBadSession = ID{"log.bad-session"}
	// LogFilter: SE cannot read what you search for in the log.
	LogFilter = ID{"log.filter"}
	// LogNoSession: The request names no session, and SE keeps one log for each.
	LogNoSession = ID{"log.no-session"}
	// LogNotFound: SE has no log of this session in this project. Old lines go when the log is full.
	LogNotFound = ID{"log.not-found"}
	// LogRead: SE cannot read its log.
	LogRead = ID{"log.read"}
	// LogWrite: SE could not write a line of its log. The work goes on, and the log has a gap.
	LogWrite = ID{"log.write"}
	// McpArgsInvalid: The arguments of the tool do not fit its schema.
	McpArgsInvalid = ID{"mcp.args.invalid"}
	// McpFailed: The connection between your agent and SE stopped with an error.
	McpFailed = ID{"mcp.failed"}
	// MsgContractCompile: The descriptions of SE's messages, which are built into SE, do not load. This copy of SE is broken.
	MsgContractCompile = ID{"msg.contract.compile"}
	// MsgContractFrame: A part of SE got something that is no message of SE.
	MsgContractFrame = ID{"msg.contract.frame"}
	// MsgContractNames: The list of the names that SE's parts use to talk to each other does not load. This copy of SE is broken.
	MsgContractNames = ID{"msg.contract.names"}
	// MsgRuleAbsent: A message between two parts of SE has a field that does not belong to it.
	MsgRuleAbsent = ID{"msg.rule.absent"}
	// MsgRuleBound: A message between two parts of SE has a number that is too small or too large.
	MsgRuleBound = ID{"msg.rule.bound"}
	// MsgRuleEntry: A message between two parts of SE has a list with a wrong entry.
	MsgRuleEntry = ID{"msg.rule.entry"}
	// MsgRuleEnum: A message between two parts of SE has a value that is not allowed there.
	MsgRuleEnum = ID{"msg.rule.enum"}
	// MsgRuleField: A message between two parts of SE has a field that nobody knows.
	MsgRuleField = ID{"msg.rule.field"}
	// MsgRuleGiven: A message between two parts of SE lacks a list that it must have.
	MsgRuleGiven = ID{"msg.rule.given"}
	// MsgRuleKind: A message between two parts of SE has a value of the wrong kind, such as a text in place of a number.
	MsgRuleKind = ID{"msg.rule.kind"}
	// MsgRuleMissing: A message between two parts of SE lacks a field that it must have.
	MsgRuleMissing = ID{"msg.rule.missing"}
	// MsgRuleText: A message between two parts of SE lacks a text that it must have.
	MsgRuleText = ID{"msg.rule.text"}
	// MsgType: A part of SE got a message of a kind that it does not take.
	MsgType = ID{"msg.type"}
	// MsgVersion: Two parts of SE of different versions talk to each other, and one does not read the messages of the other.
	MsgVersion = ID{"msg.version"}
	// NotesBadId: The number of the note holds a character that no number of a note has.
	NotesBadId = ID{"notes.bad-id"}
	// NotesNoContent: A note came without its text or without its session, so SE does not keep it.
	NotesNoContent = ID{"notes.no-content"}
	// NotesNoId: The part of SE that keeps the notes gave no answer that names the note. The note may be lost.
	NotesNoId = ID{"notes.no-id"}
	// NotesNoProject: This folder is no SE project, so SE keeps no note here.
	NotesNoProject = ID{"notes.no-project"}
	// NotesNoSession: A note belongs to the session in which you write it, and this one comes from no session.
	NotesNoSession = ID{"notes.no-session"}
	// NotesNoTarget: SE collects notes for a gate or for a retro, and the request names neither.
	NotesNoTarget = ID{"notes.no-target"}
	// NotesNoText: The note is empty.
	NotesNoText = ID{"notes.no-text"}
	// NotesNotFound: SE keeps no note with this number on this machine. It may be deleted.
	NotesNotFound = ID{"notes.not-found"}
	// NotesOp: A part of SE asked for something that nobody can do with a note.
	NotesOp = ID{"notes.op"}
	// NotesParse: A kept note is damaged, and SE cannot read it.
	NotesParse = ID{"notes.parse"}
	// NotesPersonOnly: The list of your open notes is for you alone. An agent does not read it.
	NotesPersonOnly = ID{"notes.person-only"}
	// NotesReportForm: SE cannot read the report on the notes, because its form was changed.
	NotesReportForm = ID{"notes.report.form"}
	// NotesReportIncomplete: The report on the notes still has empty fields.
	NotesReportIncomplete = ID{"notes.report.incomplete"}
	// NotesReportIssue: The report names an issue that SE could not read.
	NotesReportIssue = ID{"notes.report.issue"}
	// NotesReportUnreadable: SE cannot open the report that it drafted from the notes.
	NotesReportUnreadable = ID{"notes.report.unreadable"}
	// NotesTaken: Another note has the same number already. SE keeps the first one.
	NotesTaken = ID{"notes.taken"}
	// NotesWrite: SE cannot store or read the notes on this machine.
	NotesWrite = ID{"notes.write"}
	// PagesChoice: The page does not have the choice that you made.
	PagesChoice = ID{"pages.choice"}
	// PagesCopies: SE cannot take the copy of a page that you gave back.
	PagesCopies = ID{"pages.copies"}
	// PagesSnapshotBroken: The file is not the copy of the page that SE made.
	PagesSnapshotBroken = ID{"pages.snapshot.broken"}
	// PagesSnapshotLoads: The copy of the page would load something from the network, and a copy must work without it.
	PagesSnapshotLoads = ID{"pages.snapshot.loads"}
	// PagesSnapshotNone: Nobody said what a copy of this page holds, so SE makes none.
	PagesSnapshotNone = ID{"pages.snapshot.none"}
	// PagesUnknown: SE has no page of this name.
	PagesUnknown = ID{"pages.unknown"}
	// PrivateKind: SE does not know what kind of text is about to leave the machine, so it does not check it.
	PrivateKind = ID{"private.kind"}
	// PrivateList: A line of your list of private words is no pattern that SE can read.
	PrivateList = ID{"private.list"}
	// PrivateNote: A note of yours was about to leave this machine as you wrote it. SE stopped it.
	PrivateNote = ID{"private.note"}
	// ProcessAct: A part of SE asked for the yes of a person for something that needs none.
	ProcessAct = ID{"process.act"}
	// ProcessGate: The process has no gate of this name.
	ProcessGate = ID{"process.gate"}
	// ProcessModuleName: The name does not work for a module.
	ProcessModuleName = ID{"process.module.name"}
	// ProcessPersonOnly: Only a person may do this, never an agent.
	ProcessPersonOnly = ID{"process.person-only"}
	// ProcessRefused: SE does not let this through. The line says why.
	ProcessRefused = ID{"process.refused"}
	// ProgramsAskInvalid: The request names a program that SE does not run, or gives its arguments in a wrong form.
	ProgramsAskInvalid = ID{"programs.ask.invalid"}
	// ProgramsAskNewer: The request is of another version than this se reads.
	ProgramsAskNewer = ID{"programs.ask.newer"}
	// ProgramsRunFailed: The program did not start.
	ProgramsRunFailed = ID{"programs.run.failed"}
	// ReleaseBadAsk: A part of SE asked for a release in a form that does not work.
	ReleaseBadAsk = ID{"release.bad-ask"}
	// ReleaseBadStatus: SE cannot tell how far the release is.
	ReleaseBadStatus = ID{"release.bad-status"}
	// ReleaseMergeFailed: Git could not join the main branch and the release branch.
	ReleaseMergeFailed = ID{"release.merge-failed"}
	// ReleaseNewerStatus: A newer SE than yours started the release.
	ReleaseNewerStatus = ID{"release.newer-status"}
	// ReleaseNoStart: The release could not start.
	ReleaseNoStart = ID{"release.no-start"}
	// ReleaseRunning: A release runs already.
	ReleaseRunning = ID{"release.running"}
	// ResolveCommandPlace: A module declares a command and does not say where it can be typed.
	ResolveCommandPlace = ID{"resolve.command.place"}
	// ResolveCommandPurpose: A module declares a command and does not say what the command is for.
	ResolveCommandPurpose = ID{"resolve.command.purpose"}
	// ResolveDeclaredTwice: Two modules declare the same command, setting, guard, error or name.
	ResolveDeclaredTwice = ID{"resolve.declared-twice"}
	// ResolveHelpSee: A help text points to a command that no module has.
	ResolveHelpSee = ID{"resolve.help.see"}
	// ResolveLinkDirect: The file se.yaml connects two modules directly. It works, but a third module cannot join.
	ResolveLinkDirect = ID{"resolve.link.direct"}
	// ResolveLinkUnknown: The file se.yaml connects a module or a port that the project does not have.
	ResolveLinkUnknown = ID{"resolve.link.unknown"}
	// ResolveManifest: A module.yaml breaks a rule of its form, so SE does not use the module.
	ResolveManifest = ID{"resolve.manifest"}
	// ResolveManifestUnreadable: SE cannot open a module.yaml.
	ResolveManifestUnreadable = ID{"resolve.manifest.unreadable"}
	// ResolveNameMissing: A module needs something that no module of the project gives.
	ResolveNameMissing = ID{"resolve.name.missing"}
	// ResolveNameUnknown: A port of a module names something that SE's list of standard names does not have.
	ResolveNameUnknown = ID{"resolve.name.unknown"}
	// ResolveOwnsTwo: Two modules say that the same file or folder is theirs.
	ResolveOwnsTwo = ID{"resolve.owns.two"}
	// ResolvePortBad: SE cannot connect the port of a module, because its declaration is wrong.
	ResolvePortBad = ID{"resolve.port.bad"}
	// ResolveProject: SE cannot read se.yaml, so it does not know how the modules of the project connect.
	ResolveProject = ID{"resolve.project"}
	// ResolveTypeMismatch: A port of a module has another type than the name that it is connected to.
	ResolveTypeMismatch = ID{"resolve.type.mismatch"}
	// ResolveWriterTwo: Two modules give the same value, or answer the same request. Only one may.
	ResolveWriterTwo = ID{"resolve.writer.two"}
	// SeUnexpected: SE met an error that no part of it names.
	SeUnexpected = ID{"se.unexpected"}
	// SettingsComponentConflict: Two parts of the project ask for versions of one component that do not fit together.
	SettingsComponentConflict = ID{"settings.component.conflict"}
	// SettingsComponentCopy: The folder that you named as your copy of a component is not a copy that SE can use.
	SettingsComponentCopy = ID{"settings.component.copy"}
	// SettingsComponentList: The list components in se.yaml is not written in the form that SE reads.
	SettingsComponentList = ID{"settings.component.list"}
	// SettingsComponentLock: SE cannot read se.lock, the list of the releases that it chose.
	SettingsComponentLock = ID{"settings.component.lock"}
	// SettingsComponentNotFound: None of the remotes of this clone leads to a release of the component that fits.
	SettingsComponentNotFound = ID{"settings.component.not-found"}
	// SettingsComponentPin: SE cannot read the version that is asked for a component.
	SettingsComponentPin = ID{"settings.component.pin"}
	// SettingsComponentRelease: SE cannot read the chosen release of a component from its remote.
	SettingsComponentRelease = ID{"settings.component.release"}
	// SettingsComponentRemotes: Git does not say which remotes this clone has, and SE looks for components there.
	SettingsComponentRemotes = ID{"settings.component.remotes"}
	// SettingsComponentUnused: You named a folder for a component that the project does not use.
	SettingsComponentUnused = ID{"settings.component.unused"}
	// SettingsFileField: A setting that is written over several lines has a part that SE does not know.
	SettingsFileField = ID{"settings.file.field"}
	// SettingsFileForm: A settings file is not written as key: value lines, so SE does not use it.
	SettingsFileForm = ID{"settings.file.form"}
	// SettingsFileUnreadable: SE cannot open a settings file. Until it can, the values of that file do not count.
	SettingsFileUnreadable = ID{"settings.file.unreadable"}
	// SettingsKeyMany: The name fits more than one setting. SE changes many at once only when you say so.
	SettingsKeyMany = ID{"settings.key.many"}
	// SettingsKeyMoved: The key belongs to a module of SE, and it stands at the top of se.yaml. There it has no effect.
	SettingsKeyMoved = ID{"settings.key.moved"}
	// SettingsKeyOld: An older part of SE keeps this setting, and se cfg does not reach it.
	SettingsKeyOld = ID{"settings.key.old"}
	// SettingsKeyTwice: A settings file sets the same key two times, so nobody can tell which value counts.
	SettingsKeyTwice = ID{"settings.key.twice"}
	// SettingsKeyUnknown: No setting has this name.
	SettingsKeyUnknown = ID{"settings.key.unknown"}
	// SettingsLocalEditable: The file se.yaml says where your own copy of a component is. That is true on your machine only.
	SettingsLocalEditable = ID{"settings.local.editable"}
	// SettingsLocalKey: The file for your local paths holds a setting that belongs to the whole project.
	SettingsLocalKey = ID{"settings.local.key"}
	// SettingsLocalPath: An entry in the file for your local paths names a component and no folder.
	SettingsLocalPath = ID{"settings.local.path"}
	// SettingsLocalTracked: Git keeps the file with your local paths. These paths are right on your machine only.
	SettingsLocalTracked = ID{"settings.local.tracked"}
	// SettingsModuleUnknown: The key stands in se.yaml under a module that it does not belong to, so it has no effect.
	SettingsModuleUnknown = ID{"settings.module.unknown"}
	// SettingsNoChat: The command would change the setting for one chat, and a shell has no chat.
	SettingsNoChat = ID{"settings.no-chat"}
	// SettingsNoMark: The file se.yaml has no key project:, the mark of an SE project. Without it, the file can belong to another tool.
	SettingsNoMark = ID{"settings.no-mark"}
	// SettingsNoProject: This folder is no SE project, so SE keeps no settings here.
	SettingsNoProject = ID{"settings.no-project"}
	// SettingsNoReason: A change of a guard or of the project's settings needs a reason, so that others can follow it.
	SettingsNoReason = ID{"settings.no-reason"}
	// SettingsParamNoDefault: A module declares a setting that has no default value.
	SettingsParamNoDefault = ID{"settings.param.no-default"}
	// SettingsParamSchema: A module declares a setting whose rule for its values SE cannot read.
	SettingsParamSchema = ID{"settings.param.schema"}
	// SettingsPersonOnly: Only the person changes settings, never the agent.
	SettingsPersonOnly = ID{"settings.person-only"}
	// SettingsQuery: SE cannot read what you asked for. It takes a key, a key with *, or a filter.
	SettingsQuery = ID{"settings.query"}
	// SettingsValue: The setting does not take this value, so it has no effect.
	SettingsValue = ID{"settings.value"}
	// StateChangeClosed: The request for a change is closed already.
	StateChangeClosed = ID{"state.change.closed"}
	// StateChangeUnknown: The project has no request for a change with this number.
	StateChangeUnknown = ID{"state.change.unknown"}
	// StateForeign: This folder is no SE project, so SE writes nothing here.
	StateForeign = ID{"state.foreign"}
	// StateFormat: SE cannot read one of its own files in the project. Somebody may have changed it by hand.
	StateFormat = ID{"state.format"}
	// StateNewAlready: This folder is an SE project already.
	StateNewAlready = ID{"state.new.already"}
	// StateNewMark: SE cannot add its mark to the se.yaml that is here.
	StateNewMark = ID{"state.new.mark"}
	// StateNewName: A new project gets a folder of its name, and this name does not work for a folder.
	StateNewName = ID{"state.new.name"}
	// StateNewTaken: A file or a folder with this name is here already, and SE does not touch it.
	StateNewTaken = ID{"state.new.taken"}
	// StateNewWho: Git does not know your name and your email, and it needs them to keep your work.
	StateNewWho = ID{"state.new.who"}
	// StateNewer: A file of the project was written by a newer SE than yours.
	StateNewer = ID{"state.newer"}
	// StateProcess: SE cannot read the file that holds the steps of your process.
	StateProcess = ID{"state.process"}
	// StateRead: SE cannot read a file of the project.
	StateRead = ID{"state.read"}
	// StateStepDocuments: The step is not done, because the README does not lead to the list of the documents.
	StateStepDocuments = ID{"state.step.documents"}
	// StateStepEmpty: The step has written nothing yet, so there is nothing to keep.
	StateStepEmpty = ID{"state.step.empty"}
	// StateStepHeld: The output of the step is kept already, and nothing changed since then.
	StateStepHeld = ID{"state.step.held"}
	// StateStepIncomplete: The step is not done. Its output does not say everything that the step asks for.
	StateStepIncomplete = ID{"state.step.incomplete"}
	// StateStepTests: The step is not done, because its tests do not do what the step needs. Before the build they must fail, and after it they must pass.
	StateStepTests = ID{"state.step.tests"}
	// StateStepUnknown: The process of this project has no step of this name.
	StateStepUnknown = ID{"state.step.unknown"}
	// StateWrite: SE cannot write a file of the project.
	StateWrite = ID{"state.write"}
	// TestkitHub: A test names a caller that the wiring does not have, or scripts a reply that does not read. Only the tests of SE show this.
	TestkitHub = ID{"testkit.hub"}
	// TestkitPort: An element used the connection of another element. Only the tests of SE show this.
	TestkitPort = ID{"testkit.port"}
	// TestkitRefused: SE refused the call that a test made. Only the tests of SE show this.
	TestkitRefused = ID{"testkit.refused"}
	// TestkitScript: An element made a call that its test does not expect. Only the tests of SE show this.
	TestkitScript = ID{"testkit.script"}
	// TestsSandboxClone: The copy of the sandbox repository cannot be put back to its start.
	TestsSandboxClone = ID{"tests.sandbox.clone"}
	// TestsSandboxUrl: The tests of SE that change a repository run only in the one that is made for them.
	TestsSandboxUrl = ID{"tests.sandbox.url"}
	// TestselFailed: SE could not run the tests to their end.
	TestselFailed = ID{"testsel.failed"}
	// TestselGoldenNone: No stored result changed. The test stores none, or it is the same as before.
	TestselGoldenNone = ID{"testsel.golden.none"}
	// TestselNoCommit: The project has no commit yet, and SE tests what changed since the last one.
	TestselNoCommit = ID{"testsel.no-commit"}
	// TestselRed: Tests fail, so SE does not go on.
	TestselRed = ID{"testsel.red"}
	// TestselResultsNone: SE has no result of the tests for this state of the project.
	TestselResultsNone = ID{"testsel.results.none"}
	// TestselResultsUnkept: SE could not store the results of the tests.
	TestselResultsUnkept = ID{"testsel.results.unkept"}
	// TestselStopped: The tests could not run, so nobody knows whether they pass.
	TestselStopped = ID{"testsel.stopped"}
	// TestselUnknown: No test or function fits this name.
	TestselUnknown = ID{"testsel.unknown"}
	// ToolsBuildFailed: Go could not build the source of the side tool.
	ToolsBuildFailed = ID{"tools.build-failed"}
	// ToolsNoGo: SE builds a side tool with Go on its first call, and Go cannot run.
	ToolsNoGo = ID{"tools.no-go"}
	// ToolsNotBuilt: This copy of SE does not hold the side tool.
	ToolsNotBuilt = ID{"tools.not-built"}
	// VcAsk: A part of SE asked for a Git operation in a form that does not work.
	VcAsk = ID{"vc.ask"}
	// VcBranchDefault: You are on the main branch, and work never goes there directly.
	VcBranchDefault = ID{"vc.branch.default"}
	// VcBranchNone: No branch is checked out, so SE does not know where your work belongs.
	VcBranchNone = ID{"vc.branch.none"}
	// VcChangeIncomplete: A request for a change needs a title, and a reason when you close it.
	VcChangeIncomplete = ID{"vc.change.incomplete"}
	// VcChangeOther: The ID belongs to something else than a request for a change.
	VcChangeOther = ID{"vc.change.other"}
	// VcConflict: Two branches changed the same lines, so Git cannot join them.
	VcConflict = ID{"vc.conflict"}
	// VcCreateExists: This folder is a Git repository already, and SE does not make a second one.
	VcCreateExists = ID{"vc.create.exists"}
	// VcCreateLocalFailed: The repository on GitHub is there, but the one on this machine failed.
	VcCreateLocalFailed = ID{"vc.create.local-failed"}
	// VcCreateNameTaken: GitHub does not take the name of the repository. You may have one with this name.
	VcCreateNameTaken = ID{"vc.create.name-taken"}
	// VcCreateNoToken: SE may not make a repository on GitHub for you, because it has no right to.
	VcCreateNoToken = ID{"vc.create.no-token"}
	// VcDecisionIncomplete: A decision needs a title, two or more options, the choice and its reason.
	VcDecisionIncomplete = ID{"vc.decision.incomplete"}
	// VcDecisionUnknown: The project has no decision with this ID.
	VcDecisionUnknown = ID{"vc.decision.unknown"}
	// VcDefaultNone: Git does not say which branch is the main branch of the project.
	VcDefaultNone = ID{"vc.default.none"}
	// VcGit: Git could not do a step that SE needs. The line gives the words of Git.
	VcGit = ID{"vc.git"}
	// VcIdCount: SE gives a limited number of new IDs at once.
	VcIdCount = ID{"vc.id.count"}
	// VcIdIndex: SE cannot see which IDs the project uses already, so it gives no new one.
	VcIdIndex = ID{"vc.id.index"}
	// VcIdLedger: SE cannot read or write its list of the IDs that it gave on this machine.
	VcIdLedger = ID{"vc.id.ledger"}
	// VcIdNew: The project does not use IDs with this first part yet.
	VcIdNew = ID{"vc.id.new"}
	// VcIdPrefix: The first part of an ID is 1 to 4 letters, such as REQ or D.
	VcIdPrefix = ID{"vc.id.prefix"}
	// VcIdRandom: The machine gave no random number, and SE needs one for a new ID.
	VcIdRandom = ID{"vc.id.random"}
	// VcMoved: Somebody else pushed to this branch in the meantime.
	VcMoved = ID{"vc.moved"}
	// VcNoRepository: This folder is in no Git repository, and SE keeps its work in Git.
	VcNoRepository = ID{"vc.no-repository"}
	// VcOwner: Git does not work in this folder, because it belongs to another user of the machine.
	VcOwner = ID{"vc.owner"}
	// VcPathUnknown: The commit does not hold this file.
	VcPathUnknown = ID{"vc.path.unknown"}
	// VcRefUnknown: The project has no branch, tag or commit of this name.
	VcRefUnknown = ID{"vc.ref.unknown"}
	// WorkAsk: A part of SE asked for the next step in a form that does not work.
	WorkAsk = ID{"work.ask"}
)
