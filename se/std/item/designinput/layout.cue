// The layout of the designinput template (SET1.5).

layout: #Document & {
	node:  "document"
	title: "/title"
	children: [
		{node: "section", heading: "The design input", children: [
			{node: "field", label: "ID", at: "/id"},
			{node: "field", label: "Group", at: "/group"},
			{node: "field", label: "Build minutes", at: "/estimate_min"},
			{node: "field", label: "Status", at: "/status"},
		]},
	]
}
