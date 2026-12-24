// The contracts of the names that vc answers and writes: their meaning and types (MOD1.4). The types of the messages and what the names
// share stand in se/internal/msg/contracts.cue; the examples are in examples.cue beside this file.
package msg

#requests: "ids/take": #Question & {
	does:     "gives 1 to 100 new IDs of a prefix, unique on this machine and its branches, with no network (VC2.5, VC2.6); a new prefix needs for, what it names"
	assume: args: close({prefix: #Text, n?: int & >=1 & <=100, for?: #Text})
	guarantee: {lines: [_, ...]}
}

#requests: "vc/read": {
	asks:    "request"
	answers: "item"
	does:    "log, trailed (the commits with an SE-Step trailer, without their files), show, files, changed, unmerged (the files of a merge with a conflict), remotes (DEC-U11)"
	wait:    10 // git reads each file of a big or cold tree
	assume: args: close({op: "log" | "head" | "trailed" | "show" | "files" | "changed" | "unmerged" | "remotes" | "behind", ref?: #Text, path?: #Text})
	guarantee: #Item
}

#requests: "vc/write": #Question & {
	does:    "init, commit, branch, merge, fetch, push with the expected remote id, tag (VC1 D1)"
	assume: args: close({
		op:       "init" | "commit" | "branch" | "merge" | "fetch" | "push" | "tag"
		branch?:  #Text
		into?:    #Text
		name?:    #Text
		message?: #Text
		expect?:  #Text
		if op == "push" {expect!: #Text...} // push with the expected remote id
	})
}
