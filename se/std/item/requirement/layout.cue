// The layout of the requirement template: the text, then its fields.

layout: #Document & {
	node:  "document"
	title: "/id"
	children: [
		{node: "section", heading: "The requirement", children: [
			{node: "field", label: "Text", at: "/body/lead"},
			{node: "field", label: "Type", at: "/type"},
			{node: "field", label: "Qualities", at: "/qualities"},
			{node: "field", label: "Phases", at: "/phases"},
			{node: "field", label: "Verification", at: "/body/sections/Verification/lead"},
			{node: "field", label: "Why", at: "/body/sections/Why/lead"},
			{node: "field", label: "From", at: "/from"},
			{node: "field", label: "Adds", at: "/body/sections/Adds/lead"},
			{node: "field", label: "Proposed, not decided", at: "/body/sections/Proposed, not decided/lead"},
		]},
	]
}
