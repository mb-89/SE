// Code generated from the errors: lists of the module manifests by se test --update se/internal/errid. DO NOT EDIT.

package errid

const (
	// ActsFlow: Only you bless, send back, park and mark urgent. An agent that did it would decide in your name, so SE refuses these acts of the flow tool in each folder, also outside a project.
	ActsFlow known = "prc-020"
	// ActsReserved: Some acts are the person's alone, such as a bless, a release, the backlog or the close of an issue.
	ActsReserved known = "prc-034"
	// AgentArtifactAsk: The request for the notes artifact lacks a part, or asks for something that is not there.
	AgentArtifactAsk known = "agt-009"
	// AgentArtifactChanged: The note changed in the notes artifact since SE read it.
	AgentArtifactChanged known = "agt-012"
	// AgentArtifactNone: The session has no artifact tools, so it cannot keep notes in an artifact.
	AgentArtifactNone known = "agt-008"
	// AgentArtifactUnread: SE deletes a note only after it read it in the notes artifact.
	AgentArtifactUnread known = "agt-011"
	// AgentArtifactUnseen: The session did not yet write or read the note in the notes artifact.
	AgentArtifactUnseen known = "agt-010"
	// AgentCommandGroup: The word names a group of commands, not one command.
	AgentCommandGroup known = "agt-002"
	// AgentCommandPlace: The command cannot be typed in a session.
	AgentCommandPlace known = "agt-001"
	// AgentHookInvalid: An entry of SE's hook table is none that the harness takes, so SE writes no hooks.
	AgentHookInvalid known = "agt-005"
	// AgentStatusNewer: The status is of a newer SE than the one that reads it.
	AgentStatusNewer known = "agt-006"
	// AgentTranscriptHarness: SE reads the transcripts of Claude Code only.
	AgentTranscriptHarness known = "agt-007"
	// AgentVerdictNone: The check of a tool call gave no verdict, so the call passed unchecked.
	AgentVerdictNone known = "agt-004"
	// AgentWorkspaceClosed: The hub does not open the project of the session, so SE checks no call of the agent there.
	AgentWorkspaceClosed known = "agt-003"
	// AppHook: The agent called SE, and SE could not read what the agent sent.
	AppHook known = "cli-013"
	// AppReleasePlace: The background part of a release was started in a place where it cannot work.
	AppReleasePlace known = "cli-014"
	// AppShowcaseAgent: The showcase runs with an AI agent, and SE finds none on this machine.
	AppShowcaseAgent known = "cli-015"
	// AppShowcaseFolder: SE cannot make the folder for the showcase.
	AppShowcaseFolder known = "cli-016"
	// BenchmarkBadAsk: A part of SE asked for a benchmark in a form that does not work.
	BenchmarkBadAsk known = "bmk-001"
	// BenchmarkEmptySuite: The benchmark has no tasks.
	BenchmarkEmptySuite known = "bmk-003"
	// BenchmarkHarnessFault: The same fault of the agent hit three jobs of the benchmark, so SE stopped the run. The fault is not in the tasks.
	BenchmarkHarnessFault known = "bmk-009"
	// BenchmarkNoOutcomes: This copy of SE cannot tell whether a task was solved.
	BenchmarkNoOutcomes known = "bmk-005"
	// BenchmarkNoSession: The benchmark could not start a session of the agent.
	BenchmarkNoSession known = "bmk-006"
	// BenchmarkRecording: The recording of a session is not complete, so SE cannot play it again.
	BenchmarkRecording known = "bmk-007"
	// BenchmarkReplay: SE could not play the recording of a session.
	BenchmarkReplay known = "bmk-008"
	// BenchmarkSuiteUnreadable: SE cannot read the tasks of the benchmark.
	BenchmarkSuiteUnreadable known = "bmk-002"
	// BenchmarkTaskChanged: A task changed while the benchmark ran, so its numbers mean nothing.
	BenchmarkTaskChanged known = "bmk-004"
	// BoundaryGit: Only the version control port se/internal/io/vcs and the named doors run git. So every Git operation of SE goes through one port and its tests (DEC28). A finding names the file and line that runs git elsewhere.
	BoundaryGit known = "chk-006"
	// BoundaryImport: Only a door in se/internal/io reaches the outside world (files, programs, the network, the system, a model, the clock). The hub and the modules go through the doors (DEC-U63). A main only wires doors. Only test code imports test support. A finding names the file and line and the door to use.
	BoundaryImport known = "chk-005"
	// BuildDeparts: The program stays the one that was designed. When an integration test passes, a push compares the code with the elements of step 5.5. A finding names a use that the elements do not allow, or code that belongs to no element.
	BuildDeparts known = "chk-107"
	// CardDirectWrite: A card that fails a check must not leave the box: its body goes to GitHub only through se-flow (node flow.html new or push), which checks it first (TR1).
	CardDirectWrite known = "prc-035"
	// ChecksAsk: A part of SE asked for a check in a form that does not work.
	ChecksAsk known = "chk-070"
	// ChecksFailed: The checks could not run to their end.
	ChecksFailed known = "chk-066"
	// ChecksFileUnknown: The project has no file of this name.
	ChecksFileUnknown known = "chk-069"
	// ChecksFindingClosed: A check of SE made a finding without a cause. This is a fault of SE.
	ChecksFindingClosed known = "chk-076"
	// ChecksFindingRule: A check of SE made a finding without saying what it expects. This is a fault of SE.
	ChecksFindingRule known = "chk-075"
	// ChecksFindingTwice: A check of SE made two findings with one name. This is a fault of SE.
	ChecksFindingTwice known = "chk-077"
	// ChecksFindings: SE cannot read or keep the list of its findings.
	ChecksFindings known = "chk-067"
	// ChecksFitsNoReason: Somebody says that a place still fits, and others need to know why. An agent gives each place that rests on the changed text a reason of its own.
	ChecksFitsNoReason known = "chk-073"
	// ChecksFitsNothingOpen: Nobody asked for a look at this item, so there is nothing to close.
	ChecksFitsNothingOpen known = "chk-074"
	// ChecksInput: A check lacks something that it needs, so it could not check.
	ChecksInput known = "chk-065"
	// ChecksOutside: The file is not in this project, so SE does not check it.
	ChecksOutside known = "chk-068"
	// ChecksTraceUnknown: Nothing in the project has this ID.
	ChecksTraceUnknown known = "chk-072"
	// ChecksTraceUnread: SE cannot read which work rests on which requirement.
	ChecksTraceUnread known = "chk-071"
	// CliCommandUnknown: SE has no command of this name.
	CliCommandUnknown known = "cli-006"
	// CliDeclined: SE asked for a yes and did not get one, so nothing changed.
	CliDeclined known = "cli-010"
	// CliInputTwice: Two parts of the command want to read the same input, and it can be read only once.
	CliInputTwice known = "cli-011"
	// CliInputUnreadable: SE cannot read the text that you gave as a file or from another program.
	CliInputUnreadable known = "cli-012"
	// CliNotBuilt: The command is known, but this copy of SE does not have the part that does it.
	CliNotBuilt known = "cli-008"
	// CliPlace: The command exists, but not in this place. Some commands work only in the shell, some only in the chat.
	CliPlace known = "cli-007"
	// CliProjectWhich: You are in a folder above several projects, and the command is for one of them. SE does not know which.
	CliProjectWhich known = "cli-017"
	// CliTerminal: Only a person may do this, and SE can ask you for your yes only in a terminal.
	CliTerminal known = "cli-009"
	// CliUsage: SE does not understand the words after the command.
	CliUsage known = "cli-005"
	// ContractUnused: Every contract of the project is used by an element; a contract with no user is work for nothing.
	ContractUnused known = "chk-029"
	// DatalangOther: Data that people or agents edit is YAML, alone or as the front matter of a Markdown file. So there is one language to know (C10). A finding names the file and its language.
	DatalangOther known = "chk-098"
	// DatalangStale: Each row of the list of files in another data language covers a file, so that the list only shrinks.
	DatalangStale known = "chk-099"
	// DepDuplicate: SE requires one direct module for each job (YAML, JSON schema, HTTP routing, CLI flags), so that it keeps one way to do it. A finding names the job and the modules. Only direct requirements count; a library that another module brings is not a finding.
	DepDuplicate known = "chk-008"
	// DepTidy: SE's go.mod holds no module that nothing uses, and marks each module direct or indirect as the code needs. The check runs go mod tidy -diff against the module cache; a finding names the module and what tidy would do.
	DepTidy known = "chk-007"
	// DocAdapter: SE makes pages as html or as markdown, and you asked for something else.
	DocAdapter known = "doc-117"
	// DocArgs: A part of the request for the document is missing or cannot be read.
	DocArgs known = "doc-110"
	// DocCodeUntrusted: A module of the project brings code of its own, and nobody said yet that you trust it.
	DocCodeUntrusted known = "doc-108"
	// DocDerived: The commit would take a page that SE made from a document or another item. Such a page goes out of date when its source changes.
	DocDerived known = "doc-119"
	// DocExists: There is a document at this path already, and SE does not write over it.
	DocExists known = "doc-112"
	// DocMissing: The document says that it is complete, and a value that its form requires is not there.
	DocMissing known = "doc-103"
	// DocMissingHome: The project has no document at this path.
	DocMissingHome known = "doc-113"
	// DocPage: The file is not a page that SE made from a document.
	DocPage known = "doc-115"
	// DocPatch: The change does not fit the document, so nothing changed.
	DocPatch known = "doc-114"
	// DocPath: A document has to be a .md file inside the project, and a page made from it another file beside it.
	DocPath known = "doc-111"
	// DocPullPushonly: Changes on this kind of page cannot come back into the document.
	DocPullPushonly known = "doc-116"
	// DocRefused: The document does not say everything that its form asks for, or says it in a wrong way.
	DocRefused known = "doc-105"
	// DocRule: Each field of the document is right, but two of them do not fit together.
	DocRule known = "doc-120"
	// DocState: The state of a document is draft or complete.
	DocState known = "doc-104"
	// DocTemplate: SE cannot use the form that the document names.
	DocTemplate known = "doc-106"
	// DocTemplateConflict: A form of your own contradicts the form that it builds on. It may only ask for more.
	DocTemplateConflict known = "doc-107"
	// DocTrust: You trust a version of a module that the project does not use.
	DocTrust known = "doc-109"
	// DocUnknown: The document has a field that its form does not have.
	DocUnknown known = "doc-102"
	// DocValue: A field of the document has a value that its form does not allow.
	DocValue known = "doc-101"
	// DocWrite: SE cannot write the document or its history.
	DocWrite known = "doc-118"
	// DocsByHand: A document of SE holds its data in one block. se doc patch checks each value and keeps the history; an edit by hand does neither. A document that SE cannot read is free, for only an edit repairs it.
	DocsByHand known = "doc-121"
	// ErrShape: Every error that SE shows has an ID, a description and a remedy, so that se help <id> explains it. A finding names the line of SE's own code that makes an error without them. A new error is an entry under errors in the module.yaml of its module. se test --update se/internal/errid makes its constant, and msg.Refuse, cli.Refuse or cli.Fail takes it. Where no remedy exists, write none and why.
	ErrShape known = "chk-023"
	// FileForm: A text file is UTF-8 with no byte order mark, and has one kind of line end. A file in another form looks the same to a reader, and breaks each tool that compares its bytes.
	FileForm known = "chk-108"
	// FilesLinkOutside: A link in the repository to a file outside it lets a later write leave the repository.
	FilesLinkOutside known = "chk-123"
	// FilesOutside: A write outside the repository is refused, so that an agent changes no file of the machine by mistake. A write into another repository passes, judged by its own rules. A write into the temp folder, the harness's own folders and a working folder of the session passes too.
	FilesOutside known = "chk-122"
	// FormatMissing: Every file that SE stores starts with its format line, so that a later SE can read it.
	FormatMissing known = "chk-038"
	// GitBigFiles: Git keeps each version of a file for good, so a compiled program or a large file makes every clone slow, also after it is gone. At block the commit stops.
	GitBigFiles known = "prc-024"
	// GitDevBranch: A command that writes the default branch by hand skips the checks of se push. At block the project refuses it. A push is judged by git.push-dev.
	GitDevBranch known = "prc-019"
	// GitFlowMerge: In a project that se-flow manages, a card's work goes into the default branch only by the merge of the flow, after the person's yes. The rule is off in any other project.
	GitFlowMerge known = "prc-021"
	// GitFlowNew: In a project that se-flow manages, an issue and a pull request come only from the tool of the flow, which checks them first. Work past it has no plan, and nobody picks it up. The rule is off in any other project.
	GitFlowNew known = "prc-022"
	// GitForcePush: A force push is refused so that no worker loses another's work.
	GitForcePush known = "prc-016"
	// GitHandover: A handover is private. In version control it is a leak (HND1).
	GitHandover known = "prc-023"
	// GitHooksPath: Another hooks folder skips the tracked hooks and the pre-push checks.
	GitHooksPath known = "prc-018"
	// GitNoVerify: A push that skips its checks can bring an error to the shared branch. A project that needs such a push lowers the level to warning or off.
	GitNoVerify known = "prc-017"
	// GitPushDev: The default branch on the remote moves only through se push, which checks the work first. A push of a work branch passes. A project that wants the push by hand lowers the level to warning or off.
	GitPushDev known = "wrk-003"
	// GitPushRelease: The release branch and the tags move only through se release, which checks everything first and asks the person. A tag that you push yourself in your own terminal passes.
	GitPushRelease known = "chk-118"
	// GitRecord: SE writes its records into a commit as lines such as SE-Step and SE-Fits, and reads them as its own word or as the yes of the person. Written by hand they say what nobody did.
	GitRecord known = "prc-025"
	// GitRetro: A retro and its times are private, so no commit adds a retro report.
	GitRetro known = "lrn-025"
	// GuardUnanswered: A tool call runs with no verdict when SE gives no answer in time or is down, so that SE never stalls the agent (DEC-U84). SE counts such calls of the open sessions.
	GuardUnanswered known = "prc-008"
	// HelpQuestion: SE takes one question at a time.
	HelpQuestion known = "hlp-001"
	// HubAgain: SE's hub ended by itself, or a part of it was stuck, and it started again. The finding says why, and whether the values of SE were lost; SE makes them again as you work.
	HubAgain known = "hub-004"
	// HubAskInvalid: A request to the hub lacks a field that it needs.
	HubAskInvalid known = "hub-018"
	// HubClaimUnanswered: The hub did not count the users of a resource.
	HubClaimUnanswered known = "hub-020"
	// HubClaimUnknown: The hub cannot tell which workspace uses the resource.
	HubClaimUnknown known = "hub-019"
	// HubConnection: The connection to the hub failed.
	HubConnection known = "hub-010"
	// HubContractsNone: The hub was opened without the contracts of SE.
	HubContractsNone known = "hub-022"
	// HubDefaultBroken: The start value of a name in the contracts of SE does not read.
	HubDefaultBroken known = "hub-023"
	// HubLeaves: The hub makes place for a new one.
	HubLeaves known = "hub-008"
	// HubLock: The hub cannot take its lock in the runtime folder of SE.
	HubLock known = "hub-009"
	// HubMessageSize: The message is larger than the hub takes.
	HubMessageSize known = "hub-035"
	// HubMessageType: A module sent a message of another type than the name carries.
	HubMessageType known = "hub-034"
	// HubModuleBroken: The module failed three times within a minute, so the hub waits a minute.
	HubModuleBroken known = "hub-045"
	// HubModuleDisabled: The module is switched off.
	HubModuleDisabled known = "hub-042"
	// HubModuleDown: The process that runs some parts of SE ended.
	HubModuleDown known = "hub-003"
	// HubModuleHello: The program of a module is of another version than the hub and the install record.
	HubModuleHello known = "hub-041"
	// HubModuleOther: A part of SE acted as a module that its program does not run.
	HubModuleOther known = "hub-080"
	// HubModuleStart: The program of a module does not start.
	HubModuleStart known = "hub-040"
	// HubModuleStarting: The module starts and cannot answer yet.
	HubModuleStarting known = "hub-044"
	// HubModuleStopped: The module stopped while it answered.
	HubModuleStopped known = "hub-043"
	// HubModuleUnfit: An installed module does not fit SE or another module, so SE runs without it.
	HubModuleUnfit known = "hub-081"
	// HubModuleUnknown: The project has no module of this name.
	HubModuleUnknown known = "hub-033"
	// HubModulesBroken: The install record of the workspace's own modules does not read.
	HubModulesBroken known = "hub-047"
	// HubModulesNone: The install record of the project's own modules is there and cannot be read.
	HubModulesNone known = "hub-046"
	// HubNameClient: A program that is a client of the hub wants to answer a request. Only the modules that the hub runs answer.
	HubNameClient known = "hub-082"
	// HubNameFamily: A module wrote a whole family of values. It writes one member.
	HubNameFamily known = "hub-030"
	// HubNameKind: The name is of another kind than the operation, such as a value that is called like a request.
	HubNameKind known = "hub-029"
	// HubNameLead: A module used a name that another module leads. Each name has one lead.
	HubNameLead known = "hub-032"
	// HubNameUnbound: A module used a name that no port of its module.yaml is bound to.
	HubNameUnbound known = "hub-031"
	// HubNameUnknown: The contracts of SE define no value or request of this name.
	HubNameUnknown known = "hub-028"
	// HubNone: The hub of this machine does not answer.
	HubNone known = "hub-005"
	// HubPartPanic: A part of SE broke while it worked on one request. SE refused that request and went on.
	HubPartPanic known = "hub-001"
	// HubPartStuck: A part of SE did not come back from a request in its time.
	HubPartStuck known = "hub-002"
	// HubPortConfig: The hooks of SE read their port from the file hook.json, which cannot be read.
	HubPortConfig known = "hub-050"
	// HubPortNone: The hooks of SE reach it on one port of this machine. Every port of its range is in use.
	HubPortNone known = "hub-049"
	// HubPortTaken: The hooks of SE reach it on one port of this machine. Another program holds that port, so SE took another one. A session that is open still asks the old port, so SE does not check its calls.
	HubPortTaken known = "hub-048"
	// HubRegister: The hub gave no token for this workspace.
	HubRegister known = "hub-011"
	// HubReplyBroken: The programs of SE on the two sides of the hub do not read each other.
	HubReplyBroken known = "hub-021"
	// HubResponderFailed: The module that answers the request failed.
	HubResponderFailed known = "hub-039"
	// HubResponderTwice: Two responders answer one request.
	HubResponderTwice known = "hub-038"
	// HubRuns: A hub runs on this machine already, and one is enough.
	HubRuns known = "hub-007"
	// HubSetGroup: A change gave a member of a group that it did not name.
	HubSetGroup known = "hub-037"
	// HubSetWhole: The value has no groups, so it is read and written as a whole.
	HubSetWhole known = "hub-036"
	// HubStartClaim: SE cannot write in its runtime folder, so it starts no hub.
	HubStartClaim known = "hub-013"
	// HubStartFailed: The program of the hub did not start.
	HubStartFailed known = "hub-014"
	// HubStartLate: The hub started and did not answer in time.
	HubStartLate known = "hub-012"
	// HubTokenNone: The program was started without the token of its workspace.
	HubTokenNone known = "hub-015"
	// HubTokenUnknown: The hub does not know the token that the program has. The token is an old one.
	HubTokenUnknown known = "hub-016"
	// HubUnanswered: No part of SE answered the request, or not in time. The part may still do the request.
	HubUnanswered known = "hub-006"
	// HubValuesBroken: The entry of the value does not read. Two versions of se may write it.
	HubValuesBroken known = "hub-026"
	// HubValuesClosed: The hub cannot open the values of the workspace.
	HubValuesClosed known = "hub-024"
	// HubValuesNone: The hub holds no entry of the value. A newer se may have reset the values.
	HubValuesNone known = "hub-025"
	// HubValuesWrite: The hub refuses to take a value again and again, though nobody else writes it.
	HubValuesWrite known = "hub-027"
	// HubWorkspaceInvalid: The variable SE_WORKSPACE holds a name that is no workspace.
	HubWorkspaceInvalid known = "hub-017"
	// IdByHand: Each item ID comes from the ID service, so that no two items get one ID. An ID made by hand can be in use on another branch.
	IdByHand known = "chk-026"
	// IdTwice: Each ID names one item, so that a trace and a link reach the item they mean. Two branches can draw one ID while they are apart; the finding shows when their work meets, on the newer file.
	IdTwice known = "chk-025"
	// IdsLedger: The file .se/ids.local names the IDs that SE gave on this machine, so that no ID comes twice. Only se id writes it.
	IdsLedger known = "vc-039"
	// InstallComponentNone: This part of SE is not installed.
	InstallComponentNone known = "ins-009"
	// InstallComponentUnknown: SE has no part of this name.
	InstallComponentUnknown known = "ins-008"
	// InstallDoor: SE cannot write the file that tells the agent how to reach it.
	InstallDoor known = "ins-011"
	// InstallEditable: SE cannot use a component from its folder on this machine. The build that the project had stays in use.
	InstallEditable known = "ins-016"
	// InstallNone: SE is not installed on this machine.
	InstallNone known = "ins-001"
	// InstallPackageFailed: A program that SE needs did not install.
	InstallPackageFailed known = "ins-007"
	// InstallPackageRefused: SE may not install this program for you.
	InstallPackageRefused known = "ins-006"
	// InstallPackages: SE cannot see which programs are installed on this machine.
	InstallPackages known = "ins-005"
	// InstallRecord: SE cannot read its record of what is installed.
	InstallRecord known = "ins-002"
	// InstallRegister: SE cannot add itself to the settings of your AI agent.
	InstallRegister known = "ins-012"
	// InstallReleaseUnknown: SE has no release of this number.
	InstallReleaseUnknown known = "ins-004"
	// InstallRemove: SE could not remove everything.
	InstallRemove known = "ins-013"
	// InstallSource: SE cannot get its releases or its programs.
	InstallSource known = "ins-003"
	// InstallUpdateFailed: SE did not take its new version. The installed one stays.
	InstallUpdateFailed known = "ins-015"
	// InstallUpdateFolder: SE does not know the RUNME.cmd that installed it, and only that one can update it.
	InstallUpdateFolder known = "ins-014"
	// InstallWrite: SE cannot write its files on this machine.
	InstallWrite known = "ins-010"
	// IssuerefsBare: A sentence, list item or table cell has at least three words beside its issue references, so that it says something with no issue.
	IssuerefsBare known = "chk-022"
	// IssuerefsDefers: A sentence gives its content in the sentence, so that a reader needs no issue. A phrase such as see, per or as discussed in, followed by an issue reference, sends the reader away.
	IssuerefsDefers known = "chk-021"
	// ItemsAsk: A part of SE asked for documents of the project in a form that does not work.
	ItemsAsk known = "itm-016"
	// ItemsChanged: Somebody else wrote this document at the same moment, so SE changed nothing in it.
	ItemsChanged known = "itm-026"
	// ItemsFacet: Each facet of a requirement has its own letter, a name and a text, so that a card or a test can name it, such as F31.a. A requirement of one sentence has one facet with no letter.
	ItemsFacet known = "itm-025"
	// ItemsFieldMissing: Every item has the fields that its template requires.
	ItemsFieldMissing known = "itm-007"
	// ItemsFieldUnknown: An item has only the fields of its template, so that a wrong field name does not go unseen.
	ItemsFieldUnknown known = "itm-006"
	// ItemsFieldValue: Every field of an item holds a value that its template allows. The finding names the values. se help and the name of the template, such as se help requirement template, lists the fields.
	ItemsFieldValue known = "itm-005"
	// ItemsFilter: SE cannot read what you search for.
	ItemsFilter known = "itm-022"
	// ItemsForm: You can answer on a page only in a form that SE made for it.
	ItemsForm known = "itm-020"
	// ItemsFrontMatter: The head of the document, between the two lines ---, is damaged.
	ItemsFrontMatter known = "itm-021"
	// ItemsIndex: SE could not read the documents of the project.
	ItemsIndex known = "itm-024"
	// ItemsLinkAmbiguous: Every link names exactly one item. The finding names the files that share the name.
	ItemsLinkAmbiguous known = "itm-002"
	// ItemsLinkMissing: Every link names an item that exists, so that a reader and the trace reach what the link promises.
	ItemsLinkMissing known = "itm-001"
	// ItemsOwner: This document belongs to another part of SE, so it was not changed.
	ItemsOwner known = "itm-019"
	// ItemsPath: A document of the project is a .md file inside the project.
	ItemsPath known = "itm-018"
	// ItemsStarting: SE reads the documents of the project for the first time. In a large project this takes a while.
	ItemsStarting known = "itm-023"
	// ItemsTemplateOld: An item stays on the version of its template that it started with, also when the template changes.
	ItemsTemplateOld known = "itm-008"
	// ItemsTemplateUnknown: Every item names a template that the project has, so that SE can check its fields.
	ItemsTemplateUnknown known = "itm-004"
	// ItemsTemplateVersionMissing: SE has the version of the template that an item names, in SE or in the folder .se/frozen, so that it can check the item.
	ItemsTemplateVersionMissing known = "itm-009"
	// ItemsUnknown: SE does not know a document at this path.
	ItemsUnknown known = "itm-017"
	// ItemsUnreadable: The front matter of every item is YAML; SE cannot read the fields of an item that breaks it.
	ItemsUnreadable known = "itm-003"
	// JoinLost: A join keeps what both sides brought. When a conflict is solved by hand, an item, a test, a case or an entry of a module can go without a word, and its tests go with it. A push asks Git what the hand took out of each of its joins.
	JoinLost known = "chk-115"
	// LandApart: Your branch and the one on the remote both have commits that the other lacks.
	LandApart known = "chk-050"
	// LandBranchCard: This project works with cards, and the work of a card is pushed from its own branch.
	LandBranchCard known = "chk-056"
	// LandBranchHeld: The branch cannot move, because another folder of yours has it open with changes.
	LandBranchHeld known = "chk-057"
	// LandBusy: Another se push or se release works in this folder.
	LandBusy known = "chk-053"
	// LandCheckout: A file that Git does not know stands where the other branch has a file of the same name.
	LandCheckout known = "chk-051"
	// LandHalfWay: An earlier se push or se release stopped half way. Your changes are safe.
	LandHalfWay known = "chk-054"
	// LandHookFailed: SE could not read or write the hook that checks a push by hand.
	LandHookFailed known = "vc-038"
	// LandHookOther: This clone has hooks of its own, so SE does not switch its own hook on.
	LandHookOther known = "vc-037"
	// LandNothing: Your branch has nothing new to push.
	LandNothing known = "chk-049"
	// LandPublishBuild: The build of the release failed, or it did not make what the project declares. Nothing was released.
	LandPublishBuild known = "chk-102"
	// LandPublishPlace: A place in the setting release.places cannot take the release. Nothing was released.
	LandPublishPlace known = "chk-101"
	// LandPushBlocked: More than one error stops the push. Nothing was pushed.
	LandPushBlocked known = "chk-048"
	// LandPutBack: SE could not give you back the files as they were before the push. They are safe in Git.
	LandPutBack known = "chk-055"
	// LandReleaseFailed: A step of the release failed, so nothing was released.
	LandReleaseFailed known = "chk-063"
	// LandReleaseFindings: A release needs a clean project, and some findings are still open. Warnings count too.
	LandReleaseFindings known = "chk-064"
	// LandReleaseNothing: Nothing changed since the last release.
	LandReleaseNothing known = "chk-062"
	// LandRemoteMoved: Somebody else pushed in the meantime, so the release was not pushed.
	LandRemoteMoved known = "chk-061"
	// LandRemoteNone: The project has no remote, so your work is on this machine only.
	LandRemoteNone known = "chk-058"
	// LandRemoteRefused: The remote did not take the push. Nothing changed there.
	LandRemoteRefused known = "chk-060"
	// LandRemoteSilent: SE cannot read the project on its remote.
	LandRemoteSilent known = "chk-059"
	// LandUncommitted: You changed files and did not commit them. A release takes only what is committed and pushed.
	LandUncommitted known = "chk-052"
	// LandVersionNone: You asked for a new version, and the project does not say which file holds its version.
	LandVersionNone known = "chk-103"
	// LandVersionTagged: The version of the project has a tag already, so it was released before.
	LandVersionTagged known = "chk-105"
	// LandVersionUnreadable: The file that holds the version of the project is missing, or holds no number such as 0.1.0.
	LandVersionUnreadable known = "chk-104"
	// LanguageNew: A file is in a language that the project names in checks.languages. A new language brings a compiler or a runtime to each machine that builds the project, so a person decides it.
	LanguageNew known = "chk-109"
	// LearnBenchFailed: The benchmark could not time its task with the agent.
	LearnBenchFailed known = "lrn-012"
	// LearnRaidClosed: This entry of the list of risks is closed already.
	LearnRaidClosed known = "lrn-015"
	// LearnRaidEntry: The entry for the list of risks lacks something, or has a wrong value.
	LearnRaidEntry known = "lrn-013"
	// LearnRaidTemplate: SE cannot read its own form of an entry for the list of risks.
	LearnRaidTemplate known = "lrn-022"
	// LearnRaidUnknown: The list of risks has no entry of this number.
	LearnRaidUnknown known = "lrn-014"
	// LearnReportIncomplete: The report on the notes still has empty fields, so the retro cannot use it.
	LearnReportIncomplete known = "lrn-001"
	// LearnRetroAnswer: The answer does not fit the decision, so SE did not write it.
	LearnRetroAnswer known = "lrn-019"
	// LearnRetroDecision: The newest retro has no decision of this number.
	LearnRetroDecision known = "lrn-018"
	// LearnRetroFailed: The retro could not finish.
	LearnRetroFailed known = "lrn-016"
	// LearnRetroFinding: A judged finding lacks something, so SE added none of them to the report.
	LearnRetroFinding known = "lrn-021"
	// LearnRetroNone: There is no retro on this machine, so there is no decision to answer.
	LearnRetroNone known = "lrn-017"
	// LearnRetroUnanswered: The person did not answer the decisions of the retro yet. An answer that an agent writes is none.
	LearnRetroUnanswered known = "lrn-020"
	// LinkBroken: Every Markdown link resolves to a file of the repository, so that a reader reaches what the link promises.
	LinkBroken known = "chk-030"
	// LinksMissing: Every link names an existing item, so that a reader and the trace reach what the link promises. A finding names the item and the link target that no item has.
	LinksMissing known = "chk-002"
	// LogBadSession: The name of the session holds a character that no session has.
	LogBadSession known = "log-012"
	// LogFilter: SE cannot read what you search for in the log.
	LogFilter known = "log-013"
	// LogGap: SE writes every operation to its log, which the retro reads. The finding says why a line was not written.
	LogGap known = "chk-039"
	// LogNoSession: The request names no session, and SE keeps one log for each.
	LogNoSession known = "log-010"
	// LogNotFound: SE has no log of this session in this project. Old lines go when the log is full.
	LogNotFound known = "log-011"
	// LogRead: SE cannot read its log.
	LogRead known = "log-009"
	// LogWrite: SE could not write a line of its log. The work goes on, and the log has a gap.
	LogWrite known = "log-008"
	// McpArgsInvalid: The arguments of the tool do not fit its schema.
	McpArgsInvalid known = "agt-013"
	// McpFailed: The connection between your agent and SE stopped with an error.
	McpFailed known = "agt-014"
	// ModuleBlock: Only a module's own folder holds the entries of its block list, so that one place reaches an outside thing.
	ModuleBlock known = "chk-033"
	// MsgContractCompile: The descriptions of SE's messages, which are built into SE, do not load. This copy of SE is broken.
	MsgContractCompile known = "hub-068"
	// MsgContractFrame: A part of SE got something that is no message of SE.
	MsgContractFrame known = "hub-070"
	// MsgContractNames: The list of the names that SE's parts use to talk to each other does not load. This copy of SE is broken.
	MsgContractNames known = "hub-069"
	// MsgRuleAbsent: A message between two parts of SE has a field that does not belong to it.
	MsgRuleAbsent known = "hub-078"
	// MsgRuleBound: A message between two parts of SE has a number that is too small or too large.
	MsgRuleBound known = "hub-075"
	// MsgRuleEntry: A message between two parts of SE has a list with a wrong entry.
	MsgRuleEntry known = "hub-073"
	// MsgRuleEnum: A message between two parts of SE has a value that is not allowed there.
	MsgRuleEnum known = "hub-072"
	// MsgRuleField: A message between two parts of SE has a field that nobody knows.
	MsgRuleField known = "hub-079"
	// MsgRuleGiven: A message between two parts of SE lacks a list that it must have.
	MsgRuleGiven known = "hub-074"
	// MsgRuleKind: A message between two parts of SE has a value of the wrong kind, such as a text in place of a number.
	MsgRuleKind known = "hub-077"
	// MsgRuleMissing: A message between two parts of SE lacks a field that it must have.
	MsgRuleMissing known = "hub-076"
	// MsgRuleText: A message between two parts of SE lacks a text that it must have.
	MsgRuleText known = "hub-071"
	// MsgType: A part of SE got a message of a kind that it does not take.
	MsgType known = "hub-066"
	// MsgVersion: Two parts of SE of different versions talk to each other, and one does not read the messages of the other.
	MsgVersion known = "hub-067"
	// NotesBadId: The number of the note holds a character that no number of a note has.
	NotesBadId known = "log-007"
	// NotesElsewhere: This SE is a build beside the installed one. It keeps no note, for its records go with its file.
	NotesElsewhere known = "log-014"
	// NotesNoContent: A note came without its text or without its session, so SE does not keep it.
	NotesNoContent known = "log-002"
	// NotesNoId: The part of SE that keeps the notes gave no answer that names the note. The note may be lost.
	NotesNoId known = "lrn-005"
	// NotesNoProject: This folder is no SE project, so SE keeps no note here.
	NotesNoProject known = "lrn-004"
	// NotesNoSession: A note belongs to the session in which you write it, and this one comes from no session.
	NotesNoSession known = "lrn-003"
	// NotesNoTarget: SE collects notes for a gate or for a retro, and the request names neither.
	NotesNoTarget known = "lrn-006"
	// NotesNoText: The note is empty.
	NotesNoText known = "lrn-002"
	// NotesNotFound: SE keeps no note with this number on this machine. It may be deleted.
	NotesNotFound known = "log-004"
	// NotesOp: A part of SE asked for something that nobody can do with a note.
	NotesOp known = "log-001"
	// NotesParse: A kept note is damaged, and SE cannot read it.
	NotesParse known = "log-005"
	// NotesPersonOnly: The list of your open notes is for you alone. An agent does not read it.
	NotesPersonOnly known = "lrn-007"
	// NotesReportForm: SE cannot read the report on the notes, because its form was changed.
	NotesReportForm known = "lrn-009"
	// NotesReportIncomplete: The report on the notes still has empty fields.
	NotesReportIncomplete known = "lrn-010"
	// NotesReportIssue: The report names an issue that SE could not read.
	NotesReportIssue known = "lrn-011"
	// NotesReportUnreadable: SE cannot open the report that it drafted from the notes.
	NotesReportUnreadable known = "lrn-008"
	// NotesTaken: Another note has the same number already. SE keeps the first one.
	NotesTaken known = "log-003"
	// NotesUnknown: No open note has the number that you gave, or nothing says what became of it.
	NotesUnknown known = "lrn-023"
	// NotesWrite: SE cannot store or read the notes on this machine.
	NotesWrite known = "log-006"
	// PagesChoice: The page does not have the choice that you made.
	PagesChoice known = "pag-002"
	// PagesCopies: SE cannot take the copy of a page that you gave back.
	PagesCopies known = "pag-003"
	// PagesFormAnswer: An answer of a returned form is missing, or the template does not allow it. SE left it out, and the value from before stays.
	PagesFormAnswer known = "pag-012"
	// PagesFormChanged: Somebody else changed the document or item since the form went out, so SE wrote none of the answers.
	PagesFormChanged known = "pag-009"
	// PagesFormFile: SE does not know the file for the answers. Nobody named one for something new, or the named one holds something else.
	PagesFormFile known = "pag-010"
	// PagesFormGone: The document or item of the form is not there.
	PagesFormGone known = "pag-011"
	// PagesFormNone: The file is no form of SE, or its answers cannot be read.
	PagesFormNone known = "pag-007"
	// PagesFormOther: The document or item has another template than the form that you asked for.
	PagesFormOther known = "pag-013"
	// PagesFormTemplate: SE does not have the template that the form was made from, or has a newer one.
	PagesFormTemplate known = "pag-008"
	// PagesFormTwice: Two templates give a form of the same name, so SE makes no form.
	PagesFormTwice known = "pag-014"
	// PagesObs: This page needs obs and obs-html, which are not on this machine.
	PagesObs known = "pag-015"
	// PagesSnapshotBroken: The file is not the copy of the page that SE made.
	PagesSnapshotBroken known = "pag-005"
	// PagesSnapshotLoads: The copy of the page would load something from the network, and a copy must work without it.
	PagesSnapshotLoads known = "pag-006"
	// PagesSnapshotNone: Nobody said what a copy of this page holds, so SE makes none.
	PagesSnapshotNone known = "pag-004"
	// PagesUnknown: SE has no page of this name.
	PagesUnknown known = "pag-001"
	// PrivateKind: SE does not know what kind of text is about to leave the machine, so it does not check it.
	PrivateKind known = "vc-033"
	// PrivateList: A line of your list of private words is no pattern that SE can read.
	PrivateList known = "vc-032"
	// PrivateNote: A note of yours was about to leave this machine as you wrote it. SE stopped it.
	PrivateNote known = "vc-034"
	// PrivateSend: Everybody can read what stands at a public host, so SE reads each text before it goes there: a push, a pull request, an issue or a comment.
	PrivateSend known = "prc-036"
	// PrivateSendStopped: A text with something private in it was about to go to a host that everybody can read. SE stopped it.
	PrivateSendStopped known = "vc-035"
	// PrivateUnread: SE cannot read what goes to a host that everybody can read, so it stops it.
	PrivateUnread known = "vc-036"
	// ProcessAct: A part of SE asked for the yes of a person for something that needs none.
	ProcessAct known = "prc-011"
	// ProcessGate: The process has no gate of this name.
	ProcessGate known = "prc-012"
	// ProcessGuidance: Each note of guidance is readable, and a step of the process uses it.
	ProcessGuidance known = "prc-004"
	// ProcessModel: The files of the process model load, so that SE knows the steps. The finding names the file, the line and what is wrong.
	ProcessModel known = "prc-002"
	// ProcessModuleName: The name does not work for a module.
	ProcessModuleName known = "prc-013"
	// ProcessParam: A step gets only the parameters that it declares.
	ProcessParam known = "prc-003"
	// ProcessPersonOnly: Only a person may do this, never an agent.
	ProcessPersonOnly known = "prc-010"
	// ProcessPin: The guidance of a step is the version that the project agreed to. The finding shows a note that changed since.
	ProcessPin known = "prc-005"
	// ProcessRefused: SE does not let this through. The line says why.
	ProcessRefused known = "prc-009"
	// ProseBaseball: Prose holds no names of people, meetings or code names that its reader does not know, and no guess (F32.f).
	ProseBaseball known = "chk-020"
	// ProseBluf: A document gives its most important point first and the details after it (F32.a), so that a reader can stop early.
	ProseBluf known = "chk-016"
	// ProseEnumeration: Four or more items joined in one sentence belong in a list or a table, so that a reader can scan them (F32.d).
	ProseEnumeration known = "chk-014"
	// ProseForeshadow: Prose gives a fact where the reader needs it (F32.g). Words such as see below or as we will see point to later text.
	ProseForeshadow known = "chk-013"
	// ProseGuess: Prose says what is known. A guess marker such as probably, maybe or TBD hides an open point.
	ProseGuess known = "chk-012"
	// ProseOnce: Each fact is written once (F32.b). When two items hold the same sentence of 12 or more words, keep it in one item and link to it from the other.
	ProseOnce known = "chk-015"
	// ProseParagraph: A paragraph has at most 6 sentences, so that a reader sees its point.
	ProseParagraph known = "chk-010"
	// ProseReader: A document names its reader, and holds only what that reader can act on or use (F32.e).
	ProseReader known = "chk-019"
	// ProseSentence: A sentence has at most 25 words, so that a reader and a translation tool can follow it (simple technical English, ASD-STE100).
	ProseSentence known = "chk-009"
	// ProseShape: Facts that line up stand in a list, a table or a diagram, so that a reader can scan them (F32.d).
	ProseShape known = "chk-018"
	// ProseSte: Prose is simple technical English (F32.c, ASD-STE100), so that every engineer can follow it.
	ProseSte known = "chk-017"
	// ProseTable: Each table has a header row, and a table of keys and values names its columns Key and Value, so that a reader knows what a column holds (F32.d).
	ProseTable known = "chk-031"
	// ProseWords: Prose uses common words (simple technical English, ASD-STE100). The finding names the common word to use.
	ProseWords known = "chk-011"
	// ReleaseBadAsk: A part of SE asked for a release in a form that does not work.
	ReleaseBadAsk known = "chk-086"
	// ReleaseBadStatus: SE cannot tell how far the release is.
	ReleaseBadStatus known = "chk-089"
	// ReleaseMergeFailed: Git could not join the main branch and the release branch.
	ReleaseMergeFailed known = "chk-091"
	// ReleaseNewerStatus: A newer SE than yours started the release.
	ReleaseNewerStatus known = "chk-090"
	// ReleaseNoStart: The release could not start.
	ReleaseNoStart known = "chk-088"
	// ReleaseRecord: The records in .se/releases/ say what a release checked and what the person confirmed. Only se release writes them.
	ReleaseRecord known = "chk-119"
	// ReleaseRecordForm: The record of each release holds what its template se-std/release allows, so that a later retro can read it.
	ReleaseRecordForm known = "chk-106"
	// ReleaseRunning: A release runs already.
	ReleaseRunning known = "chk-087"
	// ReportAnswer: A research report answers first and asks after it. A report is a document with template research in its front matter. The finding names a report whose first paragraph is a question, or one that asks more than three questions in its sections of questions.
	ReportAnswer known = "chk-113"
	// RequirementExample: A requirement with an example, one input and the output you expect, means the same to the person and to the agent. A test can use it. The rule sees whether a number, a name in code or quotes, or a file stands in the check. It cannot judge the example. It is a warning, so the work goes on.
	RequirementExample known = "chk-001"
	// RequirementNoExample: Work reaches the default branch only while each requirement has an example, so that each requirement can be tested.
	RequirementNoExample known = "chk-120"
	// ResolveCommandPlace: A module declares a command and does not say where it can be typed.
	ResolveCommandPlace known = "hub-056"
	// ResolveCommandPurpose: A module declares a command and does not say what the command is for.
	ResolveCommandPurpose known = "hub-055"
	// ResolveDeclaredTwice: Two modules declare the same command, setting, guard, error or name.
	ResolveDeclaredTwice known = "hub-053"
	// ResolveHelpSee: A help text points to a command that no module has.
	ResolveHelpSee known = "hub-054"
	// ResolveLinkDirect: The file se.yaml connects two modules directly. It works, but a third module cannot join.
	ResolveLinkDirect known = "hub-061"
	// ResolveLinkUnknown: The file se.yaml connects a module or a port that the project does not have.
	ResolveLinkUnknown known = "hub-060"
	// ResolveManifest: A module.yaml breaks a rule of its form, so SE does not use the module.
	ResolveManifest known = "hub-051"
	// ResolveManifestUnreadable: SE cannot open a module.yaml.
	ResolveManifestUnreadable known = "hub-052"
	// ResolveNameMissing: A module needs something that no module of the project gives.
	ResolveNameMissing known = "hub-062"
	// ResolveNameUnknown: A port of a module names something that SE's list of standard names does not have.
	ResolveNameUnknown known = "hub-063"
	// ResolveOwnsTwo: Two modules say that the same file or folder is theirs.
	ResolveOwnsTwo known = "hub-058"
	// ResolvePortBad: SE cannot connect the port of a module, because its declaration is wrong.
	ResolvePortBad known = "hub-065"
	// ResolveProject: SE cannot read se.yaml, so it does not know how the modules of the project connect.
	ResolveProject known = "hub-057"
	// ResolveTypeMismatch: A port of a module has another type than the name that it is connected to.
	ResolveTypeMismatch known = "hub-064"
	// ResolveWriterTwo: Two modules give the same value, or answer the same request. Only one may.
	ResolveWriterTwo known = "hub-059"
	// RetroReport: The answers of the person stand in the report of the retro, and later steps read them there. se_retro_answer writes them whole and checks each one.
	RetroReport known = "lrn-024"
	// RetroTracked: A retro holds measured times, so it stays out of the repository. SE keeps its retros in .se/retros/, which Git ignores.
	RetroTracked known = "chk-100"
	// SeFailed: A command of SE failed by its own fault, not yours.
	SeFailed known = "chk-041"
	// SeUnexpected: SE met an error that no part of it names.
	SeUnexpected known = "cli-001"
	// SettingsAgentChange: Only the person changes settings, by a typed command. An agent's call cannot pass as one.
	SettingsAgentChange known = "cfg-055"
	// SettingsComponentConflict: Two parts of the project ask for versions of one component that do not fit together.
	SettingsComponentConflict known = "cfg-026"
	// SettingsComponentCopy: The folder that you named as your copy of a component is not a copy that SE can use.
	SettingsComponentCopy known = "cfg-028"
	// SettingsComponentList: The list components in se.yaml is not written in the form that SE reads.
	SettingsComponentList known = "cfg-024"
	// SettingsComponentLock: SE cannot read se.lock, the list of the releases that it chose.
	SettingsComponentLock known = "cfg-032"
	// SettingsComponentNotFound: None of the remotes of this clone leads to a release of the component that fits.
	SettingsComponentNotFound known = "cfg-030"
	// SettingsComponentPin: SE cannot read the version that is asked for a component.
	SettingsComponentPin known = "cfg-025"
	// SettingsComponentRelease: SE cannot read the chosen release of a component from its remote.
	SettingsComponentRelease known = "cfg-027"
	// SettingsComponentRemotes: Git does not say which remotes this clone has, and SE looks for components there.
	SettingsComponentRemotes known = "cfg-031"
	// SettingsComponentUnused: You named a folder for a component that the project does not use.
	SettingsComponentUnused known = "cfg-029"
	// SettingsFileField: A setting that is written over several lines has a part that SE does not know.
	SettingsFileField known = "cfg-019"
	// SettingsFileForm: A settings file is not written as key: value lines, so SE does not use it.
	SettingsFileForm known = "cfg-018"
	// SettingsFileUnreadable: SE cannot open a settings file. Until it can, the values of that file do not count.
	SettingsFileUnreadable known = "cfg-017"
	// SettingsFiles: Only se cfg changes the settings files, so that each change is the person's and is logged (C04).
	SettingsFiles known = "cfg-054"
	// SettingsKeyMany: The name fits more than one setting. SE changes many at once only when you say so.
	SettingsKeyMany known = "cfg-010"
	// SettingsKeyMoved: The key belongs to a module of SE, and it stands at the top of se.yaml. There it has no effect.
	SettingsKeyMoved known = "cfg-012"
	// SettingsKeyTwice: A settings file sets the same key two times, so nobody can tell which value counts.
	SettingsKeyTwice known = "cfg-011"
	// SettingsKeyUnknown: No setting has this name.
	SettingsKeyUnknown known = "cfg-008"
	// SettingsLevelFixed: The setting would change the level of an error that stops what you asked. There is nothing to turn down, so the setting has no effect.
	SettingsLevelFixed known = "cfg-052"
	// SettingsLocalEditable: The file se.yaml says where your own copy of a component is. That is true on your machine only.
	SettingsLocalEditable known = "cfg-023"
	// SettingsLocalKey: The file for your local paths holds a setting that belongs to the whole project.
	SettingsLocalKey known = "cfg-021"
	// SettingsLocalPath: An entry in the file for your local paths names a component and no folder.
	SettingsLocalPath known = "cfg-022"
	// SettingsLocalTracked: Git keeps the file with your local paths. These paths are right on your machine only.
	SettingsLocalTracked known = "cfg-020"
	// SettingsModuleUnknown: The key stands in se.yaml under a module that it does not belong to, so it has no effect.
	SettingsModuleUnknown known = "cfg-013"
	// SettingsNoChat: The command would change the setting for one chat, and a shell has no chat.
	SettingsNoChat known = "cfg-004"
	// SettingsNoMark: The file se.yaml has no key project:, the mark of an SE project. Without it, the file can belong to another tool.
	SettingsNoMark known = "cfg-002"
	// SettingsNoProject: This folder is no SE project, so SE keeps no settings here.
	SettingsNoProject known = "cfg-003"
	// SettingsNoReason: A change of a guard or of the project's settings needs a reason, so that others can follow it.
	SettingsNoReason known = "cfg-005"
	// SettingsNotInForce: A value in se.yaml that SE cannot use has no effect; SE takes the default. The finding says why.
	SettingsNotInForce known = "cfg-001"
	// SettingsParamNoDefault: A module declares a setting that has no default value.
	SettingsParamNoDefault known = "cfg-016"
	// SettingsParamSchema: A module declares a setting whose rule for its values SE cannot read.
	SettingsParamSchema known = "cfg-015"
	// SettingsPersonOnly: Only the person changes settings, never the agent.
	SettingsPersonOnly known = "cfg-006"
	// SettingsProjectOnly: The setting counts for the whole project, and a chat cannot have a value of its own.
	SettingsProjectOnly known = "cfg-053"
	// SettingsQuery: SE cannot read what you asked for. It takes a key, a key with *, or a filter.
	SettingsQuery known = "cfg-007"
	// SettingsValue: The setting does not take this value, so it has no effect.
	SettingsValue known = "cfg-014"
	// SetupBroken: SE's hooks and installed files must be in force, or its checks do not run.
	SetupBroken known = "chk-043"
	// ShellHereString: An expanding here-string changes every $ and backtick of the text.
	ShellHereString known = "prc-030"
	// ShellInlineCode: The shell changes the quotes of code in an argument.
	ShellInlineCode known = "prc-028"
	// ShellLongText: The shell changes line breaks, code spans and quotes of long text.
	ShellLongText known = "prc-031"
	// ShellNested: The outer shell changes the quotes and the $ variables of a script run inside another shell.
	ShellNested known = "prc-027"
	// ShellOldShell: The old shells pass arguments to programs as one string and break quotes and empty arguments.
	ShellOldShell known = "prc-033"
	// ShellPsExpanding: PowerShell expands $ and the backtick inside double quotes and changes the text.
	ShellPsExpanding known = "prc-029"
	// ShellUnparsed: The guard cannot see what the line runs.
	ShellUnparsed known = "prc-037"
	// ShellWrongShell: The other shell's syntax does something else here.
	ShellWrongShell known = "prc-032"
	// StateChangeClosed: The request for a change is closed already.
	StateChangeClosed known = "cfg-046"
	// StateChangeUnknown: The project has no request for a change with this number.
	StateChangeUnknown known = "cfg-045"
	// StateForeign: This folder is no SE project, so SE writes nothing here.
	StateForeign known = "cfg-033"
	// StateFormat: SE cannot read one of its own files in the project. Somebody may have changed it by hand.
	StateFormat known = "cfg-035"
	// StateNewAlready: This folder is an SE project already.
	StateNewAlready known = "cfg-047"
	// StateNewMark: SE cannot add its mark to the se.yaml that is here.
	StateNewMark known = "cfg-051"
	// StateNewName: A new project gets a folder of its name, and this name does not work for a folder.
	StateNewName known = "cfg-048"
	// StateNewTaken: A file or a folder with this name is here already, and SE does not touch it.
	StateNewTaken known = "cfg-049"
	// StateNewWho: Git does not know your name and your email, and it needs them to keep your work.
	StateNewWho known = "cfg-050"
	// StateNewer: A file of the project was written by a newer SE than yours.
	StateNewer known = "cfg-034"
	// StateProcess: SE cannot read the file that holds the steps of your process.
	StateProcess known = "cfg-036"
	// StateRead: SE cannot read a file of the project.
	StateRead known = "cfg-037"
	// StateStepDocuments: The step is not done, because the README does not lead to the list of the documents.
	StateStepDocuments known = "cfg-044"
	// StateStepEmpty: The step has written nothing yet, so there is nothing to keep.
	StateStepEmpty known = "cfg-040"
	// StateStepHeld: The output of the step is kept already, and nothing changed since then.
	StateStepHeld known = "cfg-041"
	// StateStepIncomplete: The step is not done. Its output does not say everything that the step asks for.
	StateStepIncomplete known = "cfg-042"
	// StateStepTests: The step is not done, because its tests do not do what the step needs. Before the build they must fail, and after it they must pass.
	StateStepTests known = "cfg-043"
	// StateStepUnknown: The process of this project has no step of this name.
	StateStepUnknown known = "cfg-039"
	// StateWrite: SE cannot write a file of the project.
	StateWrite known = "cfg-038"
	// StepHeading: Each output of a step has every heading of the step's template, so that a reviewer finds each part.
	StepHeading known = "chk-032"
	// StepOutputMissing: A finished step has an output at each path that it owns, so that the next step finds its input.
	StepOutputMissing known = "prc-006"
	// StepOutputSays: The output of a finished step says what the step must hold. Examples are a heading, an item with its check, or a test that fails before the build. An empty output helps nobody later.
	StepOutputSays known = "prc-001"
	// StepOutputTemplate: Each output of a step has the step's template, so that SE can check it.
	StepOutputTemplate known = "prc-007"
	// StoredEntry: Every entry of a file that SE keeps for you holds what its template allows, also one that somebody typed by hand. A row that SE cannot read would be lost without a word. A finding names the entry, the line and what to do. The register of risks, docs/raid.md, is such a file.
	StoredEntry known = "chk-116"
	// TemplatesFrozenEdited: The folder .se/frozen keeps the template versions of started items as they were. SE does not use a folder whose files changed.
	TemplatesFrozenEdited known = "itm-010"
	// TemplatesHome: A page that SE derives from an item is out of date at the next change of the item, so no commit takes it (PS2.4).
	TemplatesHome known = "doc-122"
	// TestAffected: Each test that a change reaches passes on its inputs now. A finding names the test that has no pass since the change.
	TestAffected known = "chk-003"
	// TestBudget: A test that counts the cost of an operation passes also when the operation runs over its budget. The note names the test, what it counted and the budget. A budget advises, and it stops no push and no release. The overhaul lists the open notes.
	TestBudget known = "chk-114"
	// TestFailed: Every test passes before the work is pushed. A test that failed before SE came counts too, once a change reaches it.
	TestFailed known = "chk-034"
	// TestFlaky: A test gives one result for its inputs. A note names the test that gave a pass and a fail on the same inputs. SE finds this in the kept results and never runs a test twice to find it. The note closes when the test or the code it builds from changes.
	TestFlaky known = "chk-004"
	// TestMissing: A test names each contract use and each error of the project, so that no promise is untested.
	TestMissing known = "chk-035"
	// TestNotRun: A check needed test results, and the tests did not run. A test that measures says here, as an information, what it lacks on this machine; no release waits for that one. The finding closes when the test ran and measured.
	TestNotRun known = "chk-042"
	// TestOs: The tests of the system door pass on this machine, so that locks, folders and links work here as SE expects.
	TestOs known = "chk-044"
	// TestRealOld: The tests of an I/O module run against the real thing after its code or its contract changed. So the stand-in of the other tests stays true.
	TestRealOld known = "chk-036"
	// TestkitHub: A test names a caller that the wiring does not have, or scripts a reply that does not read. Only the tests of SE show this.
	TestkitHub known = "chk-093"
	// TestkitPort: An element used the connection of another element. Only the tests of SE show this.
	TestkitPort known = "chk-094"
	// TestkitRefused: SE refused the call that a test made. Only the tests of SE show this.
	TestkitRefused known = "chk-095"
	// TestkitScript: An element made a call that its test does not expect. Only the tests of SE show this.
	TestkitScript known = "chk-092"
	// TestsDirect: A test run by hand runs every test; se test runs only the tests that the change touches (F29.a). The rule holds where se test can run the language in the project now, and always where the project itself sets rule.chk-121.level to block.
	TestsDirect known = "chk-121"
	// TestsSandboxClone: The copy of the sandbox repository cannot be put back to its start.
	TestsSandboxClone known = "chk-097"
	// TestsSandboxUrl: The tests of SE that change a repository run only in the one that is made for them.
	TestsSandboxUrl known = "chk-096"
	// TestselFailed: SE could not run the tests to their end.
	TestselFailed known = "chk-080"
	// TestselGoldenNone: No stored result changed. The test stores none, or it is the same as before.
	TestselGoldenNone known = "chk-083"
	// TestselNoCommit: The project has no commit yet, and SE tests what changed since the last one.
	TestselNoCommit known = "chk-082"
	// TestselRed: Tests fail, so SE does not go on.
	TestselRed known = "chk-078"
	// TestselResultsNone: SE has no result of the tests for this state of the project.
	TestselResultsNone known = "chk-084"
	// TestselResultsUnkept: SE could not store the results of the tests.
	TestselResultsUnkept known = "chk-085"
	// TestselStopped: The tests could not run, so nobody knows whether they pass.
	TestselStopped known = "chk-079"
	// TestselUnknown: No test or function fits this name.
	TestselUnknown known = "chk-081"
	// ToolMissing: A check tool that a rule needs did not run, so the rule checked nothing.
	ToolMissing known = "chk-037"
	// ToolfileAnswer: The process of a tool file ended, or its answer is no JSON.
	ToolfileAnswer known = "tlf-012"
	// ToolfileCommand: The tool file has no such command.
	ToolfileCommand known = "tlf-009"
	// ToolfileEntry: An entry of a tool file in se.yaml is not whole.
	ToolfileEntry known = "tlf-005"
	// ToolfileHash: A tool file is another one than the file whose hash se.yaml names.
	ToolfileHash known = "tlf-002"
	// ToolfileLate: A command of a tool file did not end in 10 minutes, so SE ended it.
	ToolfileLate known = "tlf-013"
	// ToolfileMissing: The tool file that se.yaml names is not there.
	ToolfileMissing known = "tlf-007"
	// ToolfileName: A tool file has the name of a command or of a tool of SE.
	ToolfileName known = "tlf-006"
	// ToolfileNode: A tool file needs Node, and this machine has none.
	ToolfileNode known = "tlf-014"
	// ToolfileNone: The project has no tool file of this name.
	ToolfileNone known = "tlf-008"
	// ToolfileRefused: SE does not take a tool file that se.yaml names. The finding says which rule it breaks. The other tools of the project go on.
	ToolfileRefused known = "tlf-001"
	// ToolfileRule: A file that se.yaml names as a tool file breaks a rule of tool files.
	ToolfileRule known = "tlf-003"
	// ToolfileSaid: The tool itself refused the call. The line is its own word.
	ToolfileSaid known = "tlf-011"
	// ToolfileVersion: The version of a tool file is another one than se.yaml says.
	ToolfileVersion known = "tlf-004"
	// ToolfileWho: An agent asks for a command of a tool file that only the person runs.
	ToolfileWho known = "tlf-010"
	// ToolsBuildFailed: Go could not build the source of the side tool.
	ToolsBuildFailed known = "cli-004"
	// ToolsNoGo: SE builds a side tool with Go on its first call, and Go cannot run.
	ToolsNoGo known = "cli-003"
	// ToolsNotBuilt: This copy of SE does not hold the side tool.
	ToolsNotBuilt known = "cli-002"
	// ToolsReplaced: A tool of SE does this step, so the step by hand is refused, and the refusal names the tool (C28).
	ToolsReplaced known = "prc-026"
	// TraceClipped: What is in the backlog is out of the work, and so is all that serves it alone. The finding names a link into the backlog from work that goes on.
	TraceClipped known = "chk-047"
	// TraceLook: What rests on a story, a use case or a requirement fits the text it has now. A finding says that this text changed since the last push, and that the named use case, requirement or test is still the one of then.
	TraceLook known = "chk-027"
	// TraceNothing: Every item, code file and test traces to an item, so that a change of a requirement shows all that it touches.
	TraceNothing known = "chk-028"
	// TraceOrphan: Every code file, element and test traces to a requirement or to an element. One that traces to nothing has no reason to exist, or its link is missing.
	TraceOrphan known = "chk-045"
	// TraceTestNotRequirement: A test names the requirement it verifies, so that you see for each requirement whether it holds. The finding names the test file and its tests without one. A file with no such line at all has the finding chk-028.
	TraceTestNotRequirement known = "chk-110"
	// TraceUnknown: Every ID in a trace names an item that exists.
	TraceUnknown known = "chk-046"
	// TraceUnserved: Each requirement is served by a design, by code or by a test, so that nothing you ask for is forgotten. The finding names the page and the requirements that nothing serves. It waits until the first requirement of the project is served.
	TraceUnserved known = "chk-111"
	// TrailerStep: A commit of a step names the step, so that the state of the process can be read from Git. The finding names a step that the process does not have.
	TrailerStep known = "chk-040"
	// ValuesBad: A named value has the form that SE reads - a number with its unit, or a text. The finding says what is wrong with it.
	ValuesBad known = "itm-013"
	// ValuesClash: A name stands for one value in an item.
	ValuesClash known = "itm-012"
	// ValuesDerive: A derived value can be calculated. The finding says what stops it - a missing input, units that do not fit, a division by zero, or a value that uses itself.
	ValuesDerive known = "itm-015"
	// ValuesFlow: A derived value only calculates with other values.
	ValuesFlow known = "itm-014"
	// ValuesMissing: A text that shows a named value links to a value that exists.
	ValuesMissing known = "itm-011"
	// VcAsk: A part of SE asked for a Git operation in a form that does not work.
	VcAsk known = "vc-013"
	// VcBranchDefault: You are on the main branch, and work never goes there directly.
	VcBranchDefault known = "vc-011"
	// VcBranchNone: No branch is checked out, so SE does not know where your work belongs.
	VcBranchNone known = "vc-010"
	// VcChangeIncomplete: A request for a change needs a title, and a reason when you close it.
	VcChangeIncomplete known = "vc-026"
	// VcChangeOther: The ID belongs to something else than a request for a change.
	VcChangeOther known = "vc-027"
	// VcConflict: Two branches changed the same lines, so Git cannot join them.
	VcConflict known = "vc-014"
	// VcCreateExists: This folder is a Git repository already, and SE does not make a second one.
	VcCreateExists known = "vc-028"
	// VcCreateLocalFailed: The repository on GitHub is there, but the one on this machine failed.
	VcCreateLocalFailed known = "vc-031"
	// VcCreateNameTaken: GitHub does not take the name of the repository. You may have one with this name.
	VcCreateNameTaken known = "vc-030"
	// VcCreateNoToken: SE may not make a repository on GitHub for you, because it has no right to.
	VcCreateNoToken known = "vc-029"
	// VcDecisionIncomplete: A decision needs a title, two or more options, the choice and its reason.
	VcDecisionIncomplete known = "vc-024"
	// VcDecisionUnknown: The project has no decision with this ID.
	VcDecisionUnknown known = "vc-025"
	// VcDefaultNone: Git does not say which branch is the main branch of the project.
	VcDefaultNone known = "vc-012"
	// VcGateFailed: A passed gate is kept on the remote. SE could not read the branch or the remote. The finding gives the reason.
	VcGateFailed known = "vc-005"
	// VcGateMissing: A passed gate is kept on the remote, so that another machine has it. The remote lacks the commit of the gate.
	VcGateMissing known = "vc-006"
	// VcGateMoved: A passed gate is kept on the remote. The branch of the remote moved while SE pushed.
	VcGateMoved known = "vc-002"
	// VcGateNoRemote: A passed gate is kept on the remote, so that another machine has it. This repository has no remote.
	VcGateNoRemote known = "vc-001"
	// VcGateNotMerged: A passed gate is kept on the remote. The branch of the remote holds commits that yours lacks.
	VcGateNotMerged known = "vc-003"
	// VcGateRefused: A passed gate is kept on the remote, and the remote refused the push. The finding gives its reason.
	VcGateRefused known = "vc-004"
	// VcGit: Git could not do a step that SE needs. The line gives the words of Git.
	VcGit known = "vc-007"
	// VcIdCount: SE gives a limited number of new IDs at once.
	VcIdCount known = "vc-019"
	// VcIdIndex: SE cannot see which IDs the project uses already, so it gives no new one.
	VcIdIndex known = "vc-021"
	// VcIdLedger: SE cannot read or write its list of the IDs that it gave on this machine.
	VcIdLedger known = "vc-023"
	// VcIdNew: The project does not use IDs with this first part yet.
	VcIdNew known = "vc-020"
	// VcIdPrefix: The first part of an ID is 1 to 4 letters, such as REQ or D.
	VcIdPrefix known = "vc-018"
	// VcIdRandom: The machine gave no random number, and SE needs one for a new ID.
	VcIdRandom known = "vc-022"
	// VcMoved: Somebody else pushed to this branch in the meantime.
	VcMoved known = "vc-015"
	// VcNoRepository: This folder is in no Git repository, and SE keeps its work in Git.
	VcNoRepository known = "vc-009"
	// VcOwner: Git does not work in this folder, because it belongs to another user of the machine.
	VcOwner known = "vc-008"
	// VcPathUnknown: The commit does not hold this file.
	VcPathUnknown known = "vc-017"
	// VcRefUnknown: The project has no branch, tag or commit of this name.
	VcRefUnknown known = "vc-016"
	// WorkAsk: A part of SE asked for the next step in a form that does not work.
	WorkAsk known = "wrk-001"
	// WorkIssue: SE cannot find the issue with its comments in the copy that se-flow keeps on this machine.
	WorkIssue known = "wrk-002"
)

// Rules gives each entry of the register whose level the person sets, by ID.
func Rules() []Entry {
	return []Entry{
		{ID: SettingsNotInForce, Name: "settings.not-in-force", Level: "warning"},
		{ID: SettingsNoMark, Name: "settings.no-mark", Level: "warning"},
		{ID: SettingsKeyUnknown, Name: "settings.key.unknown", Level: "warning"},
		{ID: SettingsKeyTwice, Name: "settings.key.twice", Level: "warning"},
		{ID: SettingsKeyMoved, Name: "settings.key.moved", Level: "warning"},
		{ID: SettingsModuleUnknown, Name: "settings.module.unknown", Level: "warning"},
		{ID: SettingsValue, Name: "settings.value", Level: "warning"},
		{ID: SettingsFileUnreadable, Name: "settings.file.unreadable", Level: "warning"},
		{ID: SettingsFileForm, Name: "settings.file.form", Level: "warning"},
		{ID: SettingsFileField, Name: "settings.file.field", Level: "warning"},
		{ID: SettingsLocalKey, Name: "settings.local.key", Level: "warning"},
		{ID: SettingsLevelFixed, Name: "settings.level.fixed", Level: "warning"},
		{ID: SettingsFiles, Name: "settings.files", Level: "block", Doors: []string{"write", "command"}, Expects: "a settings file changes only through se cfg"},
		{ID: SettingsAgentChange, Name: "settings.agent-change", Level: "block", Doors: []string{"command"}, Expects: "the person changes settings"},
		{ID: RequirementExample, Name: "requirement.example", Level: "warning", Doors: []string{"write"}, Expects: "each requirement has an example: an input and the output you expect", Was: "no-example"},
		{ID: LinksMissing, Name: "links.missing", Level: "error"},
		{ID: TestAffected, Name: "test.affected", Level: "error", Expects: "each test that a change reaches passes on its inputs now", Was: "tst-004"},
		{ID: TestFlaky, Name: "test.flaky", Level: "info", Expects: "a test gives one result for its inputs", Was: "tst-005"},
		{ID: BoundaryImport, Name: "boundary.import", Level: "error"},
		{ID: BoundaryGit, Name: "boundary.git", Level: "error"},
		{ID: DepTidy, Name: "dep.tidy", Level: "error", Was: "dep-001"},
		{ID: DepDuplicate, Name: "dep.duplicate", Level: "error", Was: "dep-002"},
		{ID: ProseSentence, Name: "prose.sentence", Level: "warning", Doors: []string{"write"}, Expects: "each sentence of the prose has at most 25 words", Was: "doc-003"},
		{ID: ProseWords, Name: "prose.words", Level: "warning", Doors: []string{"write"}, Expects: "the prose uses the common word, and no word of the blocked list", Was: "doc-003"},
		{ID: ProseForeshadow, Name: "prose.foreshadow", Level: "warning"},
		{ID: ProseOnce, Name: "prose.once", Level: "warning"},
		{ID: ProseBluf, Name: "prose.bluf", Level: "warning"},
		{ID: ProseSte, Name: "prose.ste", Level: "warning"},
		{ID: ProseShape, Name: "prose.shape", Level: "warning"},
		{ID: ProseReader, Name: "prose.reader", Level: "warning"},
		{ID: ProseBaseball, Name: "prose.baseball", Level: "warning"},
		{ID: IssuerefsDefers, Name: "issuerefs.defers", Level: "warning", Doors: []string{"write"}, Expects: "the repository reads without the issues: no sentence sends the reader to an issue", Was: "issuerefs.defers"},
		{ID: IssuerefsBare, Name: "issuerefs.bare", Level: "warning", Doors: []string{"write"}, Expects: "the repository reads without the issues: no sentence, list item or cell is only an issue reference", Was: "issuerefs.bare"},
		{ID: ErrShape, Name: "err.shape", Level: "error", Expects: "each error of SE has an ID that a manifest declares, and a remedy", Was: "err.shape"},
		{ID: IdTwice, Name: "id.twice", Level: "error", Expects: "each ID names one item of the project", Was: "ids-001"},
		{ID: IdByHand, Name: "id.by-hand", Level: "warning", Expects: "each item ID was taken from the ID service (se id)", Was: "ids-002"},
		{ID: TraceLook, Name: "trace.look", Level: "error", Expects: "what rests on a text was looked at after the text changed", Was: "trc-002"},
		{ID: TraceNothing, Name: "trace.nothing", Level: "warning", Expects: "every item, code file and test names an item it serves", Was: "trc-001"},
		{ID: ContractUnused, Name: "contract.unused", Level: "error", Doors: []string{"write"}, Expects: "every contract of the project is used by an element", Was: "des-004"},
		{ID: LinkBroken, Name: "link.broken", Level: "warning", Doors: []string{"write"}, Expects: "every Markdown link resolves to a file of the repository", Was: "doc-001"},
		{ID: ProseTable, Name: "prose.table", Level: "warning", Doors: []string{"write"}, Expects: "each table has a header row (Key and Value on a key-value table)", Was: "doc-003"},
		{ID: StepHeading, Name: "step.heading", Level: "warning", Doors: []string{"write"}, Expects: "each output of a step has every heading of the step's template", Was: "tpl-001"},
		{ID: ModuleBlock, Name: "module.block", Level: "error", Doors: []string{"write"}, Expects: "only a module's own folder holds the entries of its block list", Was: "mod-001"},
		{ID: TestFailed, Name: "test.failed", Level: "error", Expects: "every test passes", Was: "tst-001"},
		{ID: TestMissing, Name: "test.missing", Level: "error", Expects: "a test names each contract use and error of the project", Was: "tst-002"},
		{ID: TestRealOld, Name: "test.real-old", Level: "error", Expects: "the suite of an I/O module ran after its code and its contract last changed", Was: "tst-003"},
		{ID: ToolMissing, Name: "tool.missing", Level: "warning", Expects: "every check tool that a rule needs runs", Was: "se-001"},
		{ID: FormatMissing, Name: "format.missing", Level: "error", Doors: []string{"write"}, Expects: "every stored file starts with its format line", Was: "se-002"},
		{ID: LogGap, Name: "log.gap", Level: "warning", Expects: "SE writes every operation to the op log", Was: "se-003"},
		{ID: TrailerStep, Name: "trailer.step", Level: "warning", Expects: "a commit trailer names a step of the process", Was: "se-005"},
		{ID: SeFailed, Name: "se.failed", Level: "warning", Expects: "SE answers every command without a failure of its own", Was: "se-006"},
		{ID: TestNotRun, Name: "test.not-run", Level: "warning", Expects: "the tests run when a check needs their results", Was: "se-007"},
		{ID: SetupBroken, Name: "setup.broken", Level: "critical", Expects: "SE's own machinery (its hooks and installed files) is in force", Was: "se-008"},
		{ID: TestOs, Name: "test.os", Level: "warning", Expects: "the suite of the OS door passes on this machine", Was: "se-009"},
		{ID: TraceOrphan, Name: "trace.orphan", Level: "warning"},
		{ID: TraceUnknown, Name: "trace.unknown", Level: "error"},
		{ID: TraceClipped, Name: "trace.clipped", Level: "error", Expects: "nothing outside a backlogged branch links into it"},
		{ID: DatalangOther, Name: "datalang.other", Level: "error"},
		{ID: DatalangStale, Name: "datalang.stale", Level: "error"},
		{ID: RetroTracked, Name: "retro.tracked", Level: "error", Expects: "a retro report and its times stay out of the repository (F57.h)"},
		{ID: ReleaseRecordForm, Name: "release.record-form", Level: "error", Doors: []string{"write"}, Expects: "each release record holds what its template allows"},
		{ID: BuildDeparts, Name: "build.departs", Level: "error", Expects: "the build has the structure of step 5.5 (F57.f)"},
		{ID: FileForm, Name: "file.form", Level: "error", Doors: []string{"write"}, Expects: "a text file is UTF-8 with no byte order mark, and has one kind of line end"},
		{ID: LanguageNew, Name: "language.new", Level: "error", Doors: []string{"write"}, Expects: "each file is in a language that the project names"},
		{ID: TraceTestNotRequirement, Name: "trace.test-not-requirement", Level: "warning", Expects: "each test names the requirement it verifies"},
		{ID: TraceUnserved, Name: "trace.unserved", Level: "warning", Expects: "each requirement is served by a design, by code or by a test"},
		{ID: ReportAnswer, Name: "report.answer", Level: "warning", Doors: []string{"write"}, Expects: "a research report opens with its answer and asks at most three questions"},
		{ID: TestBudget, Name: "test.budget", Level: "info", Expects: "each operation with a budget of cost stays within it"},
		{ID: JoinLost, Name: "join.lost", Level: "error", Expects: "a join has what each parent added, or a message of the push names what goes"},
		{ID: StoredEntry, Name: "stored.entry", Level: "error", Doors: []string{"write"}, Expects: "each entry of a stored file holds what its template allows"},
		{ID: GitPushRelease, Name: "git.push-release", Level: "block", Doors: []string{"command"}, Expects: "the release branch and the tags move only through se release"},
		{ID: ReleaseRecord, Name: "release.record", Level: "block", Doors: []string{"write", "command"}, Expects: "the record of a release comes from the release"},
		{ID: RequirementNoExample, Name: "requirement.no-example", Level: "block", Doors: []string{"write", "command"}, Expects: "each requirement has an example before a push", Was: "no-example"},
		{ID: TestsDirect, Name: "tests.direct", Level: "block", Doors: []string{"command"}, Expects: "tests run through se test, which runs only the tests the change touches"},
		{ID: FilesOutside, Name: "files.outside", Level: "block", Doors: []string{"write", "command"}, Expects: "an agent writes only where the session works, or into the temp folder"},
		{ID: FilesLinkOutside, Name: "files.link-outside", Level: "block", Doors: []string{"write", "command"}, Expects: "a link in the repository leads to a file of the repository"},
		{ID: DocValue, Name: "doc.value", Level: "error"},
		{ID: DocUnknown, Name: "doc.unknown", Level: "error"},
		{ID: DocMissing, Name: "doc.missing", Level: "error"},
		{ID: DocState, Name: "doc.state", Level: "error"},
		{ID: DocRule, Name: "doc.rule", Level: "error"},
		{ID: DocsByHand, Name: "docs.by-hand", Level: "block", Doors: []string{"write", "command"}, Expects: "the data of a document of SE changes through se doc patch"},
		{ID: TemplatesHome, Name: "templates.home", Level: "block", Doors: []string{"write", "command"}, Expects: "each item has one home; SE derives views, forms and tool schemas and commits none (F44.c)"},
		{ID: HubPartPanic, Name: "hub.part.panic", Level: "critical"},
		{ID: HubPartStuck, Name: "hub.part.stuck", Level: "critical"},
		{ID: HubModuleDown, Name: "hub.module.down", Level: "critical"},
		{ID: HubAgain, Name: "hub.again", Level: "warning"},
		{ID: ResolveLinkDirect, Name: "resolve.link.direct", Level: "info"},
		{ID: HubModuleUnfit, Name: "hub.module.unfit", Level: "warning", Expects: "each installed module has a module.yaml and a contract.cue that SE reads, and names that no other module has"},
		{ID: ItemsLinkMissing, Name: "items.link-missing", Level: "error"},
		{ID: ItemsLinkAmbiguous, Name: "items.link-ambiguous", Level: "error"},
		{ID: ItemsUnreadable, Name: "items.unreadable", Level: "error"},
		{ID: ItemsTemplateUnknown, Name: "items.template-unknown", Level: "error"},
		{ID: ItemsFieldValue, Name: "items.field-value", Level: "error"},
		{ID: ItemsFieldUnknown, Name: "items.field-unknown", Level: "error"},
		{ID: ItemsFieldMissing, Name: "items.field-missing", Level: "error"},
		{ID: ItemsTemplateOld, Name: "items.template-old", Level: "warning"},
		{ID: ItemsTemplateVersionMissing, Name: "items.template-version-missing", Level: "error"},
		{ID: TemplatesFrozenEdited, Name: "templates.frozen-edited", Level: "error"},
		{ID: ValuesMissing, Name: "values.missing", Level: "error"},
		{ID: ValuesClash, Name: "values.clash", Level: "error"},
		{ID: ValuesBad, Name: "values.bad", Level: "error"},
		{ID: ValuesFlow, Name: "values.flow", Level: "error"},
		{ID: ValuesDerive, Name: "values.derive", Level: "error"},
		{ID: ItemsFacet, Name: "items.facet", Level: "error"},
		{ID: LearnReportIncomplete, Name: "learn.report-incomplete", Level: "error"},
		{ID: RetroReport, Name: "retro.report", Level: "block", Doors: []string{"write", "command"}, Expects: "an answer of the person goes into the report through se_retro_answer"},
		{ID: GitRetro, Name: "git.retro", Level: "block", Doors: []string{"command"}, Expects: "a commit adds no retro report (F57.h)"},
		{ID: StepOutputSays, Name: "step.output-says", Level: "error", Expects: "the output of a finished step says what the step must hold", Was: "step.output-says"},
		{ID: ProcessModel, Name: "process.model", Level: "error"},
		{ID: ProcessParam, Name: "process.param", Level: "error"},
		{ID: ProcessGuidance, Name: "process.guidance", Level: "error"},
		{ID: ProcessPin, Name: "process.pin", Level: "warning"},
		{ID: StepOutputMissing, Name: "step.output-missing", Level: "warning"},
		{ID: StepOutputTemplate, Name: "step.output-template", Level: "warning"},
		{ID: GuardUnanswered, Name: "guard.unanswered", Level: "warning"},
		{ID: GitForcePush, Name: "git.force-push", Level: "block", Doors: []string{"command"}, Expects: "an agent pushes through se push, which merges and checks first"},
		{ID: GitNoVerify, Name: "git.no-verify", Level: "block", Doors: []string{"command"}, Expects: "every push runs the pre-push checks"},
		{ID: GitHooksPath, Name: "git.hooks-path", Level: "block", Doors: []string{"command"}, Expects: "git runs the tracked hooks of the project"},
		{ID: GitDevBranch, Name: "git.dev-branch", Level: "warning", Doors: []string{"command"}, Expects: "the default branch moves only through se push"},
		{ID: ActsFlow, Name: "acts.flow", Level: "block", Doors: []string{"command"}, Expects: "only the person blesses, sends back, parks and marks urgent (F64)"},
		{ID: GitFlowMerge, Name: "git.flow-merge", Level: "off", Doors: []string{"command"}, Expects: "a project without se-flow merges as it wants"},
		{ID: GitFlowNew, Name: "git.flow-new", Level: "off", Doors: []string{"command"}, Expects: "a project without se-flow files its issues and pull requests as it wants"},
		{ID: GitHandover, Name: "git.handover", Level: "block", Doors: []string{"command"}, Expects: "a commit adds no handover file"},
		{ID: GitBigFiles, Name: "git.big-files", Level: "warning", Doors: []string{"command"}, Expects: "a commit adds no compiled program, no file over process.file-limit-kb, and not more than that in all of generated and binary files"},
		{ID: GitRecord, Name: "git.record", Level: "block", Doors: []string{"command"}, Expects: "only SE writes its records into a commit"},
		{ID: ToolsReplaced, Name: "tools.replaced", Level: "block", Doors: []string{"command"}, Expects: "a step that a tool replaces runs through the tool"},
		{ID: ShellNested, Name: "shell.nested", Level: "block", Doors: []string{"command"}, Expects: "one shell, never a shell inside another shell (DEC-U28 rule 2)"},
		{ID: ShellInlineCode, Name: "shell.inline-code", Level: "block", Doors: []string{"command"}, Expects: "no code through a quoted argument (DEC-U28 rule 1)"},
		{ID: ShellPsExpanding, Name: "shell.ps-expanding", Level: "block", Doors: []string{"command"}, Expects: "no $ or backtick inside double quotes in PowerShell (DEC-U28 rule 5)"},
		{ID: ShellHereString, Name: "shell.here-string", Level: "block", Doors: []string{"command"}, Expects: "no expanding here-string in PowerShell (DEC-U28 rule 5)"},
		{ID: ShellLongText, Name: "shell.long-text", Level: "block", Doors: []string{"command"}, Expects: "long text goes in a file or on standard input, never in a quoted argument (DEC-U28 rule 1)"},
		{ID: ShellWrongShell, Name: "shell.wrong-shell", Level: "block", Doors: []string{"command"}, Expects: "the syntax of the shell the call runs in (DEC-U28 rule 6)"},
		{ID: ShellOldShell, Name: "shell.old-shell", Level: "block", Doors: []string{"command"}, Expects: "PowerShell 7.3 or later, or bash; never Windows PowerShell 5.1 or cmd.exe (DEC-U28 rule 3)"},
		{ID: ActsReserved, Name: "acts.reserved", Level: "block", Doors: []string{"command"}, Expects: "only a person does a reserved act (F64)"},
		{ID: CardDirectWrite, Name: "card.direct-write", Level: "block", Doors: []string{"command"}, Expects: "a card's body goes to GitHub only through se-flow (node flow.html new or push), which writes nothing while a check fails (TR1)"},
		{ID: PrivateSend, Name: "private.send", Level: "block", Doors: []string{"command"}, Expects: "nothing private leaves this computer for a host that everybody can read (F54.d)"},
		{ID: ShellUnparsed, Name: "shell.unparsed", Level: "block", Doors: []string{"command"}, Expects: "a command line the guard can read (DEC-U28 rule 5)"},
		{ID: ToolfileRefused, Name: "toolfile.refused", Level: "warning"},
		{ID: VcGateNoRemote, Name: "vc.gate.no-remote", Level: "warning", Was: "vc/gate-not-pushed/no-remote"},
		{ID: VcGateMoved, Name: "vc.gate.moved", Level: "warning", Was: "vc/gate-not-pushed/moved"},
		{ID: VcGateNotMerged, Name: "vc.gate.not-merged", Level: "warning", Was: "vc/gate-not-pushed/not-merged"},
		{ID: VcGateRefused, Name: "vc.gate.refused", Level: "warning", Was: "vc/gate-not-pushed/refused"},
		{ID: VcGateFailed, Name: "vc.gate.failed", Level: "warning", Was: "vc/gate-not-pushed/failed"},
		{ID: VcGateMissing, Name: "vc.gate.missing", Level: "warning", Was: "vc/gate-not-pushed/missing"},
		{ID: IdsLedger, Name: "ids.ledger", Level: "block", Doors: []string{"write", "command"}, Expects: "a new ID comes from se id, which gives none twice"},
		{ID: GitPushDev, Name: "git.push-dev", Level: "block", Doors: []string{"command"}, Expects: "the default branch moves only through se push"},
	}
}

// Errors gives each entry of the register that is fixed: an error that stops what was asked.
func Errors() []Entry {
	return []Entry{
		{ID: AgentCommandPlace, Name: "agent.command.place", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AgentCommandGroup, Name: "agent.command.group", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AgentWorkspaceClosed, Name: "agent.workspace.closed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AgentVerdictNone, Name: "agent.verdict.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: AgentHookInvalid, Name: "agent.hook.invalid", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: AgentStatusNewer, Name: "agent.status.newer", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AgentTranscriptHarness, Name: "agent.transcript.harness", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AgentArtifactNone, Name: "agent.artifact.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: AgentArtifactAsk, Name: "agent.artifact.ask", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: AgentArtifactUnseen, Name: "agent.artifact.unseen", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AgentArtifactUnread, Name: "agent.artifact.unread", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: AgentArtifactChanged, Name: "agent.artifact.changed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: McpArgsInvalid, Name: "mcp.args.invalid", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: McpFailed, Name: "mcp.failed", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: BenchmarkBadAsk, Name: "benchmark.bad-ask", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: BenchmarkSuiteUnreadable, Name: "benchmark.suite-unreadable", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: BenchmarkEmptySuite, Name: "benchmark.empty-suite", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: BenchmarkTaskChanged, Name: "benchmark.task-changed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: BenchmarkNoOutcomes, Name: "benchmark.no-outcomes", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: BenchmarkNoSession, Name: "benchmark.no-session", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: BenchmarkRecording, Name: "benchmark.recording", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: BenchmarkReplay, Name: "benchmark.replay", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: BenchmarkHarnessFault, Name: "benchmark.harness-fault", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsNoProject, Name: "settings.no-project", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsNoChat, Name: "settings.no-chat", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsNoReason, Name: "settings.no-reason", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: SettingsPersonOnly, Name: "settings.person-only", Level: "error", Fixed: "only the person decides this"},
		{ID: SettingsQuery, Name: "settings.query", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: SettingsKeyMany, Name: "settings.key.many", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsParamSchema, Name: "settings.param.schema", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsParamNoDefault, Name: "settings.param.no-default", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsLocalTracked, Name: "settings.local.tracked", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsLocalPath, Name: "settings.local.path", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsLocalEditable, Name: "settings.local.editable", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsComponentList, Name: "settings.component.list", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsComponentPin, Name: "settings.component.pin", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsComponentConflict, Name: "settings.component.conflict", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsComponentRelease, Name: "settings.component.release", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsComponentCopy, Name: "settings.component.copy", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsComponentUnused, Name: "settings.component.unused", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsComponentNotFound, Name: "settings.component.not-found", Level: "error", Fixed: "what the command needs is not there"},
		{ID: SettingsComponentRemotes, Name: "settings.component.remotes", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsComponentLock, Name: "settings.component.lock", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateForeign, Name: "state.foreign", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateNewer, Name: "state.newer", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateFormat, Name: "state.format", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: StateProcess, Name: "state.process", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateRead, Name: "state.read", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: StateWrite, Name: "state.write", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: StateStepUnknown, Name: "state.step.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: StateStepEmpty, Name: "state.step.empty", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateStepHeld, Name: "state.step.held", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateStepIncomplete, Name: "state.step.incomplete", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: StateStepTests, Name: "state.step.tests", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateStepDocuments, Name: "state.step.documents", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateChangeUnknown, Name: "state.change.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: StateChangeClosed, Name: "state.change.closed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateNewAlready, Name: "state.new.already", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: StateNewName, Name: "state.new.name", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateNewTaken, Name: "state.new.taken", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateNewWho, Name: "state.new.who", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: StateNewMark, Name: "state.new.mark", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: SettingsProjectOnly, Name: "settings.project-only", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ProseParagraph, Name: "prose.paragraph", Level: "warning", Fixed: "no program checks this rule yet"},
		{ID: ProseGuess, Name: "prose.guess", Level: "warning", Fixed: "no program checks this rule yet"},
		{ID: ProseEnumeration, Name: "prose.enumeration", Level: "warning", Fixed: "no program checks this rule yet"},
		{ID: LandPushBlocked, Name: "land.push.blocked", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandNothing, Name: "land.nothing", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandApart, Name: "land.apart", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandCheckout, Name: "land.checkout", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandUncommitted, Name: "land.uncommitted", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandBusy, Name: "land.busy", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandHalfWay, Name: "land.half-way", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandPutBack, Name: "land.put-back", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: LandBranchCard, Name: "land.branch.card", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandBranchHeld, Name: "land.branch.held", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandRemoteNone, Name: "land.remote.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: LandRemoteSilent, Name: "land.remote.silent", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandRemoteRefused, Name: "land.remote.refused", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandRemoteMoved, Name: "land.remote.moved", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandReleaseNothing, Name: "land.release.nothing", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandReleaseFailed, Name: "land.release.failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandReleaseFindings, Name: "land.release.findings", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ChecksInput, Name: "checks.input", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ChecksFailed, Name: "checks.failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ChecksFindings, Name: "checks.findings", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ChecksOutside, Name: "checks.outside", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ChecksFileUnknown, Name: "checks.file.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ChecksAsk, Name: "checks.ask", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: ChecksTraceUnread, Name: "checks.trace.unread", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: ChecksTraceUnknown, Name: "checks.trace.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ChecksFitsNoReason, Name: "checks.fits.no-reason", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: ChecksFitsNothingOpen, Name: "checks.fits.nothing-open", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ChecksFindingRule, Name: "checks.finding.rule", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ChecksFindingClosed, Name: "checks.finding.closed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ChecksFindingTwice, Name: "checks.finding.twice", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: TestselRed, Name: "testsel.red", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: TestselStopped, Name: "testsel.stopped", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: TestselFailed, Name: "testsel.failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: TestselUnknown, Name: "testsel.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: TestselNoCommit, Name: "testsel.no-commit", Level: "error", Fixed: "what the command needs is not there"},
		{ID: TestselGoldenNone, Name: "testsel.golden.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: TestselResultsNone, Name: "testsel.results.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: TestselResultsUnkept, Name: "testsel.results.unkept", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: ReleaseBadAsk, Name: "release.bad-ask", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: ReleaseRunning, Name: "release.running", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ReleaseNoStart, Name: "release.no-start", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ReleaseBadStatus, Name: "release.bad-status", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ReleaseNewerStatus, Name: "release.newer-status", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ReleaseMergeFailed, Name: "release.merge-failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: TestkitScript, Name: "testkit.script", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: TestkitHub, Name: "testkit.hub", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: TestkitPort, Name: "testkit.port", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: TestkitRefused, Name: "testkit.refused", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: TestsSandboxUrl, Name: "tests.sandbox.url", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: TestsSandboxClone, Name: "tests.sandbox.clone", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: LandPublishPlace, Name: "land.publish.place", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandPublishBuild, Name: "land.publish.build", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandVersionNone, Name: "land.version.none", Level: "error", Fixed: "nothing says where the new number goes"},
		{ID: LandVersionUnreadable, Name: "land.version.unreadable", Level: "error", Fixed: "there is no number to count from"},
		{ID: LandVersionTagged, Name: "land.version.tagged", Level: "error", Fixed: "one version names one release"},
		{ID: SeUnexpected, Name: "se.unexpected", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ToolsNotBuilt, Name: "tools.not-built", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ToolsNoGo, Name: "tools.no-go", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ToolsBuildFailed, Name: "tools.build-failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: CliUsage, Name: "cli.usage", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: CliCommandUnknown, Name: "cli.command.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: CliPlace, Name: "cli.place", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: CliNotBuilt, Name: "cli.not-built", Level: "error", Fixed: "what the command needs is not there"},
		{ID: CliTerminal, Name: "cli.terminal", Level: "error", Fixed: "only the person decides this"},
		{ID: CliDeclined, Name: "cli.declined", Level: "error", Fixed: "only the person decides this"},
		{ID: CliInputTwice, Name: "cli.input.twice", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: CliInputUnreadable, Name: "cli.input.unreadable", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: AppHook, Name: "app.hook", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AppReleasePlace, Name: "app.release.place", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AppShowcaseAgent, Name: "app.showcase.agent", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: AppShowcaseFolder, Name: "app.showcase.folder", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: CliProjectWhich, Name: "cli.project.which", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: DocRefused, Name: "doc.refused", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocTemplate, Name: "doc.template", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocTemplateConflict, Name: "doc.template.conflict", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocCodeUntrusted, Name: "doc.code.untrusted", Level: "error", Fixed: "only the person decides this"},
		{ID: DocTrust, Name: "doc.trust", Level: "error", Fixed: "only the person decides this"},
		{ID: DocArgs, Name: "doc.args", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: DocPath, Name: "doc.path", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocExists, Name: "doc.exists", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocMissingHome, Name: "doc.missing-home", Level: "error", Fixed: "what the command needs is not there"},
		{ID: DocPatch, Name: "doc.patch", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocPage, Name: "doc.page", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocPullPushonly, Name: "doc.pull.pushonly", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocAdapter, Name: "doc.adapter", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: DocWrite, Name: "doc.write", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: DocDerived, Name: "doc.derived", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: HelpQuestion, Name: "help.question", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: HubNone, Name: "hub.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubUnanswered, Name: "hub.unanswered", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubRuns, Name: "hub.runs", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubLeaves, Name: "hub.leaves", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubLock, Name: "hub.lock", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubConnection, Name: "hub.connection", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubRegister, Name: "hub.register", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubStartLate, Name: "hub.start.late", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubStartClaim, Name: "hub.start.claim", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubStartFailed, Name: "hub.start.failed", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubTokenNone, Name: "hub.token.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubTokenUnknown, Name: "hub.token.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubWorkspaceInvalid, Name: "hub.workspace.invalid", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: HubAskInvalid, Name: "hub.ask.invalid", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: HubClaimUnknown, Name: "hub.claim.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubClaimUnanswered, Name: "hub.claim.unanswered", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubReplyBroken, Name: "hub.reply.broken", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: HubContractsNone, Name: "hub.contracts.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubDefaultBroken, Name: "hub.default.broken", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: HubValuesClosed, Name: "hub.values.closed", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubValuesNone, Name: "hub.values.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubValuesBroken, Name: "hub.values.broken", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: HubValuesWrite, Name: "hub.values.write", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: HubNameUnknown, Name: "hub.name.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubNameKind, Name: "hub.name.kind", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubNameFamily, Name: "hub.name.family", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubNameUnbound, Name: "hub.name.unbound", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubNameLead, Name: "hub.name.lead", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubModuleUnknown, Name: "hub.module.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubMessageType, Name: "hub.message.type", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubMessageSize, Name: "hub.message.size", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubSetWhole, Name: "hub.set.whole", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubSetGroup, Name: "hub.set.group", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubResponderTwice, Name: "hub.responder.twice", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubResponderFailed, Name: "hub.responder.failed", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubModuleStart, Name: "hub.module.start", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubModuleHello, Name: "hub.module.hello", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubModuleDisabled, Name: "hub.module.disabled", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubModuleStopped, Name: "hub.module.stopped", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubModuleStarting, Name: "hub.module.starting", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubModuleBroken, Name: "hub.module.broken", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: HubModulesNone, Name: "hub.modules.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubModulesBroken, Name: "hub.modules.broken", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: HubPortTaken, Name: "hub.port.taken", Level: "error", Fixed: "the calls of an open session go unchecked"},
		{ID: HubPortNone, Name: "hub.port.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: HubPortConfig, Name: "hub.port.config", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: ResolveManifest, Name: "resolve.manifest", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ResolveManifestUnreadable, Name: "resolve.manifest.unreadable", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: ResolveDeclaredTwice, Name: "resolve.declared-twice", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ResolveHelpSee, Name: "resolve.help.see", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ResolveCommandPurpose, Name: "resolve.command.purpose", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ResolveCommandPlace, Name: "resolve.command.place", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ResolveProject, Name: "resolve.project", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ResolveOwnsTwo, Name: "resolve.owns.two", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ResolveWriterTwo, Name: "resolve.writer.two", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: ResolveLinkUnknown, Name: "resolve.link.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ResolveNameMissing, Name: "resolve.name.missing", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ResolveNameUnknown, Name: "resolve.name.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ResolveTypeMismatch, Name: "resolve.type.mismatch", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ResolvePortBad, Name: "resolve.port.bad", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: MsgType, Name: "msg.type", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgVersion, Name: "msg.version", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgContractCompile, Name: "msg.contract.compile", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgContractNames, Name: "msg.contract.names", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgContractFrame, Name: "msg.contract.frame", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleText, Name: "msg.rule.text", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleEnum, Name: "msg.rule.enum", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleEntry, Name: "msg.rule.entry", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleGiven, Name: "msg.rule.given", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleBound, Name: "msg.rule.bound", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleMissing, Name: "msg.rule.missing", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleKind, Name: "msg.rule.kind", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleAbsent, Name: "msg.rule.absent", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: MsgRuleField, Name: "msg.rule.field", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: HubModuleOther, Name: "hub.module.other", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: HubNameClient, Name: "hub.name.client", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: InstallNone, Name: "install.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: InstallRecord, Name: "install.record", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallSource, Name: "install.source", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallReleaseUnknown, Name: "install.release.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: InstallPackages, Name: "install.packages", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallPackageRefused, Name: "install.package.refused", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallPackageFailed, Name: "install.package.failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallComponentUnknown, Name: "install.component.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: InstallComponentNone, Name: "install.component.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: InstallWrite, Name: "install.write", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: InstallDoor, Name: "install.door", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallRegister, Name: "install.register", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallRemove, Name: "install.remove", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallUpdateFolder, Name: "install.update.folder", Level: "error", Fixed: "what the command needs is not there"},
		{ID: InstallUpdateFailed, Name: "install.update.failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: InstallEditable, Name: "install.editable", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ItemsAsk, Name: "items.ask", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: ItemsUnknown, Name: "items.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ItemsPath, Name: "items.path", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ItemsOwner, Name: "items.owner", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ItemsForm, Name: "items.form", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ItemsFrontMatter, Name: "items.front-matter", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ItemsFilter, Name: "items.filter", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: ItemsStarting, Name: "items.starting", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ItemsIndex, Name: "items.index", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: ItemsChanged, Name: "items.changed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: NotesOp, Name: "notes.op", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: NotesNoContent, Name: "notes.no-content", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: NotesTaken, Name: "notes.taken", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: NotesNotFound, Name: "notes.not-found", Level: "error", Fixed: "what the command needs is not there"},
		{ID: NotesParse, Name: "notes.parse", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: NotesWrite, Name: "notes.write", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: NotesBadId, Name: "notes.bad-id", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LogWrite, Name: "log.write", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: LogRead, Name: "log.read", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: LogNoSession, Name: "log.no-session", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: LogNotFound, Name: "log.not-found", Level: "error", Fixed: "what the command needs is not there"},
		{ID: LogBadSession, Name: "log.bad-session", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LogFilter, Name: "log.filter", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: NotesElsewhere, Name: "notes.elsewhere", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: NotesNoText, Name: "notes.no-text", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: NotesNoSession, Name: "notes.no-session", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: NotesNoProject, Name: "notes.no-project", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: NotesNoId, Name: "notes.no-id", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: NotesNoTarget, Name: "notes.no-target", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: NotesPersonOnly, Name: "notes.person-only", Level: "error", Fixed: "only the person decides this"},
		{ID: NotesReportUnreadable, Name: "notes.report.unreadable", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: NotesReportForm, Name: "notes.report.form", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: NotesReportIncomplete, Name: "notes.report.incomplete", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: NotesReportIssue, Name: "notes.report.issue", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LearnBenchFailed, Name: "learn.bench.failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LearnRaidEntry, Name: "learn.raid.entry", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: LearnRaidUnknown, Name: "learn.raid.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: LearnRaidClosed, Name: "learn.raid.closed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LearnRetroFailed, Name: "learn.retro.failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LearnRetroNone, Name: "learn.retro.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: LearnRetroDecision, Name: "learn.retro.decision", Level: "error", Fixed: "what the command needs is not there"},
		{ID: LearnRetroAnswer, Name: "learn.retro.answer", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LearnRetroUnanswered, Name: "learn.retro.unanswered", Level: "error", Fixed: "what the command needs is not there"},
		{ID: LearnRetroFinding, Name: "learn.retro.finding", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LearnRaidTemplate, Name: "learn.raid.template", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: NotesUnknown, Name: "notes.unknown", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PagesUnknown, Name: "pages.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: PagesChoice, Name: "pages.choice", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PagesCopies, Name: "pages.copies", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PagesSnapshotNone, Name: "pages.snapshot.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: PagesSnapshotBroken, Name: "pages.snapshot.broken", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: PagesSnapshotLoads, Name: "pages.snapshot.loads", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PagesFormNone, Name: "pages.form.none", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: PagesFormTemplate, Name: "pages.form.template", Level: "error", Fixed: "what the command needs is not there"},
		{ID: PagesFormChanged, Name: "pages.form.changed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PagesFormFile, Name: "pages.form.file", Level: "error", Fixed: "what the command needs is not there"},
		{ID: PagesFormGone, Name: "pages.form.gone", Level: "error", Fixed: "what the command needs is not there"},
		{ID: PagesFormAnswer, Name: "pages.form.answer", Level: "error", Fixed: "the value from before stays, and the first line says how many answers SE took"},
		{ID: PagesFormOther, Name: "pages.form.other", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PagesFormTwice, Name: "pages.form.twice", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PagesObs, Name: "pages.obs", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ProcessRefused, Name: "process.refused", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ProcessPersonOnly, Name: "process.person-only", Level: "error", Fixed: "only the person decides this"},
		{ID: ProcessAct, Name: "process.act", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ProcessGate, Name: "process.gate", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ProcessModuleName, Name: "process.module.name", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ToolfileHash, Name: "toolfile.hash", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ToolfileRule, Name: "toolfile.rule", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: ToolfileVersion, Name: "toolfile.version", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ToolfileEntry, Name: "toolfile.entry", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: ToolfileName, Name: "toolfile.name", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ToolfileMissing, Name: "toolfile.missing", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ToolfileNone, Name: "toolfile.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ToolfileCommand, Name: "toolfile.command", Level: "error", Fixed: "what the command needs is not there"},
		{ID: ToolfileWho, Name: "toolfile.who", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ToolfileSaid, Name: "toolfile.said", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: ToolfileAnswer, Name: "toolfile.answer", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: ToolfileLate, Name: "toolfile.late", Level: "error", Fixed: "the part that answers cannot go on"},
		{ID: ToolfileNode, Name: "toolfile.node", Level: "error", Fixed: "what the command needs is not there"},
		{ID: VcGit, Name: "vc.git", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcOwner, Name: "vc.owner", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcNoRepository, Name: "vc.no-repository", Level: "error", Fixed: "what the command needs is not there"},
		{ID: VcBranchNone, Name: "vc.branch.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: VcBranchDefault, Name: "vc.branch.default", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcDefaultNone, Name: "vc.default.none", Level: "error", Fixed: "what the command needs is not there"},
		{ID: VcAsk, Name: "vc.ask", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: VcConflict, Name: "vc.conflict", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcMoved, Name: "vc.moved", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcRefUnknown, Name: "vc.ref.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: VcPathUnknown, Name: "vc.path.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: VcIdPrefix, Name: "vc.id.prefix", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcIdCount, Name: "vc.id.count", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcIdNew, Name: "vc.id.new", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcIdIndex, Name: "vc.id.index", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: VcIdRandom, Name: "vc.id.random", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcIdLedger, Name: "vc.id.ledger", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcDecisionIncomplete, Name: "vc.decision.incomplete", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: VcDecisionUnknown, Name: "vc.decision.unknown", Level: "error", Fixed: "what the command needs is not there"},
		{ID: VcChangeIncomplete, Name: "vc.change.incomplete", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: VcChangeOther, Name: "vc.change.other", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: VcCreateExists, Name: "vc.create.exists", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: VcCreateNoToken, Name: "vc.create.no-token", Level: "error", Fixed: "only the person decides this"},
		{ID: VcCreateNameTaken, Name: "vc.create.name-taken", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: VcCreateLocalFailed, Name: "vc.create.local-failed", Level: "error", Fixed: "nothing was written, so there is nothing to go on with"},
		{ID: PrivateList, Name: "private.list", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PrivateKind, Name: "private.kind", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PrivateNote, Name: "private.note", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PrivateSendStopped, Name: "private.send-stopped", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: PrivateUnread, Name: "private.unread", Level: "error", Fixed: "SE cannot read what it needs"},
		{ID: LandHookOther, Name: "land.hook.other", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: LandHookFailed, Name: "land.hook.failed", Level: "error", Fixed: "the command stopped here, and nothing after it ran"},
		{ID: WorkAsk, Name: "work.ask", Level: "error", Fixed: "the request lacks what SE needs to do it"},
		{ID: WorkIssue, Name: "work.issue", Level: "error", Fixed: "what the command needs is not there"},
	}
}
