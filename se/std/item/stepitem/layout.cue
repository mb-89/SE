// The layout of the stepitem template (SET1.5).

layout: #Document & {
	node:  "document"
	title: "/title"
	children: [
		{node: "section", heading: "The step", children: [
			{node: "field", label: "ID", at: "/id"},
			{node: "field", label: "Role", at: "/role"},
			{node: "field", label: "Process", at: "/sipoc/process"},
			{node: "field", label: "Status", at: "/status"},
		]},
	]
}
