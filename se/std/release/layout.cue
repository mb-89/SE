// The layout of the record of a release (TPL1.39): its version, then its branch and its report.

layout: #Document & {
	node:  "document"
	title: "/version"
	children: [
		{node: "field", label: "Branch", at: "/branch"},
		{node: "field", label: "Report", at: "/report"},
	]
}
