// The contracts of the names that the module sentinel answers and writes with its checks: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#values: "trace/current": {
	type:      "trace"
	holds:     "the trace derived from what exists: links, orphans, files that trace to nothing, suspects, clipped branches, per requirement"
	invariant: #Trace
	default:   #Unknown
}

#values: "results/tests": #Set & {
	type:      "result"
	key:       "test"
	holds:     "each test result for its inputs' hash, with the green points it serves"
	invariant: #Results
	default:   #Empty // no result: every test counts as not run
}

#requests: "checks/run": {
	asks:     "request"
	answers:  "item"
	does:     "gives the findings of the named files, or with all of every file of the project, as the files are now; the owner of the workspace's findings checks only what changed since it last checked. With all, due counts the files that it did not check yet: ask again, with more, which takes in no change that came after the first ask. With trace, nodes holds what each file gives to the trace instead. With kept, a process that checked the files itself says that it kept their findings: the owner checks them again, soon, and the answer has none. The session is the chat whose rule levels count"
	assume: args: close({paths: [#Text, ...#Text], kept?: true} | {all: true, more?: true} | {trace: true})
	guarantee: #Item & {fields: {read: int, due: int, found: _, missed: _, nodes?: _}}
}

#requests: "release/start": #Question & {
	does:     "runs every check at full strictness, and then asks the person for the release"
	assume: args: close({})
}
