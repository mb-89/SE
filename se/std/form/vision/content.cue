// The form se-std/form/vision (TPL1.2, with TPL1.3 and TPL1.4): what changes for whom, and why now.

template: {name: "form/vision", version: "1.0.0", ancestry: ["se-std/form"], steps: ["1.1", "1.2", "1.3"]}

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
	// What do people do now, and what does it cost them?
	today!: #Text
	// What is missing between today and the vision?
	gap!: #Text
	// What makes this the time to do it?
	why_now!: #Text
}

#Vision: Vision
