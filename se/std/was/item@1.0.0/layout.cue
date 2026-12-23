// The layout of the item template (SET1.4): the title and the fields of an item.

layout: #Document & {
	node:  "document"
	title: "/title"
	children: [
		{node: "section", heading: "The item", children: [
			{node: "field", label: "ID", at: "/id"},
			{node: "field", label: "Status", at: "/status"},
		]},
	]
}
