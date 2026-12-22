// The layout of the outputs of the steps (TPL1): the title, then each field in the order of its template. A step
// template has no layout of its own.

layout: #Document & {
	node:  "document"
	title: "/title"
	children: [{node: "widget", template: "se-std/step", at: ""}]
}
