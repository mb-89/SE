// acme/risk: a template of its own, with no se-std ancestor.
template: {name: "risk", ancestry: []}

#Risk: close({
	title!:  string & !=""
	level!:  "low" | "medium" | "high"
	reason?: string & !=""
})
