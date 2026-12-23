// Code generated from the errors: lists of the module manifests by se test --update se/internal/errid. DO NOT EDIT.

package errid

const (
	// AgentArtifactAsk: The request for the notes artifact lacks a part, or asks for something that is not there.
	AgentArtifactAsk known = "agent.artifact.ask"
	// AgentArtifactChanged: The note changed in the notes artifact since SE read it.
	AgentArtifactChanged known = "agent.artifact.changed"
	// AgentArtifactNone: The session has no artifact tools, so it cannot keep notes in an artifact.
	AgentArtifactNone known = "agent.artifact.none"
	// AgentArtifactUnread: SE deletes a note only after it read it in the notes artifact.
	AgentArtifactUnread known = "agent.artifact.unread"
	// AgentArtifactUnseen: The session did not yet write or read the note in the notes artifact.
	AgentArtifactUnseen known = "agent.artifact.unseen"
	// AgentCommandGroup: The word names a group of commands, not one command.
	AgentCommandGroup known = "agent.command.group"
	// AgentCommandPlace: The command cannot be typed in a session.
	AgentCommandPlace known = "agent.command.place"
	// AgentHookInvalid: An entry of SE's hook table is none that the harness takes, so SE writes no hooks.
	AgentHookInvalid known = "agent.hook.invalid"
	// AgentStatusNewer: The status is of a newer SE than the one that reads it.
	AgentStatusNewer known = "agent.status.newer"
	// AgentTranscriptHarness: SE reads the transcripts of Claude Code only.
	AgentTranscriptHarness known = "agent.transcript.harness"
	// AgentVerdictNone: The check of a tool call gave no verdict, so the call passed unchecked.
	AgentVerdictNone known = "agent.verdict.none"
	// AgentWorkspaceClosed: The hub does not open the project of the session, so SE checks no call of the agent there.
	AgentWorkspaceClosed known = "agent.workspace.closed"
	// AppHook: The agent called SE, and SE could not read what the agent sent.
	AppHook known = "app.hook"
	// AppReleasePlace: The background part of a release was started in a place where it cannot work.
	AppReleasePlace known = "app.release.place"
	// AppShowcaseAgent: The showcase runs with an AI agent, and SE finds none on this machine.
	AppShowcaseAgent known = "app.showcase.agent"
	// AppShowcaseFolder: SE cannot make the folder for the showcase.
	AppShowcaseFolder known = "app.showcase.folder"
	// BenchmarkBadAsk: A part of SE asked for a benchmark in a form that does not work.
	BenchmarkBadAsk known = "benchmark.bad-ask"
	// BenchmarkEmptySuite: The benchmark has no tasks.
	BenchmarkEmptySuite known = "benchmark.empty-suite"
	// BenchmarkNoOutcomes: This copy of SE cannot tell whether a task was solved.
	BenchmarkNoOutcomes known = "benchmark.no-outcomes"
	// BenchmarkNoSession: The benchmark could not start a session of the agent.
	BenchmarkNoSession known = "benchmark.no-session"
	// BenchmarkRecording: The recording of a session is not complete, so SE cannot play it again.
	BenchmarkRecording known = "benchmark.recording"
	// BenchmarkReplay: SE could not play the recording of a session.
	BenchmarkReplay known = "benchmark.replay"
	// BenchmarkSuiteUnreadable: SE cannot read the tasks of the benchmark.
	BenchmarkSuiteUnreadable known = "benchmark.suite-unreadable"
	// BenchmarkTaskChanged: A task changed while the benchmark ran, so its numbers mean nothing.
	BenchmarkTaskChanged known = "benchmark.task-changed"
	// ChecksAsk: A part of SE asked for a check in a form that does not work.
	ChecksAsk known = "checks.ask"
	// ChecksFailed: The checks could not run to their end.
	ChecksFailed known = "checks.failed"
	// ChecksFileUnknown: The project has no file of this name.
	ChecksFileUnknown known = "checks.file.unknown"
	// ChecksFindingClosed: A check of SE made a finding without a cause. This is a fault of SE.
	ChecksFindingClosed known = "checks.finding.closed"
	// ChecksFindingRule: A check of SE made a finding without saying what it expects. This is a fault of SE.
	ChecksFindingRule known = "checks.finding.rule"
	// ChecksFindingTwice: A check of SE made two findings with one name. This is a fault of SE.
	ChecksFindingTwice known = "checks.finding.twice"
	// ChecksFindings: SE cannot read or keep the list of its findings.
	ChecksFindings known = "checks.findings"
	// ChecksFitsNoReason: You say that something still fits, and others need to know why.
	ChecksFitsNoReason known = "checks.fits.no-reason"
	// ChecksFitsNothingOpen: Nobody asked for a look at this item, so there is nothing to close.
	ChecksFitsNothingOpen known = "checks.fits.nothing-open"
	// ChecksInput: A check lacks something that it needs, so it could not check.
	ChecksInput known = "checks.input"
	// ChecksOutside: The file is not in this project, so SE does not check it.
	ChecksOutside known = "checks.outside"
	// ChecksTraceUnknown: Nothing in the project has this ID.
	ChecksTraceUnknown known = "checks.trace.unknown"
	// ChecksTraceUnread: SE cannot read which work rests on which requirement.
	ChecksTraceUnread known = "checks.trace.unread"
	// CliCommandUnknown: SE has no command of this name.
	CliCommandUnknown known = "cli.command.unknown"
	// CliDeclined: SE asked for a yes and did not get one, so nothing changed.
	CliDeclined known = "cli.declined"
	// CliInputTwice: Two parts of the command want to read the same input, and it can be read only once.
	CliInputTwice known = "cli.input.twice"
	// CliInputUnreadable: SE cannot read the text that you gave as a file or from another program.
	CliInputUnreadable known = "cli.input.unreadable"
	// CliNotBuilt: The command is known, but this copy of SE does not have the part that does it.
	CliNotBuilt known = "cli.not-built"
	// CliPlace: The command exists, but not in this place. Some commands work only in the shell, some only in the chat.
	CliPlace known = "cli.place"
	// CliTerminal: Only a person may do this, and SE can ask you for your yes only in a terminal.
	CliTerminal known = "cli.terminal"
	// CliUsage: SE does not understand the words after the command.
	CliUsage known = "cli.usage"
	// DocAdapter: SE makes pages as html or as markdown, and you asked for something else.
	DocAdapter known = "doc.adapter"
	// DocArgs: A part of the request for the document is missing or cannot be read.
	DocArgs known = "doc.args"
	// DocCodeUntrusted: A module of the project brings code of its own, and nobody said yet that you trust it.
	DocCodeUntrusted known = "doc.code.untrusted"
	// DocDerived: The commit would take a page that SE made from a document or another item. Such a page goes out of date when its source changes.
	DocDerived known = "doc.derived"
	// DocExists: There is a document at this path already, and SE does not write over it.
	DocExists known = "doc.exists"
	// DocMissingHome: The project has no document at this path.
	DocMissingHome known = "doc.missing-home"
	// DocPage: The file is not a page that SE made from a document.
	DocPage known = "doc.page"
	// DocPatch: The change does not fit the document, so nothing changed.
	DocPatch known = "doc.patch"
	// DocPath: A document has to be a .md file inside the project, and a page made from it another file beside it.
	DocPath known = "doc.path"
	// DocPullPushonly: Changes on this kind of page cannot come back into the document.
	DocPullPushonly known = "doc.pull.pushonly"
	// DocRefused: The document does not say everything that its form asks for, or says it in a wrong way.
	DocRefused known = "doc.refused"
	// DocTemplate: SE cannot use the form that the document names.
	DocTemplate known = "doc.template"
	// DocTemplateConflict: A form of your own contradicts the form that it builds on. It may only ask for more.
	DocTemplateConflict known = "doc.template.conflict"
	// DocTrust: You trust a version of a module that the project does not use.
	DocTrust known = "doc.trust"
	// DocWrite: SE cannot write the document or its history.
	DocWrite known = "doc.write"
	// GuidanceBroken: SE cannot read the guidance that came with it.
	GuidanceBroken known = "guidance.broken"
	// GuidanceNoStep: No step is open, so there is no guidance to explain.
	GuidanceNoStep known = "guidance.no-step"
	// HelpQuestion: SE takes one question at a time.
	HelpQuestion known = "help.question"
	// HelpTemplates: SE cannot read the forms of its documents, so it cannot explain their fields.
	HelpTemplates known = "help.templates"
	// HubAskInvalid: A request to the hub lacks a field that it needs.
	HubAskInvalid known = "hub.ask.invalid"
	// HubClaimUnanswered: The hub did not count the users of a resource.
	HubClaimUnanswered known = "hub.claim.unanswered"
	// HubClaimUnknown: The hub cannot tell which workspace uses the resource.
	HubClaimUnknown known = "hub.claim.unknown"
	// HubConnection: The connection to the hub failed.
	HubConnection known = "hub.connection"
	// HubContractsNone: The hub was opened without the contracts of SE.
	HubContractsNone known = "hub.contracts.none"
	// HubDefaultBroken: The start value of a name in the contracts of SE does not read.
	HubDefaultBroken known = "hub.default.broken"
	// HubLeaves: The hub makes place for a new one.
	HubLeaves known = "hub.leaves"
	// HubLock: The hub cannot take its lock in the runtime folder of SE.
	HubLock known = "hub.lock"
	// HubMessageSize: The message is larger than the hub takes.
	HubMessageSize known = "hub.message.size"
	// HubMessageType: A module sent a message of another type than the name carries.
	HubMessageType known = "hub.message.type"
	// HubModuleBroken: The module failed three times within a minute, so the hub waits a minute.
	HubModuleBroken known = "hub.module.broken"
	// HubModuleDisabled: The module is switched off.
	HubModuleDisabled known = "hub.module.disabled"
	// HubModuleHello: The program of a module is of another version than the hub and the install record.
	HubModuleHello known = "hub.module.hello"
	// HubModuleStart: The program of a module does not start.
	HubModuleStart known = "hub.module.start"
	// HubModuleStarting: The module starts and cannot answer yet.
	HubModuleStarting known = "hub.module.starting"
	// HubModuleStopped: The module stopped while it answered.
	HubModuleStopped known = "hub.module.stopped"
	// HubModuleUnknown: The project has no module of this name.
	HubModuleUnknown known = "hub.module.unknown"
	// HubModulesBroken: The install record of the workspace's own modules does not read.
	HubModulesBroken known = "hub.modules.broken"
	// HubModulesNone: The folder with the workspace's own modules has no install record.
	HubModulesNone known = "hub.modules.none"
	// HubNameFamily: A module wrote a whole family of values. It writes one member.
	HubNameFamily known = "hub.name.family"
	// HubNameKind: The name is of another kind than the operation, such as a value that is called like a request.
	HubNameKind known = "hub.name.kind"
	// HubNameLead: A module used a name that another module leads. Each name has one lead.
	HubNameLead known = "hub.name.lead"
	// HubNameUnbound: A module used a name that no port of its module.yaml is bound to.
	HubNameUnbound known = "hub.name.unbound"
	// HubNameUnknown: The contracts of SE define no value or request of this name.
	HubNameUnknown known = "hub.name.unknown"
	// HubNone: The hub of this machine does not answer.
	HubNone known = "hub.none"
	// HubPortConfig: The hooks of SE read their port from the file hook.json, which cannot be read.
	HubPortConfig known = "hub.port.config"
	// HubPortNone: The hooks of SE reach it on one port of this machine. Every port of its range is in use.
	HubPortNone known = "hub.port.none"
	// HubPortTaken: The hooks of SE reach it on one port of this machine. Another program holds the port, so the hooks do not run and SE does not check your work.
	HubPortTaken known = "hub.port.taken"
	// HubRegister: The hub gave no token for this workspace.
	HubRegister known = "hub.register"
	// HubReplyBroken: The programs of SE on the two sides of the hub do not read each other.
	HubReplyBroken known = "hub.reply.broken"
	// HubResponderFailed: The module that answers the request failed.
	HubResponderFailed known = "hub.responder.failed"
	// HubResponderTwice: Two responders answer one request.
	HubResponderTwice known = "hub.responder.twice"
	// HubRuns: A hub runs on this machine already, and one is enough.
	HubRuns known = "hub.runs"
	// HubSetGroup: A change gave a member of a group that it did not name.
	HubSetGroup known = "hub.set.group"
	// HubSetWhole: The value has no groups, so it is read and written as a whole.
	HubSetWhole known = "hub.set.whole"
	// HubStartClaim: SE cannot write in its runtime folder, so it starts no hub.
	HubStartClaim known = "hub.start.claim"
	// HubStartFailed: The program of the hub did not start.
	HubStartFailed known = "hub.start.failed"
	// HubStartLate: The hub started and did not answer in time.
	HubStartLate known = "hub.start.late"
	// HubTokenNone: The program was started without the token of its workspace.
	HubTokenNone known = "hub.token.none"
	// HubTokenUnknown: The hub does not know the token that the program has. The token is an old one.
	HubTokenUnknown known = "hub.token.unknown"
	// HubUnanswered: No part of SE answered the request, or not in time. The part may still do the request.
	HubUnanswered known = "hub.unanswered"
	// HubValuesBroken: The entry of the value does not read. Two versions of se may write it.
	HubValuesBroken known = "hub.values.broken"
	// HubValuesClosed: The hub cannot open the values of the workspace.
	HubValuesClosed known = "hub.values.closed"
	// HubValuesNone: The hub holds no entry of the value. A newer se may have reset the values.
	HubValuesNone known = "hub.values.none"
	// HubValuesWrite: The hub refuses to take a value again and again, though nobody else writes it.
	HubValuesWrite known = "hub.values.write"
	// HubWorkspaceInvalid: The variable SE_WORKSPACE holds a name that is no workspace.
	HubWorkspaceInvalid known = "hub.workspace.invalid"
	// InstallComponentNone: This part of SE is not installed.
	InstallComponentNone known = "install.component.none"
	// InstallComponentUnknown: SE has no part of this name.
	InstallComponentUnknown known = "install.component.unknown"
	// InstallDoor: SE cannot write the file that tells the agent how to reach it.
	InstallDoor known = "install.door"
	// InstallNone: SE is not installed on this machine.
	InstallNone known = "install.none"
	// InstallPackageFailed: A program that SE needs did not install.
	InstallPackageFailed known = "install.package.failed"
	// InstallPackageRefused: SE may not install this program for you.
	InstallPackageRefused known = "install.package.refused"
	// InstallPackages: SE cannot see which programs are installed on this machine.
	InstallPackages known = "install.packages"
	// InstallRecord: SE cannot read its record of what is installed.
	InstallRecord known = "install.record"
	// InstallRegister: SE cannot add itself to the settings of your AI agent.
	InstallRegister known = "install.register"
	// InstallReleaseUnknown: SE has no release of this number.
	InstallReleaseUnknown known = "install.release.unknown"
	// InstallRemove: SE could not remove everything.
	InstallRemove known = "install.remove"
	// InstallSource: SE cannot get its releases or its programs.
	InstallSource known = "install.source"
	// InstallUpdateFailed: SE did not take its new version. The installed one stays.
	InstallUpdateFailed known = "install.update.failed"
	// InstallUpdateFolder: SE does not know the RUNME.cmd that installed it, and only that one can update it.
	InstallUpdateFolder known = "install.update.folder"
	// InstallWrite: SE cannot write its files on this machine.
	InstallWrite known = "install.write"
	// ItemsAsk: A part of SE asked for documents of the project in a form that does not work.
	ItemsAsk known = "items.ask"
	// ItemsFilter: SE cannot read what you search for.
	ItemsFilter known = "items.filter"
	// ItemsForm: You can answer on a page only in a form that SE made for it.
	ItemsForm known = "items.form"
	// ItemsFrontMatter: The head of the document, between the two lines ---, is damaged.
	ItemsFrontMatter known = "items.front-matter"
	// ItemsIndex: SE could not read the documents of the project.
	ItemsIndex known = "items.index"
	// ItemsOwner: This document belongs to another part of SE, so it was not changed.
	ItemsOwner known = "items.owner"
	// ItemsPath: A document of the project is a .md file inside the project.
	ItemsPath known = "items.path"
	// ItemsStarting: SE reads the documents of the project for the first time. In a large project this takes a while.
	ItemsStarting known = "items.starting"
	// ItemsUnknown: SE does not know a document at this path.
	ItemsUnknown known = "items.unknown"
	// LandApart: Your branch and the one on the remote both have commits that the other lacks.
	LandApart known = "land.apart"
	// LandBranchCard: This project works with cards, and the work of a card is pushed from its own branch.
	LandBranchCard known = "land.branch.card"
	// LandBranchHeld: The branch cannot move, because another folder of yours has it open with changes.
	LandBranchHeld known = "land.branch.held"
	// LandBusy: Another se push or se release works in this folder.
	LandBusy known = "land.busy"
	// LandCheckout: A file that Git does not know stands where the other branch has a file of the same name.
	LandCheckout known = "land.checkout"
	// LandHalfWay: An earlier se push or se release stopped half way. Your changes are safe.
	LandHalfWay known = "land.half-way"
	// LandNothing: Your branch has nothing new to push.
	LandNothing known = "land.nothing"
	// LandPushBlocked: More than one error stops the push. Nothing was pushed.
	LandPushBlocked known = "land.push.blocked"
	// LandPutBack: SE could not give you back the files as they were before the push. They are safe in Git.
	LandPutBack known = "land.put-back"
	// LandReleaseFailed: A step of the release failed, so nothing was released.
	LandReleaseFailed known = "land.release.failed"
	// LandReleaseFindings: A release needs a clean project, and some findings are still open. Warnings count too.
	LandReleaseFindings known = "land.release.findings"
	// LandReleaseNothing: Nothing changed since the last release.
	LandReleaseNothing known = "land.release.nothing"
	// LandRemoteMoved: Somebody else pushed in the meantime, so the release was not pushed.
	LandRemoteMoved known = "land.remote.moved"
	// LandRemoteNone: The project has no remote, so your work is on this machine only.
	LandRemoteNone known = "land.remote.none"
	// LandRemoteRefused: The remote did not take the push. Nothing changed there.
	LandRemoteRefused known = "land.remote.refused"
	// LandRemoteSilent: SE cannot read the project on its remote.
	LandRemoteSilent known = "land.remote.silent"
	// LandUncommitted: You changed files and did not commit them. A release takes only what is committed and pushed.
	LandUncommitted known = "land.uncommitted"
	// LearnBenchFailed: The benchmark could not time its task with the agent.
	LearnBenchFailed known = "learn.bench.failed"
	// LearnRaidClosed: This entry of the list of risks is closed already.
	LearnRaidClosed known = "learn.raid.closed"
	// LearnRaidEntry: The entry for the list of risks lacks something, or has a wrong value.
	LearnRaidEntry known = "learn.raid.entry"
	// LearnRaidUnknown: The list of risks has no entry of this number.
	LearnRaidUnknown known = "learn.raid.unknown"
	// LearnRetroAnswer: The answer does not fit the decision, so SE did not write it.
	LearnRetroAnswer known = "learn.retro.answer"
	// LearnRetroDecision: The newest retro has no decision of this name.
	LearnRetroDecision known = "learn.retro.decision"
	// LearnRetroFailed: The retro could not finish.
	LearnRetroFailed known = "learn.retro.failed"
	// LearnRetroNone: There is no retro on this machine, so there is no decision to answer.
	LearnRetroNone known = "learn.retro.none"
	// LearnRetroPersonOnly: A decision of a retro is for the person alone. An agent does not answer it.
	LearnRetroPersonOnly known = "learn.retro.person-only"
	// LogBadSession: The name of the session holds a character that no session has.
	LogBadSession known = "log.bad-session"
	// LogFilter: SE cannot read what you search for in the log.
	LogFilter known = "log.filter"
	// LogNoSession: The request names no session, and SE keeps one log for each.
	LogNoSession known = "log.no-session"
	// LogNotFound: SE has no log of this session in this project. Old lines go when the log is full.
	LogNotFound known = "log.not-found"
	// LogRead: SE cannot read its log.
	LogRead known = "log.read"
	// LogWrite: SE could not write a line of its log. The work goes on, and the log has a gap.
	LogWrite known = "log.write"
	// McpArgsInvalid: The arguments of the tool do not fit its schema.
	McpArgsInvalid known = "mcp.args.invalid"
	// McpFailed: The connection between your agent and SE stopped with an error.
	McpFailed known = "mcp.failed"
	// MsgContractCompile: The descriptions of SE's messages, which are built into SE, do not load. This copy of SE is broken.
	MsgContractCompile known = "msg.contract.compile"
	// MsgContractFrame: A part of SE got something that is no message of SE.
	MsgContractFrame known = "msg.contract.frame"
	// MsgContractNames: The list of the names that SE's parts use to talk to each other does not load. This copy of SE is broken.
	MsgContractNames known = "msg.contract.names"
	// MsgRuleAbsent: A message between two parts of SE has a field that does not belong to it.
	MsgRuleAbsent known = "msg.rule.absent"
	// MsgRuleBound: A message between two parts of SE has a number that is too small or too large.
	MsgRuleBound known = "msg.rule.bound"
	// MsgRuleEntry: A message between two parts of SE has a list with a wrong entry.
	MsgRuleEntry known = "msg.rule.entry"
	// MsgRuleEnum: A message between two parts of SE has a value that is not allowed there.
	MsgRuleEnum known = "msg.rule.enum"
	// MsgRuleField: A message between two parts of SE has a field that nobody knows.
	MsgRuleField known = "msg.rule.field"
	// MsgRuleGiven: A message between two parts of SE lacks a list that it must have.
	MsgRuleGiven known = "msg.rule.given"
	// MsgRuleKind: A message between two parts of SE has a value of the wrong kind, such as a text in place of a number.
	MsgRuleKind known = "msg.rule.kind"
	// MsgRuleMissing: A message between two parts of SE lacks a field that it must have.
	MsgRuleMissing known = "msg.rule.missing"
	// MsgRuleText: A message between two parts of SE lacks a text that it must have.
	MsgRuleText known = "msg.rule.text"
	// MsgType: A part of SE got a message of a kind that it does not take.
	MsgType known = "msg.type"
	// MsgVersion: Two parts of SE of different versions talk to each other, and one does not read the messages of the other.
	MsgVersion known = "msg.version"
	// NotesBadId: The number of the note holds a character that no number of a note has.
	NotesBadId known = "notes.bad-id"
	// NotesNoContent: A note came without its text or without its session, so SE does not keep it.
	NotesNoContent known = "notes.no-content"
	// NotesNoId: The part of SE that keeps the notes gave no answer that names the note. The note may be lost.
	NotesNoId known = "notes.no-id"
	// NotesNoProject: This folder is no SE project, so SE keeps no note here.
	NotesNoProject known = "notes.no-project"
	// NotesNoSession: A note belongs to the session in which you write it, and this one comes from no session.
	NotesNoSession known = "notes.no-session"
	// NotesNoTarget: SE collects notes for a gate or for a retro, and the request names neither.
	NotesNoTarget known = "notes.no-target"
	// NotesNoText: The note is empty.
	NotesNoText known = "notes.no-text"
	// NotesNotFound: SE keeps no note with this number on this machine. It may be deleted.
	NotesNotFound known = "notes.not-found"
	// NotesOp: A part of SE asked for something that nobody can do with a note.
	NotesOp known = "notes.op"
	// NotesParse: A kept note is damaged, and SE cannot read it.
	NotesParse known = "notes.parse"
	// NotesPersonOnly: The list of your open notes is for you alone. An agent does not read it.
	NotesPersonOnly known = "notes.person-only"
	// NotesReportForm: SE cannot read the report on the notes, because its form was changed.
	NotesReportForm known = "notes.report.form"
	// NotesReportIncomplete: The report on the notes still has empty fields.
	NotesReportIncomplete known = "notes.report.incomplete"
	// NotesReportIssue: The report names an issue that SE could not read.
	NotesReportIssue known = "notes.report.issue"
	// NotesReportUnreadable: SE cannot open the report that it drafted from the notes.
	NotesReportUnreadable known = "notes.report.unreadable"
	// NotesTaken: Another note has the same number already. SE keeps the first one.
	NotesTaken known = "notes.taken"
	// NotesWrite: SE cannot store or read the notes on this machine.
	NotesWrite known = "notes.write"
	// PagesChoice: The page does not have the choice that you made.
	PagesChoice known = "pages.choice"
	// PagesCopies: SE cannot take the copy of a page that you gave back.
	PagesCopies known = "pages.copies"
	// PagesSnapshotBroken: The file is not the copy of the page that SE made.
	PagesSnapshotBroken known = "pages.snapshot.broken"
	// PagesSnapshotLoads: The copy of the page would load something from the network, and a copy must work without it.
	PagesSnapshotLoads known = "pages.snapshot.loads"
	// PagesSnapshotNone: Nobody said what a copy of this page holds, so SE makes none.
	PagesSnapshotNone known = "pages.snapshot.none"
	// PagesUnknown: SE has no page of this name.
	PagesUnknown known = "pages.unknown"
	// PrivateKind: SE does not know what kind of text is about to leave the machine, so it does not check it.
	PrivateKind known = "private.kind"
	// PrivateList: A line of your list of private words is no pattern that SE can read.
	PrivateList known = "private.list"
	// PrivateNote: A note of yours was about to leave this machine as you wrote it. SE stopped it.
	PrivateNote known = "private.note"
	// ProcessAct: A part of SE asked for the yes of a person for something that needs none.
	ProcessAct known = "process.act"
	// ProcessGate: The process has no gate of this name.
	ProcessGate known = "process.gate"
	// ProcessModuleName: The name does not work for a module.
	ProcessModuleName known = "process.module.name"
	// ProcessPersonOnly: Only a person may do this, never an agent.
	ProcessPersonOnly known = "process.person-only"
	// ProcessRefused: SE does not let this through. The line says why.
	ProcessRefused known = "process.refused"
	// ProgramsAskInvalid: The request names a program that SE does not run, or gives its arguments in a wrong form.
	ProgramsAskInvalid known = "programs.ask.invalid"
	// ProgramsAskNewer: The request is of another version than this se reads.
	ProgramsAskNewer known = "programs.ask.newer"
	// ProgramsRunFailed: The program did not start.
	ProgramsRunFailed known = "programs.run.failed"
	// ReleaseBadAsk: A part of SE asked for a release in a form that does not work.
	ReleaseBadAsk known = "release.bad-ask"
	// ReleaseBadStatus: SE cannot tell how far the release is.
	ReleaseBadStatus known = "release.bad-status"
	// ReleaseMergeFailed: Git could not join the main branch and the release branch.
	ReleaseMergeFailed known = "release.merge-failed"
	// ReleaseNewerStatus: A newer SE than yours started the release.
	ReleaseNewerStatus known = "release.newer-status"
	// ReleaseNoStart: The release could not start.
	ReleaseNoStart known = "release.no-start"
	// ReleaseRunning: A release runs already.
	ReleaseRunning known = "release.running"
	// ResolveCommandPlace: A module declares a command and does not say where it can be typed.
	ResolveCommandPlace known = "resolve.command.place"
	// ResolveCommandPurpose: A module declares a command and does not say what the command is for.
	ResolveCommandPurpose known = "resolve.command.purpose"
	// ResolveDeclaredTwice: Two modules declare the same command, setting, guard, error or name.
	ResolveDeclaredTwice known = "resolve.declared-twice"
	// ResolveHelpSee: A help text points to a command that no module has.
	ResolveHelpSee known = "resolve.help.see"
	// ResolveLinkDirect: The file se.yaml connects two modules directly. It works, but a third module cannot join.
	ResolveLinkDirect known = "resolve.link.direct"
	// ResolveLinkUnknown: The file se.yaml connects a module or a port that the project does not have.
	ResolveLinkUnknown known = "resolve.link.unknown"
	// ResolveManifest: A module.yaml breaks a rule of its form, so SE does not use the module.
	ResolveManifest known = "resolve.manifest"
	// ResolveManifestUnreadable: SE cannot open a module.yaml.
	ResolveManifestUnreadable known = "resolve.manifest.unreadable"
	// ResolveNameMissing: A module needs something that no module of the project gives.
	ResolveNameMissing known = "resolve.name.missing"
	// ResolveNameUnknown: A port of a module names something that SE's list of standard names does not have.
	ResolveNameUnknown known = "resolve.name.unknown"
	// ResolveOwnsTwo: Two modules say that the same file or folder is theirs.
	ResolveOwnsTwo known = "resolve.owns.two"
	// ResolvePortBad: SE cannot connect the port of a module, because its declaration is wrong.
	ResolvePortBad known = "resolve.port.bad"
	// ResolveProject: SE cannot read se.yaml, so it does not know how the modules of the project connect.
	ResolveProject known = "resolve.project"
	// ResolveTypeMismatch: A port of a module has another type than the name that it is connected to.
	ResolveTypeMismatch known = "resolve.type.mismatch"
	// ResolveWriterTwo: Two modules give the same value, or answer the same request. Only one may.
	ResolveWriterTwo known = "resolve.writer.two"
	// SeUnexpected: SE met an error that no part of it names.
	SeUnexpected known = "se.unexpected"
	// SettingsComponentConflict: Two parts of the project ask for versions of one component that do not fit together.
	SettingsComponentConflict known = "settings.component.conflict"
	// SettingsComponentCopy: The folder that you named as your copy of a component is not a copy that SE can use.
	SettingsComponentCopy known = "settings.component.copy"
	// SettingsComponentList: The list components in se.yaml is not written in the form that SE reads.
	SettingsComponentList known = "settings.component.list"
	// SettingsComponentLock: SE cannot read se.lock, the list of the releases that it chose.
	SettingsComponentLock known = "settings.component.lock"
	// SettingsComponentNotFound: None of the remotes of this clone leads to a release of the component that fits.
	SettingsComponentNotFound known = "settings.component.not-found"
	// SettingsComponentPin: SE cannot read the version that is asked for a component.
	SettingsComponentPin known = "settings.component.pin"
	// SettingsComponentRelease: SE cannot read the chosen release of a component from its remote.
	SettingsComponentRelease known = "settings.component.release"
	// SettingsComponentRemotes: Git does not say which remotes this clone has, and SE looks for components there.
	SettingsComponentRemotes known = "settings.component.remotes"
	// SettingsComponentUnused: You named a folder for a component that the project does not use.
	SettingsComponentUnused known = "settings.component.unused"
	// SettingsFileField: A setting that is written over several lines has a part that SE does not know.
	SettingsFileField known = "settings.file.field"
	// SettingsFileForm: A settings file is not written as key: value lines, so SE does not use it.
	SettingsFileForm known = "settings.file.form"
	// SettingsFileUnreadable: SE cannot open a settings file. Until it can, the values of that file do not count.
	SettingsFileUnreadable known = "settings.file.unreadable"
	// SettingsKeyMany: The name fits more than one setting. SE changes many at once only when you say so.
	SettingsKeyMany known = "settings.key.many"
	// SettingsKeyMoved: The key belongs to a module of SE, and it stands at the top of se.yaml. There it has no effect.
	SettingsKeyMoved known = "settings.key.moved"
	// SettingsKeyOld: An older part of SE keeps this setting, and se cfg does not reach it.
	SettingsKeyOld known = "settings.key.old"
	// SettingsKeyTwice: A settings file sets the same key two times, so nobody can tell which value counts.
	SettingsKeyTwice known = "settings.key.twice"
	// SettingsKeyUnknown: No setting has this name.
	SettingsKeyUnknown known = "settings.key.unknown"
	// SettingsLocalEditable: The file se.yaml says where your own copy of a component is. That is true on your machine only.
	SettingsLocalEditable known = "settings.local.editable"
	// SettingsLocalKey: The file for your local paths holds a setting that belongs to the whole project.
	SettingsLocalKey known = "settings.local.key"
	// SettingsLocalPath: An entry in the file for your local paths names a component and no folder.
	SettingsLocalPath known = "settings.local.path"
	// SettingsLocalTracked: Git keeps the file with your local paths. These paths are right on your machine only.
	SettingsLocalTracked known = "settings.local.tracked"
	// SettingsModuleUnknown: The key stands in se.yaml under a module that it does not belong to, so it has no effect.
	SettingsModuleUnknown known = "settings.module.unknown"
	// SettingsNoChat: The command would change the setting for one chat, and a shell has no chat.
	SettingsNoChat known = "settings.no-chat"
	// SettingsNoMark: The file se.yaml has no key project:, the mark of an SE project. Without it, the file can belong to another tool.
	SettingsNoMark known = "settings.no-mark"
	// SettingsNoProject: This folder is no SE project, so SE keeps no settings here.
	SettingsNoProject known = "settings.no-project"
	// SettingsNoReason: A change of a guard or of the project's settings needs a reason, so that others can follow it.
	SettingsNoReason known = "settings.no-reason"
	// SettingsParamNoDefault: A module declares a setting that has no default value.
	SettingsParamNoDefault known = "settings.param.no-default"
	// SettingsParamSchema: A module declares a setting whose rule for its values SE cannot read.
	SettingsParamSchema known = "settings.param.schema"
	// SettingsPersonOnly: Only the person changes settings, never the agent.
	SettingsPersonOnly known = "settings.person-only"
	// SettingsQuery: SE cannot read what you asked for. It takes a key, a key with *, or a filter.
	SettingsQuery known = "settings.query"
	// SettingsValue: The setting does not take this value, so it has no effect.
	SettingsValue known = "settings.value"
	// StateChangeClosed: The request for a change is closed already.
	StateChangeClosed known = "state.change.closed"
	// StateChangeUnknown: The project has no request for a change with this number.
	StateChangeUnknown known = "state.change.unknown"
	// StateForeign: This folder is no SE project, so SE writes nothing here.
	StateForeign known = "state.foreign"
	// StateFormat: SE cannot read one of its own files in the project. Somebody may have changed it by hand.
	StateFormat known = "state.format"
	// StateNewAlready: This folder is an SE project already.
	StateNewAlready known = "state.new.already"
	// StateNewMark: SE cannot add its mark to the se.yaml that is here.
	StateNewMark known = "state.new.mark"
	// StateNewName: A new project gets a folder of its name, and this name does not work for a folder.
	StateNewName known = "state.new.name"
	// StateNewTaken: A file or a folder with this name is here already, and SE does not touch it.
	StateNewTaken known = "state.new.taken"
	// StateNewWho: Git does not know your name and your email, and it needs them to keep your work.
	StateNewWho known = "state.new.who"
	// StateNewer: A file of the project was written by a newer SE than yours.
	StateNewer known = "state.newer"
	// StateProcess: SE cannot read the file that holds the steps of your process.
	StateProcess known = "state.process"
	// StateRead: SE cannot read a file of the project.
	StateRead known = "state.read"
	// StateStepDocuments: The step is not done, because the README does not lead to the list of the documents.
	StateStepDocuments known = "state.step.documents"
	// StateStepEmpty: The step has written nothing yet, so there is nothing to keep.
	StateStepEmpty known = "state.step.empty"
	// StateStepHeld: The output of the step is kept already, and nothing changed since then.
	StateStepHeld known = "state.step.held"
	// StateStepIncomplete: The step is not done. Its output does not say everything that the step asks for.
	StateStepIncomplete known = "state.step.incomplete"
	// StateStepTests: The step is not done, because its tests do not do what the step needs. Before the build they must fail, and after it they must pass.
	StateStepTests known = "state.step.tests"
	// StateStepUnknown: The process of this project has no step of this name.
	StateStepUnknown known = "state.step.unknown"
	// StateWrite: SE cannot write a file of the project.
	StateWrite known = "state.write"
	// TestkitHub: A test names a caller that the wiring does not have, or scripts a reply that does not read. Only the tests of SE show this.
	TestkitHub known = "testkit.hub"
	// TestkitPort: An element used the connection of another element. Only the tests of SE show this.
	TestkitPort known = "testkit.port"
	// TestkitRefused: SE refused the call that a test made. Only the tests of SE show this.
	TestkitRefused known = "testkit.refused"
	// TestkitScript: An element made a call that its test does not expect. Only the tests of SE show this.
	TestkitScript known = "testkit.script"
	// TestsSandboxClone: The copy of the sandbox repository cannot be put back to its start.
	TestsSandboxClone known = "tests.sandbox.clone"
	// TestsSandboxUrl: The tests of SE that change a repository run only in the one that is made for them.
	TestsSandboxUrl known = "tests.sandbox.url"
	// TestselFailed: SE could not run the tests to their end.
	TestselFailed known = "testsel.failed"
	// TestselGoldenNone: No stored result changed. The test stores none, or it is the same as before.
	TestselGoldenNone known = "testsel.golden.none"
	// TestselNoCommit: The project has no commit yet, and SE tests what changed since the last one.
	TestselNoCommit known = "testsel.no-commit"
	// TestselRed: Tests fail, so SE does not go on.
	TestselRed known = "testsel.red"
	// TestselResultsNone: SE has no result of the tests for this state of the project.
	TestselResultsNone known = "testsel.results.none"
	// TestselResultsUnkept: SE could not store the results of the tests.
	TestselResultsUnkept known = "testsel.results.unkept"
	// TestselStopped: The tests could not run, so nobody knows whether they pass.
	TestselStopped known = "testsel.stopped"
	// TestselUnknown: No test or function fits this name.
	TestselUnknown known = "testsel.unknown"
	// ToolsBuildFailed: Go could not build the source of the side tool.
	ToolsBuildFailed known = "tools.build-failed"
	// ToolsNoGo: SE builds a side tool with Go on its first call, and Go cannot run.
	ToolsNoGo known = "tools.no-go"
	// ToolsNotBuilt: This copy of SE does not hold the side tool.
	ToolsNotBuilt known = "tools.not-built"
	// VcAsk: A part of SE asked for a Git operation in a form that does not work.
	VcAsk known = "vc.ask"
	// VcBranchDefault: You are on the main branch, and work never goes there directly.
	VcBranchDefault known = "vc.branch.default"
	// VcBranchNone: No branch is checked out, so SE does not know where your work belongs.
	VcBranchNone known = "vc.branch.none"
	// VcChangeIncomplete: A request for a change needs a title, and a reason when you close it.
	VcChangeIncomplete known = "vc.change.incomplete"
	// VcChangeOther: The ID belongs to something else than a request for a change.
	VcChangeOther known = "vc.change.other"
	// VcConflict: Two branches changed the same lines, so Git cannot join them.
	VcConflict known = "vc.conflict"
	// VcCreateExists: This folder is a Git repository already, and SE does not make a second one.
	VcCreateExists known = "vc.create.exists"
	// VcCreateLocalFailed: The repository on GitHub is there, but the one on this machine failed.
	VcCreateLocalFailed known = "vc.create.local-failed"
	// VcCreateNameTaken: GitHub does not take the name of the repository. You may have one with this name.
	VcCreateNameTaken known = "vc.create.name-taken"
	// VcCreateNoToken: SE may not make a repository on GitHub for you, because it has no right to.
	VcCreateNoToken known = "vc.create.no-token"
	// VcDecisionIncomplete: A decision needs a title, two or more options, the choice and its reason.
	VcDecisionIncomplete known = "vc.decision.incomplete"
	// VcDecisionUnknown: The project has no decision with this ID.
	VcDecisionUnknown known = "vc.decision.unknown"
	// VcDefaultNone: Git does not say which branch is the main branch of the project.
	VcDefaultNone known = "vc.default.none"
	// VcGit: Git could not do a step that SE needs. The line gives the words of Git.
	VcGit known = "vc.git"
	// VcIdCount: SE gives a limited number of new IDs at once.
	VcIdCount known = "vc.id.count"
	// VcIdIndex: SE cannot see which IDs the project uses already, so it gives no new one.
	VcIdIndex known = "vc.id.index"
	// VcIdLedger: SE cannot read or write its list of the IDs that it gave on this machine.
	VcIdLedger known = "vc.id.ledger"
	// VcIdNew: The project does not use IDs with this first part yet.
	VcIdNew known = "vc.id.new"
	// VcIdPrefix: The first part of an ID is 1 to 4 letters, such as REQ or D.
	VcIdPrefix known = "vc.id.prefix"
	// VcIdRandom: The machine gave no random number, and SE needs one for a new ID.
	VcIdRandom known = "vc.id.random"
	// VcMoved: Somebody else pushed to this branch in the meantime.
	VcMoved known = "vc.moved"
	// VcNoRepository: This folder is in no Git repository, and SE keeps its work in Git.
	VcNoRepository known = "vc.no-repository"
	// VcOwner: Git does not work in this folder, because it belongs to another user of the machine.
	VcOwner known = "vc.owner"
	// VcPathUnknown: The commit does not hold this file.
	VcPathUnknown known = "vc.path.unknown"
	// VcRefUnknown: The project has no branch, tag or commit of this name.
	VcRefUnknown known = "vc.ref.unknown"
	// WorkAsk: A part of SE asked for the next step in a form that does not work.
	WorkAsk known = "work.ask"
)
