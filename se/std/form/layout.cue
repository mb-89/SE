// The layout of the forms (TPL1): the title, then each field in the order of its template. A form with a picture of its
// own has its own layout.

layout: #Document & {
	node:  "document"
	title: "/title"
	children: [{node: "widget", template: "se-std/form", at: ""}]
}
