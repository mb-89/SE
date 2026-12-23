// The layout of the RAID template (PS2.8): the text of the entry, then its fields.

layout: #Document & {
	node:  "document"
	title: "/body/lead"
	children: [
		{node: "section", heading: "The entry", children: [
			{node: "field", label: "Type", at: "/type"},
			{node: "field", label: "State", at: "/state"},
			{node: "field", label: "Probability", at: "/probability"},
			{node: "field", label: "Impact", at: "/impact"},
			{node: "field", label: "Tripwire", at: "/tripwire"},
			{node: "field", label: "Fallback", at: "/fallback"},
			{node: "field", label: "From", at: "/from"},
			{node: "field", label: "Check", at: "/check"},
		]},
	]
}
