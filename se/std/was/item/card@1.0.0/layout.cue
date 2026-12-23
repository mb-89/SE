// The layout of the card template (SET1.4): the title, what the card does and what it owns.

layout: #Document & {
	node:  "document"
	title: "/title"
	children: [
		{node: "section", heading: "The card", children: [
			{node: "field", label: "ID", at: "/id"},
			{node: "field", label: "Kind", at: "/kind"},
			{node: "field", label: "What it does", at: "/do"},
			{node: "field", label: "What it delivers", at: "/out"},
			{node: "field", label: "Checks", at: "/test"},
			{node: "field", label: "Build minutes", at: "/estimate_min"},
		]},
	]
}
