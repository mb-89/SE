// The form se-std/form/vision (TPL1.2): what changes for whom.

template: {name: "form/vision", version: "1.0.0", ancestry: ["se-std/form"], steps: ["1.1"]}

Vision: {
	Form
	// What is different for whom once this exists?
	vision!: #Text
	// What do we want, the most important first?
	goals!: #Texts
	// Which goal wins when two conflict?
	conflict!: #Text
	the_bet!: close({
		// What do we believe?
		belief!: #Text
		// What would prove us wrong?
		wrong_if!: #Text
	})
}

#Vision: Vision
