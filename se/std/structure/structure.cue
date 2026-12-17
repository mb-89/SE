// The layout vocabulary of SE documents (SET1.1, D12). A layout is a tree of nodes; a node refers to the content
// by JSON Pointer (RFC 6901). SET1.1 has the nodes that the Pugh matrix needs.

#Pointer: =~"^(/[^/]*)*$"

#Node: #Document | #Section | #Field | #Matrix | #Widget

// The whole document: its title and its parts, in order.
#Document: close({
	node:  "document"
	title: #Pointer
	children: [...#Node]
})

// A part with a heading.
#Section: close({
	node:    "section"
	heading: string & !=""
	children: [...#Node]
})

// One value of the content, with its label. each: the field is shown once for each item of the list at the
// pointer, at the relative pointer of the item.
#Field: close({
	node:  "field"
	label: string & !=""
	at:    #Pointer
	each?: #Pointer
})

// A decision matrix: rows from one list, columns from another. Each cell is the mark of a column for a row, at
// marks/<row key>/mark, and its reason at marks/<row key>/because. Totals are weight times mark, summed.
#Matrix: close({
	node:    "matrix"
	rows:    #Pointer
	columns: #Pointer
	datum:   #Pointer
})

// An instance of another template inside the document, at the pointer (SET1.2). An adapter draws it natively, by
// an ancestor of its template, or as a table of its fields.
#Widget: close({
	node:     "widget"
	template: string & !=""
	at:       #Pointer
	label?:   string & !=""
})
