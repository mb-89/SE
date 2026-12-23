// The layout of the requirement template (SET1.5).

layout: #Document & {
	node:  "document"
	title: "/title"
	children: [
		{node: "section", heading: "The requirement", children: [
			{node: "field", label: "ID", at: "/id"},
			{node: "field", label: "Kind", at: "/kind"},
			{node: "field", label: "Statement", at: "/statement"},
			{node: "field", label: "Why", at: "/why"},
			{node: "field", label: "Status", at: "/status"},
		]},
	]
}
