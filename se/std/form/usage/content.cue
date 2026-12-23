// The form se-std/form/usage (TPL1.26): how a reader tries each story, and what they see. These are the acceptance tests.

template: {name: "form/usage", version: "1.0.0", ancestry: ["se-std/form"], steps: ["6.1"]}

Usage: {
	Form
	usage!: [_, ...] & [...close({
		// Which story?
		story!: =~"^S[0-9]+$"
		// What does the reader do: the exact command or action?
		try_this!: #Text
		// What do they see then?
		see_this!: #Text
	})]
}

#Usage: Usage
