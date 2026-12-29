// What the output of each step of chapter 6 must say (F61.i). A step is green only when its output says it. skip holds the rules that
// let an output go; an output with none is always asked. person holds what the person decides, open what they have still to answer.
package model

uses: {
	"6.1": holds: [{
		in: "ch6/usage-in-the-stories/"
		sections: [
			{name: "Usage", says: "Each story with its usage: the acceptance tests"},
			{name: "Rows", says: "for each row of each story: the command, agent tool or page action, and the expected result"},
			{name: "Where it runs", says: "for each block: shell, session, cloud or page", short: true},
			{name: "Places", says: "for each command, the places that it declares; or none", none: true, short: true},
			{name: "Outside interfaces", says: "The outside interfaces: commands, agent tools, page actions", short: true},
			{name: "Requirement changes", says: "each change of a requirement; or none", none: true},
			{name: "Design changes", says: "The design changes with their reasons; new spikes", none: true},
		]
		titles: [{by: "Want", from: "ch2/user-stories/"}]
		skip:   ["Never for a change that a user sees. A change inside one element starts at 6.3."]
		open: ["where a change of a requirement is written down. Until then here, below \"Requirement changes\", and in the requirement itself, in chapter 3: its step, 3.2 or 3.3, is open again then, and so is what reads it"]
		person: ["the usage of each story row, as a user would like to use it, and its expected result"]
	}]
	"6.2": holds: [{
		in: "ch6/consistency-check/"
		sections: [
			{name: "Findings", says: "The findings, each fed forward or with its reason", none: true},
			{name: "Synergies and conflicts", says: "each new synergy: is it used; each conflict: resolved, or why not", none: true},
			{name: "Tools", says: "The tools at exit 0"},
			{name: "Each tool", says: "trace, cases, RAID, reuse and plan, each with its exit code"},
			{name: "Reader", says: "the fresh reader, who worked with the repository and not from the memory of one session", fresh: "the repository"},
		]
		skip: ["Never, once 6.1 changed something."]
		open: ["what the fresh reader gets beside the repository, so that they see the whole design. Until then the repository is all there is", "where a finding goes beside the design inputs. Until then an issue of its own with the flow, and without it an issue in the RAID register, docs/raid.md", "which of the tools for the trace, the cases, the RAID register, the reuse and the plan another project has. Until then se check --trace for the trace and se check --all for the rest that SE checks; say of each other one that there is none"]
	}]
	"6.3": holds: [{
		in: "ch6/contracts-between-elements/"
		items: {prefix: "CT", says: "One contract per message type, with its examples", labels: [
			{name: "Message", says: "the type of the message", short: true},
			{name: "Owner", says: "the element that owns it", short: true},
			{name: "Version", says: "its version", short: true},
			{name: "Fields", says: "its fields, written from the readers' side"},
			{name: "Errors", says: "its errors; or none", none: true},
			{name: "Examples", says: "its examples"},
			{name: "Schema", says: "where its schema stands", short: true},
		]}
		sections: [
			{name: "Ports", says: "The ports per element and the wiring file"},
			{name: "Each port", says: "for each element, the types it sends and reads; for each hub subject, its one writer"},
			{name: "Shared stores", says: "each shared store, with the contract of what stands in it; or none", none: true},
			{name: "Contract tests", says: "The contract tests per element"},
			{name: "Report", says: "The tool report"},
			{name: "Checked", says: "both sides agree, no contract runs past the hub, and each outside thing has one I/O module"},
		]
		names: [{prefix: "E", from: "ch5/element-structure/"}]
		skip:  ["When a change adds no crossing flow, no store and no message type. A change to a contract starts here."]
		open: ["whether the hub between the elements holds for every project, or only where the design has one. Until then for every project", "in which language the schema is written where a project has no CUE. Until then in one that the project has, and \"Schema\" says where it stands", "where a change inside one element starts when it adds no flow, no store and no message type. Until then this step goes by its own rule, and the change starts in 6.4", "which tool pools the contracts and writes the report. Until then you do it by hand, and \"Report\" says what you compared"]
	}]
	"6.4": holds: [{
		in: "ch6/work-packages/"
		files: {prefix: "W", says: "The packages, each with its prepared card and no design input", parts: [
			{name: "Does", says: "the one thing it does, as one process sentence"},
			{name: "Output", says: "its one output"},
			{name: "Element", says: "the element it builds; or none for a spike", short: true, none: true},
			{name: "Files", says: "the files it owns", short: true, none: true},
			{name: "Serves", says: "what it serves", short: true, none: true},
			{name: "Contracts", says: "the contracts it offers and uses", short: true, none: true},
			{name: "Tests", says: "its tests", short: true, none: true},
			{name: "Waits for", says: "the packages that it waits for, by their numbers; or none", short: true, none: true},
			{name: "Reviewer", says: "its reviewer", short: true},
			{name: "Kind", says: "a package, an enabler, which is also a tool that the iteration needs, or a spike", short: true},
			{name: "Trivial", says: "yes for boilerplate that meets the person nowhere and uses only fixed contracts, else no", short: true},
			{name: "Card", says: "what its worker needs to start at once: the inputs with their links, the references and what to look for in them, and the open points it inherits"},
		]}
		sections: [
			{name: "Enabler packages and spikes", says: "The enabler packages and spikes", short: true, none: true},
			{name: "Assumptions", says: "each assumption that a design rests on, with its spike; or none", short: true, none: true},
			{name: "Elements without a package", says: "each element that no package builds, by its number, and why; or none", none: true},
		]
		names: [{prefix: "E", from: "ch5/element-structure/"}]
	}]
	"6.5": holds: [{
		in: "ch6/package-verification/"
		sections: [
			{name: "Per package", says: "Per package: the sentences and contract tests it must pass, on its card", short: true},
			{name: "Across packages", says: "The sentences that span unordered packages", none: true, short: true},
			{name: "Fitness tests", says: "each fitness test of 5.6, with the package that runs it or that it goes on to 6.6; or none", none: true},
			{name: "In a story", says: "the sentences that a story acceptance test already checks, each with its story: they are not tested again; or none", none: true, short: true},
		]
		lines: [{name: "Test command", says: "the one command that runs all tests from the top folder: SE needs it to run them"}]
		names: [{prefix: "W", from: "ch6/work-packages/", files: true}, {prefix: "F", from: "ch3/functional-requirements/"}, {prefix: "IF", from: "ch3/functional-requirements/"}, {prefix: "C", from: "ch3/functional-requirements/"}, {prefix: "Q", from: "ch3/quality-requirements/"}]
		open: ["whether the sentences and contract tests of a package stand here, or on its card in the work packages. Until then here", "where SE may ask for the command that runs the tests. Until then here, on the line \"Test command\"", "which tool splits the sentences and makes the contract tests. Until then you do both by hand"]
	}]
	"6.6": holds: [{
		in: "ch6/integration-tests/"
		sections: [
			{name: "Tests", says: "The integration tests, each naming the words it serves and the packages it needs"},
			{name: "Judged", says: "for each test that no mechanical test can check: a fixture, a rubric, a pass rule, and why no mechanical test can substitute; or none", none: true},
			{name: "Read", says: "The change requests from the read", none: true},
			{name: "Each change request", says: "for each one, its issue or its entry in docs/raid.md; or none", none: true},
			{name: "Reader", says: "who read each test against its words, and did not write the tests"},
		]
		skip: ["When every sentence, and every fitness test of 5.6, sits with a package or a story acceptance test."]
		open: ["where a change request goes. Until then an issue of its own with the flow, and without it an issue in the RAID register, docs/raid.md"]
	}]
	"6.7": holds: [{
		in: "ch6/work-plan/"
		sections: [
			{name: "Streams", says: "The packages in streams, scheduled: (each package by its number, in the order of the plan, with its reviewer and the packages that it waits for); (why they stand in this order, where there are two or more: enabler packages and spikes first, then risky packages, then the longest remaining chain)", short: true},
			{name: "Backlog", says: "each package that is not done now, on a line of its own: \"W3: <why>\". Only the person puts one there, so propose it to them", short: true, none: true},
			{name: "Green points", says: "The green points: the only milestones: (each integration test with the last package that it needs)", short: true, none: true},
			{name: "Hand-offs", says: "the hand-offs between the streams: the contracts", short: true, none: true},
			{name: "Trivial packages", says: "each package that goes from the plan to the merge under this bless, with no review of its own, by its number and what it does; or none", none: true},
			{name: "Projection", says: "The projection against the deadline; the baseline of the progress map"},
		]
		names:  [{prefix: "W", from: "ch6/work-packages/", files: true, below: "Streams", later: "Backlog"}]
		lines: [{name: "Deadline", says: "the deadline that the person gave; or none", none: true}]
		person: [
			"the plan: the packages in their streams, their order, their reviewers, the hand-offs between the streams, the green points and the projection against the deadline",
			"the packages below \"Trivial packages\": they go from the plan to the merge under this bless, with no review of their own. Name each of them to the person, or say that there is none",
			"the packages below \"Backlog\": they are not built now. Name each of them to the person with what it does and why, or say that there is none",
		]
		open: ["from what the first projection is made, when there are no estimates and nothing is measured yet. Until then from the number of the packages and the longest chain, and it says so", "where the projection stands, when it rests on measured times. Until then here, with no measured time in it", "how many workers there are when nobody says it. Until then as many as the settings of the flow allow, and without the flow one", "what the projection is made against when you gave no deadline. Until then against none: it says only the order", "which tool schedules the packages. Until then you do it by hand, by the three rules of this step"]
	}]
	"6.8": holds: [{
		in: "ch6/red-for-the-right-reason/"
		sections: [
			{name: "Red", says: "Every test red, each with its reason"},
			{name: "Can fail", says: "for each test, that it does not pass before the build and does not hold if nothing is done"},
			{name: "Fixed", says: "The tests that failed for a wrong reason, fixed", none: true},
		]
	}, {
		in:      "tests/"
		tests:   "fail"
		command: "ch6/package-verification/"
	}]
}
