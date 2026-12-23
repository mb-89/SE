// The layout of the Pugh template (SET1.1, D12): the title, the matrix with its totals and suggestion, and the
// candidates with what each one is.

layout: #Document & {
	node:  "document"
	title: "/title"
	children: [
		{node: "matrix", rows: "/criteria", columns: "/candidates", datum: "/datum"},
		{node: "section", heading: "The candidates", children: [
			{node: "field", label: "What it is", each: "/candidates", at: "/what"},
		]},
	]
}
