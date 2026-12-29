// Chapter 6, Interfaces, integration tests and plan: the steps to the gate, each with its step model, row by row. Gate
// preparation and the gate come with the gate steps (PS5.1).
package model

uses: [=~"^6\\."]: tags: "chapter-6": true

// What an agent reads of the chapter before its first step: where the steps come from, the steps in short, and what is not here.
intros: "6": "Steps after the Last Planner System (Ballard and Howell). From the outside in: usage first, then the contracts between elements, then the work packages, then their tests; the inside must meet the outside. Each check sits at the lowest level that can make it, so nothing is tested twice. Element design is not here: each package gets its design input just before its work (chapter 7). 6.1 Usage in the stories: each story row gets its usage (command, agent tool or page action) and its expected result. These are the acceptance tests, and they define the outside interfaces. 6.2 Consistency check: once, before the contracts and the packages. Tools first, then a fresh reader checks what the walk changed against the rest. Each finding is fed forward. 6.3 Contracts between elements: the 5.5 interfaces, brought up to date. They come before the cut, because a contract can change the shape of a package. 6.4 Work packages: the work cut into packages, drafted locally and published when done. Enabler packages and spikes are packages too. 6.5 Package verification: each verification sentence one package can check goes to that package, with its contract tests. The tests are named in its design input and written in its build (chapter 7). 6.6 Integration tests: only what no single package and no story acceptance test covers. 6.7 Work plan: streams; a tool schedules the packages, enablers and spikes first, then risky ones. Each integration test is attached to the last package it needs: a green point, the only milestones. 6.8 Red for the right reason: every test of this chapter fails for the right reason, and each want can fail. 6.9 Gate preparation, then Gate 6. Then the parallel work starts (chapter 7). The contracts replace stand-ins"

// What the gate of the chapter passes on. Gate preparation and the gate ask for each. "(tool)" says that a tool checks it.
passes: "6": [
	"every step above has its inputs and its outputs",
	"each story row has its usage and expected result, and runs (tool)",
	"the consistency check ran, tools first; each finding is fed forward or has its reason",
	"each message type has one owner, a version and examples; both sides agree, and no contract runs past the hub (tool)",
	"each package names its element, its files, what it serves and its contracts",
	"each verification sentence sits at one level: a package, a story acceptance test or an integration test; none at two (tool)",
	"each package is in the plan with its stream and reviewer (no estimate); each integration test has a green point; the person blessed the plan",
	"every test is red for the right reason (tool)",
	"every note has a disposition; trace, cases, RAID, reuse and plan exit 0 (tools)",
]

uses: {
	"6.0": #Kickoff & {with: chapter: 6}
	"6.1": #Step & {
		name:   "Usage in the stories"
		inputs: ["6.0", "5.5", "2.1", "2.3", "3.2", "3.3"]
		owns:   ["ch6/usage-in-the-stories/"]
		model: {
			suppliers: [
				"Chapter 2: the stories and use cases",
				"Chapter 3: the requirements",
				"5.5: the elements and the outside interfaces",
				"The example format",
				"The person",
			]
			inputs: [
				"Each story row (\"You do, {project} does\")",
				"The order in which a newcomer learns {project}, and the conventions of the stories",
				"What every page of {project} has in common, where it has pages",
			]
			process: [
				"1. Walk (agent with the person): story by story, row by row. For each row, the usage as a user would like to use it (the command, agent tool or page action) and the expected result.",
				"2. Fence: each block names where it runs: shell, session, cloud or page.",
				"3. Earn its keep: a command only where it has a mechanical part; each command declares its places; no interface for hyper-specific needs.",
				"4. Lean: a warning or another small reaction is not a row.",
				"5. Record: each design change with its reason; each requirement change.",
			]
			outputs: [
				"Each story with its usage: the acceptance tests",
				"The outside interfaces: commands, agent tools, page actions",
				"The design changes with their reasons; new spikes",
			]
			customers: [
				"6.2 Consistency check: what the walk changed",
				"6.3 Contracts: the outside side of each element",
				"6.6 Integration tests",
				"Chapter 7: each package's design input",
			]
			enablers: [
				"Specification by example (Adzic)",
				"Design-first APIs",
				"Examples that run",
			]
			why: [
				"An interface written after the inside carries the inside's knowledge; a user does not have it. Written first, from the user's side, the inside must meet it, and the APIs stay simple.",
			]
			skip: [
				"Never for a change that a user sees. A change inside one element starts at 6.3.",
			]
		}
	}
	"6.2": #Step & {
		name:   "Consistency check"
		inputs: ["6.0", "6.1"]
		owns:   ["ch6/consistency-check/"]
		model: {
			suppliers: [
				"6.1: what the walk changed",
				"The repository: records, design inputs, plan",
			]
			inputs: [
				"The design changes of 6.1",
				"The requirements, the RAID register, the design inputs and the plan, as far as they are there",
			]
			process: [
				"1. Tools first: trace, cases, RAID, reuse and plan; each error is fixed.",
				"2. Read (a fresh reader with the repository, not one session's memory): the new work against itself and against the rest of the system.",
				"3. Each new synergy: is it used? Each conflict: resolve it, or name why not.",
				"4. Feed forward: each finding goes into the design inputs, or to the step that writes them.",
			]
			outputs: [
				"The findings, each fed forward or with its reason",
				"The tools at exit 0",
			]
			customers: [
				"6.3 Contracts",
				"6.4 Work packages",
				"Gate 6",
			]
			enablers: [
				"Change impact analysis",
				"Tools before reviews",
			]
			why: [
				"The walk changes things that ripple through the rest of the system. Contracts and packages cut on a broken trace cut the wrong work.",
			]
			skip: [
				"Never, once 6.1 changed something.",
			]
		}
	}
	"6.3": #Step & {
		name:   "Contracts between elements"
		inputs: ["6.0", "5.5", "6.1", "6.2"]
		owns:   ["ch6/contracts-between-elements/"]
		model: {
			suppliers: [
				"5.5: the interfaces, the elements, the element DSM",
				"6.1: the outside interfaces",
				"6.2: the findings",
				"The wiring: modules stay local",
			]
			inputs: [
				"The 5.5 interfaces: each flow that crosses an element edge, and each shared store",
				"The message types the usage implies",
			]
			process: [
				"1. Update (tool, agent): each 5.5 interface against the usage of 6.1; each crossing flow and each shared store.",
				"2. Message types (agent): owner, version, fields, errors and examples, written from the readers' side; the schema in CUE.",
				"3. Ports (agent): each element names the types it sends and reads, locally; a wiring file binds each port to a hub subject with one writer.",
				"4. Derive (tool): pool all contracts; per element, every test it must meet goes to its package.",
				"5. Check (tool): both sides agree; no contract runs between two elements past the hub; each outside thing has one I/O module.",
			]
			outputs: [
				"One contract per message type, with its examples",
				"The ports per element and the wiring file",
				"The contract tests per element",
				"The tool report",
			]
			customers: [
				"6.4 Work packages: a contract can change a package's shape",
				"6.5: each package's contract tests",
				"6.7: the hand-offs between streams",
				"Gate 6",
			]
			enablers: [
				"Consumer-driven contracts (Pact)",
				"Interface control documents (NASA SE Handbook)",
				"Small interfaces, deep elements (Ousterhout); each element hides one decision (Parnas)",
			]
			why: [
				"Interfaces cross the packages, so no single package can decide them. Decided before the cut, they can still reshape a package; decided once, each element is built and tested alone. The contracts replace stand-ins.",
			]
			skip: [
				"When a change adds no crossing flow, no store and no message type. A change to a contract starts here.",
			]
		}
	}
	"6.4": #Step & {
		name:   "Work packages"
		inputs: ["6.0", "5.5", "5.6", "6.1", "6.2", "6.3"]
		owns:   ["ch6/work-packages/"]
		model: {
			suppliers: [
				"5.5: the elements",
				"5.6: the trace, from each requirement to its elements",
				"6.1: the new spikes",
				"6.2: the findings",
				"6.3: the contracts",
				"The preliminary packages, their design inputs and the reuse index, where there are some",
			]
			inputs: [
				"The elements and their contracts",
				"What each requirement needs (the trace)",
			]
			process: [
				"1. Cut (agent): the work into packages, each doing one thing: one process sentence, one output, the files it owns, what it serves, the contracts it offers and uses, its tests, its reviewer. No estimate.",
				"2. Mark trivial: boilerplate packages that meet the person nowhere and use only fixed contracts. They go from the plan to the merge under the plan bless, with no review of their own.",
				"3. Prepare: each card gives its worker what it needs to start at once: the inputs with their links, the references and what to look for in them, and the open points it inherits. The design input is not written here: a worker writes it in the loop, so the build starts early.",
				"4. Enablers: the modules most other packages use, the tools the iteration needs, and a spike for each assumption a design rests on, each as a package.",
				"5. Draft locally; when the cut is done, publish the packages: with the flow each is an issue, without it its file is all there is.",
			]
			outputs: [
				"The packages, each with its prepared card and no design input",
				"The enabler packages and spikes",
			]
			customers: [
				"6.5 Package verification",
				"6.7 Work plan",
			]
			enablers: [
				"Work breakdown structure (NASA SE Handbook)",
				"A preliminary plan",
			]
			why: [
				"A package that one worker can build alone, on one side of its contracts, needs no waiting and no meeting. A prepared card lets the loop start at once: the design inputs are written while earlier packages build. Trivial packages keep the build going while the person works on the pages.",
			]
			skip: [
				"Never.",
			]
		}
	}
	"6.5": #Step & {
		name:   "Package verification"
		inputs: ["6.0", "6.4", "6.3", "5.6", "3.2", "3.3"]
		owns:   ["ch6/package-verification/"]
		model: {
			suppliers: [
				"6.4: the packages and what each serves",
				"6.3: the contracts each package offers",
				"5.6: the fitness tests",
				"Chapter 3: the verification sentences",
				"The trace",
			]
			inputs: [
				"Each verification sentence and the packages that serve it",
			]
			process: [
				"1. Split (tool): a sentence served by one package goes to that package. A sentence served by packages on one chain goes to the last of them; its test runs against the real earlier packages. A sentence served by unordered packages goes on to 6.6.",
				"2. Contracts (tool): each package gets the contract tests of the contracts it offers, generated from the 6.3 schemas. Each fitness test of 5.6 goes the same way: to the one package that can run it, else on to 6.6.",
				"3. Check (agent): each allocation against the sentence's words; a sentence a story acceptance test already checks is not tested again.",
				"No package test is written here: a worker names them in the design input and writes them in the build, in the loop.",
			]
			outputs: [
				"Per package: the sentences and contract tests it must pass, on its card",
				"The sentences that span unordered packages",
			]
			customers: [
				"6.6 Integration tests",
				"Chapter 7: each package's design input",
			]
			enablers: [
				"Test at the lowest level that can check it (test pyramid; NASA verification)",
				"Tools: the trace",
			]
			why: [
				"A test is written where all it needs is known. A test across packages needs only the contracts, so it is written now. A test inside a package needs its design, so its worker writes it. Each check is made once, at the lowest level that can check it.",
			]
			skip: [
				"Never.",
			]
		}
	}
	"6.6": #Step & {
		name:   "Integration tests"
		inputs: ["6.0", "6.5", "6.1"]
		owns:   ["ch6/integration-tests/"]
		model: {
			suppliers: [
				"6.5: the sentences that span packages",
				"6.1: the usage and the example format",
			]
			inputs: [
				"Each verification sentence that unordered packages serve and no story acceptance test covers",
				"The example format",
			]
			process: [
				"1. Write (agent): one integration test per such sentence, in the example format.",
				"2. Judge only where no mechanical test can check: a fixture, a rubric, a pass rule, and why no mechanical test can substitute.",
				"3. Read (a reader who did not write the tests): each test against its words; a gap is a change request.",
			]
			outputs: [
				"The integration tests, each naming the words it serves and the packages it needs",
				"The change requests from the read",
			]
			customers: [
				"6.7 Work plan: the green points",
				"6.8 Red for the right reason",
				"Chapter 8 Verification and validation, which is not there yet",
			]
			enablers: [
				"NASA verification matrix; ISO/IEC/IEEE 29119-3",
				"Integration strategies (Pezzè and Young)",
			]
			why: [
				"A test that no package owns is written by no one. Only the rest is written here, so nothing is tested twice.",
			]
			skip: [
				"When every sentence, and every fitness test of 5.6, sits with a package or a story acceptance test.",
			]
		}
	}
	"6.7": #Step & {
		name:   "Work plan"
		inputs: ["6.0", "6.4", "6.3", "6.6"]
		owns:   ["ch6/work-plan/"]
		model: {
			suppliers: [
				"6.4: the packages",
				"6.3: the contracts",
				"6.6: the integration tests",
				"The person: the deadline",
			]
			inputs: [
				"The packages and their dependencies (no estimates)",
				"The integration tests and the packages each needs",
				"The number of workers",
			]
			process: [
				"1. Streams (agent): group the packages; the hand-offs between streams are the contracts of 6.3.",
				"2. Schedule (tool): the packages on N workers: enabler packages and spikes first, then risky packages, then the longest remaining chain.",
				"3. Green points (tool): each integration test at the last package it needs; that package's acceptance runs it.",
				"4. Bless (the person, in the cockpit).",
			]
			outputs: [
				"The packages in streams, scheduled",
				"The green points: the only milestones",
				"The projection against the deadline; the baseline of the progress map",
			]
			customers: [
				"Chapter 7: the queue follows the plan",
				"The cockpit",
			]
			enablers: [
				"Last Planner System (Ballard and Howell)",
				"Tools: the scheduler of the plan",
			]
			why: [
				"Each side of a hand-off promises to meet its contract, and the other side tests against that promise. So the streams run in parallel without waiting, and progress counts what works.",
			]
			skip: [
				"Never.",
			]
		}
	}
	"6.8": #Step & {
		name:   "Red for the right reason"
		inputs: ["6.0", "6.1", "6.3", "6.6"]
		owns:   ["ch6/red-for-the-right-reason/", "tests/"]
		model: {
			suppliers: [
				"6.1: the acceptance tests",
				"6.3: the contract tests",
				"6.6: the integration tests",
			]
			inputs: [
				"Every test written in this chapter",
			]
			process: [
				"1. Write (agent): the tests of this chapter that are not yet there as files, into tests/: the usage of 6.1, the contract tests of 6.3, the integration tests of 6.6. Run (tool): every test.",
				"2. Each fails for the right reason: the part that it tests is not built.",
				"3. Each want can fail: a test that passes before the build, or that holds if {project} does nothing, tests nothing.",
				"The tests of this chapter stand in tests/. Those of a package come in chapter 7, beside its code in src/.",
			]
			outputs: [
				"Every test red, each with its reason",
				"The tests that failed for a wrong reason, fixed",
			]
			customers: [
				"Chapter 7: what to make green",
				"Gate 6",
			]
			enablers: [
				"Red, green, refactor (Beck)",
				"Tools: the test command of 6.5",
			]
			why: [
				"A test that cannot fail, or fails for another reason, says nothing when it turns green.",
			]
			skip: [
				"Never.",
			]
		}
	}
}

// The method cards that name a step of this chapter.
uses: {
	"6.1": tags: {"methods": true, "interface-requirements": true}
	"6.3": tags: {"methods": true, "interface-requirements": true}
}
